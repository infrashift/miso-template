// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

// Package logging sends the log of the program to the standard error output, to
// a file and to syslog.
package logging

import (
	"errors"
	"fmt"
	"io"
	"log"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/hashicorp/logutils"

	cnf "github.com/infrashift/miso-template/config"
)

// timeFmt is the format of the time at the start of each line.
const timeFmt = "2006-01-02T15:04:05.000Z0700"

// levels gives the log levels, from the lowest to the highest.
func levels() []logutils.LogLevel {
	return []logutils.LogLevel{"TRACE", "DEBUG", "INFO", "WARN", "ERR"}
}

// timeWriter writes the time before each line.
type timeWriter struct {
	out io.Writer
}

func (w timeWriter) Write(line []byte) (int, error) {
	if len(line) == 0 {
		return 0, nil
	}
	if _, err := fmt.Fprintf(w.out, "%s %s", time.Now().Format(timeFmt), line); err != nil {
		return 0, err
	}
	return len(line), nil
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

// Setup sends the output of the package log to the outputs in the
// configuration.
func Setup(config *Config) error {
	output, err := newWriter(config)
	if err != nil {
		return err
	}
	log.SetFlags(0)
	log.SetOutput(output)
	return nil
}

// newWriter gives a writer for all the outputs. One filter for the log level is
// before all of them.
func newWriter(config *Config) (io.Writer, error) {
	level := logutils.LogLevel(strings.ToUpper(config.Level))
	if !slices.Contains(levels(), level) {
		return nil, fmt.Errorf("invalid log level %q, valid log levels are %v", level, levels())
	}

	outputs := fanOut{}
	if config.Writer != nil {
		outputs = append(outputs, timeWriter{config.Writer})
	}
	if config.LogFilePath != "" {
		file, err := newLogFile(config)
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, timeWriter{file})
	}
	if config.Syslog {
		log.Printf("[DEBUG] (logging) enabling syslog on %s", config.SyslogFacility)
		sys, err := newSyslog(config.SyslogFacility, config.SyslogName)
		if err != nil {
			return nil, fmt.Errorf("error setting up syslog logger: %w", err)
		}
		outputs = append(outputs, sys)
	}
	return &logutils.LevelFilter{Levels: levels(), MinLevel: level, Writer: outputs}, nil
}

// fanOut writes each line to all the outputs. A problem with one output does not
// stop the other outputs.
type fanOut []io.Writer

func (f fanOut) Write(line []byte) (int, error) {
	problems := make([]error, 0, len(f))
	for _, w := range f {
		_, err := w.Write(line)
		problems = append(problems, err)
	}
	return len(line), errors.Join(problems...)
}

// newLogFile opens the log file of the configuration.
func newLogFile(config *Config) (*LogFile, error) {
	dir, name := filepath.Split(config.LogFilePath)
	if name == "" {
		name = cnf.DefaultLogFileName
	}
	duration := config.LogRotateDuration
	if duration == 0 {
		duration = cnf.DefaultLogRotateDuration
	}
	log.Printf("[DEBUG] (logging) enabling log_file logging to %s with rotation every %s",
		filepath.Join(dir, name), duration)

	file := &LogFile{
		fileName: name,
		logPath:  dir,
		duration: duration,
		MaxBytes: config.LogRotateBytes,
		MaxFiles: config.LogRotateMaxFiles,
	}
	if err := file.pruneFiles(); err != nil {
		return nil, fmt.Errorf("error while pruning log files: %w", err)
	}
	if err := file.openNew(); err != nil {
		return nil, fmt.Errorf("error setting up log_file logging: %w", err)
	}
	return file, nil
}
