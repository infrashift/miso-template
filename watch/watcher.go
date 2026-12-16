// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

// Package watch gets the data of the dependencies and tells the program about each
// change.
package watch

import (
	"log"
	"sync"
	"time"

	dep "github.com/infrashift/miso-template/dependency"
)

// dataBufferSize is the default number of views to process in a batch.
const dataBufferSize = 2048

// RetryFunc tells if a view tries again after an error, and the time to wait. The
// input is the number of retries after the last response.
type RetryFunc func(int) (bool, time.Duration) // semscope: allow(NASA-P10-09) the configuration gives the function

// Watcher is a top-level manager for views that poll OpenMiso for data.
type Watcher struct {
	lock sync.Mutex

	// clients is the collection of API clients to talk to upstreams.
	clients *dep.ClientSet

	// dataCh is the chan where Views will be published.
	dataCh chan *View

	// errCh is the chan where any errors will be published.
	errCh chan error

	// serverErrCh is the chan where response errors from the server will be published
	serverErrCh chan error

	// blockQueryWaitTime is amount of time in seconds to do a blocking query for
	blockQueryWaitTime time.Duration

	// failLookupErrors triggers error when a dependency Fetch fails to
	// return data after the first pass.
	failLookupErrors bool

	// depViewMap is a map of Templates to Views. Templates are keyed by
	// their string.
	depViewMap map[string]*View

	// maxStale specifies the maximum staleness of a query response.
	maxStale time.Duration

	// once signals if this watcher should tell views to retrieve data exactly
	// one time instead of polling infinitely.
	once bool

	// stopped signals if this watcher should stop adding any new dependencies
	stopped bool

	// stopCh closes when the watcher stops.
	stopCh chan struct{}

	// retryFuncs specifies the different ways to retry based on the upstream.
	retryFuncMiso    RetryFunc
	retryFuncDefault RetryFunc
	retryFuncOpenBao RetryFunc
}

// NewWatcherInput is the input of NewWatcher.
type NewWatcherInput struct {
	// Clients is the client set to communicate with upstreams.
	Clients *dep.ClientSet

	// MaxStale is the maximum staleness of a query.
	MaxStale time.Duration

	// Once specifies this watcher should tell views to poll exactly once.
	Once bool

	// WaitTime is amount of time in seconds to do a blocking query for
	BlockQueryWaitTime time.Duration

	// FailLookupErrors triggers error when a dependency Fetch fails to
	// return data after the first pass.
	FailLookupErrors bool

	// RetryFuncs specify the different ways to retry based on the upstream.
	RetryFuncMiso    RetryFunc
	RetryFuncDefault RetryFunc
	RetryFuncOpenBao RetryFunc
}

// NewWatcher creates a new watcher using the given API client.
func NewWatcher(i *NewWatcherInput) *Watcher {
	return &Watcher{
		clients:            i.Clients,
		stopCh:             make(chan struct{}),
		depViewMap:         make(map[string]*View),
		dataCh:             make(chan *View, dataBufferSize),
		errCh:              make(chan error),
		serverErrCh:        make(chan error),
		maxStale:           i.MaxStale,
		once:               i.Once,
		blockQueryWaitTime: i.BlockQueryWaitTime,
		failLookupErrors:   i.FailLookupErrors,
		retryFuncMiso:      i.RetryFuncMiso,
		retryFuncDefault:   i.RetryFuncDefault,
		retryFuncOpenBao:   i.RetryFuncOpenBao,
	}
}

// DataCh returns a read-only channel of Views which is populated when a view
// receives data from its upstream.
func (w *Watcher) DataCh() <-chan *View {
	return w.dataCh
}

// ErrCh returns a read-only channel of errors returned by the upstream.
func (w *Watcher) ErrCh() <-chan error {
	if w == nil {
		return nil
	}
	return w.errCh
}

// ServerErrCh returns a read-only channel of errors returned by the server
// as a response to each miso-template instance
func (w *Watcher) ServerErrCh() <-chan error {
	if w == nil {
		return nil
	}
	return w.serverErrCh
}

// Add adds the given dependency to the list of monitored dependencies
// and start the associated view. If the dependency already exists, no action is
// taken.
//
// The result is true if the watcher starts a new view. It is false if the view
// exists or if the watcher stopped.
func (w *Watcher) Add(d dep.Dependency) bool {
	w.lock.Lock()
	defer w.lock.Unlock()
	if w.stopped {
		log.Printf("[TRACE] (watcher) did not add %s because watcher is stopped", d)
		return false
	}

	log.Printf("[DEBUG] (watcher) adding %s", d)

	if _, ok := w.depViewMap[d.String()]; ok {
		log.Printf("[TRACE] (watcher) %s already exists, skipping", d)
		return false
	}

	// Choose the correct retry function based off of the dependency's type.
	var retryFunc RetryFunc
	switch d.Type() {
	case dep.TypeMiso:
		retryFunc = w.retryFuncMiso
	case dep.TypeOpenBao:
		retryFunc = w.retryFuncOpenBao
	default:
		retryFunc = w.retryFuncDefault
	}

	v := NewView(&NewViewInput{
		Dependency:         d,
		Clients:            w.clients,
		MaxStale:           w.maxStale,
		BlockQueryWaitTime: w.blockQueryWaitTime,
		FailLookupErrors:   w.failLookupErrors,
		Once:               w.once,
		RetryFunc:          retryFunc,
	})
	log.Printf("[TRACE] (watcher) %s starting", d)

	w.depViewMap[d.String()] = v
	go v.poll(w.dataCh, w.errCh, w.serverErrCh)

	return true
}

// Watching determines if the given dependency is being watched.
func (w *Watcher) Watching(d dep.Dependency) bool {
	w.lock.Lock()
	defer w.lock.Unlock()

	_, ok := w.depViewMap[d.String()]
	return ok
}

// Remove removes the given dependency from the list and stops the
// associated View. If a View for the given dependency does not exist, this
// function will return false. If the View does exist, this function will return
// true upon successful deletion.
func (w *Watcher) Remove(d dep.Dependency) bool {
	w.lock.Lock()
	defer w.lock.Unlock()

	log.Printf("[DEBUG] (watcher) removing %s", d)

	if view, ok := w.depViewMap[d.String()]; ok {
		log.Printf("[TRACE] (watcher) actually removing %s", d)
		view.stop()
		delete(w.depViewMap, d.String())
		return true
	}

	log.Printf("[TRACE] (watcher) %s did not exist, skipping", d)
	return false
}

// Size returns the number of views this watcher is watching.
func (w *Watcher) Size() int {
	w.lock.Lock()
	defer w.lock.Unlock()
	return len(w.depViewMap)
}

// Stop halts this watcher and any currently polling views immediately. If a
// view was in the middle of a poll, no data will be returned.
func (w *Watcher) Stop() {
	if w == nil {
		return
	}
	w.lock.Lock()
	defer w.lock.Unlock()

	if w.stopped {
		return
	}
	w.stopped = true
	close(w.stopCh)
	log.Printf("[DEBUG] (watcher) stopping all views")

	for _, view := range w.depViewMap {
		log.Printf("[TRACE] (watcher) stopping %s", view.Dependency())
		view.stop()
	}

	// Reset the map to have no views
	w.depViewMap = make(map[string]*View)

	// Close any idle TCP connections
	w.clients.Stop()
}
