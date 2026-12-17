// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package manager

import (
	"errors"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/infrashift/miso-template/config"
	"github.com/infrashift/miso-template/template"
	"github.com/stretchr/testify/require"
)

// newTestRunner makes a runner with one template.
func newTestRunner(t *testing.T, contents string) *Runner {
	t.Helper()
	r, err := NewRunner(&config.Config{
		Templates: &config.TemplateConfigs{{
			Contents:    config.String(contents),
			Destination: config.String(filepath.Join(t.TempDir(), "out")),
		}},
	}, false, nil)
	require.NoError(t, err)
	return r
}

// TestRunner_serverErrors checks that the channel has the last error, also when
// the caller did not read the first one.
func TestRunner_serverErrors(t *testing.T) {
	r := newTestRunner(t, "x")
	defer r.Stop()
	first, last := errors.New("first"), errors.New("last")
	r.reportServerError(first)
	r.reportServerError(last)
	require.ErrorIs(t, <-r.ServerErrCh, last)
	require.Empty(t, r.ServerErrCh)
}

// TestRunner_stopWithError checks that Start returns after a stop when no code
// reads its error.
func TestRunner_stopWithError(t *testing.T) {
	r := newTestRunner(t, `{{ parseInt "x" }}`)
	done := make(chan struct{})
	go func() {
		r.Start()
		close(done)
	}()
	// Start has the error now, and it waits for a reader.
	select {
	case <-done:
		t.Fatal("Start returned before the stop")
	case <-time.After(200 * time.Millisecond):
	}
	r.Stop()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Start did not return")
	}
}

// TestQuiescence_stop checks that the timer leaves no goroutine after a stop.
func TestQuiescence_stop(t *testing.T) {
	before := runtime.NumGoroutine()
	stopCh := make(chan struct{})
	ch := make(chan *template.Template)
	for range 20 {
		newQuiescence(ch, stopCh, time.Millisecond, time.Millisecond, nil).tick()
		newQuiescence(ch, stopCh, time.Hour, time.Hour, nil).tick()
	}
	time.Sleep(20 * time.Millisecond)
	close(stopCh)
	require.Eventually(t, func() bool { return runtime.NumGoroutine() <= before+2 }, time.Second, 10*time.Millisecond)
}

// TestDedup_stopFollower checks that a stop is fast while the instance waits for
// the lock of a different instance.
func TestDedup_stopFollower(t *testing.T) {
	tmpl, err := template.NewTemplate(&template.NewTemplateInput{Contents: "follower"})
	require.NoError(t, err)
	leader := testDedupManager(t, []*template.Template{tmpl})
	leader.Start()
	defer leader.Stop()
	require.Eventually(t, func() bool { return leader.IsLeader(tmpl) }, 4*time.Second, 10*time.Millisecond)

	follower := testDedupManager(t, []*template.Template{tmpl})
	follower.lockWait = 15 * time.Second
	follower.Start()
	time.Sleep(300 * time.Millisecond)
	start := time.Now()
	follower.Stop()
	require.Less(t, time.Since(start), 5*time.Second)
	require.False(t, follower.IsLeader(tmpl))
}

// TestDedup_data checks the format of the shared data.
func TestDedup_data(t *testing.T) {
	want := templateData{Version: "1", Data: map[string]any{"a": "b"}}
	raw, err := encodeData(&want)
	require.NoError(t, err)
	got, err := decodeData(raw)
	require.NoError(t, err)
	require.Equal(t, want, got)
	_, err = decodeData(raw[:len(raw)/2])
	require.Error(t, err)
}

// TestRunner_TemplateConfigMapping checks that the runner keeps the template
// configurations of its caller. OpenRonin finds its own data by their pointers.
func TestRunner_TemplateConfigMapping(t *testing.T) {
	one := &config.TemplateConfig{Contents: config.String("same")}
	two := &config.TemplateConfig{Contents: config.String("same")}
	r, err := NewRunner(&config.Config{Templates: &config.TemplateConfigs{one, two}}, false, nil)
	require.NoError(t, err)
	defer r.Stop()

	mapping := r.TemplateConfigMapping()
	require.Len(t, mapping, 1)
	for _, configs := range mapping {
		require.Len(t, configs, 2)
		require.Same(t, one, configs[0])
		require.Same(t, two, configs[1])
	}
}
