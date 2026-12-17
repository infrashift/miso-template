// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package manager

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"sync"
	"time"

	"github.com/infrashift/miso-template/child"
	"github.com/infrashift/miso-template/config"
	dep "github.com/infrashift/miso-template/dependency"
	"github.com/infrashift/miso-template/logging"
	"github.com/infrashift/miso-template/template"
	"github.com/infrashift/miso-template/watch"
)

const (
	// viewLimit is the number of views that we consider reasonable before we
	// warn the user that they might be DDoSing their OpenMiso cluster.
	viewLimit = 128
)

// Runner responsible rendering Templates and invoking Commands.
type Runner struct {
	// ErrCh and DoneCh are channels where errors and finish notifications occur.
	ErrCh  chan error
	DoneCh chan struct{}

	// ServerErrCh is a channel to surface error responses from the server up the calling stack
	// and will only hold a maximum of one error at a time
	ServerErrCh chan error

	// config is the Config that created this Runner. It is used internally to
	// construct other objects and pass data.
	config *config.Config

	// signals sending output to STDOUT instead of to a file.
	dry bool

	// outStream and errStream are the io.Writer streams where the runner will
	// write information. These can be modified by calling SetOutStream and
	// SetErrStream accordingly.

	// inStream is the ioReader where the runner will read information.
	outStream, errStream io.Writer
	inStream             io.Reader

	// templates is the list of calculated templates.
	templates []*template.Template

	// renderEvents is a mapping of a template ID to the render event.
	renderEvents map[string]*RenderEvent

	// renderEventLock protects access into the renderEvents map
	renderEventsLock sync.RWMutex

	// renderedCh is used to signal that a template has been rendered
	renderedCh chan struct{}

	// renderEventCh is used to signal that there is a new render event. A
	// render event doesn't necessarily mean that a template has been rendered,
	// only that templates attempted to render and may have updated their
	// dependency sets.
	renderEventCh chan struct{}

	// dependencies is the list of dependencies this runner is watching.
	dependencies map[string]dep.Dependency

	// dependenciesLock is a lock around touching the dependencies map.
	dependenciesLock sync.Mutex

	// token watcher
	openbaoTokenWatcher *watch.Watcher
	// watcher is the watcher this runner is using.
	watcher *watch.Watcher

	// brain is the internal storage database of returned dependency data.
	brain *template.Brain

	// child is the child process under management. This may be nil if not running
	// in exec mode.
	child *child.Child

	// childLock is the internal lock around the child process.
	childLock sync.RWMutex

	// quiescenceMap is the map of templates to their quiescence timers.
	// quiescenceCh is the channel where templates report returns from quiescence
	// fires.
	// quiescenceRun is the template that was triggered to render via
	// its respective timer. This flag is an optimization used to avoid infinite
	// rendering when multiple templates exist.
	quiescenceMap map[string]*quiescence
	quiescenceCh  chan *template.Template
	quiescenceRun *template.Template

	// dedup is the deduplication manager if enabled
	dedup *DedupManager

	// Env represents a custom set of environment variables to populate the
	// template and command runtime with. These environment variables will be
	// available in both the command's environment as well as the template's
	// environment.
	// NOTE this is only used when CT is being used as a library.
	Env map[string]string

	// stopLock is the lock around checking if the runner can be stopped
	stopLock sync.Mutex

	// stopped is a boolean of whether the runner is stopped
	stopped bool

	// fileWrites has the sum of the last writes for each template and file: see
	// writeFiles.
	fileWrites map[string]string

	// readyCh is a channel used to signal readiness to the systemd init system.
	// When a struct{} is sent on this channel, it triggers a notification to systemd
	// that the application is ready. This helps in managing application state and
	// integration with systemd's readiness protocol.
	readyCh chan struct{}

	// baseLog is the logger that the runner gets. The parts of the runner get it
	// and add their component. logger adds the component "runner".
	baseLog *slog.Logger
	logger  *slog.Logger
}

