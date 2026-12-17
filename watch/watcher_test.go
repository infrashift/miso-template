// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package watch

import (
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	dep "github.com/infrashift/miso-template/dependency"
)

func newTestWatcher(t *testing.T) *Watcher {
	t.Helper()
	w := NewWatcher(&NewWatcherInput{Clients: dep.NewClientSet(nil), Once: true})
	t.Cleanup(w.Stop)
	return w
}

func TestWatcher_add(t *testing.T) {
	w := newTestWatcher(t)
	d := newDep("a", hasData("one", 1))
	require.False(t, w.Watching(d))
	require.True(t, w.Add(d))
	require.True(t, w.Watching(d))
	require.Equal(t, "one", receive(t, w.DataCh()).Data())
	require.False(t, w.Add(d), "the view exists")
	require.Equal(t, 1, w.Size())
}

func TestWatcher_remove(t *testing.T) {
	w := newTestWatcher(t)
	d := newDep("a", hasData("one", 1))
	require.False(t, w.Remove(d))
	require.True(t, w.Add(d))
	require.True(t, w.Remove(d))
	require.False(t, w.Watching(d))
}

func TestWatcher_size(t *testing.T) {
	w := newTestWatcher(t)
	require.Zero(t, w.Size())
	for i := range 10 {
		require.True(t, w.Add(newDep(strconv.Itoa(i), hasData("one", 1))))
	}
	require.Equal(t, 10, w.Size())
	w.Stop()
	require.Zero(t, w.Size())
}

func TestWatcher_stop(t *testing.T) {
	w := newTestWatcher(t)
	w.Stop()
	w.Stop()
	d := newDep("a", hasData("one", 1))
	require.False(t, w.Add(d))
	require.False(t, w.Watching(d))

	// The methods of a nil watcher are safe.
	var none *Watcher
	none.Stop()
	require.Nil(t, none.ErrCh())
	require.Nil(t, none.ServerErrCh())
}

// typedDep is a fakeDep with a different type.
type typedDep struct {
	*fakeDep
	kind dep.Type
}

func (d typedDep) Type() dep.Type { return d.kind }

// Each type of dependency has its own retry function.
func TestWatcher_retryFunc(t *testing.T) {
	used := make(chan string, 1)
	named := func(name string) RetryFunc {
		return func(int) (bool, time.Duration) {
			used <- name
			return false, 0
		}
	}
	w := NewWatcher(&NewWatcherInput{
		Clients:          dep.NewClientSet(nil),
		RetryFuncMiso:    named("miso"),
		RetryFuncOpenBao: named("openbao"),
		RetryFuncDefault: named("default"),
	})
	t.Cleanup(w.Stop)
	for kind, want := range map[dep.Type]string{
		dep.TypeMiso: "miso", dep.TypeOpenBao: "openbao", dep.TypeLocal: "default",
	} {
		require.True(t, w.Add(typedDep{newDep(want, answer{err: errServer}), kind}))
		require.Equal(t, want, receive(t, used))
		require.ErrorIs(t, receive(t, w.ServerErrCh()), errServer)
		require.ErrorIs(t, receive(t, w.ErrCh()), errServer)
	}
}
