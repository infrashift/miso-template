// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/infrashift/miso-template/logging"
	"github.com/stretchr/testify/require"
)

// countWrites starts a server that counts the write requests. Each response has
// the body.
func countWrites(t *testing.T, body string) (*ClientSet, *atomic.Int32) {
	t.Helper()
	writes := new(atomic.Int32)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method != http.MethodPut:
			w.WriteHeader(http.StatusNotFound)
		case body == "":
			writes.Add(1)
			w.WriteHeader(http.StatusNoContent)
		default:
			writes.Add(1)
			writeText(w, body)
		}
	}))
	t.Cleanup(server.Close)
	clients := NewClientSet(nil)
	require.NoError(t, clients.CreateOpenBaoClient(&CreateOpenBaoClientInput{Address: server.URL, Token: "a"}))
	return clients, writes
}

// After a stop, a query that waits must not send one more request. The request
// can make a credential that nobody uses.
func TestOpenBaoWriteQuery_stopDuringWait(t *testing.T) {
	// The first case has the life of a secret. A KV version 1 engine gives no
	// response, so the query must wait for the default lease duration.
	for name, body := range map[string]string{"lease": `{"lease_duration": 3600, "data": {"a": "b"}}`, "KV version 1": ""} {
		t.Run(name, func(t *testing.T) {
			clients, writes := countWrites(t, body)
			query, err := NewOpenBaoWriteQuery("db/creds", map[string]any{"a": "b"})
			require.NoError(t, err)
			_, _, err = query.Fetch(clients, nil)
			require.NoError(t, err)
			requireStop(t, query, clients)
			require.Equal(t, int32(1), writes.Load())
		})
	}
}

func TestOpenBaoPKIQuery_stopDuringWait(t *testing.T) {
	clients, writes := countWrites(t, "")
	query, err := NewOpenBaoPKIQuery("pki/issue/a", filepath.Join(t.TempDir(), "cert"), nil)
	require.NoError(t, err)
	query.sleepCh <- time.Hour
	requireStop(t, query, clients)
	require.Zero(t, writes.Load())
}

// requireStop makes sure that the query waits and that a stop ends the wait.
func requireStop(t *testing.T, query Dependency, clients *ClientSet) {
	t.Helper()
	result := make(chan error, 1)
	go func() {
		_, _, err := query.Fetch(clients, nil)
		result <- err
	}()
	select {
	case err := <-result:
		t.Fatalf("the query did not wait: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	query.Stop()
	select {
	case err := <-result:
		require.ErrorIs(t, err, ErrStopped)
	case <-time.After(5 * time.Second):
		t.Fatal("the query did not stop")
	}
}

func TestNextPem_incorrect(t *testing.T) {
	for _, text := range []string{
		"", "text", "-----BEGIN", "-----BEGIN A-----", "-----BEGIN A-----\n-----END", "-----BEGIN A-----\n-----END A",
		"-----BEGIN A-----\n!\n-----END A-----",
	} {
		block, _ := nextPem([]byte(text), logging.Discard())
		require.Nil(t, block, text)
	}
}

// The copy must not read the environment. It must not change the first client.
func TestCopyOpenBaoClient(t *testing.T) {
	t.Setenv("VAULT_TOKEN", "environment")
	t.Setenv("VAULT_NAMESPACE", "environment")
	t.Setenv("VAULT_CACERT", "/no/such/file")
	clients := NewClientSet(nil)
	require.NoError(t, clients.CreateOpenBaoClient(&CreateOpenBaoClientInput{Address: "http://127.0.0.1:1", Token: "a"}))
	client := clients.OpenBao()
	client.SetNamespace("team")
	client.SetWrappingLookupFunc(func(string, string) string { return "5m" })

	clone, err := CopyOpenBaoClient(client)
	require.NoError(t, err)
	require.Equal(t, []string{"a", "team", client.Address()}, []string{clone.Token(), clone.Namespace(), clone.Address()})
	clone.SetToken("b")
	clone.SetNamespace("other")
	require.Equal(t, []string{"a", "team"}, []string{client.Token(), client.Namespace()})

	client.ClearNamespace()
	client.SetToken("")
	clone, err = CopyOpenBaoClient(client)
	require.NoError(t, err)
	require.Empty(t, clone.Namespace()+clone.Token())
}
