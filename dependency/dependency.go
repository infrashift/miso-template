// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

// Package dependency gets the data for the templates from OpenMiso, OpenBao and
// the files of the computer.
package dependency

import (
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"time"

	misoapi "github.com/infrashift/openmiso/api"
)

const (
	dcRe          = `(@(?P<dc>[[:word:]\.\-\_]+))?`
	keyRe         = `/?(?P<key>[^@\?]+)`
	filterRe      = `(\|(?P<filter>[[:word:]\,]+))?`
	serviceNameRe = `(?P<name>[[:word:]\-\_]+)`
	queryRe       = `(\?(?P<query>[[:word:]\-\_=&]+))?`
	nodeNameRe    = `(?P<name>[[:word:]\.\-\_]+)`
	nearRe        = `(~(?P<near>[[:word:]\.\-\_]+))?`
	prefixRe      = `/?(?P<prefix>[^@\?]+)`
	tagRe         = `((?P<tag>[[:word:]=:\.\-\_]+)\.)?`

	// DefaultNonBlockingQuerySleepTime is the time between two queries of an
	// endpoint that cannot wait for a change.
	DefaultNonBlockingQuerySleepTime = 15 * time.Second
)

// Type tells which server has the data of a dependency.
type Type int

const (
	// TypeMiso is a dependency on OpenMiso.
	TypeMiso Type = iota
	// TypeOpenBao is a dependency on OpenBao.
	TypeOpenBao
	// TypeLocal is a dependency on this computer.
	TypeLocal
)

// Dependency is an interface for a dependency that Miso Template is capable
// of watching.
type Dependency interface {
	Fetch(*ClientSet, *QueryOptions) (any, *ResponseMetadata, error)
	CanShare() bool

	// String is used to uniquely identify a dependency. If a dependency receives arguments and
	// may be used multiple times w/ different args, then it should make sure to differentiate
	// itself based on those args; otherwise, only one instance of the dependency will be created.
	//
	// For example, a template can call the peerings function for two partitions. If String does not
	// contain the name of the partition, the second call gets the data of the first partition.
	String() string

	Stop()
	Type() Type
}

// ServiceTags is a slice of tags assigned to a Service
type ServiceTags []string

// QueryOptions is a list of options to send with the query. These options are
// client-agnostic, and the dependency determines which, if any, of the options
// to use.
type QueryOptions struct {
	AllowStale        bool
	Datacenter        string
	Near              string
	RequireConsistent bool
	WaitIndex         uint64
	WaitTime          time.Duration
	MisoPeer          string
	MisoPartition     string
	MisoNamespace     string
}

// Merge gives a copy of q with the options that o sets.
func (q *QueryOptions) Merge(o *QueryOptions) *QueryOptions {
	var r QueryOptions

	if q == nil {
		if o == nil {
			return &QueryOptions{}
		}
		r = *o
		return &r
	}

	r = *q

	if o == nil {
		return &r
	}

	if o.AllowStale {
		r.AllowStale = o.AllowStale
	}

	if o.Datacenter != "" {
		r.Datacenter = o.Datacenter
	}

	if o.Near != "" {
		r.Near = o.Near
	}

	if o.RequireConsistent {
		r.RequireConsistent = o.RequireConsistent
	}

	if o.WaitIndex != 0 {
		r.WaitIndex = o.WaitIndex
	}

	if o.WaitTime != 0 {
		r.WaitTime = o.WaitTime
	}

	if o.MisoNamespace != "" {
		r.MisoNamespace = o.MisoNamespace
	}

	if o.MisoPartition != "" {
		r.MisoPartition = o.MisoPartition
	}

	if o.MisoPeer != "" {
		r.MisoPeer = o.MisoPeer
	}

	return &r
}

// ToMisoOpts returns the same options for the OpenMiso client.
func (q *QueryOptions) ToMisoOpts() *misoapi.QueryOptions {
	return &misoapi.QueryOptions{
		AllowStale:        q.AllowStale,
		Datacenter:        q.Datacenter,
		Namespace:         q.MisoNamespace,
		Partition:         q.MisoPartition,
		Peer:              q.MisoPeer,
		Near:              q.Near,
		RequireConsistent: q.RequireConsistent,
		WaitIndex:         q.WaitIndex,
		WaitTime:          q.WaitTime,
	}
}

