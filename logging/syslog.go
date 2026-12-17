// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package logging

import (
	"bytes"
	"fmt"
	"log/slog"
	"log/syslog"
	"strings"
)

// syslogWriter sends each line to syslog with the priority of its log level.
type syslogWriter struct {
	out *syslog.Writer
}

// newSyslog connects to the syslog server of the computer.
func newSyslog(facility, name string) (*syslogWriter, error) {
	priority, err := parseFacility(facility)
	if err != nil {
		return nil, err
	}
	out, err := syslog.New(priority|syslog.LOG_NOTICE, name)
	if err != nil {
		return nil, err
	}
	return &syslogWriter{out: out}, nil
}

// parseFacility gives the syslog facility with the name.
func parseFacility(name string) (syslog.Priority, error) {
	facilities := map[string]syslog.Priority{
		"KERN":     syslog.LOG_KERN,
		"USER":     syslog.LOG_USER,
		"MAIL":     syslog.LOG_MAIL,
		"DAEMON":   syslog.LOG_DAEMON,
		"AUTH":     syslog.LOG_AUTH,
		"SYSLOG":   syslog.LOG_SYSLOG,
		"LPR":      syslog.LOG_LPR,
		"NEWS":     syslog.LOG_NEWS,
		"UUCP":     syslog.LOG_UUCP,
		"CRON":     syslog.LOG_CRON,
		"AUTHPRIV": syslog.LOG_AUTHPRIV,
		"FTP":      syslog.LOG_FTP,
		"LOCAL0":   syslog.LOG_LOCAL0,
		"LOCAL1":   syslog.LOG_LOCAL1,
		"LOCAL2":   syslog.LOG_LOCAL2,
		"LOCAL3":   syslog.LOG_LOCAL3,
		"LOCAL4":   syslog.LOG_LOCAL4,
		"LOCAL5":   syslog.LOG_LOCAL5,
		"LOCAL6":   syslog.LOG_LOCAL6,
		"LOCAL7":   syslog.LOG_LOCAL7,
	}
	priority, ok := facilities[strings.ToUpper(name)]
	if !ok {
		return 0, fmt.Errorf("invalid syslog facility: %q", name)
	}
	return priority, nil
}

// Write sends one line of the text handler. The line has no time, because syslog
// adds the time. The function removes the log level from the text, because the
// priority contains it.
func (s *syslogWriter) Write(line []byte) (int, error) {
	level, text := splitLevel(line)
	var err error
	switch level {
	case traceName, debugName:
		err = s.out.Info(text)
	case warnName:
		err = s.out.Warning(text)
	case slog.LevelError.String():
		err = s.out.Err(text)
	default:
		err = s.out.Notice(text)
	}
	return len(line), err
}

// splitLevel divides a line such as "level=WARN msg=text" into "WARN" and
// "msg=text". A line without a level at its start gives an empty level.
func splitLevel(line []byte) (level, text string) {
	rest, ok := bytes.CutPrefix(line, []byte("level="))
	if !ok {
		return "", string(line)
	}
	before, after, ok := bytes.Cut(rest, []byte(" "))
	if !ok {
		return "", string(line)
	}
	return string(before), string(after)
}
