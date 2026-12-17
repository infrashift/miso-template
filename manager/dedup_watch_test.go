// SPDX-License-Identifier: MPL-2.0

package manager

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/infrashift/miso-template/logging"
	misoapi "github.com/infrashift/openmiso/api"
	"github.com/stretchr/testify/require"
)

// The watch must ignore data that is older than max_stale. The next request must
// go to the leader of the servers, with the index of the last good data.
func TestDedupWatch_AsksTheLeaderForNewData(t *testing.T) {
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		value, contact := "bmV3", "0"
		if query.Has("stale") {
			value, contact = "b2xk", "60000"
		}
		requests = append(requests, fmt.Sprintf("stale=%t index=%s", query.Has("stale"), query.Get("index")))
		w.Header().Set("X-Miso-Index", "7")
		w.Header().Set("X-Miso-LastContact", contact)
		w.Header().Set("X-Miso-KnownLeader", "true")
		if _, err := fmt.Fprintf(w, `[{"Key":"k","Value":%q}]`, value); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()

	client, err := misoapi.NewClient(&misoapi.Config{Address: server.URL})
	require.NoError(t, err)

	watch := newDedupWatch(t.Context(), "k", time.Second, logging.Discard())
	pair, err := watch.next(t.Context(), client)
	require.NoError(t, err)
	require.Nil(t, pair, "the old data must not appear")

	pair, err = watch.next(t.Context(), client)
	require.NoError(t, err)
	require.Equal(t, "new", string(pair.Value))
	require.Equal(t, []string{"stale=true index=", "stale=false index="}, requests)
	require.True(t, watch.opts.AllowStale, "the subsequent request can go to each server")
}
