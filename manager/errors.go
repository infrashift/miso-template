// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

// Package manager renders the templates, watches their data and runs the commands.
package manager

import "fmt"

// ErrExitable is an error that gives the exit code of the program.
type ErrExitable interface {
	ExitStatus() int
}

// ChildDiedError is the error for the end of the child process. The exit code can
// be 0.
type ChildDiedError struct {
	code int
}

// NewChildDiedError makes an error with the exit code of the child process.
func NewChildDiedError(code int) *ChildDiedError {
	return &ChildDiedError{code: code}
}

// Error implements the interface error.
func (e *ChildDiedError) Error() string {
	return fmt.Sprintf("child process exited with code %d", e.code)
}

// ExitStatus implements the interface ErrExitable.
func (e *ChildDiedError) ExitStatus() int {
	return e.code
}
