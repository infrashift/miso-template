// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package manager

import (
	"bytes"
	"compress/lzw"
	"context"
	"encoding/gob"
	"errors"
	"fmt"
	"log/slog"
	"path"
	"sync"
	"time"

	"github.com/mitchellh/hashstructure"

	"github.com/infrashift/miso-template/config"
	dep "github.com/infrashift/miso-template/dependency"
	"github.com/infrashift/miso-template/logging"
	"github.com/infrashift/miso-template/template"
	"github.com/infrashift/miso-template/version"
	misoapi "github.com/infrashift/openmiso/api"
)

const (
	// templateNoDataStr is the value of a key while the leader has no data.
	templateNoDataStr = "__NO_DATA__"

	// sessionCreateRetry is the time between the end of a session and the next
	// session.
	sessionCreateRetry = 15 * time.Second

	// lockRetry is the time after a failed lock request.
	lockRetry = 10 * time.Second

	// listRetry is the time after a failed read of the data.
	listRetry = 10 * time.Second

	// lockWaitTime is the maximum time of one request for a lock.
	lockWaitTime = 15 * time.Second

	// destroyTimeout is the maximum time to remove the session.
	destroyTimeout = 5 * time.Second

	// lzwWidth is the number of bits of a literal in the compressed data.
	lzwWidth = 8
)

// templateData is GOB encoded share the dependency values
type templateData struct {
	// Version is the version of Miso Template which created this template data.
	// This is important because users may be running multiple versions of CT
	// with the same templates. This provides a nicer upgrade path.
	Version string

	// Data is the actual template data.
	Data map[string]any
}

func templateNoData() []byte {
	return []byte(templateNoDataStr)
}

// DedupManager selects the instance of Miso Template that does the work for
// each template. The MD5 sum of the template gives a lock path. The instance
// that holds the lock is the leader.
//
// The leader gets the data of the template and renders the template. It also
// writes the data to the OpenMiso KV store, below the lock path.
//
// The follower instances depend on the leader to do the primary watching
// and rendering, and instead only watch the aggregated data in the KV.
// Followers wait for updates and re-render the template.
//
// If a template depends on 50 views, and is running on 50 machines, that
// would normally require 2500 blocking queries. Using deduplication, one
// instance has 50 view queries, plus 50 additional queries on the lock
// path for a total of 100.
type DedupManager struct {
	// config is the deduplicate configuration
	config *config.DedupConfig

	// clients is used to access the underlying clients
	clients *dep.ClientSet

	// Brain is where we inject updates
	brain *template.Brain

	// templates is the set of templates we are trying to dedup
	templates []*template.Template

	// leader tracks if we are currently the leader
	leader     map[*template.Template]<-chan struct{}
	leaderLock sync.RWMutex

	// lastWrite tracks the hash of the data paths
	lastWrite     map[*template.Template]uint64
	lastWriteLock sync.RWMutex

	// updateCh is used to indicate an update watched data
	updateCh chan struct{}

	// cancel stops all the goroutines, and wg counts them.
	cancel context.CancelFunc
	wg     sync.WaitGroup

	// sessionRetry and lockWait are sessionCreateRetry and lockWaitTime. The tests
	// use shorter times.
	sessionRetry, lockWait time.Duration

	// logger has the component "dedup".
	logger *slog.Logger
}

// NewDedupManager makes a manager. Start starts it. The manager writes its
// records to the logger. A nil logger writes no record.
func NewDedupManager(c *config.DedupConfig, clients *dep.ClientSet, brain *template.Brain, templates []*template.Template,
	logger *slog.Logger,
) *DedupManager {
	dep.RegisterTypes()
	return &DedupManager{
		logger:       logging.OrDiscard(logger).With("component", "dedup"),
		config:       c,
		clients:      clients,
		brain:        brain,
		templates:    templates,
		leader:       make(map[*template.Template]<-chan struct{}),
		lastWrite:    make(map[*template.Template]uint64),
		updateCh:     make(chan struct{}, 1),
		sessionRetry: sessionCreateRetry,
		lockWait:     lockWaitTime,
	}
}

