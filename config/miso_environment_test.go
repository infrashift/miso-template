// SPDX-License-Identifier: MPL-2.0

package config

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// A CONSUL_* variable has no effect. The MISO_* variable with the same name has
// an effect (ADR-0007).
func TestMisoConfig_IgnoresConsulEnvironment(t *testing.T) {
	settings := map[string]func(*MisoConfig) string{
		"HTTP_ADDR":       func(c *MisoConfig) string { return StringVal(c.Address) },
		"NAMESPACE":       func(c *MisoConfig) string { return StringVal(c.Namespace) },
		"HTTP_TOKEN":      func(c *MisoConfig) string { return StringVal(c.Token) },
		"HTTP_TOKEN_FILE": func(c *MisoConfig) string { return StringVal(c.TokenFile) },
	}
	for name, get := range settings {
		t.Run(name, func(t *testing.T) {
			t.Setenv("CONSUL_"+name, "from-consul")
			t.Setenv("MISO_"+name, "")
			c := DefaultMisoConfig()
			c.Finalize()
			require.Empty(t, get(c))

			t.Setenv("MISO_"+name, "from-miso")
			c = DefaultMisoConfig()
			c.Finalize()
			require.Equal(t, "from-miso", get(c))
		})
	}
}

// The program writes its configuration to the debug log. The log must not
// contain the token.
func TestMisoConfig_HidesTheToken(t *testing.T) {
	const value = "aaaaaaaaaaaaaaaa"
	c := &MisoConfig{Token: String(value)}
	text, err := json.Marshal(c)
	require.NoError(t, err)
	require.NotContains(t, string(text), value)
	require.NotContains(t, c.GoString(), value)
}
