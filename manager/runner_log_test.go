// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package manager

import (
	"context"
	"log/slog"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/infrashift/miso-template/config"
)

// record is one log record with its message and its attributes as text.
type record struct {
	level slog.Level
	msg   string
	attrs map[string]string
}

// recordHandler keeps each record in memory. All the handlers that one handler
// makes share the list.
type recordHandler struct {
	mu      *sync.Mutex
	records *[]record
	attrs   []slog.Attr
}

func newRecordHandler() *recordHandler {
	return &recordHandler{mu: new(sync.Mutex), records: new([]record)}
}

func (*recordHandler) Enabled(context.Context, slog.Level) bool { return true }

//nolint:gocritic // hugeParam: slog.Handler gives the record by value.
func (h *recordHandler) Handle(_ context.Context, r slog.Record) error {
	rec := record{level: r.Level, msg: r.Message, attrs: make(map[string]string)}
	for _, a := range h.attrs {
		rec.attrs[a.Key] = a.Value.String()
	}
	r.Attrs(func(a slog.Attr) bool {
		rec.attrs[a.Key] = a.Value.String()
		return true
	})
	h.mu.Lock()
	defer h.mu.Unlock()
	*h.records = append(*h.records, rec)
	return nil
}

func (h *recordHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	next := *h
	next.attrs = append(append([]slog.Attr{}, h.attrs...), attrs...)
	return &next
}

func (h *recordHandler) WithGroup(string) slog.Handler { return h }

// find gives the first record with the component and the message.
func (h *recordHandler) find(component, msg string) (record, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, rec := range *h.records {
		if rec.attrs["component"] == component && rec.msg == msg {
			return rec, true
		}
	}
	return record{}, false
}

// The runner and its parts write to the logger that the runner gets. Each record
// has the attribute component.
func TestRunner_logger(t *testing.T) {
	handler := newRecordHandler()
	dest := filepath.Join(t.TempDir(), "out")
	c := config.TestConfig(&config.Config{
		Once: true,
		Templates: &config.TemplateConfigs{{
			Contents:    config.String("hello"),
			Destination: config.String(dest),
			Exec:        &config.ExecConfig{Command: []string{"true"}},
		}},
	})
	r, err := NewRunner(c, false, slog.New(handler))
	require.NoError(t, err)
	go r.Start()
	defer r.Stop()

	select {
	case err := <-r.ErrCh:
		t.Fatal(err)
	case <-r.DoneCh:
	case <-time.After(10 * time.Second):
		t.Fatal("the runner did not stop")
	}

	rec, ok := handler.find("runner", "creating new runner")
	require.True(t, ok, "no record of the runner")
	require.Equal(t, slog.LevelInfo, rec.level)
	require.Equal(t, "true", rec.attrs["once"])

	rec, ok = handler.find("runner", "rendered")
	require.True(t, ok, "no record of the render")
	require.Contains(t, rec.attrs["template"], dest)

	// The child process of the command gets the logger from the runner.
	rec, ok = handler.find("child", "start the process")
	require.True(t, ok, "no record of the child process")
	require.Equal(t, "true", rec.attrs["command"])
}

// A runner with a nil logger writes no record and works.
func TestRunner_nilLogger(t *testing.T) {
	r, err := NewRunner(config.TestConfig(&config.Config{Once: true}), true, nil)
	require.NoError(t, err)
	require.False(t, r.logger.Enabled(t.Context(), slog.LevelError))
}
