// SPDX-License-Identifier: MPL-2.0

package template

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const outsideText = "outside"

// renderInSandbox renders the contents with a sandbox and writes the files.
func renderInSandbox(t *testing.T, sandbox, contents string) (*ExecuteResult, error) {
	t.Helper()
	tmpl, err := NewTemplate(&NewTemplateInput{Contents: contents, SandboxPath: sandbox})
	require.NoError(t, err)
	result, err := tmpl.Execute(&ExecuteInput{Brain: NewBrain()})
	if err != nil {
		return nil, err
	}
	return result, WriteFiles(result.Writes)
}

func writeCall(path string) string {
	return `{{ "text" | writeToFile "` + path + `" "" "" "0600" }}`
}

func TestSandbox_writeToFile(t *testing.T) {
	sandbox, outside := t.TempDir(), t.TempDir()
	require.NoError(t, os.Symlink(outside, filepath.Join(sandbox, "link")))
	alias := filepath.Join(t.TempDir(), "alias")
	require.NoError(t, os.Symlink(sandbox, alias))

	t.Run("in the sandbox", func(t *testing.T) {
		path := filepath.Join(sandbox, "new", "dir", "file")
		_, err := renderInSandbox(t, sandbox, writeCall(path))
		require.NoError(t, err)
		require.FileExists(t, path)
	})
	t.Run("a link to the sandbox", func(t *testing.T) {
		path := filepath.Join(sandbox, "alias-file")
		_, err := renderInSandbox(t, alias, writeCall(path))
		require.NoError(t, err)
		require.FileExists(t, path)
	})

	// Each path names a file outside of the sandbox.
	for name, path := range map[string]string{
		"a different directory": filepath.Join(outside, "file"),
		"a path with dots":      sandbox + "/../" + filepath.Base(outside) + "/file",
		"a link":                filepath.Join(sandbox, "link", "file"),
		"a directory in a link": filepath.Join(sandbox, "link", "dir", "file"),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := renderInSandbox(t, sandbox, writeCall(path))
			require.Error(t, err)
			entries, err := os.ReadDir(outside)
			require.NoError(t, err)
			require.Empty(t, entries)
		})
	}
}

// A plugin is a program that can read and write each file. So a template with a
// sandbox cannot start one.
func TestSandbox_plugin(t *testing.T) {
	_, err := renderInSandbox(t, t.TempDir(), `{{ plugin "echo" "text" }}`)
	require.ErrorContains(t, err, "sandbox")

	result, err := renderInSandbox(t, "", `{{ plugin "echo" "text" }}`)
	require.NoError(t, err)
	require.Equal(t, "text", string(result.Output))
}

// A link can replace a file or its directory after the check of the path.
func TestSandbox_fileLink(t *testing.T) {
	for _, name := range []string{"the file", "the directory"} {
		t.Run(name, func(t *testing.T) {
			sandbox, outside := t.TempDir(), t.TempDir()
			dir := filepath.Join(sandbox, "dir")
			path := filepath.Join(dir, "file")
			require.NoError(t, os.Mkdir(dir, 0o700))
			require.NoError(t, os.WriteFile(path, []byte("inside"), 0o600))
			secret := filepath.Join(outside, "file")
			require.NoError(t, os.WriteFile(secret, []byte(outsideText), 0o600))

			result, err := renderInSandbox(t, sandbox, `{{ file "`+path+`" }}`)
			require.NoError(t, err)
			query := result.Used.List()[0]

			if name == "the file" {
				require.NoError(t, os.Remove(path))
				require.NoError(t, os.Symlink(secret, path))
			} else {
				require.NoError(t, os.RemoveAll(dir))
				require.NoError(t, os.Symlink(outside, dir))
			}
			data, _, err := query.Fetch(nil, nil)
			require.Error(t, err)
			require.NotEqual(t, outsideText, data)
		})
	}
}
