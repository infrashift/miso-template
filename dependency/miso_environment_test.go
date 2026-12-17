// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestCreateMisoClient_DisableEnvironment checks that a client without a token does
// not send the token of the user, if the program does not permit it.
func TestCreateMisoClient_DisableEnvironment(t *testing.T) {
	requests := make(chan *http.Request, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r
		if _, err := io.WriteString(w, `"leader"`); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	t.Setenv("MISO_HTTP_TOKEN", "host-token")
	t.Setenv("MISO_HTTP_AUTH", "host:password")
	t.Setenv("MISO_NAMESPACE", "host")
	t.Setenv("MISO_PARTITION", "host")

	for _, disabled := range []bool{true, false} {
		clients := NewClientSet(nil)
		require.NoError(t, clients.CreateMisoClient(&CreateMisoClientInput{
			Address: server.URL, DisableEnvironment: disabled,
		}))
		_, _, err := clients.Miso().KV().List("a", nil)
		require.Error(t, err) // The answer is not a list of keys.

		r := <-requests
		_, _, auth := r.BasicAuth()
		require.Equal(t, !disabled, r.Header.Get("X-Miso-Token") == "host-token")
		require.Equal(t, !disabled, auth)
		require.Equal(t, !disabled, r.URL.Query().Has("ns"))
		require.Equal(t, !disabled, r.URL.Query().Has("partition"))
	}
}
