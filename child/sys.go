// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package child

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

func setSysProcAttr(cmd *exec.Cmd, setpgid, setsid bool) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: setpgid,
		Setsid:  setsid,
	}
}

// isProcessGone reports that the error means "the process does not exist".
func isProcessGone(err error) bool {
	return errors.Is(err, syscall.ESRCH) || errors.Is(err, os.ErrProcessDone)
}
