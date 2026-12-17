// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package logging

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"log/syslog"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// requireLine verifies that a line has the time of now and then the text.
func requireLine(t *testing.T, want, line string) {
	t.Helper()
	stamp, text, ok := strings.Cut(line, " ")
	require.True(t, ok, line)
	value, ok := strings.CutPrefix(stamp, "time=")
	require.True(t, ok, line)
	when, err := time.Parse(time.RFC3339Nano, value)
	require.NoError(t, err)
	require.WithinDuration(t, time.Now(), when, time.Minute)
	require.Equal(t, want, text)
}

func TestParseLevel(t *testing.T) {
	for name, want := range map[string]slog.Level{
		"trace": LevelTrace,
		"TRACE": LevelTrace,
		"debug": slog.LevelDebug,
		"Info":  slog.LevelInfo,
		"warn":  slog.LevelWarn,
		"err":   slog.LevelError,
		"ERR":   slog.LevelError,
		"error": slog.LevelError,
		"ERROR": slog.LevelError,
	} {
		got, err := ParseLevel(name)
		require.NoError(t, err, name)
		require.Equal(t, want, got, name)
	}
	for _, name := range []string{"", "loud", "warning", "fatal"} {
		_, err := ParseLevel(name)
		require.ErrorContains(t, err, "[TRACE DEBUG INFO WARN ERR]", name)
	}
}

// The level of the configuration removes the records below it. The output has
// the name TRACE for LevelTrace.
func TestSetup_level(t *testing.T) {
	cases := []struct {
		level string
		want  []string
	}{
		{"trace", []string{"TRACE", "DEBUG", "INFO", "WARN", "ERROR"}},
		{"debug", []string{"DEBUG", "INFO", "WARN", "ERROR"}},
		{"info", []string{"INFO", "WARN", "ERROR"}},
		{"WARN", []string{"WARN", "ERROR"}},
		{"err", []string{"ERROR"}},
		{"error", []string{"ERROR"}},
	}
	for _, tc := range cases {
		t.Run(tc.level, func(t *testing.T) {
			var out bytes.Buffer
			logger, err := Setup(&Config{Level: tc.level, Writer: &out})
			require.NoError(t, err)
			ctx := t.Context()
			Trace(ctx, logger, "a")
			logger.Debug("a")
			logger.Info("a")
			logger.Warn("a")
			logger.Error("a")

			lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
			require.Len(t, lines, len(tc.want))
			for i, level := range tc.want {
				_, text, ok := strings.Cut(lines[i], " ")
				require.True(t, ok)
				require.Equal(t, "level="+level+" msg=a", text)
			}
		})
	}
}

func TestSetup_badLevel(t *testing.T) {
	_, err := Setup(&Config{Level: "loud"})
	require.ErrorContains(t, err, "[TRACE DEBUG INFO WARN ERR]")
}

// Each line has the time, the level, the message and the attributes.
func TestSetup_format(t *testing.T) {
	var out bytes.Buffer
	logger, err := Setup(&Config{Level: "info", Writer: &out})
	require.NoError(t, err)
	logger.With("component", "test").Info("hello", "path", "a b")
	requireLine(t, `level=INFO msg=hello component=test path="a b"`+"\n", out.String())
}

// The log file must contain the time of each line.
func TestSetup_file(t *testing.T) {
	dir := t.TempDir()
	logger, err := Setup(&Config{Level: "INFO", LogFilePath: filepath.Join(dir, "a.log")})
	require.NoError(t, err)
	logger.Debug("no")
	logger.Info("yes")
	names := listDir(t, dir)
	require.Len(t, names, 1)
	requireLine(t, "level=INFO msg=yes\n", readText(t, filepath.Join(dir, names[0])))
}

// The program can use a log file and syslog at the same time.
func TestSetup_fileAndSyslog(t *testing.T) {
	socket := "/dev/log"
	if conn, err := net.DialUnix("unixgram", nil, &net.UnixAddr{Name: socket, Net: "unixgram"}); err != nil {
		t.Skipf("this computer has no syslog: %v", err)
	} else {
		require.NoError(t, conn.Close())
	}
	logger, err := Setup(&Config{
		Level:          "ERR",
		LogFilePath:    filepath.Join(t.TempDir(), "a.log"),
		Syslog:         true,
		SyslogFacility: "LOCAL0",
		SyslogName:     "miso-template-test",
	})
	require.NoError(t, err)
	logger.Info("no output")
}

func TestSetup_facility(t *testing.T) {
	_, err := Setup(&Config{Level: "INFO", Syslog: true, SyslogFacility: "LOCAL9"})
	require.ErrorContains(t, err, `invalid syslog facility: "LOCAL9"`)
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("broken") }

// When one output does not work, the others continue.
func TestSetup_brokenOutput(t *testing.T) {
	dir := t.TempDir()
	logger, err := Setup(&Config{Level: "INFO", Writer: brokenWriter{}, LogFilePath: filepath.Join(dir, "a.log")})
	require.NoError(t, err)
	logger.Info("text")
	names := listDir(t, dir)
	require.Len(t, names, 1)
	requireLine(t, "level=INFO msg=text\n", readText(t, filepath.Join(dir, names[0])))
}

// A nil logger becomes a logger that writes no record.
func TestOrDiscard(t *testing.T) {
	require.False(t, OrDiscard(nil).Enabled(t.Context(), slog.LevelError))
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	require.Same(t, logger, OrDiscard(logger))
}

func TestSyslog_priority(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log")
	server, err := net.ListenUnixgram("unixgram", &net.UnixAddr{Name: path, Net: "unixgram"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, server.Close()) })
	out, err := syslog.Dial("unixgram", path, syslog.LOG_LOCAL0, "test")
	require.NoError(t, err)
	writer := io.Writer(&syslogWriter{out: out})

	// The number is 8 * 16 (LOCAL0) and the severity.
	for line, want := range map[string][2]string{
		"level=TRACE msg=a\n":       {"<134>", "msg=a\n"},
		"level=DEBUG msg=a\n":       {"<134>", "msg=a\n"},
		"level=INFO msg=\"a b\"\n":  {"<133>", "msg=\"a b\"\n"},
		"level=WARN msg=a\n":        {"<132>", "msg=a\n"},
		"level=ERROR msg=a\n":       {"<131>", "msg=a\n"},
		"msg=a level=WARN\n":        {"<133>", "msg=a level=WARN\n"},
		"level=WARN":                {"<133>", "level=WARN\n"},
		"level=ERROR msg=a b=c d\n": {"<131>", "msg=a b=c d\n"},
	} {
		_, err := writer.Write([]byte(line))
		require.NoError(t, err)
		message := make([]byte, 1024)
		n, err := server.Read(message)
		require.NoError(t, err)
		got := string(message[:n])
		require.True(t, strings.HasPrefix(got, want[0]), got)
		require.True(t, strings.HasSuffix(got, "]: "+want[1]), "%q", got)
	}
}

// The syslog output has the same records as the other outputs, without the time.
func TestSetup_syslogLine(t *testing.T) {
	var out bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&out, handlerOptions(new(slog.LevelVar), false)))
	Trace(t.Context(), logger, "hidden")
	logger.Warn("a", "k", "v")
	require.Equal(t, "level=WARN msg=a k=v\n", out.String())
}
