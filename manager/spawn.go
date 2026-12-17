// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package manager

import (
	"fmt"
	"time"

	"github.com/infrashift/miso-template/child"
	"github.com/infrashift/miso-template/config"
)

// spawn starts a command. With a timeout that is not zero, it waits for the end of
// the command.
func (r *Runner) spawn(c *config.ExecConfig, timeout time.Duration) (*child.Child, error) {
	args, subshell, err := child.CommandPrep(c.Command)
	if err != nil {
		return nil, fmt.Errorf("failed parsing command: %w", err)
	}
	process, err := child.New(&child.NewInput{
		Stdin:        r.inStream,
		Stdout:       r.outStream,
		Stderr:       r.errStream,
		Command:      args[0],
		Args:         args[1:],
		Env:          r.commandEnv(c.Env),
		Timeout:      timeout,
		ReloadSignal: config.SignalVal(c.ReloadSignal),
		KillSignal:   config.SignalVal(c.KillSignal),
		KillTimeout:  config.TimeDurationVal(c.KillTimeout),
		Splay:        config.TimeDurationVal(c.Splay),
		// With a process group, the processes of the shell also get the signals.
		Setpgid: subshell,
		Logger:  r.baseLog,
	})
	if err != nil {
		return nil, fmt.Errorf("error creating child: %w", err)
	}
	if err := process.Start(); err != nil {
		return nil, fmt.Errorf("child: %w", err)
	}
	return process, nil
}
