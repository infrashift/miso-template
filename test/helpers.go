// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

// Package test contains the helpers of the tests. They start OpenMiso servers and
// OpenBao servers.
package test

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/infrashift/openmiso/sdk/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// CreateTempfile that will be closed and removed at the end of the test.
func CreateTempfile(tb testing.TB, b []byte) *os.File {
	tb.Helper()

	f, err := os.CreateTemp(os.TempDir(), "")
	require.NoError(tb, err)

	tb.Cleanup(func() {
		fName := f.Name()
		assert.NoError(tb, f.Close())
		assert.NoError(tb, os.Remove(fName))
	})

	if len(b) > 0 {
		_, err = f.Write(b)
		assert.NoError(tb, err)
	}

	return f
}

// StopMiso stops an OpenMiso test server. It writes an error to stderr.
func StopMiso(server *testutil.TestServer) {
	if err := server.Stop(); err != nil {
		fmt.Fprintln(os.Stderr, "stop miso:", err)
	}
}

// WaitForContents waits until a file has the contents. Upper case and lower case
// are equal.
func WaitForContents(t *testing.T, d time.Duration, path, want string) {
	t.Helper()
	last := ""
	for deadline := time.Now().Add(d); time.Now().Before(deadline); {
		actual, err := os.ReadFile(path) //nolint:gosec // G304: the test gives the path.
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		last = string(actual)
		if strings.EqualFold(last, want) {
			return
		}
		time.Sleep(pollInterval)
	}
	t.Errorf("contents not present after %s, expected: %q, actual: %q", d, want, last)
}

// TestingTB gives the methods of `testing.TB` that a test server uses. The function
// TestMain has no `testing.TB`. It must call DoCleanup at the end.
type TestingTB struct {
	lock    sync.Mutex
	cleanup []func() // semscope: allow(NASA-P10-09) the interface has functions
}

// DoCleanup calls the functions of Cleanup. The last one comes first.
func (t *TestingTB) DoCleanup() {
	t.lock.Lock()
	defer t.lock.Unlock()
	for _, f := range slices.Backward(t.cleanup) {
		f()
	}
	t.cleanup = nil
}

// Cleanup adds a function for DoCleanup.
func (t *TestingTB) Cleanup(f func()) { // semscope: allow(NASA-P10-09) the interface has functions
	t.lock.Lock()
	defer t.lock.Unlock()
	t.cleanup = append(t.cleanup, f)
}

// Failed is always false.
func (*TestingTB) Failed() bool { return false }

// Name gives a constant name.
func (*TestingTB) Name() string { return "TestingTB" }

// Helper has no effect.
func (*TestingTB) Helper() {}

// Log has no effect.
func (*TestingTB) Log(...any) {}

// Logf has no effect.
func (*TestingTB) Logf(string, ...any) {}

// Error writes the problem to stderr.
func (*TestingTB) Error(args ...any) { printProblem(fmt.Sprint(args...)) }

// Errorf writes the problem to stderr.
func (*TestingTB) Errorf(format string, args ...any) { printProblem(fmt.Sprintf(format, args...)) }

// Fatal writes the problem to stderr. It does not stop the caller.
func (*TestingTB) Fatal(args ...any) { printProblem(fmt.Sprint(args...)) }

// Fatalf writes the problem to stderr. It does not stop the caller.
func (*TestingTB) Fatalf(format string, args ...any) { printProblem(fmt.Sprintf(format, args...)) }

// Fail has no effect.
func (*TestingTB) Fail() {}

// FailNow has no effect.
func (*TestingTB) FailNow() {}

// Setenv has no effect.
func (*TestingTB) Setenv(string, string) {}

// TempDir gives no directory. The test server then makes its own.
func (*TestingTB) TempDir() string { return "" }

func printProblem(text string) {
	log.New(os.Stderr, "", 0).Print(text)
}
