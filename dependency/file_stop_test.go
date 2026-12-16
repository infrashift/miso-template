// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// After a stop, nothing must examine the file, also if the file did not change.
func TestFileQuery_Stop_unchanged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o600))
	query, err := NewFileQuery(path)
	require.NoError(t, err)
	query.interval = 50 * time.Millisecond
	_, _, err = query.Fetch(nil, nil)
	require.NoError(t, err)

	done := make(chan error, 1)
	go func() {
		_, _, err := query.Fetch(nil, nil)
		done <- err
	}()
	// The query must wait for a change before the stop.
	time.Sleep(2 * query.interval)
	query.Stop()
	require.ErrorIs(t, <-done, ErrStopped)
	require.Eventually(t, func() bool { return fileWork() == 0 }, 2*time.Second, 10*time.Millisecond)
}

// fileWork gives the number of the goroutines that examine a file.
func fileWork() int {
	stacks := make([]byte, 1<<20)
	stacks = stacks[:runtime.Stack(stacks, true)]
	return strings.Count(string(stacks), "dependency.(*FileQuery).wa")
}
