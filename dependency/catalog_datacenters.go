// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"fmt"
	"net/url"
	"sort"
	"time"

	"github.com/infrashift/openmiso/api"
)

// CatalogDatacentersQuery is the dependency to query all datacenters
type CatalogDatacentersQuery struct {
	ignoreFailing bool

	stopCh chan struct{}

	// interval is the time between two queries.
	interval time.Duration
}

// NewCatalogDatacentersQuery creates a new datacenter dependency.
func NewCatalogDatacentersQuery(ignoreFailing bool) (*CatalogDatacentersQuery, error) {
	return &CatalogDatacentersQuery{
		ignoreFailing: ignoreFailing,
		stopCh:        make(chan struct{}, 1),
		interval:      DefaultNonBlockingQuerySleepTime,
	}, nil
}

// Fetch queries the OpenMiso API defined by the given client and returns a slice
// of strings representing the datacenters
func (d *CatalogDatacentersQuery) Fetch(clients *ClientSet, opts *QueryOptions) (any, *ResponseMetadata, error) {
	dlog := clients.logFor(d)
	opts = opts.Merge(&QueryOptions{})

	dlog.trace("GET", "url", &url.URL{
		Path:     "/v1/catalog/datacenters",
		RawQuery: opts.String(),
	})

	// This endpoint cannot wait for a change. The first query has the index 0 and
	// gets the data immediately. Each subsequent query waits first, then it gets
	// the data again.
	if opts.WaitIndex != 0 {
		dlog.trace("wait before the next query", "interval", d.interval)

		if err := pause(d.stopCh, d.interval); err != nil {
			return nil, nil, err
		}
	}

	result, err := clients.Miso().Catalog().Datacenters()
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", d, err)
	}

	// If the user opted in for skipping "down" datacenters, figure out which
	// datacenters are down.
	if d.ignoreFailing {
		dcs := make([]string, 0, len(result))
		for _, dc := range result {
			if _, _, err := clients.Miso().Catalog().Services(&api.QueryOptions{
				Datacenter:        dc,
				AllowStale:        false,
				RequireConsistent: true,
			}); err == nil {
				dcs = append(dcs, dc)
			}
		}
		result = dcs
	}

	dlog.trace("returned results", "count", len(result))

	sort.Strings(result)

	return respWithMetadata(result)
}

// CanShare returns if this dependency is shareable.
func (d *CatalogDatacentersQuery) CanShare() bool {
	return true
}

// String returns the human-friendly version of this dependency.
func (d *CatalogDatacentersQuery) String() string {
	return "catalog.datacenters"
}

// Stop terminates this dependency's fetch.
func (d *CatalogDatacentersQuery) Stop() {
	close(d.stopCh)
}

// Type returns the type of this dependency.
func (d *CatalogDatacentersQuery) Type() Type {
	return TypeMiso
}
