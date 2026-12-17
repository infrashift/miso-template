// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"fmt"
	"net/url"
)

// ConnectCAQuery gets the root certificates of the service mesh.
type ConnectCAQuery struct {
	stopCh chan struct{}
}

// NewConnectCAQuery makes a query for the root certificates.
func NewConnectCAQuery() *ConnectCAQuery {
	return &ConnectCAQuery{
		stopCh: make(chan struct{}, 1),
	}
}

// Fetch gets the data. With a wait index, it waits for a change.
func (d *ConnectCAQuery) Fetch(clients *ClientSet, opts *QueryOptions) (
	any, *ResponseMetadata, error,
) {
	dlog := clients.logFor(d)
	select {
	case <-d.stopCh:
		return nil, nil, ErrStopped
	default:
	}

	opts = opts.Merge(nil)
	dlog.trace("GET", "url", &url.URL{
		Path:     "/v1/agent/connect/ca/roots",
		RawQuery: opts.String(),
	})

	certs, md, err := clients.Miso().Agent().ConnectCARoots(
		opts.ToMisoOpts())
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", d, err)
	}

	dlog.trace("returned results", "count", len(certs.Roots))
	dlog.trace("query metadata", "metadata", fmt.Sprintf("%#v", md))

	rm := &ResponseMetadata{
		LastIndex:   md.LastIndex,
		LastContact: md.LastContact,
	}

	return certs.Roots, rm, nil
}

// Stop stops a fetch that waits.
func (d *ConnectCAQuery) Stop() {
	close(d.stopCh)
}

// CanShare reports if instances of Miso Template can share the data.
func (d *ConnectCAQuery) CanShare() bool {
	return false
}

// Type gives the type of the dependency.
func (d *ConnectCAQuery) Type() Type {
	return TypeMiso
}

// String gives the name of the dependency.
func (d *ConnectCAQuery) String() string {
	return "connect.caroots"
}
