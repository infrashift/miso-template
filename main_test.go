// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"testing"

	dep "github.com/infrashift/miso-template/dependency"
	"github.com/infrashift/miso-template/test"
	"github.com/infrashift/openmiso/sdk/testutil"
)

var (
	testMiso    *testutil.TestServer
	testClients *dep.ClientSet
)

func TestMain(m *testing.M) {
	tb := &test.TestingTB{}
	miso, err := testutil.NewTestServerConfigT(tb,
		func(c *testutil.TestServerConfig) {
			c.LogLevel = "warn"
			c.Stdout = io.Discard
			c.Stderr = io.Discard
		})
	if err != nil {
		log.Fatal(fmt.Errorf("failed to start miso server: %w", err))
	}
	testMiso = miso
	if err = test.WaitForMisoLeader(testMiso.HTTPAddr); err != nil {
		test.StopMiso(testMiso)
		log.Fatal(err)
	}
	log.SetOutput(io.Discard)

	clients := dep.NewClientSet()
	if err := clients.CreateMisoClient(&dep.CreateMisoClientInput{
		Address: testMiso.HTTPAddr,
	}); err != nil {
		test.StopMiso(testMiso)
		log.Fatal(err)
	}
	testClients = clients

	exitCh := make(chan int, 1)
	func() {
		defer func() {
			// Attempt to recover from a panic and stop the server. If we don't stop
			// it, the panic will cause the server to remain running in the
			// background. Here we catch the panic and the re-raise it.
			if r := recover(); r != nil {
				test.StopMiso(testMiso)
				panic(r)
			}
		}()

		exitCh <- m.Run()
	}()

	exit := <-exitCh

	tb.DoCleanup()
	test.StopMiso(testMiso)
	os.Exit(exit)
}
