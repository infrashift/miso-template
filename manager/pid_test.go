// SPDX-License-Identifier: MPL-2.0

package manager

import (
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/infrashift/miso-template/config"
	"github.com/infrashift/miso-template/logging"
)

// Only the owner can change the PID file, also when the umask permits more. A
// different user could else select the process that an operator stops.
func TestRunner_storePid_mode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pid")
	old := syscall.Umask(0)
	defer syscall.Umask(old)

	runner := &Runner{config: &config.Config{PidFile: config.String(path)}, logger: logging.Discard()}
	require.NoError(t, runner.storePid())
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o644), info.Mode().Perm())

	contents, err := os.ReadFile(path) //nolint:gosec // G304: the test gives the path.
	require.NoError(t, err)
	require.Equal(t, strconv.Itoa(os.Getpid()), string(contents))
}
