// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"fmt"
	"log"
	"os"
	"time"
)

const (
	// OpenBaoAgentTokenSleepTime is the amount of time to sleep between queries, since
	// the fsnotify library is not compatible with solaris and other OSes yet.
	OpenBaoAgentTokenSleepTime = DefaultNonBlockingQuerySleepTime
)

// OpenBaoAgentTokenQuery is the dependency to OpenBao Agent token
type OpenBaoAgentTokenQuery struct {
	stopCh chan struct{}
	path   string
	stat   os.FileInfo
}

// NewOpenBaoAgentTokenQuery creates a new dependency.
func NewOpenBaoAgentTokenQuery(path string) (*OpenBaoAgentTokenQuery, error) {
	return &OpenBaoAgentTokenQuery{
		stopCh: make(chan struct{}, 1),
		path:   path,
	}, nil
}

// Fetch retrieves this dependency and returns the result or any errors that
// occur in the process.
func (d *OpenBaoAgentTokenQuery) Fetch(_ *ClientSet, _ *QueryOptions) (interface{}, *ResponseMetadata, error) {
	log.Printf("[TRACE] %s: READ %s", d, d.path)

	var token string
	select {
	case <-d.stopCh:
		log.Printf("[TRACE] %s: stopped", d)
		return "", nil, ErrStopped
	case r := <-d.watch(d.stat):
		if r.err != nil {
			return "", nil, fmt.Errorf("%s: %w", d, r.err)
		}

		log.Printf("[TRACE] %s: reported change", d)

		rawToken, err := os.ReadFile(d.path)
		if err != nil {
			return "", nil, fmt.Errorf("%s: %w", d, err)
		}
		d.stat = r.stat
		token = string(rawToken)
	}

	return respWithMetadata(token)
}

// CanShare returns if this dependency is sharable.
func (d *OpenBaoAgentTokenQuery) CanShare() bool {
	return false
}

// Stop halts the dependency's fetch function.
func (d *OpenBaoAgentTokenQuery) Stop() {
	close(d.stopCh)
}

// String returns the human-friendly version of this dependency.
func (d *OpenBaoAgentTokenQuery) String() string {
	return "openbao-agent.token"
}

// Type returns the type of this dependency.
func (d *OpenBaoAgentTokenQuery) Type() Type {
	return TypeOpenBao
}

// watch looks at the file at regular times. It sends one result when the file
// changes or when an error occurs.
func (d *OpenBaoAgentTokenQuery) watch(lastStat os.FileInfo) <-chan *watchResult {
	ch := make(chan *watchResult, 1)

	go func() {
		ticker := time.NewTicker(OpenBaoAgentTokenSleepTime)
		defer ticker.Stop()

		result := d.checkFile(lastStat)
		for result == nil {
			select {
			case <-d.stopCh:
				return
			case <-ticker.C:
			}
			result = d.checkFile(lastStat)
		}
		// The channel has room for this one result.
		ch <- result
	}()

	return ch
}

// checkFile returns nil if the file did not change.
func (d *OpenBaoAgentTokenQuery) checkFile(lastStat os.FileInfo) *watchResult {
	stat, err := os.Stat(d.path)
	if err != nil {
		return &watchResult{err: err}
	}
	if lastStat != nil && lastStat.Size() == stat.Size() && lastStat.ModTime().Equal(stat.ModTime()) {
		return nil
	}
	return &watchResult{stat: stat}
}
