// SPDX-License-Identifier: MPL-2.0

package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestDisableEnvironment checks that a program can keep all the settings of its user
// out of the configuration.
func TestDisableEnvironment(t *testing.T) {
	expected := &Config{DisableEnvironment: true}
	expected.Finalize()
	expected.RendererFunc, expected.ReaderFunc = nil, nil

	home := t.TempDir()
	t.Setenv("HOME", home)
	require.NoError(t, os.WriteFile(filepath.Join(home, ".vault-token"), []byte("host"), 0o600))
	for _, name := range []string{
		"CT_LOG", "MISO_TEMPLATE_LOG", "MISO_TEMPLATE_LOG_LEVEL",
		"MISO_HTTP_ADDR", "MISO_NAMESPACE", "MISO_HTTP_TOKEN", "MISO_HTTP_TOKEN_FILE",
		"BAO_ADDR", "BAO_NAMESPACE", "BAO_TOKEN", "BAO_CACERT", "BAO_CACERT_BYTES", "BAO_CAPATH",
		"BAO_CLIENT_CERT", "BAO_CLIENT_KEY", "BAO_TLS_SERVER_NAME", "BAO_K8S_AUTH_ROLE_NAME",
		"BAO_K8S_SERVICE_ACCOUNT_TOKEN", "BAO_K8S_SERVICE_ACCOUNT_TOKEN_PATH", "BAO_K8S_SERVICE_MOUNT_PATH",
	} {
		t.Setenv(name, "host")
	}
	for _, name := range []string{"BAO_SKIP_VERIFY", "BAO_RENEW_TOKEN", "BAO_UNWRAP_TOKEN"} {
		t.Setenv(name, "true")
	}

	// A merge keeps the option of each side.
	for _, c := range []*Config{
		{DisableEnvironment: true},
		DefaultConfig().Merge(&Config{DisableEnvironment: true}),
		(&Config{DisableEnvironment: true}).Merge(DefaultConfig()),
	} {
		c.Finalize()
		c.RendererFunc, c.ReaderFunc = nil, nil // Two functions are never equal.
		require.Empty(t, expected.Diff(c))
	}

	c := DefaultConfig()
	c.Finalize()
	require.Equal(t, "host", *c.OpenBao.Token)
	require.Equal(t, "host", *c.Miso.Token)
}

// TestOpenBaoConfig_CopyUserAgent checks that a copy and a merge keep the
// User-Agent header.
func TestOpenBaoConfig_CopyUserAgent(t *testing.T) {
	c := &OpenBaoConfig{ClientUserAgent: String("agent")}
	require.Equal(t, c, c.Copy())
	require.Equal(t, "agent", StringVal(c.Merge(DefaultOpenBaoConfig()).ClientUserAgent))
}
