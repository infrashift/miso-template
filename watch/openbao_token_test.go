// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package watch

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/openbao/openbao/api/v2"
	"github.com/stretchr/testify/require"

	"github.com/infrashift/miso-template/config"
	dep "github.com/infrashift/miso-template/dependency"
)

// newClients gives a new client set for the OpenBao server of the tests.
func newClients(t *testing.T, token string) *dep.ClientSet {
	t.Helper()
	clients := dep.NewClientSet(nil)
	require.NoError(t, clients.CreateOpenBaoClient(&dep.CreateOpenBaoClientInput{
		Address: openbaoAddr,
		Token:   token,
	}))
	return clients
}

// tokenConfig gives a configuration with fast retries.
func tokenConfig(token string) *config.OpenBaoConfig {
	c := config.DefaultOpenBaoConfig()
	// With an empty token, Finalize reads the file .vault-token of the user. A
	// test must not use that token.
	c.Token = config.String("not used")
	c.RenewToken = config.Bool(false)
	c.Retry = &config.RetryConfig{
		Attempts: config.Int(2),
		Backoff:  config.TimeDuration(time.Millisecond),
	}
	c.Finalize()
	c.Token = &token
	return c
}

// wrapped gives the text that the OpenBao agent writes with a wrap_ttl.
func wrapped(t *testing.T, token string) string {
	t.Helper()
	text, err := json.Marshal(api.SecretWrapInfo{Token: token})
	require.NoError(t, err)
	return string(text)
}

func TestOpenBaoTokenWatcher_noWatcher(t *testing.T) {
	for name, text := range map[string]string{
		"no token": "", "token": "a", "spaces": " a\n", "JSON": wrapped(t, "a"),
	} {
		t.Run(name, func(t *testing.T) {
			clients := newClients(t, "")
			watcher, err := OpenBaoTokenWatcher(clients, tokenConfig(text))
			require.NoError(t, err)
			require.Nil(t, watcher)
			want := "a"
			if text == "" {
				want = ""
			}
			require.Equal(t, want, clients.OpenBao().Token())
		})
	}
}

// The watcher gets the token that an OpenBao agent writes to a file.
func TestOpenBaoTokenWatcher_agent(t *testing.T) {
	clients := newClients(t, "")
	tokenFile := runOpenBaoAgent(t, newClients(t, openbaoToken))
	conf := tokenConfig("first")
	conf.OpenBaoAgentTokenFile = &tokenFile
	watcher, err := OpenBaoTokenWatcher(clients, conf)
	require.NoError(t, err)
	t.Cleanup(watcher.Stop)
	require.Eventually(t, func() bool { return clients.OpenBao().Token() != "first" },
		10*time.Second, 5*time.Millisecond)
	requireQuiet(t, watcher.ErrCh())
}

// Without a token file, the retries end and the program gets the error.
func TestOpenBaoTokenWatcher_noFile(t *testing.T) {
	conf := tokenConfig("first")
	conf.OpenBaoAgentTokenFile = config.String("/no/such/file")
	watcher, err := OpenBaoTokenWatcher(newClients(t, ""), conf)
	require.NoError(t, err)
	t.Cleanup(watcher.Stop)
	require.ErrorContains(t, receive(t, watcher.ErrCh()), "/no/such/file")
}

func TestOpenBaoTokenWatcher_renew(t *testing.T) {
	tokens := newClients(t, openbaoToken).OpenBao().Auth().Token()
	secret, err := tokens.Create(&api.TokenCreateRequest{TTL: "1m", Renewable: config.Bool(true)})
	require.NoError(t, err)
	// OpenBao cannot renew the root token. This must not stop the program.
	for name, token := range map[string]string{"renewable": secret.Auth.ClientToken, "root": openbaoToken} {
		t.Run(name, func(t *testing.T) {
			conf := tokenConfig(token)
			conf.RenewToken = config.Bool(true)
			watcher, err := OpenBaoTokenWatcher(newClients(t, ""), conf)
			require.NoError(t, err)
			t.Cleanup(watcher.Stop)
			select {
			case err := <-watcher.ErrCh():
				t.Fatal(err)
			case <-time.After(300 * time.Millisecond):
			}
		})
	}
}

func TestUpdateToken(t *testing.T) {
	client := newClients(t, "first").OpenBao()
	watcher := newTestWatcher(t)
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		watcher.updateToken(client, "first", false)
	}()
	for _, tc := range []struct {
		data any
		want string
	}{
		{"second", "second"},
		{" third\n", "third"},
		{wrapped(t, "fourth"), "fourth"},
		{"", "fourth"},
		{nil, "fourth"},
		{"fifth", "fifth"},
	} {
		watcher.dataCh <- &View{data: tc.data}
		require.Eventually(t, func() bool { return len(watcher.dataCh) == 0 && client.Token() == tc.want },
			5*time.Second, time.Millisecond)
	}
	watcher.Stop()
	receive(t, ended)
}

func TestUnpackToken_unwrap(t *testing.T) {
	root := newClients(t, openbaoToken).OpenBao()
	root.SetWrappingLookupFunc(func(string, string) string { return "30s" })
	secret, err := root.Auth().Token().Create(&api.TokenCreateRequest{TTL: "1h"})
	require.NoError(t, err)
	wrap := secret.WrapInfo.Token

	client := newClients(t, "first").OpenBao()
	token, err := unpackToken(client, wrap, true)
	require.NoError(t, err)
	require.NotEmpty(t, token)
	require.NotEqual(t, wrap, token)

	// A wrapped token is valid one time. The error must not change the client.
	_, err = unpackToken(client, wrap, true)
	require.ErrorContains(t, err, "openbao unwrap")
	require.Equal(t, "first", client.Token())
}
