package dependency

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/infrashift/openmiso/api"
)

// Ensure implements
var (
	_ Dependency = (*ListPartitionsQuery)(nil)

	// ListPartitionsQuerySleepTime is the amount of time to sleep between
	// queries, since the endpoint does not support blocking queries.
	ListPartitionsQuerySleepTime = DefaultNonBlockingQuerySleepTime
)

// Partition is a partition in Miso.
type Partition struct {
	Name        string
	Description string
}

// ListPartitionsQuery is the representation of a requested partitions
// dependency from inside a template.
type ListPartitionsQuery struct {
	stopCh chan struct{}
}

func NewListPartitionsQuery() (*ListPartitionsQuery, error) {
	return &ListPartitionsQuery{
		stopCh: make(chan struct{}, 1),
	}, nil
}

func (c *ListPartitionsQuery) Fetch(clients *ClientSet, opts *QueryOptions) (interface{}, *ResponseMetadata, error) {
	opts = opts.Merge(&QueryOptions{})

	log.Printf("[TRACE] %s: GET %s", c, &url.URL{
		Path:     "/v1/partitions",
		RawQuery: opts.String(),
	})

	// This endpoint cannot wait for a change. The first query has the index 0 and
	// gets the data immediately. Each subsequent query waits first, then it gets
	// the data again.
	if opts.WaitIndex != 0 {
		log.Printf("[TRACE] %s: long polling for %s", c, ListPartitionsQuerySleepTime)

		select {
		case <-c.stopCh:
			return nil, nil, ErrStopped
		case <-time.After(ListPartitionsQuerySleepTime):
		}
	}

	partitions, _, err := clients.Miso().Partitions().List(context.Background(), opts.ToMisoOpts())
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", c.String(), err)
	}

	log.Printf("[TRACE] %s: returned %d results", c, len(partitions))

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

	// Use respWithMetadata which always increments LastIndex and results
	// in fetching new data for endpoints that don't support blocking queries
	return respWithMetadata(resp)
}

// CanShare returns if this dependency is shareable when consul-template is running in de-duplication mode.
func (c *ListPartitionsQuery) CanShare() bool {
	return true
}

func (c *ListPartitionsQuery) String() string {
	return "list.partitions"
}

func (c *ListPartitionsQuery) Stop() {
	close(c.stopCh)
}

func (c *ListPartitionsQuery) Type() Type {
	return TypeMiso
}
