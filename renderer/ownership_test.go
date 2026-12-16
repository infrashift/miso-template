// SPDX-License-Identifier: MPL-2.0

//go:build !windows

package renderer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// The file gets its owner before it has its final name. So a failure to set the
// owner must not change the destination.
func TestRender_ownerFirst(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("the user root can set each owner")
	}
	dir := t.TempDir()
	input := &RenderInput{Path: filepath.Join(dir, "new"), Contents: []byte("secret"), User: "0"}
	_, err := Render(input)
	require.Error(t, err)
	require.NoFileExists(t, input.Path)

	input.Path = filepath.Join(dir, "old")
	require.NoError(t, os.WriteFile(input.Path, []byte("before"), 0o600))
	_, err = Render(input)
	require.Error(t, err)
	got, err := os.ReadFile(input.Path)
	require.NoError(t, err)
	require.Equal(t, "before", string(got))

	// No temporary file stays.
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, 1)
}
