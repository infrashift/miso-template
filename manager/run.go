// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package manager

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"reflect"
	"time"

	"github.com/infrashift/miso-template/config"
	dep "github.com/infrashift/miso-template/dependency"
	"github.com/infrashift/miso-template/renderer"
	"github.com/infrashift/miso-template/template"
)

// Run renders all the templates that have their data. Then it runs the commands of
// the templates that changed. It runs all the commands, also after an error.
func (r *Runner) Run() error {
	r.logger.Debug("initiating run")

	var hasEvent, wouldRender, didRender bool
	runCtx := &templateRunCtx{
		depsMap: make(map[string]dep.Dependency),
		logger:  r.logger,
	}
	for _, tmpl := range r.templates {
		event, err := r.runTemplate(tmpl, runCtx)
		if err != nil {
			return err
		}
		if event == nil {
			continue
		}
		r.renderEventsLock.Lock()
		r.renderEvents[tmpl.ID()] = event
		r.renderEventsLock.Unlock()
		hasEvent = true
		wouldRender = wouldRender || event.WouldRender
		didRender = didRender || event.DidRender
	}

	// A timer starts only one run.
	r.quiescenceRun = nil
	r.diffAndUpdateDeps(runCtx.depsMap)
	errs := r.runCommands(runCtx.commands)

	if wouldRender || didRender {
		notify(r.renderedCh)
	}
	if hasEvent {
		notify(r.renderEventCh)
	}
	if didRender {
		errs = append(errs, r.reloadChild())
	}
	return errors.Join(errs...)
}

// This function tells the reader of the channel that there is an event. If the reader did
// not read the last event, the function does nothing.
func notify(ch chan<- struct{}) {
	select {
	case ch <- struct{}{}:
	default:
	}
}

// runCommands runs the commands of the templates, one after the other.
func (r *Runner) runCommands(templates []*config.TemplateConfig) []error {
	var errs []error
	for _, t := range templates {
		r.logger.Info("executing command", "command", []string(t.Exec.Command), "template", t.Display())
		if _, err := r.spawn(t.Exec, config.TimeDurationVal(t.Exec.Timeout)); err != nil {
			errs = append(errs, fmt.Errorf("failed to execute command %q from %s: %w", t.Exec.Command, t.Display(), err))
		}
	}
	return errs
}

// reloadChild tells the child process that a template changed.
func (r *Runner) reloadChild() error {
	r.childLock.RLock()
	defer r.childLock.RUnlock()
	if r.child == nil {
		return nil
	}
	return r.child.Reload()
}

// templateRunCtx is the data that all the templates of one run share.
type templateRunCtx struct {
	// commands has the commands that the runner starts after it renders all the
	// templates. Each command must be in the list only one time.
	commands []*config.TemplateConfig

	// depsMap is the set of dependencies shared across all templates.
	depsMap map[string]dep.Dependency

	// logger is the logger of the runner.
	logger *slog.Logger
}

// addDeps adds the dependencies to the run. A nil set adds nothing.
func (c *templateRunCtx) addDeps(deps *dep.Set) {
	if deps == nil {
		return
	}
	for _, d := range deps.List() {
		if _, ok := c.depsMap[d.String()]; !ok {
			c.depsMap[d.String()] = d
		}
	}
}

// addCommand adds the command of a template. When two templates have the same
// command, it runs one time. The list keeps the order of the templates.
func (c *templateRunCtx) addCommand(t *config.TemplateConfig) {
	command := t.Exec.Command
	if command.Empty() {
		return
	}
	if existing := findCommand(t, c.commands); existing != nil {
		c.logger.Debug("skipping command: another template added it",
			"command", []string(command), "template", t.Display(), "other_template", existing.Display())
		return
	}
	c.logger.Debug("appending command", "command", []string(command), "template", t.Display())
	c.commands = append(c.commands, t)
}

// runTemplate renders one template. The event is nil when the program stops for
// the error, and in the once mode after the first render. runCtx
// contains the data that all the templates of one run share.
func (r *Runner) runTemplate(tmpl *template.Template, runCtx *templateRunCtx) (*RenderEvent, error) {
	r.logger.Debug("checking template", "template", tmpl.ID())

	r.renderEventsLock.RLock()
	lastEvent := r.renderEvents[tmpl.ID()]
	r.renderEventsLock.RUnlock()

	event := &RenderEvent{
		Template:        tmpl,
		TemplateConfigs: config.TemplateConfigs{tmpl.Config()},
	}
	if lastEvent != nil {
		event.LastWouldRender = lastEvent.LastWouldRender
		event.LastDidRender = lastEvent.LastDidRender

		// The once mode renders each template one time, and runs each command one
		// time.
		if r.config.Once && (lastEvent.WouldRender || lastEvent.DidRender) {
			r.logger.Debug("once mode and already rendered", "template", tmpl.ID())
			return nil, nil
		}
	}

	result, err := tmpl.Execute(&template.ExecuteInput{
		Brain:     r.brain,
		Env:       r.templateEnv(),
		ParseOnly: r.config.ParseOnly,
	})
	if err != nil {
		err = fmt.Errorf("%s: %w", tmpl.Source(), err)
		if lastEvent != nil {
			// Continue to watch the dependencies. A change can correct the error.
			runCtx.addDeps(lastEvent.UsedDeps)
			event.UsedDeps = lastEvent.UsedDeps
		}
	} else {
		err = r.useResult(event, result, runCtx)
	}
	if err != nil {
		if tmpl.ErrFatal() {
			return nil, err
		}
		r.logger.Error("template failed", "error", err)
		event.Error = err
	}
	return event, nil
}

