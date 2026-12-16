// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package watch

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	dep "github.com/hashicorp/consul-template/dependency"
	"github.com/hashicorp/consul-template/test"
	"github.com/openbao/openbao/api/v2"
	"github.com/stretchr/testify/require"
)

const (
	openbaoAddr  = "http://127.0.0.1:8200"
	openbaoToken = "a_token"
)

var (
	testClients *dep.ClientSet
	tokenRoleId string
)

func TestMain(m *testing.M) {
	os.Exit(main(m))
}

// sub-main so I can use defer
func main(m *testing.M) int {
	log.SetOutput(io.Discard)
	server, err := test.StartOpenBao(openbaoAddr, openbaoToken, &http.Client{Timeout: time.Second})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer func() {
		if err := server.Stop(); err != nil {
			fmt.Fprintln(os.Stderr, "stop openbao:", err)
		}
	}()

	clients := dep.NewClientSet()
	if err := clients.CreateOpenBaoClient(&dep.CreateOpenBaoClientInput{
		Address: openbaoAddr,
		Token:   openbaoToken,
	}); err != nil {
		panic(err)
	}

	testClients = clients
	tokenRoleId = openbaoTokenSetup(clients)

	return m.Run()
}

// Sets up approle auto-auth for token generation/testing
func openbaoTokenSetup(clients *dep.ClientSet) string {
	vc := clients.OpenBao()

	// OpenBao auth enable approle
	err := vc.Sys().EnableAuthWithOptions("approle",
		&api.MountInput{
			Type: "approle",
		})
	if err != nil && !strings.Contains(err.Error(), "path is already in use") {
		panic(err)
	}

	// OpenBao policy write foo 'path ...'
	err = vc.Sys().PutPolicy("foo",
		`path "secret/data/foo" { capabilities = ["read"] }`)
	if err != nil {
		panic(err)
	}

	// OpenBao write auth/approle/role/foo ...
	_, err = vc.Logical().Write("auth/approle/role/foo",
		map[string]interface{}{
			"token_policies":     "foo",
			"secret_id_num_uses": 100,
			"secret_id_ttl":      "5m",
			"token_num_users":    10,
			"token_ttl":          "7m",
			"token_max_ttl":      "10m",
		})
	if err != nil {
		panic(err)
	}

	var sec *api.Secret
	// OpenBao read -field=role_id auth/approle/role/foo/role-id
	sec, err = vc.Logical().Read("auth/approle/role/foo/role-id")
	if err != nil {
		panic(err)
	}
	role_id := sec.Data["role_id"]
	return role_id.(string)
}

// runOpenBaoAgent starts an OpenBao agent that gets one token. It returns the
// path of the file with the token.
func runOpenBaoAgent(t *testing.T, clients *dep.ClientSet, roleID string) string {
	t.Helper()
	dir := t.TempDir()
	tokenFile := filepath.Join(dir, "token.txt")
	roleIDPath := filepath.Join(dir, "roleid")
	secretIDPath := filepath.Join(dir, "secretid")
	configPath := filepath.Join(dir, "openbao-agent-config.json")

	// Each run of the agent needs a new secret_id.
	sec, err := clients.OpenBao().Logical().Write("auth/approle/role/foo/secret-id", nil)
	require.NoError(t, err)
	secretID, ok := sec.Data["secret_id"].(string)
	require.True(t, ok, "the response must contain a secret_id")
	require.NoError(t, os.WriteFile(secretIDPath, []byte(secretID), 0o600))
	require.NoError(t, os.WriteFile(roleIDPath, []byte(roleID), 0o600))

	type obj map[string]interface{}
	type list []obj
	txt, err := json.Marshal(obj{
		// The OpenBao agent keeps the name "vault" for this block.
		"vault": obj{"address": openbaoAddr},
		"auto_auth": obj{
			"method": obj{
				"type": "approle",
				"config": obj{
					"role_id_file_path":   roleIDPath,
					"secret_id_file_path": secretIDPath,
				},
				"wrap_ttl": "5m",
			},
			"sinks": list{
				{"sink": obj{"type": "file", "config": obj{"path": tokenFile}}},
			},
		},
	})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(configPath, txt, 0o600))

	cmd := exec.CommandContext(t.Context(), "bao", "agent", "-exit-after-auth", "-config="+configPath) //nolint:gosec // G204: the test makes the path.
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "openbao agent: %s", output)
	return tokenFile
}
