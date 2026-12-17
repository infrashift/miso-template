// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package watch

import (
	"context"
	"errors"
	"log/slog"
	"math/rand/v2"
	"reflect"
	"sync"
	"sync/atomic"
	"time"

	dep "github.com/infrashift/miso-template/dependency"
	"github.com/infrashift/miso-template/logging"
)

var errLookup = errors.New("lookup error") // semscope: allow(NASA-P10-06) a sentinel error

// View is a representation of a Dependency and the most recent data it has
// received from Miso.
type View struct {
	// dependency is the dependency that is associated with this View
	dependency dep.Dependency

	// clients is the list of clients to communicate upstream. This is passed
	// directly to the dependency.
	clients *dep.ClientSet

	// data is the newest data from OpenMiso for this View. The fields below
	// protect it and give its state.
	dataLock     sync.RWMutex
	data         any
	receivedData bool
	lastIndex    uint64

	// blockQueryWaitTime is amount of time in seconds to do a blocking query for
	blockQueryWaitTime time.Duration

	// maxStale is the maximum amount of time to allow a query to be stale.
	maxStale time.Duration

	// once determines if this view should receive data exactly once.
	once bool
	// failLookupErrors triggers error when a dependency Fetch fails to
	// return data after the first pass.
	failLookupErrors bool

	// retryFunc is the function to invoke on failure to determine if a retry
	// should be attempted.
	retryFunc RetryFunc

	// retries is the number of retries after the last response.
	retries atomic.Int32

	// stopCh is used to stop polling on this View
	stopCh chan struct{}

	// logger has the component "view" and the name of the dependency. logCtx is
	// the context of the TRACE records, because the methods have no context.
	logger *slog.Logger
	logCtx context.Context
}

// NewViewInput is used as input to the NewView function.
type NewViewInput struct {
	// Dependency is the dependency to associate with the new view.
	Dependency dep.Dependency

	// Clients is the list of clients to communicate upstream. This is passed
	// directly to the dependency.
	Clients *dep.ClientSet

	// BlockQueryWaitTime is amount of time in seconds to do a blocking query for
	BlockQueryWaitTime time.Duration

	// MaxStale is the maximum amount a time a query response is allowed to be
	// stale before forcing a read from the leader.
	MaxStale time.Duration

	// Once indicates this view should poll for data exactly one time.
	Once bool

	// FailLookupErrors triggers error when a dependency Fetch fails to
	// return data after the first pass.
	FailLookupErrors bool

	// RetryFunc is a function which dictates how this view should retry on
	// upstream errors.
	RetryFunc RetryFunc

	// Logger gets the records of the view. If it is nil, the view uses the logger
	// of Clients.
	Logger *slog.Logger
}

// NewView constructs a new view with the given inputs.
func NewView(i *NewViewInput) *View {
	logger := i.Logger
	if logger == nil {
		logger = i.Clients.Logger()
	}
	return &View{
		logger:             logger.With("component", "view", "dependency", i.Dependency.String()),
		logCtx:             context.Background(),
		dependency:         i.Dependency,
		clients:            i.Clients,
		blockQueryWaitTime: i.BlockQueryWaitTime,
		maxStale:           i.MaxStale,
		once:               i.Once,
		failLookupErrors:   i.FailLookupErrors,
		retryFunc:          i.RetryFunc,
		stopCh:             make(chan struct{}, 1),
	}
}

// Dependency returns the dependency attached to this View.
func (v *View) Dependency() dep.Dependency {
	return v.dependency
}

// Data returns the most-recently-received data from OpenMiso for this View.
func (v *View) Data() any {
	v.dataLock.RLock()
	defer v.dataLock.RUnlock()
	return v.data
}

// DataAndLastIndex returns the most-recently-received data from OpenMiso for
// this view, along with the last index. This is atomic so you will get the
// index that goes with the data you are fetching.
func (v *View) DataAndLastIndex() (data any, lastIndex uint64) {
	v.dataLock.RLock()
	defer v.dataLock.RUnlock()
	return v.data, v.lastIndex
}

// active returns false after the view stops.
func (v *View) active() bool {
	select {
	case <-v.stopCh:
		return false
	default:
		return true
	}
}

// poll gets data from OpenMiso with the fetch function until the view stops. It
// stops immediately, also while fetch waits for a response. After an error it
// tries again, as the retry function tells it. If serverErrCh is not nil, poll
// also sends each error there.
func (v *View) poll(viewCh chan<- *View, errCh, serverErrCh chan<- error) {
	for v.active() {
		result := make(chan error, 1)
		go func() { result <- v.fetch() }()

		var err error
		select {
		case <-v.stopCh:
			v.trace("stopped")
			return
		case err = <-result:
		}

		switch {
		case errors.Is(err, dep.ErrStopped):
			v.trace("the dependency reported a stop")
			return
		case err == nil:
			v.trace("received data")
			if !send(v.stopCh, viewCh, v) || v.once {
				return
			}
		case !v.waitForRetry(err, serverErrCh):
			v.reportEnd(err, errCh)
			return
		}
	}
}

