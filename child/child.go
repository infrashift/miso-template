// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

// Package child starts a child process, gives signals to it and stops it.
package child

import (
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/infrashift/miso-template/signals"
)

const (
	// ExitCodeOK is the exit code of a correct run.
	ExitCodeOK = 0

	// ExitCodeError is the exit code when the process gives no code of its own.
	ExitCodeError = 127

	// reapTimeout is the time that a process has to disappear after SIGKILL.
	reapTimeout = time.Second
)

// ErrMissingCommand is the error when there is no command to run.
var ErrMissingCommand = errors.New("missing command") // semscope: allow(NASA-P10-06) a sentinel error

// Child is a wrapper around a child process which can be used to send signals
// and manage the processes' lifecycle.
type Child struct {
	// lock protects process.
	lock sync.RWMutex

	stdin          io.Reader
	stdout, stderr io.Writer
	command        string
	args           []string
	env            []string

	timeout time.Duration

	reloadSignal os.Signal

	killSignal  os.Signal
	killTimeout time.Duration

	splay time.Duration

	// process is the current run of the command. It is nil when there is none.
	process *process

	// exitCh is the channel of the last run. It stays when the run ends.
	exitCh chan int

	// stopLock protects stopped. After a stop, the channel gets no exit code.
	stopLock sync.RWMutex
	stopped  bool

	// whether to set process group id or not (default on)
	setpgid bool

	// whether to set process session id or not (default off)
	setsid bool

	// a logger that can be used for messages pertinent to this child process
	logger *log.Logger
}

// process is one run of the command.
type process struct {
	cmd *exec.Cmd

	// done closes when the process ends.
	done chan struct{}

	// exitCh gets the exit code and then closes.
	exitCh chan int
}

// ended reports that the process does not run.
func (p *process) ended() bool {
	select {
	case <-p.done:
		return true
	default:
		return false
	}
}

// NewInput is input to the NewChild function.
type NewInput struct {
	// Stdin is the io.Reader where input will come from. This is sent directly to
	// the child process. Stdout and Stderr represent the io.Writer objects where
	// the child process will send output and errorput.
	Stdin          io.Reader
	Stdout, Stderr io.Writer

	// Command is the name of the command to execute. Args are the list of
	// arguments to pass when starting the command.
	Command string
	Args    []string

	// Timeout is the maximum amount of time to allow the command to execute. If
	// set to 0, the command is permitted to run infinitely.
	Timeout time.Duration

	// Env represents the condition of the child processes' environment
	// variables. Only these environment variables will be given to the child, so
	// it is the responsibility of the caller to include the parent processes
	// environment, if required. This should be in the key=value format.
	Env []string

	// ReloadSignal is the signal to send to reload this process. This value may
	// be nil.
	ReloadSignal os.Signal

	// KillSignal is the signal to send to gracefully kill this process. This
	// value may be nil.
	KillSignal os.Signal

	// KillTimeout is the amount of time to wait for the process to gracefully
	// terminate before force-killing.
	KillTimeout time.Duration

	// Splay is the maximum random amount of time to wait before sending signals.
	// This option helps reduce the thundering herd problem by effectively
	// sleeping for a random amount of time before sending the signal. This
	// prevents multiple processes from all signaling at the same time. This value
	// may be zero (which disables the splay entirely).
	Splay time.Duration

	// Setsid flag, if set to true will create the child processes with their own
	// session ID and Process group ID. Note this overrides Setpgid below.
	Setsid bool

	// Setpgid flag, if set to true will create the child processes with their
	// own Process group ID. If set the child processes to have their own PGID
	// but they will have the same SID as that of their parent
	Setpgid bool

	// an optional logger that can be used for messages pertinent to the child process
	Logger *log.Logger
}

// New creates a new child process for management with high-level APIs for
// sending signals to the child process, restarting the child process, and
// gracefully terminating the child process.
func New(i *NewInput) (*Child, error) {
	if i == nil {
		i = new(NewInput)
	}

	if i.Command == "" {
		return nil, ErrMissingCommand
	}

	if i.Logger == nil {
		i.Logger = log.Default()
	}

	child := &Child{
		stdin:        i.Stdin,
		stdout:       i.Stdout,
		stderr:       i.Stderr,
		command:      i.Command,
		args:         i.Args,
		env:          i.Env,
		timeout:      i.Timeout,
		reloadSignal: i.ReloadSignal,
		killSignal:   i.KillSignal,
		killTimeout:  i.KillTimeout,
		splay:        i.Splay,
		setpgid:      i.Setpgid && !i.Setsid,
		setsid:       i.Setsid,
		logger:       i.Logger,
	}

	return child, nil
}