// GetMisoQueryOpts parses optional miso query params into key pairs.
// supports namespace, peer and partition params
func GetMisoQueryOpts(queryMap map[string]string, endpointLabel string) (url.Values, error) {
	queryParams := url.Values{}

	if queryRaw := queryMap["query"]; queryRaw != "" {
		var err error
		queryParams, err = url.ParseQuery(queryRaw)
		if err != nil {
			return nil, fmt.Errorf(
				"%s: invalid query: %q: %w", endpointLabel, queryRaw, err)
		}
		// Validate keys.
		for key := range queryParams {
			switch key {
			case QueryNamespace,
				QueryPeer,
				QueryPartition:
			default:
				return nil,
					fmt.Errorf("%s: invalid query parameter key %q in query %q: supported keys: %s,%s,%s", endpointLabel, key, queryRaw, QueryNamespace, QueryPeer, QueryPartition)
			}
		}
	}

	return queryParams, nil
}

// String gives the name of the dependency.
func (q *QueryOptions) String() string {
	u := &url.Values{}

	if q.AllowStale {
		u.Add("stale", strconv.FormatBool(q.AllowStale))
	}

	if q.Datacenter != "" {
		u.Add("dc", q.Datacenter)
	}

	if q.MisoNamespace != "" {
		u.Add(QueryNamespace, q.MisoNamespace)
	}

	if q.MisoPeer != "" {
		u.Add(QueryPeer, q.MisoPeer)
	}

	if q.MisoPartition != "" {
		u.Add(QueryPartition, q.MisoPartition)
	}

	if q.Near != "" {
		u.Add("near", q.Near)
	}

	if q.RequireConsistent {
		u.Add("consistent", strconv.FormatBool(q.RequireConsistent))
	}

	if q.WaitIndex != 0 {
		u.Add("index", strconv.FormatUint(q.WaitIndex, 10))
	}

	if q.WaitTime != 0 {
		u.Add("wait", q.WaitTime.String())
	}

	return u.Encode()
}

// ResponseMetadata is a struct that contains metadata about the response. This
// is returned from a Fetch function call.
type ResponseMetadata struct {
	LastIndex   uint64
	LastContact time.Duration
	BlockOnNil  bool // keep blocking on `nil` data returns
}

// deepCopyAndSortTags deep copies the tags in the given string slice and then
// sorts and returns the copied result.
func deepCopyAndSortTags(tags []string) []string {
	newTags := make([]string, 0, len(tags))
	newTags = append(newTags, tags...)
	sort.Strings(newTags)
	return newTags
}

// respWithMetadata is a short wrapper to return the given interface with fake
// response metadata for non-OpenMiso dependencies.
func respWithMetadata(i any) (any, *ResponseMetadata, error) {
	return i, &ResponseMetadata{
		LastContact: 0,
		LastIndex:   uint64(time.Now().Unix()), //nolint:gosec // G115: the time is after 1970.
	}, nil
}

// pause waits for the duration. After a stop, it gives ErrStopped immediately.
func pause(stopCh <-chan struct{}, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-stopCh:
		return ErrStopped
	case <-timer.C:
		return nil
	}
}

// pauseNext waits for the duration in the channel, if there is one.
func pauseNext(stopCh <-chan struct{}, sleepCh <-chan time.Duration) error {
	select {
	case <-stopCh:
		return ErrStopped
	case wait := <-sleepCh:
		return pause(stopCh, wait)
	default:
		return nil
	}
}

// regexpMatch matches the given regexp and extracts the match groups into a
// named map.
func regexpMatch(re *regexp.Regexp, q string) map[string]string {
	names := re.SubexpNames()
	match := re.FindAllStringSubmatch(q, -1)

	if len(match) == 0 {
		return map[string]string{}
	}

	m := map[string]string{}
	for i, n := range match[0] {
		if names[i] != "" {
			m[names[i]] = n
		}
	}

	return m
}