// waitForRetry waits for the time that the retry function gives. It reports
// false when there are no more retries.
func (v *View) waitForRetry(err error, serverErrCh chan<- error) bool {
	if errors.Is(err, errLookup) || v.retryFunc == nil {
		return false
	}
	count := int(v.retries.Load())
	retry, sleep := v.retryFunc(count)
	if serverErrCh != nil && !send(v.stopCh, serverErrCh, err) {
		return false
	}
	if !retry {
		v.logger.Error("exceeded the maximum number of retries", "error", err)
		return false
	}
	v.logger.Warn("query failed: try again", "error", err, "attempt", count+1, "wait", sleep)
	v.retries.Add(1)
	return v.pause(sleep)
}

// reportEnd sends the last error to the watcher. The end of a token lease is not
// an error of the program, because OpenBao cannot renew each token. When a token
// is not valid, the queries that use it give an error.
func (v *View) reportEnd(err error, errCh chan<- error) {
	if !v.active() {
		return
	}
	if errors.Is(err, dep.ErrLeaseExpired) {
		v.logger.Warn("the lease ended: the program does not renew the token again")
		return
	}
	send(v.stopCh, errCh, err)
}

// send sends a value, if the view does not stop first.
func send[T any](stopCh <-chan struct{}, ch chan<- T, value T) bool {
	select {
	case <-stopCh:
		return false
	case ch <- value:
		return true
	}
}

// pause waits for the duration. It reports false if the view stops first.
func (v *View) pause(d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-v.stopCh:
		return false
	case <-timer.C:
		return true
	}
}

// fetch asks the dependency for data until there is new data or an error. Only
// one fetch can run for a view.
func (v *View) fetch() error {
	v.trace("start the fetch")
	allowStale := v.maxStale != 0
	first := true // There is no rate limit for the first query.

	for v.active() {
		start := time.Now()
		data, rm, err := v.dependency.Fetch(v.clients, &dep.QueryOptions{
			AllowStale: allowStale,
			WaitTime:   v.blockQueryWaitTime,
			WaitIndex:  v.lastIndex,
		})
		if err != nil {
			return err
		}
		if rm == nil {
			return errors.New("received nil response metadata - this is a bug and should be reported")
		}

		// The server gave a response, also if the data is not new.
		v.trace("the server gave a response")
		v.retries.Store(0)

		if allowStale && rm.LastContact > v.maxStale {
			v.trace("stale data: the last contact is older than max_stale")
			allowStale = false
			continue
		}
		allowStale = v.maxStale != 0

		if v.failLookupErrors && !first && !v.receivedData {
			return errLookup
		}
		if !first {
			v.pause(rateLimiter(start))
		}
		first = false

		if v.store(data, rm) {
			return nil
		}
	}
	return dep.ErrStopped
}

// store keeps the data if it is new. It reports that the data is new.
func (v *View) store(data any, rm *dep.ResponseMetadata) bool {
	v.dataLock.Lock()
	defer v.dataLock.Unlock()

	switch {
	case rm.LastIndex == v.lastIndex:
		// A query with a wait time gives the same index after its maximum time.
		v.trace("no new data: the index is the same")
		return false
	case rm.LastIndex < v.lastIndex:
		v.trace("the index is lower: start again from 0")
		v.lastIndex = 0
		return false
	}
	v.lastIndex = rm.LastIndex

	switch {
	case v.receivedData && reflect.DeepEqual(data, v.data):
		v.trace("no new data: the contents are the same")
		return false
	case data == nil && rm.BlockOnNil:
		// The object does not exist. Wait for it with the next query.
		v.trace("no data: wait for the object with a blocking query")
		return false
	}
	v.data = data
	v.receivedData = true
	return true
}

const minDelayBetweenUpdates = time.Millisecond * 100

// rateLimiter gives the time to wait before the next query. A random part
// prevents that many views send a query at the same time.
func rateLimiter(start time.Time) time.Duration {
	remaining := minDelayBetweenUpdates - time.Since(start)
	if remaining <= 0 {
		return 0
	}
	return remaining + rand.N(20*time.Millisecond) //nolint:gosec // G404: this is not for security.
}

// stop halts polling of this view.
func (v *View) stop() {
	v.dependency.Stop()
	close(v.stopCh)
}

// trace writes a record of the view at the level TRACE.
func (v *View) trace(msg string) {
	logging.Trace(v.logCtx, v.logger, msg)
}
