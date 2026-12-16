// SPDX-License-Identifier: MPL-2.0

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/infrashift/miso-template/config"
)

// Each CUE example in the documents must be a correct configuration.
func TestDocs_configuration(t *testing.T) {
	fence := regexp.MustCompile("(?s)```cue\n(.*?)\n *```")
	count := 0
	for _, pattern := range []string{"README.md", "docs/*.md", "examples/*.md"} {
		paths, err := filepath.Glob(pattern)
		require.NoError(t, err)
		for _, path := range paths {
			for _, match := range fence.FindAllStringSubmatch(readFile(t, path), -1) {
				text := match[1]
				switch {
				case strings.Contains(text, "services:"):
					continue // The configuration of an OpenMiso agent.
				case strings.HasPrefix(text, "command:"):
					text = "exec: " + text
				}
				_, err := config.Parse(text)
				require.NoError(t, err, "%s:\n%s", path, text)
				count++
			}
		}
	}
	require.Greater(t, count, 15)

	files, err := filepath.Glob("examples/*/*.cue")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, path := range files {
		if strings.HasPrefix(filepath.Base(path), "services") {
			continue
		}
		_, err := config.FromFile(path)
		require.NoError(t, err)
	}
}

// The text of an error must help an operator to find the line.
func TestDocs_error(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.cue")
	require.NoError(t, os.WriteFile(path, []byte("template: [{\n  source: \"a\"\n  destination: \"b\"\n  perms:       600\n}]\n"), 0o600))
	_, err := config.FromFile(path)
	require.ErrorContains(t, err, "template.0.perms: conflicting values")
	require.ErrorContains(t, err, path+":4:16")
	require.NotContains(t, err.Error(), "schema.cue")
}
