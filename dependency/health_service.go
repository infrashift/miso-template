// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"fmt"
	"log"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"github.com/infrashift/openmiso/api"
)

// These are the filters for the state of a service.
const (
	HealthAny      = "any"
	HealthPassing  = "passing"
	HealthWarning  = "warning"
	HealthCritical = "critical"
	HealthMaint    = "maintenance"
)

// These are the parameters of a query.
const (
	QueryNamespace = "ns"
	QueryPartition = "partition"
	QueryPeer      = "peer"
)

// These are the names of the checks for the maintenance mode.
const (
	NodeMaint    = "_node_maintenance"
	ServiceMaint = "_service_maintenance:"
)

// HealthServiceQueryRe is the regular expression to use.
var HealthServiceQueryRe = regexp.MustCompile(`\A` + tagRe + serviceNameRe + queryRe + dcRe + nearRe + filterRe + `\z`) // semscope: allow(NASA-P10-06) a compiled regular expression

// HealthService is a service entry in Miso.
type HealthService struct {
	Node                   string
	NodeID                 string
	NodeAddress            string
	NodeTaggedAddresses    map[string]string
	NodeMeta               map[string]string
	ServiceMeta            map[string]string
	Address                string
	ServiceTaggedAddresses map[string]api.ServiceAddress
	ID                     string
	Name                   string
	Tags                   ServiceTags
	Checks                 api.HealthChecks
	Status                 string
	Port                   int
	Weights                api.AgentWeights
}

// HealthServiceQuery gets the healthy instances of a service from OpenMiso.
type HealthServiceQuery struct {
	stopCh chan struct{}

	dc        string
	filters   []string
	name      string
	near      string
	tag       string
	connect   bool
	partition string
	peer      string
	namespace string
}

// NewHealthServiceQuery processes the strings to build a service dependency.
func NewHealthServiceQuery(s string) (*HealthServiceQuery, error) {
	return healthServiceQuery(s, false)
}

// NewHealthConnectQuery processes the strings to build a connect dependency.
func NewHealthConnectQuery(s string) (*HealthServiceQuery, error) {
	return healthServiceQuery(s, true)
}

func healthServiceQuery(s string, connect bool) (*HealthServiceQuery, error) {
	if !HealthServiceQueryRe.MatchString(s) {
		return nil, fmt.Errorf("health.service: invalid format: %q", s)
	}

	m := regexpMatch(HealthServiceQueryRe, s)

	filters, err := parseFilters(m["filter"])
	if err != nil {
		return nil, fmt.Errorf("health.service: %w in %q", err, s)
	}

	queryParams, err := GetMisoQueryOpts(m, "health.service")
	if err != nil {
		return nil, err
	}

	return &HealthServiceQuery{
		stopCh:    make(chan struct{}, 1),
		dc:        m["dc"],
		filters:   filters,
		name:      m["name"],
		near:      m["near"],
		tag:       m["tag"],
		connect:   connect,
		namespace: queryParams.Get(QueryNamespace),
		peer:      queryParams.Get(QueryPeer),
		partition: queryParams.Get(QueryPartition),
	}, nil
}

// parseFilters gives the sorted states of a filter. Without a filter, the
// query gets only the healthy services.
func parseFilters(text string) ([]string, error) {
	if text == "" {
		return []string{HealthPassing}, nil
	}
	var filters []string
	for state := range strings.SplitSeq(text, ",") {
		switch state = strings.TrimSpace(state); state {
		case HealthAny, HealthPassing, HealthWarning, HealthCritical, HealthMaint:
			filters = append(filters, state)
		case "":
		default:
			return nil, fmt.Errorf("invalid filter: %q", state)
		}
	}
	sort.Strings(filters)
	return filters, nil
}

