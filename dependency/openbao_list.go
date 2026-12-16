// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"fmt"
	"log"
	"net/url"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/openbao/openbao/api/v2"
	"github.com/pkg/errors"
)

// OpenBaoListQuery is the dependency to OpenBao for a secret
type OpenBaoListQuery struct {
	stopCh chan struct{}

	path string
}

// NewOpenBaoListQuery creates a new datacenter dependency.
func NewOpenBaoListQuery(s string) (*OpenBaoListQuery, error) {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "/")
	if s == "" {
		return nil, fmt.Errorf("openbao.list: invalid format: %q", s)
	}

	return &OpenBaoListQuery{
		stopCh: make(chan struct{}, 1),
		path:   s,
	}, nil
}

// Fetch queries the OpenBao API
func (d *OpenBaoListQuery) Fetch(clients *ClientSet, opts *QueryOptions) (interface{}, *ResponseMetadata, error) {
	select {
	case <-d.stopCh:
		return nil, nil, ErrStopped
	default:
	}

	opts = opts.Merge(&QueryOptions{})

	// If this is not the first query, poll to simulate blocking-queries.
	if opts.WaitIndex != 0 {
		dur := clients.OpenBaoLease().DefaultDuration
		log.Printf("[TRACE] %s: long polling for %s", d, dur)

		select {
		case <-d.stopCh:
			return nil, nil, ErrStopped
		case <-time.After(dur):
		}
	}

	secretsPath := d.path

	// Checking secret engine version. If it's v2, we should shim /metadata/
	// to secret path if necessary.
	mountPath, isV2 := kvMount(d, clients.OpenBao(), secretsPath)
	if isV2 {
		secretsPath = shimKvV2ListPath(secretsPath, mountPath)
	}

	// If we got this far, we either didn't have a secret to renew, the secret was
	// not renewable, or the renewal failed, so attempt a fresh list.
	log.Printf("[TRACE] %s: LIST %s", d, &url.URL{
		Path:     "/v1/" + secretsPath,
		RawQuery: opts.String(),
	})
	secret, err := clients.OpenBao().Logical().List(secretsPath)
	if err != nil {
		return nil, nil, errors.Wrap(err, d.String())
	}

	result, err := d.keys(secret)
	if err != nil {
		return nil, nil, err
	}
	log.Printf("[TRACE] %s: returned %d results", d, len(result))
	return respWithMetadata(result)
}

// keys returns the sorted names in the response. The result is nil if the path
// does not exist or has no names.
func (d *OpenBaoListQuery) keys(secret *api.Secret) ([]string, error) {
	if secret == nil || secret.Data == nil {
		log.Printf("[TRACE] %s: no data", d)
		return nil, nil
	}
	keys, ok := secret.Data["keys"]
	if !ok {
		log.Printf("[TRACE] %s: no keys", d)
		return nil, nil
	}
	list, ok := keys.([]interface{})
	if !ok {
		log.Printf("[TRACE] %s: not list", d)
		return nil, fmt.Errorf("%s: unexpected response", d)
	}

	result := make([]string, 0, len(list))
	for _, v := range list {
		typed, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("%s: non-string in list", d)
		}
		result = append(result, typed)
	}
	sort.Strings(result)
	return result, nil
}

// CanShare returns if this dependency is shareable.
func (d *OpenBaoListQuery) CanShare() bool {
	return false
}

// Stop halts the given dependency's fetch.
func (d *OpenBaoListQuery) Stop() {
	close(d.stopCh)
}

// String returns the human-friendly version of this dependency.
func (d *OpenBaoListQuery) String() string {
	return fmt.Sprintf("openbao.list(%s)", d.path)
}

// Type returns the type of this dependency.
func (d *OpenBaoListQuery) Type() Type {
	return TypeOpenBao
}

// shimKvV2ListPath aligns the supported legacy path to KV v2 specs by inserting
// /metadata/ into the path for listing secrets. Paths with /metadata/ are not modified.
func shimKvV2ListPath(rawPath, mountPath string) string {
	mountPath = strings.TrimSuffix(mountPath, "/")

	if strings.HasPrefix(rawPath, path.Join(mountPath, "metadata")) {
		// It doesn't need modifying.
		return rawPath
	}

	switch rawPath {
	case mountPath:
		return path.Join(mountPath, "metadata")
	default:
		rawPath = strings.TrimPrefix(rawPath, mountPath)
		return path.Join(mountPath, "metadata", rawPath)
	}
}
