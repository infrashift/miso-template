// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestCreateOpenBaoClient_IgnoresEnvironment shows that the client reads no
// VAULT_* variable (ADR-0003). The OpenBao client reads them by default.
func TestCreateOpenBaoClient_IgnoresEnvironment(t *testing.T) {
	t.Setenv("VAULT_ADDR", "http://vault.example.com:8200")
	t.Setenv("VAULT_AGENT_ADDR", "http://agent.example.com:8200")
	t.Setenv("VAULT_TOKEN", "old-token")
	t.Setenv("VAULT_NAMESPACE", "old-namespace")
	t.Setenv("VAULT_MAX_RETRIES", "not-a-number")

	clients := NewClientSet(nil)
	require.NoError(t, clients.CreateOpenBaoClient(&CreateOpenBaoClientInput{}))

	client := clients.OpenBao()
	require.Equal(t, defaultOpenBaoAddress, client.Address())
	require.Empty(t, client.Token())
	require.Empty(t, client.Namespace())
}
