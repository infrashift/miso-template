// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"errors"
	"fmt"
	"log"
)

const (
	// OpenBaoAgentTokenSleepTime is the amount of time to sleep between queries, since
	// the fsnotify library is not compatible with solaris and other OSes yet.
	OpenBaoAgentTokenSleepTime = DefaultNonBlockingQuerySleepTime
)

// OpenBaoAgentTokenQuery is the dependency to OpenBao Agent token
type OpenBaoAgentTokenQuery struct {
	file *FileQuery
}

// NewOpenBaoAgentTokenQuery creates a new dependency.
func NewOpenBaoAgentTokenQuery(path string) (*OpenBaoAgentTokenQuery, error) {
	return &OpenBaoAgentTokenQuery{file: &FileQuery{
		stopCh:   make(chan struct{}, 1),
		path:     path,
		interval: OpenBaoAgentTokenSleepTime,
	}}, nil
}

// Fetch retrieves this dependency and returns the result or any errors that
// occur in the process.
func (d *OpenBaoAgentTokenQuery) Fetch(_ *ClientSet, _ *QueryOptions) (interface{}, *ResponseMetadata, error) {
	log.Printf("[TRACE] %s: READ %s", d, d.file.path)

	token, err := d.file.nextContents()
	switch {
	case errors.Is(err, ErrStopped):
		log.Printf("[TRACE] %s: stopped", d)
		return "", nil, ErrStopped
	case err != nil:
		return "", nil, fmt.Errorf("%s: %w", d, err)
	}
	log.Printf("[TRACE] %s: reported change", d)
	return respWithMetadata(string(token))
}

// CanShare returns if this dependency is sharable.
func (d *OpenBaoAgentTokenQuery) CanShare() bool {
	return false
}

// Stop halts the dependency's fetch function.
func (d *OpenBaoAgentTokenQuery) Stop() {
	d.file.Stop()
}

// String returns the human-friendly version of this dependency.
func (d *OpenBaoAgentTokenQuery) String() string {
	return "openbao-agent.token"
}

// Type returns the type of this dependency.
func (d *OpenBaoAgentTokenQuery) Type() Type {
	return TypeOpenBao
}