// Start starts the requests for the locks and the watch of each template. The
// caller calls it one time, before Stop.
func (d *DedupManager) Start() {
	d.logger.Info("starting de-duplication manager")
	ctx, cancel := context.WithCancel(context.Background())
	d.cancel = cancel

	client := d.clients.Miso()
	d.wg.Go(func() { d.keepSession(ctx, client) })
	for _, t := range d.templates {
		d.wg.Go(func() { d.watchTemplate(ctx, client, t) })
	}
}

// Stop stops the manager and removes its session. Then a different instance can be
// the leader immediately.
func (d *DedupManager) Stop() {
	if d.cancel == nil {
		return
	}
	d.logger.Info("stopping de-duplication manager")
	d.cancel()
	d.wg.Wait()
}

// pause waits. It stops when the context ends.
func pause(ctx context.Context, wait time.Duration) {
	select {
	case <-time.After(wait):
	case <-ctx.Done():
	}
}

// keepSession makes a session in OpenMiso. It makes a new one when the session
// ends.
func (d *DedupManager) keepSession(ctx context.Context, client *misoapi.Client) {
	for ctx.Err() == nil {
		if err := d.useSession(ctx, client); err != nil {
			d.logger.Error("session failed", "error", err)
		}
		pause(ctx, d.sessionRetry)
	}
}

// useSession makes one session and asks for the lock of each template. It returns
// when the session ends.
func (d *DedupManager) useSession(ctx context.Context, client *misoapi.Client) error {
	d.logger.Info("attempting to create session")
	options := (&misoapi.WriteOptions{}).WithContext(ctx)
	ttl := fmt.Sprintf("%.6fs", d.config.TTL.Seconds())
	session := client.Session()
	id, _, err := session.Create(&misoapi.SessionEntry{
		Name:      "Miso Template de-duplication",
		Behavior:  "delete",
		TTL:       ttl,
		LockDelay: 1 * time.Millisecond,
	}, options)
	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}
	d.logger.Info("created session", "session", id)

	ended := make(chan struct{})
	var locks sync.WaitGroup
	for _, t := range d.templates {
		locks.Go(func() { d.holdLock(client, id, ended, t) })
	}
	renewErr := session.RenewPeriodic(ttl, id, options, nil)
	close(ended)

	// The context can be at its end, so the last request has its own context.
	last, cancel := context.WithTimeout(context.WithoutCancel(ctx), destroyTimeout)
	defer cancel()
	d.logger.Info("releasing session", "session", id)
	_, destroyErr := session.Destroy(id, options.WithContext(last))
	if ctx.Err() != nil {
		// Do not wait for a lock request. Without the session, it cannot get the lock.
		return destroyErr
	}
	locks.Wait()
	if renewErr == nil {
		renewErr = misoapi.ErrSessionExpired
	}
	return errors.Join(renewErr, destroyErr)
}

// IsLeader checks if we are currently the leader instance
func (d *DedupManager) IsLeader(tmpl *template.Template) bool {
	d.leaderLock.RLock()
	defer d.leaderLock.RUnlock()

	lockCh, ok := d.leader[tmpl]
	if !ok {
		return false
	}
	select {
	case <-lockCh:
		return false
	default:
		return true
	}
}

// UpdateDeps is used to update the values of the dependencies for a template
func (d *DedupManager) UpdateDeps(t *template.Template, deps []dep.Dependency) error {
	// Calculate the path to write updates to
	dataPath := path.Join(*d.config.Prefix, t.ID(), "data")

	// Package up the dependency data
	td := templateData{
		Version: version.Version,
		Data:    make(map[string]any),
	}
	for _, dp := range deps {
		// Skip any dependencies that can't be shared
		if !dp.CanShare() {
			continue
		}

		// Pull the current value from the brain
		val, ok := d.brain.Recall(dp)
		if ok {
			td.Data[dp.String()] = val
		}
	}

	// Compute stable hash of the data. Note we don't compute this over the actual
	// encoded value since gob encoding does not guarantee stable ordering for
	// maps so spuriously returns a different hash most times. See
	// https://github.com/hashicorp/consul-template/issues/1099.
	hash, err := hashstructure.Hash(td, nil)
	if err != nil {
		return fmt.Errorf("calculating hash failed: %w", err)
	}
	d.lastWriteLock.RLock()
	existing, ok := d.lastWrite[t]
	d.lastWriteLock.RUnlock()
	if ok && existing == hash {
		d.logger.Info("de-duplicate data already current", "path", dataPath)
		return nil
	}

	value, err := encodeData(&td)
	if err != nil {
		return fmt.Errorf("encode failed: %w", err)
	}
	pair := misoapi.KVPair{Key: dataPath, Value: value, Flags: misoapi.LockFlagValue}
	if _, err := d.clients.Miso().KV().Put(&pair, nil); err != nil {
		return fmt.Errorf("failed to write '%s': %w", dataPath, err)
	}
	d.logger.Info("updated de-duplicate data", "path", dataPath)
	d.lastWriteLock.Lock()
	d.lastWrite[t] = hash
	d.lastWriteLock.Unlock()
	return nil
}