// RenderEvent captures the time and events that occurred for a template
// rendering.
type RenderEvent struct {
	// Missing is the list of dependencies that we do not yet have data for, but
	// are contained in the watcher. This is different from unwatched dependencies,
	// which includes dependencies the watcher has not yet started querying for
	// data.
	MissingDeps *dep.Set

	// Template is the template attempting to be rendered.
	Template *template.Template

	// Contents is the raw, rendered contents from the template.
	Contents []byte

	// TemplateConfigs is the list of template configs that correspond to this
	// template.
	TemplateConfigs []*config.TemplateConfig

	// Unwatched is the list of dependencies that are not present in the watcher.
	// This value may change over time due to the n-pass evaluation.
	UnwatchedDeps *dep.Set

	// UpdatedAt is the last time this render event was updated.
	UpdatedAt time.Time

	// Used is the full list of dependencies seen in the template. Because of
	// the n-pass evaluation, this number can change over time. The dependencies
	// in this list may or may not have data. This just contains the list of all
	// dependencies parsed out of the template with the current data.
	UsedDeps *dep.Set

	// WouldRender determines if the template would have been rendered. A template
	// would have been rendered if all the dependencies are satisfied, but may
	// not have actually rendered if the file was already present or if an error
	// occurred when trying to write the file.
	WouldRender bool

	// LastWouldRender marks the last time the template would have rendered.
	LastWouldRender time.Time

	// DidRender determines if the Template was actually written to disk. In dry
	// mode, this will always be false, since templates are not written to disk
	// in dry mode. A template is only rendered to disk if all dependencies are
	// satisfied and the template is not already in place with the same contents.
	DidRender bool

	// LastDidRender marks the last time the template was written to disk.
	LastDidRender time.Time

	// ForQuiescence determines if this event is returned early in the
	// render loop due to quiescence. When evaluating if all templates have
	// been rendered we need to know if the event is triggered by quiescence
	// and if we can skip evaluating it as a render event for those purposes
	ForQuiescence bool

	// Error contains the error encountered while rendering the template.
	Error error
}

// NewRunner makes a runner for the configuration. With dry, the runner writes the
// templates to its output and not to files. NewRunner gives a value to each empty
// field of conf, and the runner keeps conf. So the caller can find its template
// configurations in TemplateConfigMapping.
//
// The runner and all its parts write their records to the logger. Each record
// has the attribute "component", for example "runner" or "watcher". A nil logger
// writes no record.
func NewRunner(conf *config.Config, dry bool, logger *slog.Logger) (*Runner, error) {
	if conf == nil {
		conf = config.DefaultConfig()
	}
	conf.Finalize()
	baseLog := logging.OrDiscard(logger)
	runnerLog := baseLog.With("component", "runner")
	runnerLog.Info("creating new runner", "dry", dry, "once", conf.Once)

	// The JSON form does not contain the passwords and the tokens.
	text, err := json.Marshal(conf)
	if err != nil {
		return nil, fmt.Errorf("runner: %w", err)
	}
	runnerLog.Debug("final config", "config", string(text))

	r := &Runner{
		ErrCh:         make(chan error),
		DoneCh:        make(chan struct{}),
		ServerErrCh:   make(chan error, 1),
		config:        conf,
		dry:           dry,
		inStream:      os.Stdin,
		outStream:     os.Stdout,
		errStream:     os.Stderr,
		renderEvents:  make(map[string]*RenderEvent, len(*conf.Templates)),
		renderedCh:    make(chan struct{}, 1),
		renderEventCh: make(chan struct{}, 1),
		dependencies:  make(map[string]dep.Dependency),
		brain:         template.NewBrain(),
		quiescenceMap: make(map[string]*quiescence),
		quiescenceCh:  make(chan *template.Template),
		fileWrites:    make(map[string]string),
		baseLog:       baseLog,
		logger:        runnerLog,
	}
	r.templates, err = newTemplates(conf)
	if err != nil {
		return nil, err
	}
	err = r.connect()
	if err != nil {
		r.stopWatchers()
		return nil, err
	}
	return r, nil
}

// connect makes the clients and the parts of the runner that use them.
func (r *Runner) connect() error {
	clients, err := NewClientSet(r.config, r.baseLog)
	if err != nil {
		return err
	}
	clients.SetOpenBaoLease(dep.OpenBaoLease{
		DefaultDuration:  config.TimeDurationVal(r.config.OpenBao.DefaultLeaseDuration),
		RenewalThreshold: *r.config.OpenBao.LeaseRenewalThreshold,
	})
	// The first queries need the token.
	r.openbaoTokenWatcher, err = watch.OpenBaoTokenWatcher(clients, r.config.OpenBao)
	if err != nil {
		return err
	}
	r.watcher = newWatcher(r.config, clients, r.baseLog)

	switch {
	case !config.BoolVal(r.config.Dedup.Enabled):
		return nil
	case r.config.Once:
		r.logger.Info("disabling de-duplication in once mode")
		return nil
	}
	r.dedup = NewDedupManager(r.config.Dedup, clients, r.brain, r.templates, r.baseLog)
	return nil
}

