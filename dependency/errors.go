// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import "errors"

// ErrStopped is a special error that is returned when a dependency is
// prematurely stopped, usually due to a configuration reload or a process
// interrupt.
var ErrStopped = errors.New("dependency stopped") // semscope: allow(NASA-P10-06) a sentinel error

// ErrLeaseExpired is the error when OpenBao cannot renew the token of the program.
var ErrLeaseExpired = errors.New("lease expired or is not renewable") // semscope: allow(NASA-P10-06) a sentinel error
