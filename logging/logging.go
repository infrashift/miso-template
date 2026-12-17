// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

// Package logging makes the slog logger of the program. The logger writes to the
// standard error output, to a file and to syslog.
package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"time"

	"github.com/infrashift/miso-template/version"
)

const (
	// LevelTrace is the level below slog.LevelDebug. log/slog has no such level.
	LevelTrace slog.Level = slog.LevelDebug - 4

	// DefaultLogFileName is the name of the log file when the configuration gives
	// only a directory.
	DefaultLogFileName = version.Name + ".log"

	// DefaultLogRotateDuration is the maximum time that the program writes to one
	// log file.
	DefaultLogRotateDuration = 24 * time.Hour
)

// The names of the levels in the configuration. The output has the same names,
// but ERROR in place of ERR.
const (
	traceName = "TRACE"
	debugName = "DEBUG"
	infoName  = "INFO"
	warnName  = "WARN"
	errName   = "ERR"
)

// levelNames gives the names of the levels, from the lowest to the highest.
func levelNames() []string {
	return []string{traceName, debugName, infoName, warnName, errName}
}

// ParseLevel gives the level with the name. The name can have uppercase or
// lowercase letters. ERROR is the same as ERR.
func ParseLevel(name string) (slog.Level, error) {
	switch strings.ToUpper(name) {
	case traceName:
		return LevelTrace, nil
	case debugName:
		return slog.LevelDebug, nil
	case infoName:
		return slog.LevelInfo, nil
	case warnName:
		return slog.LevelWarn, nil
	case errName, slog.LevelError.String():
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("invalid log level %q, valid log levels are %v", name, levelNames())
	}
}

// Trace writes a record at LevelTrace. slog.Logger has no Trace method.
func Trace(ctx context.Context, l *slog.Logger, msg string, args ...any) {
	l.Log(ctx, LevelTrace, msg, args...)
}

// Discard gives a logger that writes no record.
func Discard() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

// OrDiscard gives the logger, or Discard if the logger is nil.
func OrDiscard(l *slog.Logger) *slog.Logger {
	if l == nil {
		return Discard()
	}
	return l
}

// Config is the configuration for this log setup.
type Config struct {
	// Level is the log level to use.
	Level string `json:"level"`

	// LogFilePath is the path to the file the logs get written to
	LogFilePath string `json:"log_file"`

	// LogRotateBytes is the maximum number of bytes that should be written to a log
	// file
	LogRotateBytes int `json:"log_rotate_bytes"`

	// LogRotateDuration is the time after which log rotation needs to be performed
	LogRotateDuration time.Duration `json:"log_rotate_duration"`

	// LogRotateMaxFiles is the maximum number of log file archives to keep
	LogRotateMaxFiles int `json:"log_rotate_max_files"`

	// Syslog and SyslogFacility are the syslog configuration options.
	Syslog         bool   `json:"syslog"`
	SyslogFacility string `json:"syslog_facility"`
	// SyslogName is the progname as it will appear in syslog output (if enabled).
	SyslogName string `json:"name"`

	// Writer is the output where logs should go. If syslog is enabled, data will
	// be written to writer in addition to syslog.
	Writer io.Writer `json:"-"`
}

// Setup makes the logger for the outputs in the configuration. The logger writes
// the slog text format. The level of the configuration applies to all the
// outputs. When one output fails, the other outputs continue.
func Setup(config *Config) (*slog.Logger, error) {
	level, err := ParseLevel(config.Level)
	if err != nil {
		return nil, err
	}
	levelVar := new(slog.LevelVar)
	levelVar.Set(level)

	// The records about the outputs go to the new logger after its start.
	var notes [][]any
	var handlers []slog.Handler
	if config.Writer != nil {
		handlers = append(handlers, slog.NewTextHandler(config.Writer, handlerOptions(levelVar, true)))
	}
	if config.LogFilePath != "" {
		file, note, err := newLogFile(config)
		if err != nil {
			return nil, err
		}
		notes = append(notes, note)
		handlers = append(handlers, slog.NewTextHandler(file, handlerOptions(levelVar, true)))
	}
	if config.Syslog {
		sys, err := newSyslog(config.SyslogFacility, config.SyslogName)
		if err != nil {
			return nil, fmt.Errorf("error setting up syslog logger: %w", err)
		}
		notes = append(notes, []any{"syslog_facility", config.SyslogFacility})
		// Syslog adds the time to each message.
		handlers = append(handlers, slog.NewTextHandler(sys, handlerOptions(levelVar, false)))
	}

	logger := slog.New(slog.NewMultiHandler(handlers...))
	setupLog := logger.With("component", "logging")
	for _, note := range notes {
		setupLog.Debug("enabling an output", note...)
	}
	return logger, nil
}

// handlerOptions gives the options of one text handler. All the handlers of a
// logger use the same level. Without withTime, the records have no time.
func handlerOptions(level *slog.LevelVar, withTime bool) *slog.HandlerOptions {
	return &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) > 0 {
				return a
			}
			switch {
			case a.Key == slog.TimeKey && !withTime:
				return slog.Attr{}
			case a.Key == slog.LevelKey:
				return slog.String(slog.LevelKey, levelName(a.Value))
			default:
				return a
			}
		},
	}
}

// levelName gives the name of a level in the output. Without it, log/slog writes
// LevelTrace as "DEBUG-4".
func levelName(v slog.Value) string {
	level, ok := v.Any().(slog.Level)
	if ok && level == LevelTrace {
		return traceName
	}
	return v.String()
}

// newLogFile opens the log file of the configuration. It also gives the
// attributes of a record about the file.
func newLogFile(config *Config) (*LogFile, []any, error) {
	dir, name := filepath.Split(config.LogFilePath)
	if name == "" {
		name = DefaultLogFileName
	}
	duration := config.LogRotateDuration
	if duration == 0 {
		duration = DefaultLogRotateDuration
	}
	note := []any{"log_file", filepath.Join(dir, name), "rotation", duration}

	file := &LogFile{
		fileName: name,
		logPath:  dir,
		duration: duration,
		MaxBytes: config.LogRotateBytes,
		MaxFiles: config.LogRotateMaxFiles,
	}
	if err := file.pruneFiles(); err != nil {
		return nil, nil, fmt.Errorf("error while pruning log files: %w", err)
	}
	if err := file.openNew(); err != nil {
		return nil, nil, fmt.Errorf("error setting up log_file logging: %w", err)
	}
	return file, note, nil
}
