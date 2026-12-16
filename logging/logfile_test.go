// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package logging

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/infrashift/miso-template/config"
	"github.com/stretchr/testify/require"
)

func TestLogFile_Rotation_MaxDuration(t *testing.T) {
	if testing.Short() {
		t.Skip("too slow for testing.Short")
	}

	tempDir := t.TempDir()
	logFile := LogFile{
		fileName: "something.log",
		logPath:  tempDir,
		duration: 50 * time.Millisecond,
	}

	writeLog(t, &logFile, "Hello World")
	time.Sleep(3 * logFile.duration)
	writeLog(t, &logFile, "Second File")
	require.Len(t, listDir(t, tempDir), 2)
}

func TestLogFile_openNew(t *testing.T) {
	tempDir := t.TempDir()
	logFile := LogFile{
		fileName: "something.log",
		logPath:  tempDir,
		duration: config.DefaultLogRotateDuration,
	}
	require.NoError(t, logFile.openNew())

	msg := "[INFO] Something"
	writeLog(t, &logFile, msg)

	require.Equal(t, msg, readText(t, logFile.FileInfo.Name()))
}

func TestLogFile_Rotation_MaxBytes(t *testing.T) {
	tempDir := t.TempDir()
	logFile := LogFile{
		fileName: "somefile.log",
		logPath:  tempDir,
		MaxBytes: 10,
		duration: config.DefaultLogRotateDuration,
	}
	writeLog(t, &logFile, "Hello World")
	writeLog(t, &logFile, "Second File")
	require.Len(t, listDir(t, tempDir), 2)
}

func TestLogFile_PruneFiles(t *testing.T) {
	tempDir := t.TempDir()
	logFile := LogFile{
		fileName: "something.log",
		logPath:  tempDir,
		MaxBytes: 10,
		duration: config.DefaultLogRotateDuration,
		MaxFiles: 1,
	}
	writeLog(t, &logFile, "[INFO] Hello World")
	writeLog(t, &logFile, "[INFO] Second File")
	writeLog(t, &logFile, "[INFO] Third File")

	logFiles := listDir(t, tempDir)
	sort.Strings(logFiles)
	require.Len(t, logFiles, 2)

	require.Contains(t, readText(t, filepath.Join(tempDir, logFiles[0])), "Second File")

	require.Contains(t, readText(t, filepath.Join(tempDir, logFiles[1])), "Third File")
}

func TestLogFile_PruneFiles_Disabled(t *testing.T) {
	tempDir := t.TempDir()
	logFile := LogFile{
		fileName: "somename.log",
		logPath:  tempDir,
		MaxBytes: 10,
		duration: config.DefaultLogRotateDuration,
		MaxFiles: 0,
	}
	writeLog(t, &logFile, "[INFO] Hello World")
	writeLog(t, &logFile, "[INFO] Second File")
	writeLog(t, &logFile, "[INFO] Third File")
	require.Len(t, listDir(t, tempDir), 3)
}

func TestLogFile_FileRotation_Disabled(t *testing.T) {
	tempDir := t.TempDir()
	logFile := LogFile{
		fileName: "something.log",
		logPath:  tempDir,
		MaxBytes: 10,
		MaxFiles: -1,
	}
	writeLog(t, &logFile, "[INFO] Hello World")
	writeLog(t, &logFile, "[INFO] Second File")
	writeLog(t, &logFile, "[INFO] Third File")
	require.Len(t, listDir(t, tempDir), 1)
}

// After an error, the program must write to the file again when it can.
func TestLogFile_errorThenWrite(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs")
	require.NoError(t, os.Mkdir(dir, 0o700))
	file := LogFile{fileName: "a.log", logPath: dir, duration: config.DefaultLogRotateDuration, MaxBytes: 1}
	writeLog(t, &file, "one")

	require.NoError(t, os.RemoveAll(dir))
	_, err := file.Write([]byte("two"))
	require.Error(t, err)

	require.NoError(t, os.Mkdir(dir, 0o700))
	writeLog(t, &file, "three")
	require.Equal(t, "three", readText(t, file.FileInfo.Name()))
}

func writeLog(t *testing.T, file *LogFile, text string) {
	t.Helper()
	n, err := file.Write([]byte(text))
	require.NoError(t, err)
	require.Equal(t, len(text), n)
}

func readText(t *testing.T, path string) string {
	t.Helper()
	text, err := os.ReadFile(path) //nolint:gosec // G304: the test gives the path.
	require.NoError(t, err)
	return string(text)
}

func listDir(t *testing.T, name string) []string {
	t.Helper()
	entries, err := os.ReadDir(name)
	require.NoError(t, err)
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}
