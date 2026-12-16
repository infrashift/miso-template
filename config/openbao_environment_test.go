// SPDX-License-Identifier: MPL-2.0

package config

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestOpenBaoConfig_IgnoresVaultEnvironment shows that a VAULT_* variable has
// no effect, and that the BAO_* variable with the same name has (ADR-0003).
func TestOpenBaoConfig_IgnoresVaultEnvironment(t *testing.T) {
	settings := map[string]func(*OpenBaoConfig) string{
		"ADDR":                           func(c *OpenBaoConfig) string { return StringVal(c.Address) },
		"NAMESPACE":                      func(c *OpenBaoConfig) string { return StringVal(c.Namespace) },
		"TOKEN":                          func(c *OpenBaoConfig) string { return StringVal(c.Token) },
		"CACERT":                         func(c *OpenBaoConfig) string { return StringVal(c.SSL.CaCert) },
		"CACERT_BYTES":                   func(c *OpenBaoConfig) string { return StringVal(c.SSL.CaCertBytes) },
		"CAPATH":                         func(c *OpenBaoConfig) string { return StringVal(c.SSL.CaPath) },
		"CLIENT_CERT":                    func(c *OpenBaoConfig) string { return StringVal(c.SSL.Cert) },
		"CLIENT_KEY":                     func(c *OpenBaoConfig) string { return StringVal(c.SSL.Key) },
		"TLS_SERVER_NAME":                func(c *OpenBaoConfig) string { return StringVal(c.SSL.ServerName) },
		"K8S_AUTH_ROLE_NAME":             func(c *OpenBaoConfig) string { return StringVal(c.K8SAuthRoleName) },
		"K8S_SERVICE_ACCOUNT_TOKEN":      func(c *OpenBaoConfig) string { return StringVal(c.K8SServiceAccountToken) },
		"K8S_SERVICE_ACCOUNT_TOKEN_PATH": func(c *OpenBaoConfig) string { return StringVal(c.K8SServiceAccountTokenPath) },
		"K8S_SERVICE_MOUNT_PATH":         func(c *OpenBaoConfig) string { return StringVal(c.K8SServiceMountPath) },
	}
	for name, get := range settings {
		t.Run(name, func(t *testing.T) {
			t.Setenv("VAULT_"+name, "from-vault")
			c := DefaultOpenBaoConfig()
			c.Finalize()
			require.NotEqual(t, "from-vault", get(c))

			t.Setenv("BAO_"+name, "from-bao")
			c = DefaultOpenBaoConfig()
			c.Finalize()
			require.Equal(t, "from-bao", get(c))
		})
	}

	t.Run("SKIP_VERIFY", func(t *testing.T) {
		t.Setenv("VAULT_SKIP_VERIFY", "true")
		c := DefaultOpenBaoConfig()
		c.Finalize()
		require.True(t, BoolVal(c.SSL.Verify))
	})
}

// The program writes its configuration to the debug log. The log must not
// contain a token.
func TestOpenBaoConfig_HidesTheTokens(t *testing.T) {
	const secret = "aaaaaaaaaaaaaaaa"
	c := &OpenBaoConfig{Token: String(secret), K8SServiceAccountToken: String(secret)}
	text, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(text), secret) || strings.Contains(c.GoString(), secret) {
		t.Errorf("the text of the configuration contains a token: %s %s", text, c.GoString())
	}
}