// useResult writes the files of a template if it has all its data and does not wait
// for its timer.
func (r *Runner) useResult(event *RenderEvent, result *template.ExecuteResult, runCtx *templateRunCtx) error {
	tmpl := event.Template
	isLeader := r.dedup == nil || r.dedup.IsLeader(tmpl)
	if !r.watchMissing(event, result, runCtx, isLeader) {
		return nil
	}
	if r.dedup != nil && isLeader {
		if err := r.dedup.UpdateDeps(tmpl, result.Used.List()); err != nil {
			r.logger.Error("failed to update dependency data for de-duplication", "error", err)
		}
	}
	if r.waitForQuiescence(tmpl) {
		event.ForQuiescence = true
		return nil
	}
	if err := r.renderTemplate(event, result, tmpl.Config(), runCtx); err != nil {
		return fmt.Errorf("error rendering %s: %w", tmpl.Config().Display(), err)
	}
	return nil
}

// watchMissing starts to watch each dependency that has no watcher. It reports
// that the template has all its data.
func (r *Runner) watchMissing(event *RenderEvent, result *template.ExecuteResult,
	runCtx *templateRunCtx, isLeader bool,
) bool {
	missing, used := result.Missing, result.Used
	runCtx.addDeps(used)
	for _, d := range used.List() {
		// A new leader can have the data from the old leader, but no watcher. Then
		// the template waits for the data again.
		if isLeader && !r.watcher.Watching(d) {
			r.logger.Debug("the leader has no watcher for a used dependency: add it to the missing dependencies",
				"dependency", d.String())
			missing.Add(d)
		}
	}

	unwatched := new(dep.Set)
	for _, d := range missing.List() {
		r.logger.Debug("missing dependency", "dependency", d.String())
		if !r.watcher.Watching(d) {
			unwatched.Add(d)
		}
	}

	event.MissingDeps = missing
	event.UnwatchedDeps = unwatched
	event.UsedDeps = used
	event.UpdatedAt = time.Now().UTC()

	for _, d := range unwatched.List() {
		// With deduplication, the leader gets the data. But it does not share each
		// type of dependency.
		if isLeader || !d.CanShare() {
			r.watcher.Add(d)
		}
	}
	return missing.Len() == 0
}

// waitForQuiescence reports that the template must wait for its "wait" timer.
func (r *Runner) waitForQuiescence(tmpl *template.Template) bool {
	// The timer of a different template started this run.
	if r.quiescenceRun != nil && r.quiescenceRun != tmpl {
		return true
	}
	q, ok := r.quiescenceMap[tmpl.ID()]
	if ok {
		q.tick()
	}
	return ok
}

// renderTemplate writes the files of a template that has all its data. If the
// destination changes, it adds the command of the template to runCtx.
func (r *Runner) renderTemplate(event *RenderEvent, result *template.ExecuteResult,
	c *config.TemplateConfig, runCtx *templateRunCtx,
) error {
	r.logger.Debug("rendering", "template", c.Display())

	if err := r.writeFiles(event.Template.ID(), result.Writes); err != nil {
		return err
	}
	rendered, err := r.config.RendererFunc(&renderer.RenderInput{
		Backup:         config.BoolVal(c.Backup),
		Contents:       result.Output,
		CreateDestDirs: config.BoolVal(c.CreateDestDirs),
		Dry:            r.dry,
		DryStream:      r.outStream,
		Path:           config.StringVal(c.Destination),
		Perms:          config.FileModeVal(c.Perms),
		User:           config.StringVal(c.User),
		Group:          config.StringVal(c.Group),
		Logger:         r.baseLog,
	})
	if err != nil {
		return err
	}

	// WouldRender is also true when the file has the same contents and the program
	// did not write it. Only a write starts the command.
	renderTime := time.Now().UTC()
	if rendered.WouldRender {
		event.WouldRender = true
		event.LastWouldRender = renderTime
	}
	if !rendered.DidRender {
		return nil
	}
	r.logger.Info("rendered", "template", c.Display())
	event.DidRender = true
	event.LastDidRender = renderTime
	event.Contents = rendered.Contents
	if !r.dry {
		runCtx.addCommand(c)
	}
	return nil
}

// writeFiles writes the files of the template function writeToFile. It does not
// write a file again when its writes are the same as the last time and the file
// exists. So the flag "append" adds each text one time.
func (r *Runner) writeFiles(id string, writes []template.FileWrite) error {
	for _, group := range template.GroupWrites(writes) {
		path := group[0].Path
		if r.dry {
			for _, w := range group {
				if _, err := fmt.Fprintf(r.outStream, "> %s\n%s\n", path, w.Contents); err != nil {
					return err
				}
			}
			continue
		}

		key, digest := id+" "+path, template.DigestWrites(group)
		if _, err := os.Lstat(path); err == nil && r.fileWrites[key] == digest {
			continue
		}
		if err := template.WriteFiles(group); err != nil {
			return err
		}
		r.fileWrites[key] = digest
	}
	return nil
}

// findCommand searches the list of template configs for the given command and
// returns it if it exists.
func findCommand(c *config.TemplateConfig, templates []*config.TemplateConfig) *config.TemplateConfig {
	needle := c.Exec.Command
	for _, t := range templates {
		if reflect.DeepEqual(needle, t.Exec.Command) {
			return t
		}
	}
	return nil
}
