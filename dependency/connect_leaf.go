// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"fmt"
	"log"
	"net/url"
)

// ConnectLeafQuery gets the certificate of a service in the service mesh.
type ConnectLeafQuery struct {
	stopCh chan struct{}

	service string
}

// NewConnectLeafQuery makes a query for the certificate of the service.
func NewConnectLeafQuery(service string) *ConnectLeafQuery {
	return &ConnectLeafQuery{
		stopCh:  make(chan struct{}, 1),
		service: service,
	}
}

// Fetch gets the data. With a wait index, it waits for a change.
func (d *ConnectLeafQuery) Fetch(clients *ClientSet, opts *QueryOptions) (
	any, *ResponseMetadata, error,
) {
	select {
	case <-d.stopCh:
		return nil, nil, ErrStopped
	default:
	}
	opts = opts.Merge(nil)
	log.Printf("[TRACE] %s: GET %s", d, &url.URL{
		Path:     "/v1/agent/connect/ca/leaf/" + d.service,
		RawQuery: opts.String(),
	})

	cert, md, err := clients.Miso().Agent().ConnectCALeaf(d.service,
		opts.ToMisoOpts())
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", d, err)
	}

	log.Printf("[TRACE] %s: returned response", d)

	rm := &ResponseMetadata{
		LastIndex:   md.LastIndex,
		LastContact: md.LastContact,
	}

	return cert, rm, nil
}

// Stop stops a fetch that waits.
func (d *ConnectLeafQuery) Stop() {
	close(d.stopCh)
}

// CanShare reports if instances of Miso Template can share the data.
func (d *ConnectLeafQuery) CanShare() bool {
	return false
}

// Type gives the type of the dependency.
func (d *ConnectLeafQuery) Type() Type {
	return TypeMiso
}

// String gives the name of the dependency.
func (d *ConnectLeafQuery) String() string {
	if d.service != "" {
		return fmt.Sprintf("connect.caleaf(%s)", d.service)
	}
	return "connect.caleaf"
}