// newTemplates reads all the templates of the configuration.
func newTemplates(conf *config.Config) ([]*template.Template, error) {
	templates := make([]*template.Template, 0, len(*conf.Templates))
	for _, c := range *conf.Templates {
		left, right := config.StringVal(c.LeftDelim), config.StringVal(c.RightDelim)
		if left == "" {
			left = config.StringVal(conf.DefaultDelims.Left)
		}
		if right == "" {
			right = config.StringVal(conf.DefaultDelims.Right)
		}
		tmpl, err := template.NewTemplate(&template.NewTemplateInput{
			Source:           config.StringVal(c.Source),
			Contents:         config.StringVal(c.Contents),
			ErrMissingKey:    config.BoolVal(c.ErrMissingKey),
			ErrFatal:         config.BoolVal(c.ErrFatal),
			LeftDelim:        left,
			RightDelim:       right,
			ExtFuncMap:       c.ExtFuncMap,
			FunctionDenylist: c.FunctionDenylist,
			SandboxPath:      config.StringVal(c.SandboxPath),
			Destination:      config.StringVal(c.Destination),
			Config:           c,
			ReaderFunc:       conf.ReaderFunc,
		})
		if err != nil {
			return nil, err
		}
		templates = append(templates, tmpl)
	}
	return templates, nil
}

// Start renders the templates and then waits for changes. It returns after a call
// of Stop, after an error, or at the end of the once mode. It puts an
// error in ErrCh. The caller starts it as a goroutine.
func (r *Runner) Start() {
	r.logger.Info("starting")
	err := r.start()
	if err == nil {
		return
	}
	// After a call of Stop, the caller does not read the error.
	select {
	case r.ErrCh <- err:
	case <-r.DoneCh:
		r.logger.Debug("error after the stop", "error", err)
	}
}

// start is Start, but it returns the error.
func (r *Runner) start() error {
	if err := r.storePid(); err != nil {
		return err
	}
	var dedupCh <-chan struct{}
	if r.dedup != nil {
		r.dedup.Start()
		dedupCh = r.dedup.UpdateCh()
	}

	// The first run finds the dependencies. It also renders each template that has
	// none.
	r.logger.Debug("running initial templates")
	if err := r.Run(); err != nil {
		return err
	}
	if r.config.ParseOnly {
		r.logger.Info("ParseOnly mode and all templates parsed")
		r.Stop()
		return nil
	}

	for r.active() {
		finished, err := r.step(dedupCh)
		if err != nil || finished {
			return err
		}
	}
	return nil
}

// step waits for one change and renders the templates again. It reports finished
// at the end of the once mode.
func (r *Runner) step(dedupCh <-chan struct{}) (finished bool, err error) {
	r.logWatches()
	if r.allTemplatesRendered() {
		r.logger.Debug("all templates rendered")
		err = r.afterRender()
		if err != nil {
			return false, err
		}
		if r.config.Once {
			return true, r.finishOnce()
		}
	}
	changed, err := r.waitForChange(dedupCh)
	if err != nil || !changed {
		return false, err
	}
	return false, r.Run()
}

// logWatches writes the number of the dependencies to the log.
func (r *Runner) logWatches() {
	size := r.watcher.Size()
	if size > viewLimit {
		r.logger.Warn("watching too many dependencies: this many queries can overload the servers", "dependencies", size)
		return
	}
	r.logger.Debug("watching dependencies", "dependencies", size)
}

// afterRender does the work that must wait until all the templates have their
// first result.
func (r *Runner) afterRender() error {
	if r.readyCh != nil {
		select {
		case r.readyCh <- struct{}{}:
		case <-r.DoneCh:
			return nil
		}
	}
	r.startQuiescence()
	return r.startExec()
}

// startExec starts the child process of the exec mode, if it does not run.
func (r *Runner) startExec() error {
	c := r.config.Exec
	if c.Command.Empty() {
		return nil
	}
	r.childLock.Lock()
	defer r.childLock.Unlock()
	if r.child != nil || !r.active() {
		return nil
	}
	started, err := r.spawn(c, 0)
	if err != nil {
		return err
	}
	r.child = started
	return nil
}

// childExitCh gives the channel with the exit code of the child process. The
// channel changes when the child process starts again. It is nil if there is no
// child process.
func (r *Runner) childExitCh() <-chan int {
	r.childLock.RLock()
	defer r.childLock.RUnlock()
	if r.child == nil {
		return nil
	}
	return r.child.ExitCh()
}

