// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package template

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const (
	// pluginTimeout is the maximum time of a plugin.
	pluginTimeout = 30 * time.Second

	// pluginOutputDelay is the maximum time after the end of a plugin. A child of
	// the plugin can keep the output open.
	pluginOutputDelay = 5 * time.Second
)

// plugin is the template function plugin. The plugin runs only when the queries
// before it have data. Without the data, its arguments are not correct. Then the
// function gives an empty text, and the program renders the template again later.
// A plugin can read and write each file, so a template with a sandbox cannot
// start one.
func (i *funcMapInput) plugin(name string, args ...string) (string, error) {
	if i.sandboxPath != "" {
		return "", errors.New("plugin: a template with a sandbox_path cannot start a plugin")
	}
	if name == "" || i.parseOnly || i.missing.Len() > 0 {
		return "", nil
	}
	return runPlugin(pluginTimeout, pluginOutputDelay, name, args)
}

// runPlugin starts a program and gives its output. It removes the spaces around
// each argument, because a line end at the end of a secret confuses some
// plugins. It also removes the empty arguments.
func runPlugin(timeout, outputDelay time.Duration, name string, args []string) (string, error) {
	trimmed := make([]string, 0, len(args))
	for _, arg := range args {
		if text := strings.TrimSpace(arg); text != "" {
			trimmed = append(trimmed, text)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, name, trimmed...) //nolint:gosec // G204: the template gives the program.
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.WaitDelay = outputDelay

	err := cmd.Run()
	switch {
	case err == nil, errors.Is(err, exec.ErrWaitDelay):
		return strings.TrimSpace(stdout.String()), nil
	case ctx.Err() != nil:
		return "", fmt.Errorf("exec %q: did not finish in %s", name, timeout)
	}
	return "", fmt.Errorf("exec %q: %w\n\nstdout:\n\n%s\n\nstderr:\n\n%s", name, err, stdout.Bytes(), stderr.Bytes())
}
