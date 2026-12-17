// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenBaoAgentTokenQuery_Fetch(t *testing.T) {
	// Don't use t.Parallel() here as the SetToken() calls are global and break
	// other tests if run in parallel

	// Set up the OpenBao token file.
	tokenFile := filepath.Join(t.TempDir(), "token")
	require.NoError(t, os.WriteFile(tokenFile, []byte("token"), 0o600))

	d, err := NewOpenBaoAgentTokenQuery(tokenFile)
	require.NoError(t, err)
	d.file.interval = 50 * time.Millisecond

	clientSet := testClients
	token, _, err := d.Fetch(clientSet, nil)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "token", token)

	// Update the contents.
	require.NoError(t, os.WriteFile(tokenFile, []byte("another_token"), 0o600))
	token, _, err = d.Fetch(clientSet, nil)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "another_token", token)
}

func TestOpenBaoAgentTokenQuery_Fetch_missingFile(t *testing.T) {
	// Use a file that does not exist.
	d, err := NewOpenBaoAgentTokenQuery("/tmp/invalid-file")
	if err != nil {
		t.Fatal(err)
	}

	clientSet := NewClientSet(nil)
	assert.NoError(t, clientSet.CreateOpenBaoClient(&CreateOpenBaoClientInput{
		Token: "foo",
	}))
	_, _, err = d.Fetch(clientSet, nil)
	if err == nil || !strings.Contains(err.Error(), "no such file") {
		t.Fatal(err)
	}

	// The token must not change.
	assert.Equal(t, "foo", clientSet.OpenBao().Token())
}
