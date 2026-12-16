// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"crypto/sha1"
	"fmt"
	"io"
	"log"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/openbao/openbao/api/v2"
	"github.com/pkg/errors"
)

// OpenBaoWriteQuery is the dependency to OpenBao for a secret
type OpenBaoWriteQuery struct {
	stopCh  chan struct{}
	sleepCh chan time.Duration

	path     string
	data     map[string]interface{}
	dataHash string
	secret   *Secret

	// openbaoSecret is the secret of the API that this query renews.
	openbaoSecret *api.Secret
}

// NewOpenBaoWriteQuery creates a new datacenter dependency.
func NewOpenBaoWriteQuery(s string, d map[string]interface{}) (*OpenBaoWriteQuery, error) {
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
		dataHash: sha1Map(d),
	}, nil
}

// Fetch queries the OpenBao API
func (d *OpenBaoWriteQuery) Fetch(clients *ClientSet, opts *QueryOptions,
) (interface{}, *ResponseMetadata, error) {
	select {
	case <-d.stopCh:
		return nil, nil, ErrStopped
	default:
	}
	select {
	case dur := <-d.sleepCh:
		time.Sleep(dur)
	default:
	}

	firstRun := d.secret == nil

	if !firstRun && openbaoSecretRenewable(d.secret) {
		err := renewSecret(clients, d)
		if err != nil {
			return nil, nil, errors.Wrap(err, d.String())
		}
	}

	opts = opts.Merge(&QueryOptions{})
	openbaoSecret, err := d.writeSecret(clients, opts)
	if err != nil {
		return nil, nil, errors.Wrap(err, d.String())
	}

	// A write to a KVv1 engine returns no secret.
	if openbaoSecret == nil {
		return respWithMetadata(d.secret)
	}

	printOpenBaoWarnings(d, openbaoSecret.Warnings)
	d.openbaoSecret = openbaoSecret
	// cloned secret which will be exposed to the template
	d.secret = transformSecret(openbaoSecret)

	if !openbaoSecretRenewable(d.secret) {
		dur, err := clients.OpenBaoLease().wait(d.secret)
		if err != nil {
			// TTL=0 case - return error to trigger retry mechanism
			return nil, nil, err
		}
		log.Printf("[TRACE] %s: non-renewable secret, set sleep for %s", d, dur)
		d.sleepCh <- dur
	}

	return respWithMetadata(d.secret)
}

// meet renewer interface
func (d *OpenBaoWriteQuery) stopChan() chan struct{} {
	return d.stopCh
}

func (d *OpenBaoWriteQuery) secrets() (secret *Secret, raw *api.Secret) {
	return d.secret, d.openbaoSecret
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

// sha1Map returns the sha1 hash of the data in the map. The reason this data is
// hashed is because it appears in the output and could contain sensitive
// information.
func sha1Map(m map[string]interface{}) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	h := sha1.New()
	for _, k := range keys {
		io.WriteString(h, fmt.Sprintf("%s=%q", k, m[k]))
	}

	return fmt.Sprintf("%.4x", h.Sum(nil))
}

func (d *OpenBaoWriteQuery) writeSecret(clients *ClientSet, opts *QueryOptions) (*api.Secret, error) {
	log.Printf("[TRACE] %s: PUT %s", d, &url.URL{
		Path:     "/v1/" + d.path,
		RawQuery: opts.String(),
	})

	path := d.path
	data := d.data
	mountPath, isv2 := kvMount(d, clients.OpenBao(), path)
	if isv2 {
		path = shimKVv2Path(path, mountPath, clients.OpenBao().Namespace())
		data = map[string]interface{}{"data": d.data}
	}

	openbaoSecret, err := clients.OpenBao().Logical().Write(path, data)
	if err != nil {
		return nil, errors.Wrap(err, d.String())
	}
	// openbaoSecret is always nil when KVv1 engine (isv2==false)
	if isv2 && openbaoSecret == nil {
		return nil, fmt.Errorf("no secret exists at %s", d.path)
	}

	return openbaoSecret, nil
}
