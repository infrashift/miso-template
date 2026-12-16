// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

// Package signals changes the names of signals to signals.
package signals

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"syscall"
)

// SIGNULL is the signal with the number zero. It means "no signal".
const SIGNULL = syscall.Signal(0)

// Lookup gives each signal that a configuration can use, with its name. It does
// not contain two signals:
//
//   - SIGCHLD: the program manages its child process itself.
//   - SIGURG: the Go runtime uses it for its goroutines.
func Lookup() map[string]os.Signal {
	return map[string]os.Signal{
		"SIGNULL":   SIGNULL,
		"SIGABRT":   syscall.SIGABRT,
		"SIGALRM":   syscall.SIGALRM,
		"SIGBUS":    syscall.SIGBUS,
		"SIGCONT":   syscall.SIGCONT,
		"SIGFPE":    syscall.SIGFPE,
		"SIGHUP":    syscall.SIGHUP,
		"SIGILL":    syscall.SIGILL,
		"SIGINT":    syscall.SIGINT,
		"SIGIO":     syscall.SIGIO,
		"SIGIOT":    syscall.SIGIOT,
		"SIGKILL":   syscall.SIGKILL,
		"SIGPIPE":   syscall.SIGPIPE,
		"SIGPROF":   syscall.SIGPROF,
		"SIGQUIT":   syscall.SIGQUIT,
		"SIGSEGV":   syscall.SIGSEGV,
		"SIGSTOP":   syscall.SIGSTOP,
		"SIGSYS":    syscall.SIGSYS,
		"SIGTERM":   syscall.SIGTERM,
		"SIGTRAP":   syscall.SIGTRAP,
		"SIGTSTP":   syscall.SIGTSTP,
		"SIGTTIN":   syscall.SIGTTIN,
		"SIGTTOU":   syscall.SIGTTOU,
		"SIGUSR1":   syscall.SIGUSR1,
		"SIGUSR2":   syscall.SIGUSR2,
		"SIGVTALRM": syscall.SIGVTALRM,
		"SIGWINCH":  syscall.SIGWINCH,
		"SIGXCPU":   syscall.SIGXCPU,
		"SIGXFSZ":   syscall.SIGXFSZ,
	}
}

// Monitored gives the signals that the program receives.
func Monitored() []os.Signal {
	lookup := Lookup()
	monitored := make([]os.Signal, 0, len(lookup))
	for _, sig := range lookup {
		monitored = append(monitored, sig)
	}
	return monitored
}

// Parse gives the signal with the name. The case of the letters has no effect.
func Parse(s string) (os.Signal, error) {
	lookup := Lookup()
	if sig, ok := lookup[strings.ToUpper(s)]; ok {
		return sig, nil
	}
	valid := make([]string, 0, len(lookup))
	for name := range lookup {
		valid = append(valid, name)
	}
	sort.Strings(valid)
	return nil, fmt.Errorf("invalid signal %q - valid signals are %q", s, valid)
}
