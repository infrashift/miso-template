// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"fmt"

	"github.com/openbao/openbao/api/v2"
)

// OpenBaoTokenQuery renews the token of the program. It gives no data.
type OpenBaoTokenQuery struct {
	stopCh chan struct{}
	secret *api.Secret
}

// NewOpenBaoTokenQuery creates a new dependency.
func NewOpenBaoTokenQuery(token string) (*OpenBaoTokenQuery, error) {
	return &OpenBaoTokenQuery{
		stopCh: make(chan struct{}, 1),
		secret: &api.Secret{
			Auth: &api.SecretAuth{
				ClientToken:   token,
				Renewable:     true,
				LeaseDuration: 1,
			},
		},
	}, nil
}

// Fetch renews the token until OpenBao cannot renew it, so it always gives an
// error.
func (d *OpenBaoTokenQuery) Fetch(clients *ClientSet, _ *QueryOptions) (any, *ResponseMetadata, error) {
	select {
	case <-d.stopCh:
		return nil, nil, ErrStopped
	default:
	}
	if err := renewSecret(clients, d); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", d, err)
	}
	return nil, nil, ErrLeaseExpired
}

func (d *OpenBaoTokenQuery) stopChan() <-chan struct{} {
	return d.stopCh
}

func (d *OpenBaoTokenQuery) rawSecret() *api.Secret {
	return d.secret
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
