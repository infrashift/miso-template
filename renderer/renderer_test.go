// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package renderer

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

// existingFile makes a file with the contents "first" and the mode.
func existingFile(t *testing.T, mode os.FileMode) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(path, []byte("first"), mode))
	require.NoError(t, os.Chmod(path, mode))
	return path
}

func requireFile(t *testing.T, path, contents string, mode os.FileMode) {
	t.Helper()
	got, err := os.ReadFile(path) //nolint:gosec // G304: the test gives the path.
	require.NoError(t, err)
	require.Equal(t, contents, string(got))
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, mode, info.Mode())
}

func TestAtomicWrite(t *testing.T) {
	t.Run("makes the directory", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "nope", "not", "it")
		require.NoError(t, AtomicWrite(path, true, []byte("new"), 0o644, false))
		requireFile(t, path, "new", 0o644)
	})
	t.Run("no directory", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "nope", "file")
		require.ErrorIs(t, AtomicWrite(path, false, nil, 0o644, false), ErrNoParentDir)
	})
	t.Run("no destination", func(t *testing.T) {
		require.ErrorIs(t, AtomicWrite("", false, nil, 0o644, false), ErrMissingDest)
	})
	t.Run("keeps the mode", func(t *testing.T) {
		path := existingFile(t, 0o640)
		require.NoError(t, AtomicWrite(path, true, []byte("new"), 0, false))
		requireFile(t, path, "new", 0o640)
	})
	t.Run("changes the mode", func(t *testing.T) {
		path := existingFile(t, 0o644)
		require.NoError(t, AtomicWrite(path, true, []byte("new"), 0o600, false))
		requireFile(t, path, "new", 0o600)
	})
}

func TestAtomicWrite_backup(t *testing.T) {
	path := existingFile(t, 0o600)
	require.NoError(t, AtomicWrite(path, true, []byte("second"), 0o644, true))
	requireFile(t, path+".bak", "first", 0o600)
	require.NoError(t, AtomicWrite(path, true, []byte("third"), 0o644, true))
	requireFile(t, path+".bak", "second", 0o644)
	entries, err := os.ReadDir(filepath.Dir(path))
	require.NoError(t, err)
	require.Len(t, entries, 2)

	// A new file has no backup.
	path = filepath.Join(t.TempDir(), "file")
	require.NoError(t, AtomicWrite(path, true, []byte("new"), 0o644, true))
	require.NoFileExists(t, path+".bak")
}

func TestRender(t *testing.T) {
	cases := []struct {
		name, contents string
		perms          os.FileMode
		did            bool
		mode           os.FileMode
	}{
		{"same contents", "first", 0, false, 0o644},
		{"same contents and mode", "first", 0o644, false, 0o644},
		{"same contents, new mode", "first", 0o600, true, 0o600},
		{"new contents", "second", 0, true, 0o644},
		{"no contents", "", 0, true, 0o644},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := existingFile(t, 0o644)
			result, err := Render(&RenderInput{Path: path, Contents: []byte(tc.contents), Perms: tc.perms})
			require.NoError(t, err)
			require.True(t, result.WouldRender)
			require.Equal(t, tc.did, result.DidRender)
			require.Equal(t, tc.contents, string(result.Contents))
			requireFile(t, path, tc.contents, tc.mode)
		})
	}
	for _, contents := range []string{"first", ""} {
		t.Run("new file "+strconv.Quote(contents), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "file")
			result, err := Render(&RenderInput{Path: path, Contents: []byte(contents)})
			require.NoError(t, err)
			require.True(t, result.WouldRender)
			require.True(t, result.DidRender)
			requireFile(t, path, contents, DefaultFilePerms)
		})
	}
	t.Run("dry", func(t *testing.T) {
		var out bytes.Buffer
		path := filepath.Join(t.TempDir(), "file")
		result, err := Render(&RenderInput{Path: path, Contents: []byte("text"), Dry: true, DryStream: &out})
		require.NoError(t, err)
		require.True(t, result.DidRender)
		require.Equal(t, "> "+path+"\ntext", out.String())
		require.NoFileExists(t, path)
	})
}

// otherGroup gives a group of the user that is not the first group. Only root
// can change a file to a different user, but a user can select one of their
// groups.
func otherGroup(t *testing.T) int {
	t.Helper()
	groups, err := os.Getgroups()
	require.NoError(t, err)
	for _, group := range groups {
		if group != os.Getgid() {
			return group
		}
	}
	t.Skip("the user has only one group")
	return 0
}

func requireGroup(t *testing.T, path string, group int) {
	t.Helper()
	info, err := os.Stat(path)
	require.NoError(t, err)
	_, gid, err := ownerOf(info)
	require.NoError(t, err)
	require.Equal(t, group, gid)
}

func TestRender_group(t *testing.T) {
	group := otherGroup(t)
	for _, contents := range []string{"first", "second", ""} {
		t.Run("old file "+strconv.Quote(contents), func(t *testing.T) {
			path := existingFile(t, 0o644)
			input := &RenderInput{Path: path, Contents: []byte(contents), Group: strconv.Itoa(group)}
			result, err := Render(input)
			require.NoError(t, err)
			require.True(t, result.DidRender)
			requireGroup(t, path, group)

			// The second time, the file is correct.
			result, err = Render(input)
			require.NoError(t, err)
			require.False(t, result.DidRender)
		})
	}
	t.Run("new file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "file")
		result, err := Render(&RenderInput{Path: path, Contents: []byte("a"), Group: strconv.Itoa(group)})
		require.NoError(t, err)
		require.True(t, result.DidRender)
		requireGroup(t, path, group)
	})
	t.Run("no group keeps the group", func(t *testing.T) {
		path := existingFile(t, 0o644)
		require.NoError(t, os.Chown(path, -1, group))
		_, err := Render(&RenderInput{Path: path, Contents: []byte("second")})
		require.NoError(t, err)
		requireGroup(t, path, group)
	})
}

func TestRender_sameOwner(t *testing.T) {
	uid, gid := strconv.Itoa(os.Getuid()), strconv.Itoa(os.Getgid())
	for name, input := range map[string]RenderInput{
		"none":  {},
		"user":  {User: uid},
		"group": {Group: gid},
		"both":  {User: uid, Group: gid},
	} {
		t.Run(name, func(t *testing.T) {
			input.Path = existingFile(t, 0o644)
			require.NoError(t, os.Chown(input.Path, -1, os.Getgid()))
			input.Contents = []byte("first")
			result, err := Render(&input)
			require.NoError(t, err)
			require.True(t, result.WouldRender)
			require.False(t, result.DidRender)
		})
	}
}

func TestRender_unknownOwner(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	_, err := Render(&RenderInput{Path: path, User: "no-such-user"})
	require.ErrorContains(t, err, "failed looking up user")
	_, err = Render(&RenderInput{Path: path, Group: "no-such-group"})
	require.ErrorContains(t, err, "failed looking up group")
	require.NoFileExists(t, path)
}