// ExitCh returns the current exit channel for this child process. This channel
// may change if the process is restarted, so implementers must not cache this
// value. To prevent a potential race condition, this function must be invoked
// strictly after child.Start().
func (c *Child) ExitCh() <-chan int {
	c.lock.RLock()
	defer c.lock.RUnlock()
	return c.exitCh
}

// Pid returns the pid of the child process. If no child process exists, 0 is
// returned.
func (c *Child) Pid() int {
	c.lock.RLock()
	defer c.lock.RUnlock()
	return c.pid()
}

// Command returns the human-formatted command with arguments.
func (c *Child) Command() string {
	list := append([]string{c.command}, c.args...)
	return strings.Join(list, " ")
}

// Start starts and begins execution of the child process. A buffered channel
// is returned which is where the command's exit code will be returned upon
// exit. Any errors that occur prior to starting the command will be returned
// as the second error argument, but any errors returned by the command after
// execution will be returned as a non-zero value over the exit code channel.
func (c *Child) Start() error {
	c.logger.Printf("[INFO] (child) spawning: %s", c.Command())
	c.lock.Lock()
	defer c.lock.Unlock()
	return c.start()
}

// Signal sends the signal to the child process, returning any errors that
// occur.
func (c *Child) Signal(s os.Signal) error {
	c.logger.Printf("[INFO] (child) receiving signal %q", s.String())
	if s == c.killSignal && s != c.reloadSignal {
		c.lock.Lock()
		defer c.lock.Unlock()
		c.kill(true)
		return nil
	}
	c.lock.RLock()
	defer c.lock.RUnlock()
	if s == c.reloadSignal {
		return c.reload()
	}
	return c.signal(s)
}

// Reload sends the reload signal to the child process and does not wait for a
// response. If no reload signal was provided, the process is restarted and
// replaces the process attached to this Child.
func (c *Child) Reload() error {
	if c.reloadSignal == nil {
		c.logger.Printf("[INFO] (child) restarting process")

		// Take a full lock because start is going to replace the process. We also
		// want to make sure that no other routines attempt to send reload signals
		// during this transition.
		c.lock.Lock()
		defer c.lock.Unlock()

		c.kill(false)
		return c.start()
	}
	c.logger.Printf("[INFO] (child) reloading process")

	// We only need a read lock here because neither the process nor the exit
	// channel are changing.
	c.lock.RLock()
	defer c.lock.RUnlock()

	return c.reload()
}

// Kill sends the kill signal to the child process and waits for successful
// termination. If no kill signal is defined, the process is killed with the
// most aggressive kill signal. If the process does not gracefully stop within
// the provided KillTimeout, the process is force-killed. If a splay was
// provided, this function will sleep for a random period of time between 0 and
// the provided splay value to reduce the thundering herd problem. This function
// does not return any errors because it guarantees the process will be dead by
// the return of the function call.
func (c *Child) Kill() {
	c.logger.Printf("[INFO] (child) killing process")
	c.lock.Lock()
	defer c.lock.Unlock()
	c.kill(false)
}

// Stop behaves almost identical to Kill except it suppresses future processes
// from being started by this child and it prevents the killing of the child
// process from sending its value back up the exit channel. This is useful
// when doing a graceful shutdown of an application.
func (c *Child) Stop() {
	c.internalStop(false)
}

// StopImmediately behaves almost identical to Stop except it does not wait
// for any random splay if configured. The program calls it to stop quickly after
// a kill signal. It also stops the child processes.
func (c *Child) StopImmediately() {
	c.internalStop(true)
}

func (c *Child) internalStop(immediately bool) {
	c.logger.Printf("[INFO] (child) stopping process")

	c.lock.Lock()
	defer c.lock.Unlock()

	c.stopLock.Lock()
	defer c.stopLock.Unlock()
	if c.stopped {
		c.logger.Printf("[WARN] (child) already stopped")
		return
	}
	c.kill(immediately)
	c.stopped = true
}

// start starts a new run of the command. With a timeout, it waits until the run
// ends.
func (c *Child) start() error {
	cmd := exec.Command(c.command, c.args...) //nolint:gosec,noctx // G204: the configuration gives the command. Stop ends it.
	cmd.Stdin = c.stdin
	cmd.Stdout = c.stdout
	cmd.Stderr = c.stderr
	cmd.Env = c.env
	setSysProcAttr(cmd, c.setpgid, c.setsid)
	if err := cmd.Start(); err != nil {
		return err
	}

	// Each run has its own channels. So the end of an earlier run does not look
	// like the end of this run.
	run := &process{cmd: cmd, done: make(chan struct{}), exitCh: make(chan int, 1)}
	c.process = run
	c.exitCh = run.exitCh
	go c.wait(run)

	if c.timeout == 0 {
		return nil
	}
	return c.waitTimeout(run)
}

