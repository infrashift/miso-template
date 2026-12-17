// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"time"

	"github.com/infrashift/openmiso/api"
)

// ListPeeringQueryRe is the regular expression to use.
var ListPeeringQueryRe = regexp.MustCompile(`\A` + queryRe + `\z`) // semscope: allow(NASA-P10-06) a compiled regular expression

// ListPeeringQuery fetches all peering for a OpenMiso cluster.
type ListPeeringQuery struct {
	stopCh chan struct{}

	partition string
}

// Peering represent the response of the OpenMiso peering API.
type Peering struct {
	ID                  string
	Name                string
	Partition           string
	Meta                map[string]string
	PeeringState        string
	PeerID              string
	PeerServerName      string
	PeerServerAddresses []string
	StreamStatus        PeeringStreamStatus
	Remote              PeeringRemoteInfo
}

// PeeringStreamStatus is the state of the connection to the peer.
type PeeringStreamStatus struct {
	ImportedServices []string
	ExportedServices []string
	LastHeartbeat    *time.Time
	LastReceive      *time.Time
	LastSend         *time.Time
}

// PeeringRemoteInfo is the location of the peer.
type PeeringRemoteInfo struct {
	Partition  string
	Datacenter string
}

// NewListPeeringQuery parses the options of the query.
func NewListPeeringQuery(s string) (*ListPeeringQuery, error) {
	if s != "" && !ListPeeringQueryRe.MatchString(s) {
		return nil, fmt.Errorf("list.peering: invalid format: %q", s)
	}

	m := regexpMatch(ListPeeringQueryRe, s)

	queryParams, err := GetMisoQueryOpts(m, "list.peering")
	if err != nil {
		return nil, err
	}

	return &ListPeeringQuery{
		stopCh:    make(chan struct{}, 1),
		partition: queryParams.Get(QueryPartition),
	}, nil
}

// Fetch gets the data. With a wait index, it waits for a change.
func (l *ListPeeringQuery) Fetch(clients *ClientSet, opts *QueryOptions) (any, *ResponseMetadata, error) {
	dlog := clients.logFor(l)
	select {
	case <-l.stopCh:
		return nil, nil, ErrStopped
	default:
	}

	opts = opts.Merge(&QueryOptions{
		MisoPartition: l.partition,
	})

	dlog.trace("GET", "url", &url.URL{
		Path:     "/v1/peerings",
		RawQuery: opts.String(),
	})

	p, meta, err := clients.Miso().Peerings().List(context.Background(), opts.ToMisoOpts())
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", l, err)
	}

	dlog.trace("returned results", "count", len(p))

	peers := make([]*Peering, 0, len(p))
	for _, peering := range p {
		peers = append(peers, toPeering(peering))
	}

	// sort so that the result is deterministic
	sort.Stable(ByPeer(peers))

	rm := &ResponseMetadata{
		LastIndex:   meta.LastIndex,
		LastContact: meta.LastContact,
	}

	return peers, rm, nil
}

func toPeering(p *api.Peering) *Peering {
	return &Peering{
		ID:                  p.ID,
		Name:                p.Name,
		Partition:           p.Partition,
		Meta:                p.Meta,
		PeeringState:        string(p.State),
		PeerID:              p.PeerID,
		PeerServerName:      p.PeerServerName,
		PeerServerAddresses: p.PeerServerAddresses,
		StreamStatus: PeeringStreamStatus{
			ImportedServices: p.StreamStatus.ImportedServices,
			ExportedServices: p.StreamStatus.ExportedServices,
			LastHeartbeat:    p.StreamStatus.LastHeartbeat,
			LastReceive:      p.StreamStatus.LastReceive,
			LastSend:         p.StreamStatus.LastSend,
		},
		Remote: PeeringRemoteInfo{
			Partition:  p.Remote.Partition,
			Datacenter: p.Remote.Datacenter,
		},
	}
}

// String gives the name of the dependency.
func (l *ListPeeringQuery) String() string {
	if l.partition == "" {
		return "list.peerings"
	}
	return "list.peerings?partition=" + l.partition
}

// Stop stops a fetch that waits.
func (l *ListPeeringQuery) Stop() {
	close(l.stopCh)
}

// Type gives the type of the dependency.
func (l *ListPeeringQuery) Type() Type {
	return TypeMiso
}

// CanShare reports if instances of Miso Template can share the data.
func (l *ListPeeringQuery) CanShare() bool {
	return false
}

// ByPeer is a sortable list of peerings in this order:
// 1. State
// 2. Partition
// 3. Name
type ByPeer []*Peering

func (p ByPeer) Len() int      { return len(p) }
func (p ByPeer) Swap(i, j int) { p[i], p[j] = p[j], p[i] }

// Less if peer names are cluster-2, cluster-12, cluster-1
// our sorting will be cluster-1, cluster-12, cluster-2
func (p ByPeer) Less(i, j int) bool {
	if p[i].PeeringState == p[j].PeeringState {
		if p[i].Partition == p[j].Partition {
			return p[i].Name < p[j].Name
		}
		return p[i].Partition < p[j].Partition
	}
	return p[i].PeeringState < p[j].PeeringState
}
