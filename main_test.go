// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"testing"

	"github.com/infrashift/miso-template/test"
	"github.com/infrashift/openmiso/sdk/testutil"
)

// testMiso is the server for all the tests of the package.
var testMiso *testutil.TestServer

// TestMain runs the tests with an OpenMiso server.
func TestMain(m *testing.M) {
	code, err := runTests(m)
	if err != nil {
		log.Fatal(err)
	}
	os.Exit(code)
}

// runTests starts the server, runs the tests and stops the server.
func runTests(m *testing.M) (code int, err error) {
	// The programs under test must not read the token file of the user.
	home, err := os.MkdirTemp("", "")
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(home)) }()
	err = os.Setenv("HOME", home)
	if err != nil {
		return 0, err
	}

	tb := &test.TestingTB{}
	defer tb.DoCleanup()
	testMiso, err = testutil.NewTestServerConfigT(tb, func(c *testutil.TestServerConfig) {
		c.LogLevel = "warn"
		c.Stdout = io.Discard
		c.Stderr = io.Discard
	})
	if err != nil {
		return 0, fmt.Errorf("failed to start miso server: %w", err)
	}
	defer test.StopMiso(testMiso)
	err = test.WaitForMisoLeader(testMiso.HTTPAddr)
	if err != nil {
		return 0, err
	}
	log.SetOutput(io.Discard)
	return m.Run(), nil
}