// finishOnce ends the once mode. If there is a child process, it waits for the
// end of it.
func (r *Runner) finishOnce() error {
	r.logger.Info("once mode and all templates rendered")
	if exitCh := r.childExitCh(); exitCh != nil {
		r.stopDedup()
		r.stopWatchers()
		r.logger.Info("waiting for child process to exit")
		select {
		case code := <-exitCh:
			r.logger.Info("child process exited", "code", code)
			return NewChildDiedError(code)
		case <-r.DoneCh:
		}
	}
	r.Stop()
	return nil
}

// waitForChange waits for one event. It reports that the program must render the
// templates again.
func (r *Runner) waitForChange(dedupCh <-chan struct{}) (bool, error) {
	select {
	case view := <-r.watcher.DataCh():
		r.Receive(view.Dependency(), view.Data())
		// Read all the data that is ready. Then one run uses all of it. This function
		// is the only reader of the channel.
		for range len(r.watcher.DataCh()) {
			view = <-r.watcher.DataCh()
			r.Receive(view.Dependency(), view.Data())
		}
	case <-dedupCh:
		// This instance got or lost a lock, or the leader wrote new data.
		r.logger.Info("watcher triggered by de-duplication manager")
	case err := <-r.watcher.ErrCh():
		r.logger.Error("watcher reported error", "error", err)
		return false, err
	case err := <-r.watcher.ServerErrCh():
		r.reportServerError(err)
		return false, nil
	case err := <-r.openbaoTokenWatcher.ErrCh():
		r.logger.Error("openbao token watcher reported error", "error", err)
		return false, err
	case tmpl := <-r.quiescenceCh:
		// Without its timer, the next run renders this template.
		r.logger.Debug("received template from quiescence", "template", tmpl.ID())
		r.quiescenceRun = tmpl
		delete(r.quiescenceMap, tmpl.ID())
	case code := <-r.childExitCh():
		r.logger.Info("child process exited", "code", code)
		return false, NewChildDiedError(code)
	case <-r.DoneCh:
		r.logger.Info("received finish")
		return false, nil
	}
	return true, nil
}

// reportServerError puts the error in ServerErrCh. The channel has space for one
// error. So the function removes an old error that the caller did not read.
func (r *Runner) reportServerError(err error) {
	r.logger.Error("sending server error back to caller", "error", err)
	select {
	case old := <-r.ServerErrCh:
		r.logger.Debug("the caller did not read the error", "error", old)
	default:
	}
	// This function is the only writer, so the channel has space now.
	r.ServerErrCh <- err
}

// active returns false after a call of Stop.
func (r *Runner) active() bool {
	select {
	case <-r.DoneCh:
		return false
	default:
		return true
	}
}

// Stop halts the execution of this runner and its subprocesses.
func (r *Runner) Stop() {
	r.internalStop(false)
}

// StopImmediately behaves like Stop but won't wait for any splay on any child
// process it may be running.
func (r *Runner) StopImmediately() {
	r.internalStop(true)
}

// TemplateRenderedCh returns a channel that will be triggered when one or more
// templates are rendered.
func (r *Runner) TemplateRenderedCh() <-chan struct{} {
	return r.renderedCh
}

// RenderEventCh returns a channel that will be triggered when there is a new
// render event.
func (r *Runner) RenderEventCh() <-chan struct{} {
	return r.renderEventCh
}

// RenderEvents returns the render events for each template was rendered. The
// map is keyed by template ID.
func (r *Runner) RenderEvents() map[string]*RenderEvent {
	r.renderEventsLock.RLock()
	defer r.renderEventsLock.RUnlock()

	return maps.Clone(r.renderEvents)
}

func (r *Runner) internalStop(immediately bool) {
	r.stopLock.Lock()
	defer r.stopLock.Unlock()

	if r.stopped {
		return
	}

	r.logger.Info("stopping")
	r.stopDedup()
	r.stopWatchers()
	r.stopChild(immediately)

	if err := r.deletePid(); err != nil {
		r.logger.Warn("could not remove the pid file", "path", *r.config.PidFile, "error", err)
	}

	r.stopped = true

	close(r.DoneCh)
}

func (r *Runner) stopDedup() {
	if r.dedup != nil {
		r.logger.Debug("stopping de-duplication manager")
		r.dedup.Stop()
	}
}

func (r *Runner) stopWatchers() {
	if r.watcher != nil {
		r.logger.Debug("stopping watcher")
		r.watcher.Stop()
	}
	if r.openbaoTokenWatcher != nil {
		r.logger.Debug("stopping openbao token watcher")
		r.openbaoTokenWatcher.Stop()
	}
}

