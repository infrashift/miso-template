// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package child

import (
	"os/exec"
	"strings"
)

// CommandPrep changes a command from a configuration to the arguments for
// exec.Command. One text with spaces goes to a shell, and then inShell is true.
// The process needs its own process group, because the shell does not give a
// signal to the processes that it starts.
func CommandPrep(command []string) (args []string, inShell bool, err error) {
	switch {
	case len(command) == 1 && len(strings.Fields(command[0])) > 1:
		shell, err := findShell()
		if err != nil {
			return []string{}, false, err
		}
		return []string{shell, "-c", command[0]}, true, nil
	case len(command) > 0 && strings.TrimSpace(command[0]) != "":
		return command, false, nil
	default:
		return []string{}, false, exec.ErrNotFound
	}
}

// findShell gives the first shell that exists. The variable PATH can be empty, so
// the function also examines the usual directories.
func findShell() (string, error) {
	for _, shell := range []string{"sh", "/bin/sh", "/usr/bin/sh"} {
		if _, err := exec.LookPath(shell); err == nil {
			return shell, nil
		}
	}
	return "", exec.ErrNotFound
}
