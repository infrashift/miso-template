// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package watch

import (
	"errors"
	"testing"
	"time"

	dep "github.com/infrashift/miso-template/dependency"
)

// answer is one response of a fakeDep.
type answer struct {
	data any
	meta *dep.ResponseMetadata
	err  error
}

// errServer is the error of a fakeDep that has no connection.
var errServer = errors.New("failed to contact server") // semscope: allow(NASA-P10-06) a sentinel error

// fakeDep is a dependency without a server. It gives its answers in sequence
// and then repeats the last one. Only one fetch can use it.
type fakeDep struct {
	name    string
	answers []answer
	options []dep.QueryOptions
	block   chan struct{}
}

func newDep(name string, answers ...answer) *fakeDep {
	return &fakeDep{name: name, answers: answers}
}

// hasData gives an answer with data and an index.
func hasData(data any, index uint64) answer {
	return answer{data: data, meta: &dep.ResponseMetadata{LastIndex: index}}
}

func (d *fakeDep) Fetch(_ *dep.ClientSet, opts *dep.QueryOptions) (any, *dep.ResponseMetadata, error) {
	if d.block != nil {
		<-d.block
		return nil, nil, dep.ErrStopped
	}
	time.Sleep(time.Millisecond)
	next := d.answers[min(len(d.options), len(d.answers)-1)]
	d.options = append(d.options, *opts)
	return next.data, next.meta, next.err
}

func (d *fakeDep) CanShare() bool { return true }
func (d *fakeDep) String() string { return "fake(" + d.name + ")" }
func (d *fakeDep) Type() dep.Type { return dep.TypeLocal }

func (d *fakeDep) Stop() {
	if d.block != nil {
		close(d.block)
	}
}

// receive gets the next value of the channel.
func receive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-time.After(10 * time.Second):
		t.Fatal("no value after 10 s")
		panic("unreachable") //nolint:forbidigo // Fatal does not return.
	}
}

// requireQuiet makes sure that the channel gets no value for a short time.
func requireQuiet[T any](t *testing.T, ch <-chan T) {
	t.Helper()
	select {
	case value := <-ch:
		t.Fatalf("unexpected value: %v", value)
	case <-time.After(30 * time.Millisecond):
	}
}
