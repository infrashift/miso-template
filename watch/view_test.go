// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package watch

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	dep "github.com/infrashift/miso-template/dependency"
)

// activeView is a view with its channels.
type activeView struct {
	view      *View
	views     chan *View
	errs      chan error
	serverErr chan error
	ended     chan struct{}
}

func startPoll(t *testing.T, input *NewViewInput) *activeView {
	t.Helper()
	p := &activeView{
		view:      NewView(input),
		views:     make(chan *View),
		errs:      make(chan error),
		serverErr: make(chan error),
		ended:     make(chan struct{}),
	}
	go func() {
		defer close(p.ended)
		p.view.poll(p.views, p.errs, p.serverErr)
	}()
	return p
}

// retryTimes gives a function that permits a number of retries.
func retryTimes(count int, sleep time.Duration) RetryFunc {
	return func(retry int) (bool, time.Duration) { return retry < count, sleep }
}

func TestPoll_data(t *testing.T) {
	p := startPoll(t, &NewViewInput{Dependency: newDep("a", hasData("one", 1), hasData("two", 2))})
	require.Equal(t, "one", receive(t, p.views).Data())
	data, index := receive(t, p.views).DataAndLastIndex()
	require.Equal(t, "two", data)
	require.Equal(t, uint64(2), index)
	p.view.stop()
	receive(t, p.ended)
}

func TestPoll_once(t *testing.T) {
	p := startPoll(t, &NewViewInput{Dependency: newDep("a", hasData("one", 1), hasData("two", 2)), Once: true})
	require.Equal(t, "one", receive(t, p.views).Data())
	receive(t, p.ended)
}

// Without a retry function, the error goes only to the error channel.
func TestPoll_error(t *testing.T) {
	p := startPoll(t, &NewViewInput{Dependency: newDep("a", answer{err: errServer})})
	require.ErrorIs(t, receive(t, p.errs), errServer)
	receive(t, p.ended)
}

func TestPoll_retry(t *testing.T) {
	p := startPoll(t, &NewViewInput{
		Dependency: newDep("a", answer{err: errServer}, hasData("one", 1)),
		RetryFunc:  retryTimes(1, 50*time.Millisecond),
	})
	start := time.Now()
	require.ErrorIs(t, receive(t, p.serverErr), errServer)
	require.Equal(t, "one", receive(t, p.views).Data())
	require.GreaterOrEqual(t, time.Since(start), 50*time.Millisecond)
	p.view.stop()
	receive(t, p.ended)
}

func TestPoll_lastRetry(t *testing.T) {
	p := startPoll(t, &NewViewInput{
		Dependency: newDep("a", answer{err: errServer}),
		RetryFunc:  retryTimes(2, time.Millisecond),
	})
	for range 3 {
		require.ErrorIs(t, receive(t, p.serverErr), errServer)
	}
	require.ErrorIs(t, receive(t, p.errs), errServer)
	receive(t, p.ended)
}

// After a response, the view has all its retries again.
func TestPoll_responseResetsRetries(t *testing.T) {
	broken := answer{err: errServer}
	p := startPoll(t, &NewViewInput{
		Dependency: newDep("a", broken, hasData("one", 1), broken, hasData("two", 2)),
		RetryFunc:  retryTimes(1, time.Millisecond),
	})
	for _, want := range []string{"one", "two"} {
		require.ErrorIs(t, receive(t, p.serverErr), errServer)
		require.Equal(t, want, receive(t, p.views).Data())
	}
	p.view.stop()
	receive(t, p.ended)
}

// The end of a token lease does not go to the error channel.
func TestPoll_leaseExpired(t *testing.T) {
	p := startPoll(t, &NewViewInput{Dependency: newDep("a", answer{err: dep.ErrLeaseExpired})})
	receive(t, p.ended)
	requireQuiet(t, p.errs)
}

// A view must stop when no code reads its channels.
func TestPoll_stop(t *testing.T) {
	blocked := newDep("blocked")
	blocked.block = make(chan struct{})
	for name, input := range map[string]*NewViewInput{
		"data":         {Dependency: newDep("a", hasData("one", 1))},
		"error":        {Dependency: newDep("a", answer{err: errServer})},
		"server error": {Dependency: newDep("a", answer{err: errServer}), RetryFunc: retryTimes(1, 0)},
		"fetch":        {Dependency: blocked},
	} {
		t.Run(name, func(t *testing.T) {
			p := startPoll(t, input)
			time.Sleep(20 * time.Millisecond)
			p.view.stop()
			receive(t, p.ended)
		})
	}
	t.Run("retry", func(t *testing.T) {
		p := startPoll(t, &NewViewInput{
			Dependency: newDep("a", answer{err: errServer}), RetryFunc: retryTimes(1, time.Hour),
		})
		require.ErrorIs(t, receive(t, p.serverErr), errServer)
		p.view.stop()
		receive(t, p.ended)
		requireQuiet(t, p.errs)
	})
}

func TestFetch(t *testing.T) {
	missing := answer{meta: &dep.ResponseMetadata{LastIndex: 1, BlockOnNil: true}}
	stale := hasData("stale", 1)
	stale.meta.LastContact = 50 * time.Millisecond
	cases := []struct {
		name  string
		input *NewViewInput
		want  any
		err   string
	}{
		{"data", &NewViewInput{Dependency: newDep("a", hasData("one", 1))}, "one", ""},
		{"nil data", &NewViewInput{Dependency: newDep("a", hasData(nil, 1))}, nil, ""},
		{"error", &NewViewInput{Dependency: newDep("a", answer{err: errServer})}, nil, errServer.Error()},
		{"no metadata", &NewViewInput{Dependency: newDep("a", answer{data: "one"})}, nil, "nil response metadata"},
		{"wait for data", &NewViewInput{Dependency: newDep("a", missing, hasData("one", 2))}, "one", ""},
		{"lower index", &NewViewInput{Dependency: newDep("a", missing, hasData("one", 0), hasData("two", 1))}, "two", ""},
		{"stale", &NewViewInput{Dependency: newDep("a", stale, hasData("fresh", 1)), MaxStale: 10 * time.Millisecond}, "fresh", ""},
		{"permitted stale", &NewViewInput{Dependency: newDep("a", stale), MaxStale: time.Second}, "stale", ""},
		{"no lookup", &NewViewInput{Dependency: newDep("a", missing), FailLookupErrors: true}, nil, errLookup.Error()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			view := NewView(tc.input)
			err := view.fetch()
			if tc.err != "" {
				require.ErrorContains(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, view.Data())
		})
	}
}

// After stale data, the view asks the leader.
func TestFetch_staleOptions(t *testing.T) {
	stale := hasData("stale", 1)
	stale.meta.LastContact = time.Minute
	fake := newDep("a", stale, hasData("fresh", 7))
	view := NewView(&NewViewInput{Dependency: fake, MaxStale: time.Second, BlockQueryWaitTime: time.Hour})
	require.NoError(t, view.fetch())
	require.Equal(t, []dep.QueryOptions{
		{AllowStale: true, WaitTime: time.Hour},
		{AllowStale: false, WaitTime: time.Hour},
	}, fake.options)
}

func TestRateLimiter(t *testing.T) {
	dur := rateLimiter(time.Now().Add(-minDelayBetweenUpdates / 2))
	require.Positive(t, dur)
	require.LessOrEqual(t, dur, minDelayBetweenUpdates)
	require.Zero(t, rateLimiter(time.Now().Add(-minDelayBetweenUpdates)))
}