func (r *Runner) stopChild(immediately bool) {
	r.childLock.RLock()
	defer r.childLock.RUnlock()

	if r.child != nil {
		if immediately {
			r.logger.Debug("stopping child process immediately")
			r.child.StopImmediately()
		} else {
			r.logger.Debug("stopping child process")
			r.child.Stop()
		}
	}
}

// Receive accepts a Dependency and data for that dep. This data is
// cached on the Runner. This data is then used to determine if a Template
// is "renderable" (i.e. all its Dependencies have been downloaded at least
// once).
func (r *Runner) Receive(d dep.Dependency, data any) {
	r.dependenciesLock.Lock()
	defer r.dependenciesLock.Unlock()

	// Just because we received data, it does not mean that we are actually
	// watching for that data. How is that possible you may ask? Well, this
	// Runner's data channel is pooled, meaning it accepts multiple data views
	// before actually blocking. While this runner is performing a Run() and
	// executing diffs, it may be possible that more data was pushed onto the
	// data channel pool for a dependency that we no longer care about.
	//
	// Accepting this dependency would introduce stale data into the brain, and
	// that is simply unacceptable. In fact, it is a fun little bug:
	//
	//     https://github.com/hashicorp/consul-template/issues/198
	//
	// and by "little" bug, I mean really big bug.
	if _, ok := r.dependencies[d.String()]; ok {
		r.logger.Debug("receiving dependency", "dependency", d.String())
		r.brain.Remember(d, data)
	}
}

// Signal sends a signal to the child process, if it exists. Any errors that
// occur are returned.
func (r *Runner) Signal(s os.Signal) error {
	r.childLock.RLock()
	defer r.childLock.RUnlock()
	if r.child == nil {
		return nil
	}
	return r.child.Signal(s)
}

// SetReadyChannel sets the readyCh channel which is used to signal readiness to the systemd init system.
// The channel should be a struct{} channel, and when an empty struct is sent on this channel,
// it will trigger a notification to systemd that the application is ready.
func (r *Runner) SetReadyChannel(ch chan struct{}) {
	r.readyCh = ch
}

// diffAndUpdateDeps iterates through the current map of dependencies on this
// runner and stops the watcher for any deps that are no longer required.
//
// At the end of this function, the given depsMap is converted to a slice and
// stored on the runner.
func (r *Runner) diffAndUpdateDeps(depsMap map[string]dep.Dependency) {
	r.dependenciesLock.Lock()
	defer r.dependenciesLock.Unlock()

	// Diff and up the list of dependencies, stopping any unneeded watchers.
	r.logger.Debug("diffing and updating dependencies")

	for key, d := range r.dependencies {
		if _, ok := depsMap[key]; !ok {
			r.logger.Debug("the dependency is no longer needed", "dependency", d.String())
			r.watcher.Remove(d)
			r.brain.Forget(d)
		} else {
			r.logger.Debug("the dependency is still needed", "dependency", d.String())
		}
	}

	r.dependencies = depsMap
}

// TemplateConfigMapping returns a mapping between the template ID and the set
// of TemplateConfig represented by the template ID
func (r *Runner) TemplateConfigMapping() map[string][]*config.TemplateConfig {
	// A program that contains this package calls this method, for example
	// OpenRonin.
	m := make(map[string][]*config.TemplateConfig)

	for _, tmpl := range r.templates {
		m[tmpl.ID()] = []*config.TemplateConfig{}
	}

	for _, tmpl := range r.templates {
		m[tmpl.ID()] = append(m[tmpl.ID()], tmpl.Config())
	}

	return m
}

// allTemplatesRendered returns true if all the templates in this Runner have
// been rendered at least one time.
func (r *Runner) allTemplatesRendered() bool {
	r.renderEventsLock.RLock()
	defer r.renderEventsLock.RUnlock()

	for _, tmpl := range r.templates {
		event, rendered := r.renderEvents[tmpl.ID()]
		if !rendered {
			return false
		}

		// Skip evaluation of events from quiescence as they will
		// be default unrendered as we are still waiting for the
		// specified period
		if event.ForQuiescence {
			continue
		}

		// The template might already exist on disk with the exact contents, but
		// we still want to count that as "rendered" [GH-1000].
		if !event.DidRender && !event.WouldRender {
			return false
		}
	}

	return true
}

// SetOutStream modifies runner output stream. Defaults to stdout.
func (r *Runner) SetOutStream(out io.Writer) {
	r.outStream = out
}

// SetErrStream modifies runner error stream. Defaults to stderr.
func (r *Runner) SetErrStream(err io.Writer) {
	r.errStream = err
}
