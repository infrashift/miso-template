// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"fmt"

	"github.com/openbao/openbao/api/v2"
)

// OpenBaoTokenQuery is the dependency to OpenBao for a secret
type OpenBaoTokenQuery struct {
	stopCh        chan struct{}
	secret        *Secret
	openbaoSecret *api.Secret
}

// NewOpenBaoTokenQuery creates a new dependency.
func NewOpenBaoTokenQuery(token string) (*OpenBaoTokenQuery, error) {
	openbaoSecret := &api.Secret{
		Auth: &api.SecretAuth{
			ClientToken:   token,
			Renewable:     true,
			LeaseDuration: 1,
		},
	}
	return &OpenBaoTokenQuery{
		stopCh:        make(chan struct{}, 1),
		openbaoSecret: openbaoSecret,
		secret:        transformSecret(openbaoSecret),
	}, nil
}

// Fetch queries the OpenBao API
func (d *OpenBaoTokenQuery) Fetch(clients *ClientSet, _ *QueryOptions,
) (interface{}, *ResponseMetadata, error) {
	select {
	case <-d.stopCh:
		return nil, nil, ErrStopped
	default:
	}

	if openbaoSecretRenewable(d.secret) {
		err := renewSecret(clients, d)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", d, err)
		}
	}

	return nil, nil, ErrLeaseExpired
}

func (d *OpenBaoTokenQuery) stopChan() chan struct{} {
	return d.stopCh
}

func (d *OpenBaoTokenQuery) secrets() (secret *Secret, raw *api.Secret) {
	return d.secret, d.openbaoSecret
}

// CanShare returns if this dependency is shareable.
func (d *OpenBaoTokenQuery) CanShare() bool {
	return false
}

// Stop halts the dependency's fetch function.
func (d *OpenBaoTokenQuery) Stop() {
	close(d.stopCh)
}

// String returns the human-friendly version of this dependency.
func (d *OpenBaoTokenQuery) String() string {
	return "openbao.token"
}

// Type returns the type of this dependency.
func (d *OpenBaoTokenQuery) Type() Type {
	return TypeOpenBao
}
