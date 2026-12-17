// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"crypto/sha256"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/openbao/openbao/api/v2"
)

// OpenBaoWriteQuery is the dependency to OpenBao for a secret
type OpenBaoWriteQuery struct {
	stopCh  chan struct{}
	sleepCh chan time.Duration

	path     string
	data     map[string]any
	dataHash string
	secret   *Secret

	// openbaoSecret is the secret of the API that this query renews.
	openbaoSecret *api.Secret
}

// NewOpenBaoWriteQuery creates a new datacenter dependency.
func NewOpenBaoWriteQuery(s string, d map[string]any) (*OpenBaoWriteQuery, error) {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "/")
	if s == "" {
		return nil, fmt.Errorf("openbao.write: invalid format: %q", s)
	}

	return &OpenBaoWriteQuery{
		stopCh:   make(chan struct{}, 1),
		sleepCh:  make(chan time.Duration, 1),
		path:     s,
		data:     d,
		dataHash: hashMap(d),
	}, nil
}

// Fetch queries the OpenBao API
func (d *OpenBaoWriteQuery) Fetch(clients *ClientSet, opts *QueryOptions,
) (any, *ResponseMetadata, error) {
	dlog := clients.logFor(d)
	if err := pauseNext(d.stopCh, d.sleepCh); err != nil {
		return nil, nil, err
	}

	if d.secret != nil && openbaoSecretRenewable(d.secret) {
		if err := renewSecret(clients, d); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", d, err)
		}
	}

	opts = opts.Merge(&QueryOptions{})
	openbaoSecret, err := d.writeSecret(clients, opts, dlog)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", d, err)
	}

	// A write to a KVv1 engine returns no secret. The next write waits for the
	// default lease duration.
	if openbaoSecret == nil {
		d.sleepCh <- clients.OpenBaoLease().DefaultDuration
		return respWithMetadata(d.secret)
	}

	printOpenBaoWarnings(dlog, openbaoSecret.Warnings)
	d.openbaoSecret = openbaoSecret
	// The templates use this copy.
	d.secret = transformSecret(openbaoSecret)

	if !openbaoSecretRenewable(d.secret) {
		dur, err := clients.OpenBaoLease().wait(d.secret, dlog)
		if err != nil {
			// TTL=0 case - return error to trigger retry mechanism
			return nil, nil, err
		}
		dlog.trace("the secret is not renewable: wait", "wait", dur)
		d.sleepCh <- dur
	}

	return respWithMetadata(d.secret)
}

func (d *OpenBaoWriteQuery) stopChan() <-chan struct{} {
	return d.stopCh
}

func (d *OpenBaoWriteQuery) rawSecret() *api.Secret {
	return d.openbaoSecret
}

// CanShare returns if this dependency is shareable.
func (d *OpenBaoWriteQuery) CanShare() bool {
	return false
}

// Stop halts the given dependency's fetch.
func (d *OpenBaoWriteQuery) Stop() {
	close(d.stopCh)
}

// String returns the human-friendly version of this dependency.
func (d *OpenBaoWriteQuery) String() string {
	return fmt.Sprintf("openbao.write(%s -> %s)", d.path, d.dataHash)
}

// Type returns the type of this dependency.
func (d *OpenBaoWriteQuery) Type() Type {
	return TypeOpenBao
}

// hashMap gives a short hash of the data. The hash is a part of the name of the
// dependency. The name is in the log, so it cannot contain the data.
func hashMap(m map[string]any) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	text := ""
	for _, k := range keys {
		text += fmt.Sprintf("%s=%q", k, m[k])
	}
	return fmt.Sprintf("%.4x", sha256.Sum256([]byte(text)))
}

func (d *OpenBaoWriteQuery) writeSecret(clients *ClientSet, opts *QueryOptions, dlog depLog) (*api.Secret, error) {
	dlog.trace("PUT", "url", &url.URL{
		Path:     "/v1/" + d.path,
		RawQuery: opts.String(),
	})

	path := d.path
	data := d.data
	mountPath, isv2 := kvMount(dlog, clients.OpenBao(), path)
	if isv2 {
		path = shimKVv2Path(path, mountPath, clients.OpenBao().Namespace(), dlog)
		data = map[string]any{"data": d.data}
	}

	openbaoSecret, err := clients.OpenBao().Logical().Write(path, data)
	if err != nil {
		return nil, err
	}
	// openbaoSecret is always nil when KVv1 engine (isv2==false)
	if isv2 && openbaoSecret == nil {
		return nil, fmt.Errorf("no secret exists at %s", d.path)
	}

	return openbaoSecret, nil
}
