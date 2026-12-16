// SPDX-License-Identifier: MPL-2.0

package test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"time"
)

const (
	// startTimeout is the time that a test server has to become ready.
	startTimeout = 15 * time.Second

	// stopTimeout is the time that a test server has to stop after an interrupt.
	stopTimeout = 10 * time.Second

	// pollInterval is the time between two health checks.
	pollInterval = 100 * time.Millisecond
)

// OpenBaoServer is an OpenBao server in dev mode.
type OpenBaoServer struct {
	cmd *exec.Cmd
}

// StartOpenBao starts an OpenBao server in dev mode and waits until the server
// is ready. The client must accept the certificate of the server.
func StartOpenBao(address, token string, client *http.Client, args ...string) (*OpenBaoServer, error) {
	if err := checkUnused(address); err != nil {
		return nil, err
	}
	all := append([]string{"server", "-dev", "-dev-no-store-token", "-dev-root-token-id", token}, args...)
	cmd := exec.CommandContext(context.Background(), "bao", all...) //nolint:gosec // G204: the tests set the arguments.
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start openbao: %w", err)
	}
	server := &OpenBaoServer{cmd: cmd}
	if err := waitForOpenBao(address, client); err != nil {
		return nil, fmt.Errorf("%w (stop: %w)", err, server.Stop())
	}
	return server, nil
}

// checkUnused gives an error when a server uses the address. A server of an
// earlier test has old data. Then the tests fail, but their errors do not show
// the cause.
func checkUnused(address string) error {
	parsed, err := url.Parse(address)
	if err != nil {
		return fmt.Errorf("address %s: %w", address, err)
	}
	dialer := net.Dialer{Timeout: time.Second}
	conn, err := dialer.DialContext(context.Background(), "tcp", parsed.Host)
	if err != nil {
		return nil //nolint:nilerr // No server uses the address.
	}
	return errors.Join(fmt.Errorf("a server from an earlier test uses %s: stop it first", parsed.Host), conn.Close())
}

// waitForOpenBao waits until the health check of the server gives a response.
func waitForOpenBao(address string, client *http.Client) error {
	ctx, cancel := context.WithTimeout(context.Background(), startTimeout)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address+"/v1/sys/health", http.NoBody)
	if err != nil {
		return fmt.Errorf("health check of %s: %w", address, err)
	}
	for ctx.Err() == nil {
		response, err := client.Do(request)
		if err == nil {
			return response.Body.Close()
		}
		time.Sleep(pollInterval)
	}
	return fmt.Errorf("openbao at %s is not ready after %s", address, startTimeout)
}

// Stop interrupts the server and waits until the process stops. The next test
// package uses the same port, so the port must be free. If the process does not
// stop in time, the function kills it.
func (s *OpenBaoServer) Stop() error {
	if s == nil || s.cmd.Process == nil {
		return nil
	}
	if err := s.cmd.Process.Signal(os.Interrupt); err != nil {
		return fmt.Errorf("interrupt openbao: %w", err)
	}
	done := make(chan error, 1)
	go func() { done <- s.cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(stopTimeout):
		return s.cmd.Process.Kill()
	}
}