// encodeData changes the data to the GOB format and compresses it.
func encodeData(td *templateData) ([]byte, error) {
	var buf bytes.Buffer
	compress := lzw.NewWriter(&buf, lzw.LSB, lzwWidth)
	if err := gob.NewEncoder(compress).Encode(td); err != nil {
		return nil, err
	}
	// Close writes the last part of the data.
	if err := compress.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// decodeData is the opposite of encodeData.
func decodeData(raw []byte) (td templateData, err error) {
	decompress := lzw.NewReader(bytes.NewReader(raw), lzw.LSB, lzwWidth)
	defer func() { err = errors.Join(err, decompress.Close()) }()
	err = gob.NewDecoder(decompress).Decode(&td)
	return td, err
}

// UpdateCh returns a channel to watch for dependency updates
func (d *DedupManager) UpdateCh() <-chan struct{} {
	return d.updateCh
}

// setLeader sets if we are currently the leader instance
func (d *DedupManager) setLeader(tmpl *template.Template, lockCh <-chan struct{}) {
	// Update the lock state
	d.leaderLock.Lock()
	if lockCh != nil {
		d.leader[tmpl] = lockCh
	} else {
		delete(d.leader, tmpl)
	}
	d.leaderLock.Unlock()

	// Clear the lastWrite hash if we've lost leadership
	if lockCh == nil {
		d.lastWriteLock.Lock()
		delete(d.lastWrite, tmpl)
		d.lastWriteLock.Unlock()
	}

	notify(d.updateCh)
}

// leaderCh returns the channel that closes when this instance loses the lock of
// the template. It returns false if this instance is not the leader.
func (d *DedupManager) leaderCh(t *template.Template) (<-chan struct{}, bool) {
	d.leaderLock.RLock()
	defer d.leaderLock.RUnlock()
	ch, ok := d.leader[t]
	return ch, ok
}

// watchTemplate reads the data of a template while a different instance is the
// leader.
func (d *DedupManager) watchTemplate(ctx context.Context, client *misoapi.Client, t *template.Template) {
	d.logger.Info("starting watch for template", "template", t.ID())
	w := newDedupWatch(ctx, path.Join(*d.config.Prefix, t.ID(), "data"), *d.config.MaxStale, d.logger)

	for ctx.Err() == nil {
		// The leader does not read its own data. Wait until it loses the lock.
		if lockCh, leader := d.leaderCh(t); leader {
			select {
			case <-lockCh:
			case <-ctx.Done():
			}
			continue
		}

		d.logger.Info("listing data for template", "template", t.ID())
		pair, err := w.next(ctx, client)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			d.logger.Error("failed to get the data", "path", w.path, "error", err)
			pause(ctx, listRetry)
		default:
			d.usePair(t, pair)
		}
	}
}

// usePair puts the data of the leader into the brain. It ignores the data if
// this instance is now the leader.
func (d *DedupManager) usePair(t *template.Template, pair *misoapi.KVPair) {
	if _, leader := d.leaderCh(t); pair == nil || leader {
		return
	}
	if pair.Flags == misoapi.LockFlagValue && !bytes.Equal(pair.Value, templateNoData()) {
		d.parseData(pair.Key, pair.Value)
	}
}

// dedupWatch is the state of the watch of one key.
type dedupWatch struct {
	path      string
	maxStale  time.Duration
	opts      *misoapi.QueryOptions
	lastData  []byte
	lastIndex uint64
	logger    *slog.Logger
}

