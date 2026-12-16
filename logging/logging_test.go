// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package logging

import (
	"bytes"
	"errors"
	"io"
	"log/syslog"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// requireLine makes sure that a line has the time of now and then the text.
func requireLine(t *testing.T, want, line string) {
	t.Helper()
	stamp, text, ok := strings.Cut(line, " ")
	require.True(t, ok, line)
	when, err := time.Parse(timeFmt, stamp)
	require.NoError(t, err)
	require.WithinDuration(t, time.Now(), when, time.Minute)
	require.Equal(t, want, text)
}

func TestWriter(t *testing.T) {
	cases := []struct {
		name, input string
		writes      bool
	}{
		{"null", "", false},
		{"no level", "should write", true},
		{"err", "[ERR] (test) should write", true},
		{"warn", "[WARN] (test) should write", true},
		{"info", "[INFO] (test) should write", true},
		{"debug", "[DEBUG] (test) should not write", false},
		{"trace", "[TRACE] (test) should not write", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			writer, err := newWriter(&Config{Level: "info", Writer: &out})
			require.NoError(t, err)
			n, err := writer.Write([]byte(tc.input))
			require.NoError(t, err)
			require.Equal(t, len(tc.input), n)
			if tc.writes {
				requireLine(t, tc.input, out.String())
			} else {
				require.Empty(t, out.String())
			}
		})
	}
}

func TestWriter_level(t *testing.T) {
	_, err := newWriter(&Config{Level: "loud"})
	require.ErrorContains(t, err, "[TRACE DEBUG INFO WARN ERR]")
}

// The log file must contain the time of each line.
func TestWriter_file(t *testing.T) {
	dir := t.TempDir()
	writer, err := newWriter(&Config{Level: "INFO", LogFilePath: filepath.Join(dir, "a.log")})
	require.NoError(t, err)
	for _, line := range []string{"[DEBUG] no\n", "[INFO] yes\n"} {
		_, err = writer.Write([]byte(line))
		require.NoError(t, err)
	}
	names := listDir(t, dir)
	require.Len(t, names, 1)
	requireLine(t, "[INFO] yes\n", readText(t, filepath.Join(dir, names[0])))
}

// The program can use a log file and syslog at the same time.
func TestWriter_fileAndSyslog(t *testing.T) {
	socket := "/dev/log"
	if conn, err := net.DialUnix("unixgram", nil, &net.UnixAddr{Name: socket, Net: "unixgram"}); err != nil {
		t.Skipf("this computer has no syslog: %v", err)
	} else {
		require.NoError(t, conn.Close())
	}
	writer, err := newWriter(&Config{
		Level:          "ERR",
		LogFilePath:    filepath.Join(t.TempDir(), "a.log"),
		Syslog:         true,
		SyslogFacility: "LOCAL0",
		SyslogName:     "miso-template-test",
	})
	require.NoError(t, err)
	_, err = writer.Write([]byte("[INFO] no output\n"))
	require.NoError(t, err)
}

func TestWriter_facility(t *testing.T) {
	_, err := newWriter(&Config{Level: "INFO", Syslog: true, SyslogFacility: "LOCAL9"})
	require.ErrorContains(t, err, `invalid syslog facility: "LOCAL9"`)
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("broken") }

// When one output does not work, the others continue.
func TestFanOut(t *testing.T) {
	var out bytes.Buffer
	_, err := fanOut{brokenWriter{}, &out}.Write([]byte("text"))
	require.ErrorContains(t, err, "broken")
	require.Equal(t, "text", out.String())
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
		"[TRACE] a\n":    {"<134>", "a\n"},
		"[DEBUG] a\n":    {"<134>", "a\n"},
		"[INFO] a [b]\n": {"<133>", "a [b]\n"},
		"[WARN] a\n":     {"<132>", "a\n"},
		"[ERR] a\n":      {"<131>", "a\n"},
		"a [WARN] b\n":   {"<133>", "a [WARN] b\n"},
		"[WARN]":         {"<132>", "\n"},
		"[WARN":          {"<133>", "[WARN\n"},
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
