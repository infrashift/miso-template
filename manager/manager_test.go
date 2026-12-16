// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package manager

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"testing"
	"time"

	"github.com/infrashift/miso-template/config"
	dep "github.com/infrashift/miso-template/dependency"
	"github.com/infrashift/miso-template/template"
	"github.com/infrashift/miso-template/test"
	"github.com/infrashift/openmiso/sdk/testutil"
)

var (
	testMiso    *testutil.TestServer
	testClients *dep.ClientSet
)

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

	misoConfig := config.DefaultMisoConfig()
	misoConfig.Address = &testMiso.HTTPAddr
	testClients, err = NewClientSet(&config.Config{
		Miso:    misoConfig,
		OpenBao: config.DefaultOpenBaoConfig(),
	})
	if err != nil {
		return 0, fmt.Errorf("failed to start clients: %w", err)
	}
	return m.Run(), nil
}

func testDedupManager(t *testing.T, tmpls []*template.Template) *DedupManager {
	t.Helper()
	brain := template.NewBrain()
	dedupConfig := config.TestConfig(nil).Dedup
	dedup := NewDedupManager(dedupConfig, testClients, brain, tmpls)
	dedup.sessionRetry = 100 * time.Millisecond
	dedup.lockWait = 100 * time.Millisecond
	return dedup
}