// newDedupWatch makes the watch of a key. The end of the context stops a request.
func newDedupWatch(ctx context.Context, key string, maxStale time.Duration, logger *slog.Logger) *dedupWatch {
	options := misoapi.QueryOptions{AllowStale: maxStale != 0, WaitTime: 60 * time.Second}
	return &dedupWatch{
		logger:   logger.With("path", key),
		path:     key,
		maxStale: maxStale,
		opts:     options.WithContext(ctx),
	}
}

// next waits for new data. It returns nil if the key has no new data. The context
// is the context of the records.
func (w *dedupWatch) next(ctx context.Context, client *misoapi.Client) (*misoapi.KVPair, error) {
	pair, meta, err := client.KV().Get(w.path, w.opts)
	if err != nil {
		return nil, err
	}

	// If the data is too old, ignore it. The next request goes to the leader of
	// the servers. Keep the index, so that this request gives the new data.
	if w.opts.AllowStale && meta.LastContact > w.maxStale {
		w.logger.DebugContext(ctx, "stale data: the last contact is older than max_stale")
		w.opts.AllowStale = false
		return nil, nil
	}
	w.opts.AllowStale = w.maxStale != 0
	w.opts.WaitIndex = meta.LastIndex

	if meta.LastIndex == w.lastIndex {
		logging.Trace(ctx, w.logger, "no new data: the index is the same")
		return nil, nil
	}
	if meta.LastIndex < w.lastIndex {
		logging.Trace(ctx, w.logger, "the index is lower: start again from 0")
		w.lastIndex = 0
		return nil, nil
	}
	w.lastIndex = meta.LastIndex

	var data []byte
	if pair != nil {
		data = pair.Value
	}
	if bytes.Equal(w.lastData, data) {
		logging.Trace(ctx, w.logger, "no new data: the contents are the same")
		return nil, nil
	}
	w.lastData = data
	return pair, nil
}

// parseData puts the data of one key into the brain.
func (d *DedupManager) parseData(key string, raw []byte) {
	td, err := decodeData(raw)
	if err != nil {
		d.logger.Error("failed to decode the data", "path", key, "error", err)
		return
	}
	if td.Version != version.Version {
		d.logger.Warn("the data has a different version", "data_version", td.Version, "version", version.Version)
		return
	}
	d.logger.Info("loading dependencies", "dependencies", len(td.Data), "path", key)
	for hashCode, value := range td.Data {
		d.brain.ForceSet(hashCode, value)
	}
	notify(d.updateCh)
}

// holdLock asks for the lock of a template until the session ends. While it has the
// lock, this instance is the leader of the template.
func (d *DedupManager) holdLock(client *misoapi.Client, session string, ended <-chan struct{}, t *template.Template) {
	key := path.Join(*d.config.Prefix, t.ID(), "data")
	for !isClosed(ended) {
		d.logger.Info("attempting lock for template", "template", t.ID())
		lost, err := d.lock(client, session, ended, key)
		if err != nil {
			d.logger.Error("failed to acquire lock", "path", key, "error", err)
			select {
			case <-time.After(lockRetry):
			case <-ended:
			}
			continue
		}
		if lost == nil {
			// The session ended before this instance had the lock.
			return
		}

		d.logger.Info("acquired lock", "path", key)
		d.setLeader(t, lost)
		select {
		case <-lost:
			d.logger.Warn("lost lock ownership", "path", key)
		case <-ended:
		}
		d.setLeader(t, nil)
	}
}

// lock waits for the lock of a key. The result is a channel that closes when the
// session loses the lock. The result is nil if the session ends first. There is no
// unlock, because an unlock also replaces the data. The end of the session
// releases the lock.
func (d *DedupManager) lock(client *misoapi.Client, session string, ended <-chan struct{}, key string) (<-chan struct{}, error) {
	lock, err := client.LockOpts(&misoapi.LockOptions{
		Key:              key,
		Value:            templateNoData(),
		Session:          session,
		MonitorRetries:   3,
		MonitorRetryTime: 3 * time.Second,
		LockWaitTime:     d.lockWait,
	})
	if err != nil {
		return nil, err
	}
	return lock.Lock(ended)
}

// isClosed reports the end of the channel. The channel must have no data.
func isClosed(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}
