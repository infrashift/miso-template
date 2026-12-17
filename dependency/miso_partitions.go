package dependency

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/infrashift/openmiso/api"
)

// Partition is a partition in Miso.
type Partition struct {
	Name        string
	Description string
}

// ListPartitionsQuery is the query of a template for the list of partitions.
type ListPartitionsQuery struct {
	stopCh chan struct{}

	// interval is the time between two queries.
	interval time.Duration
}

// NewListPartitionsQuery makes a query for all the partitions.
func NewListPartitionsQuery() (*ListPartitionsQuery, error) {
	return &ListPartitionsQuery{
		stopCh:   make(chan struct{}, 1),
		interval: DefaultNonBlockingQuerySleepTime,
	}, nil
}

// Fetch gets the data. With a wait index, it waits for a change.
func (c *ListPartitionsQuery) Fetch(clients *ClientSet, opts *QueryOptions) (any, *ResponseMetadata, error) {
	dlog := clients.logFor(c)
	opts = opts.Merge(&QueryOptions{})

	dlog.trace("GET", "url", &url.URL{
		Path:     "/v1/partitions",
		RawQuery: opts.String(),
	})

	// This endpoint cannot wait for a change. The first query has the index 0 and
	// gets the data immediately. Each subsequent query waits first, then it gets
	// the data again.
	if opts.WaitIndex != 0 {
		dlog.trace("wait before the next query", "interval", c.interval)

		if err := pause(c.stopCh, c.interval); err != nil {
			return nil, nil, err
		}
	}

	partitions, _, err := clients.Miso().Partitions().List(context.Background(), opts.ToMisoOpts())
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", c.String(), err)
	}

	dlog.trace("returned results", "count", len(partitions))

	slices.SortFunc(partitions, func(i, j *api.Partition) int {
		return strings.Compare(i.Name, j.Name)
	})

	resp := []*Partition{}
	for _, partition := range partitions {
		if partition != nil {
			resp = append(resp, &Partition{
				Name:        partition.Name,
				Description: partition.Description,
			})
		}
	}

	// respWithMetadata always increments LastIndex. So the next query gets new
	// data from an endpoint that cannot wait for a change.
	return respWithMetadata(resp)
}

// CanShare reports that instances of Miso Template can share this dependency in
// the deduplication mode.
func (c *ListPartitionsQuery) CanShare() bool {
	return true
}

// String gives the name of the dependency.
func (c *ListPartitionsQuery) String() string {
	return "list.partitions"
}

// Stop stops a fetch that waits.
func (c *ListPartitionsQuery) Stop() {
	close(c.stopCh)
}

// Type gives the type of the dependency.
func (c *ListPartitionsQuery) Type() Type {
	return TypeMiso
}