// Fetch queries the OpenMiso API defined by the given client and returns a slice
// of HealthService objects.
func (d *HealthServiceQuery) Fetch(clients *ClientSet, opts *QueryOptions) (any, *ResponseMetadata, error) {
	select {
	case <-d.stopCh:
		return nil, nil, ErrStopped
	default:
	}

	opts = opts.Merge(&QueryOptions{
		Datacenter:    d.dc,
		Near:          d.near,
		MisoNamespace: d.namespace,
		MisoPartition: d.partition,
		MisoPeer:      d.peer,
	})

	u := &url.URL{
		Path:     "/v1/health/service/" + d.name,
		RawQuery: opts.String(),
	}
	if d.tag != "" {
		q := u.Query()
		q.Set("tag", d.tag)
		u.RawQuery = q.Encode()
	}
	log.Printf("[TRACE] %s: GET %s", d, u)

	// With a different filter, get all the services and select them here.
	passingOnly := len(d.filters) == 1 && d.filters[0] == HealthPassing

	nodes := clients.Miso().Health().Service
	if d.connect {
		nodes = clients.Miso().Health().Connect
	}
	entries, qm, err := nodes(d.name, d.tag, passingOnly, opts.ToMisoOpts())
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", d, err)
	}

	log.Printf("[TRACE] %s: returned %d results", d, len(entries))

	list := make([]*HealthService, 0, len(entries))
	for _, entry := range entries {
		if status := entry.Checks.AggregatedStatus(); acceptStatus(d.filters, status) {
			list = append(list, newHealthService(entry, status))
		}
	}

	log.Printf("[TRACE] %s: returned %d results after filtering", d, len(list))

	// Sort unless the user explicitly asked for nearness
	if d.near == "" {
		sort.Stable(ByNodeThenID(list))
	}

	return list, &ResponseMetadata{LastIndex: qm.LastIndex, LastContact: qm.LastContact}, nil
}

// newHealthService gives the data for the templates.
func newHealthService(entry *api.ServiceEntry, status string) *HealthService {
	// Without an address of the service, use the address of the node.
	address := entry.Service.Address
	if address == "" {
		address = entry.Node.Address
	}
	return &HealthService{
		Node:                   entry.Node.Node,
		NodeID:                 entry.Node.ID,
		NodeAddress:            entry.Node.Address,
		NodeTaggedAddresses:    entry.Node.TaggedAddresses,
		NodeMeta:               entry.Node.Meta,
		ServiceMeta:            entry.Service.Meta,
		Address:                address,
		ServiceTaggedAddresses: entry.Service.TaggedAddresses,
		ID:                     entry.Service.ID,
		Name:                   entry.Service.Service,
		Tags:                   ServiceTags(deepCopyAndSortTags(entry.Service.Tags)),
		Status:                 status,
		Checks:                 entry.Checks,
		Port:                   entry.Service.Port,
		Weights:                entry.Service.Weights,
	}
}

// CanShare returns a boolean if this dependency is shareable.
func (d *HealthServiceQuery) CanShare() bool {
	return true
}

// Stop halts the dependency's fetch function.
func (d *HealthServiceQuery) Stop() {
	close(d.stopCh)
}

// String returns the human-friendly version of this dependency.
func (d *HealthServiceQuery) String() string {
	name := d.name
	if d.tag != "" {
		name = d.tag + "." + name
	}
	if d.dc != "" {
		name = name + "@" + d.dc
	}
	if d.partition != "" {
		name = name + "@partition=" + d.partition
	}
	if d.namespace != "" {
		name = name + "@ns=" + d.namespace
	}
	if d.peer != "" {
		name = name + "@peer=" + d.peer
	}
	if d.near != "" {
		name = name + "~" + d.near
	}
	if len(d.filters) > 0 {
		name = name + "|" + strings.Join(d.filters, ",")
	}
	if d.connect {
		return fmt.Sprintf("health.connect(%s)", name)
	}
	return fmt.Sprintf("health.service(%s)", name)
}

// Type returns the type of this dependency.
func (d *HealthServiceQuery) Type() Type {
	return TypeMiso
}

// acceptStatus allows us to check if a slice of health checks pass this filter.
func acceptStatus(list []string, s string) bool {
	for _, status := range list {
		if status == s || status == HealthAny {
			return true
		}
	}
	return false
}

// ByNodeThenID is a sortable slice of Service
type ByNodeThenID []*HealthService

// Len, Swap, and Less are used to implement the sort.Sort interface.
func (s ByNodeThenID) Len() int      { return len(s) }
func (s ByNodeThenID) Swap(i, j int) { s[i], s[j] = s[j], s[i] }
func (s ByNodeThenID) Less(i, j int) bool {
	if s[i].Node < s[j].Node {
		return true
	} else if s[i].Node == s[j].Node {
		return s[i].ID < s[j].ID
	}
	return false
}