// wait waits for the end of the run and sends the exit code. After a stop, it
// sends no code.
func (c *Child) wait(run *process) {
	code := exitCode(run.cmd.Wait())
	close(run.done)

	c.stopLock.RLock()
	defer c.stopLock.RUnlock()
	if !c.stopped {
		run.exitCh <- code // The channel has room for this one code.
	}
	close(run.exitCh)
}

// exitCode gives the exit code of a process. A process that a signal stopped has
// the code -1.
func exitCode(err error) int {
	if err == nil {
		return ExitCodeOK
	}
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return exitErr.ExitCode()
	}
	return ExitCodeError
}

// waitTimeout waits for the end of the run. After the timeout, it stops the
// process. An exit code that is not zero is an error.
func (c *Child) waitTimeout(run *process) error {
	timer := time.NewTimer(c.timeout)
	defer timer.Stop()
	select {
	case code := <-run.exitCh:
		if code == ExitCodeOK {
			return nil
		}
		return fmt.Errorf(
			"command exited with a non-zero exit status:\n"+
				"\n    %s\n\n"+
				"Please ensure the command exits with a zero (0) "+
				"exit status to indicate success",
			c.Command())
	case <-timer.C:
		c.forceKill()
		return fmt.Errorf("command did not exit within time limit (%q):\n    %s", c.timeout, c.Command())
	}
}

func (c *Child) pid() int {
	if !c.running() {
		return 0
	}
	return c.process.cmd.Process.Pid
}

// signal sends the signal to the process, or to its process group. It does
// nothing when the process does not run.
func (c *Child) signal(s os.Signal) error {
	if !c.running() {
		return nil
	}
	sig, ok := s.(syscall.Signal)
	switch {
	case !ok:
		return fmt.Errorf("bad signal: %s", s)
	case sig == signals.SIGNULL:
		return nil
	case c.setpgid:
		// A negative number selects the process group.
		return syscall.Kill(-c.process.cmd.Process.Pid, sig)
	default:
		return c.process.cmd.Process.Signal(sig)
	}
}

func (c *Child) reload() error {
	c.waitSplay()
	return c.signal(c.reloadSignal)
}

// kill sends the kill signal and waits for the end of the process. It sends
// SIGKILL when there is no kill signal or when the process does not stop.
func (c *Child) kill(immediately bool) {
	if !c.running() {
		c.logger.Printf("[DEBUG] (child) Kill() called but process dead; not waiting for splay.")
		return
	}
	if immediately {
		c.logger.Printf("[DEBUG] (child) Kill() called but performing immediate shutdown; not waiting for splay.")
	} else {
		c.waitSplay()
	}
	if !c.requestEnd() {
		c.forceKill()
	}
	c.process = nil
}

// requestEnd sends the kill signal. It reports that the process ended in time.
func (c *Child) requestEnd() bool {
	if c.killSignal == nil {
		return false
	}
	if err := c.signal(c.killSignal); err != nil {
		c.logger.Printf("[ERR] (child) Kill failed: %s", err)
		return isProcessGone(err)
	}
	return c.waitEnd(c.killTimeout)
}

// forceKill sends SIGKILL and waits a short time for the end of the process.
func (c *Child) forceKill() {
	if err := c.signal(syscall.SIGKILL); err != nil && !isProcessGone(err) {
		c.logger.Printf("[ERR] (child) SIGKILL failed: %s", err)
		return
	}
	if !c.waitEnd(reapTimeout) {
		c.logger.Printf("[WARN] (child) the process or its output did not end after SIGKILL")
	}
}

// waitEnd waits for the end of the process, and reports it.
func (c *Child) waitEnd(limit time.Duration) bool {
	timer := time.NewTimer(limit)
	defer timer.Stop()
	select {
	case <-c.process.done:
		return true
	case <-timer.C:
		return c.process.ended()
	}
}

func (c *Child) running() bool {
	return c.process != nil && !c.process.ended()
}

// waitSplay waits for a random time up to the splay. So many instances do not
// do the same work at the same time.
func (c *Child) waitSplay() {
	if c.splay <= 0 {
		return
	}
	wait := rand.N(c.splay) //nolint:gosec // G404: this number has no effect on security.
	c.logger.Printf("[DEBUG] (child) waiting %.2fs for random splay", wait.Seconds())
	time.Sleep(wait)
}
