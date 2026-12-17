// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/infrashift/openmiso/api"
	"github.com/infrashift/openmiso/sdk/testutil"
	vapi "github.com/openbao/openbao/api/v2"

	"github.com/infrashift/miso-template/logging"
	"github.com/infrashift/miso-template/test"
)

const (
	openbaoAddr        = "http://127.0.0.1:8200"
	openbaoHTTPSListen = "127.0.0.1:8210"
	openbaoHTTPSAddr   = "https://" + openbaoHTTPSListen
	openbaoToken       = "a_token"
)

var (
	testMiso       *testutil.TestServer
	testOpenBao    *test.OpenBaoServer
	testOpenBaoTLS *test.OpenBaoServer
	testOpenBaoCA  string
	testClients    *ClientSet
	tenancyHelper  test.TenancyHelper
)

// testLog gives a dependency log that writes no record.
func testLog() depLog {
	return depLog{Logger: logging.Discard(), ctx: context.Background()}
}

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

// run starts the servers and runs the tests. It stops the servers before it
// returns.
func run(m *testing.M) int {
	tb := &test.TestingTB{}
	defer tb.DoCleanup()
	defer stopServers()
	if err := startServers(tb); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return m.Run()
}

func startServers(tb testutil.TestingTB) error {
	if err := startOpenBao(); err != nil {
		return err
	}
	if err := startOpenBaoTLS(); err != nil {
		return err
	}
	if err := startMiso(tb); err != nil {
		return err
	}

	testClients = NewClientSet(nil)
	if err := testClients.CreateMisoClient(&CreateMisoClientInput{Address: testMiso.HTTPAddr}); err != nil {
		return err
	}
	if err := testClients.CreateOpenBaoClient(&CreateOpenBaoClientInput{
		Address: openbaoAddr,
		Token:   openbaoToken,
	}); err != nil {
		return err
	}
	// The tests of the list query do not wait between two requests.
	testClients.SetOpenBaoLease(testLease())

	if err := testClients.createMisoPartitions(); err != nil {
		return err
	}
	if err := testClients.createMisoNs(); err != nil {
		return err
	}
	if err := setUpPKI(testClients.OpenBao()); err != nil {
		return err
	}
	return testClients.createMisoTestResources()
}

func stopServers() {
	if testMiso != nil {
		test.StopMiso(testMiso)
	}
	for _, server := range []*test.OpenBaoServer{testOpenBao, testOpenBaoTLS} {
		if server == nil {
			continue
		}
		if err := server.Stop(); err != nil {
			fmt.Fprintln(os.Stderr, "stop openbao:", err)
		}
	}
}

func (c *ClientSet) createMisoTestResources() error {
	catalog := testClients.Miso().Catalog()
	for _, tenancy := range tenancyHelper.TestTenancies() {
		partition, namespace := tenancy.Partition, tenancy.Namespace
		node := "node" + tenancy.Partition
		// service with meta data
		serviceMetaService := &api.AgentService{
			ID:      fmt.Sprintf("service-meta-%s-%s", tenancy.Partition, tenancy.Namespace),
			Service: fmt.Sprintf("service-meta-%s-%s", tenancy.Partition, tenancy.Namespace),
			Tags:    []string{"tag1"},
			Meta: map[string]string{
				"meta1": "value1",
			},
			Partition: partition,
			Namespace: namespace,
		}
		if _, err := catalog.Register(&api.CatalogRegistration{
			Service:   serviceMetaService,
			Partition: partition,
			Node:      node,
			Address:   "127.0.0.1",
		}, nil); err != nil {
			return err
		}
		// service with serviceTaggedAddresses
		serviceTaggedAddressesService := &api.AgentService{
			ID:      fmt.Sprintf("service-taggedAddresses-%s-%s", tenancy.Partition, tenancy.Namespace),
			Service: fmt.Sprintf("service-taggedAddresses-%s-%s", tenancy.Partition, tenancy.Namespace),
			TaggedAddresses: map[string]api.ServiceAddress{
				"lan": {
					Address: "192.0.2.1",
					Port:    80,
				},
				"wan": {
					Address: "192.0.2.2",
					Port:    443,
				},
			},
			Partition: partition,
			Namespace: namespace,
		}
		if _, err := catalog.Register(&api.CatalogRegistration{
			Service:   serviceTaggedAddressesService,
			Partition: partition,
			Node:      node,
			Address:   "127.0.0.1",
		}, nil); err != nil {
			return err
		}

		// connect enabled service
		testService := &api.AgentService{
			ID:        fmt.Sprintf("conn-enabled-service-%s-%s", tenancy.Partition, tenancy.Namespace),
			Service:   fmt.Sprintf("conn-enabled-service-%s-%s", tenancy.Partition, tenancy.Namespace),
			Port:      12345,
			Connect:   &api.AgentServiceConnect{},
			Partition: partition,
			Namespace: namespace,
		}
		// The command "miso connect proxy" registers the same service.
		testConnect := &api.AgentService{
			Kind:    api.ServiceKindConnectProxy,
			ID:      fmt.Sprintf("conn-enabled-service-proxy-%s-%s", tenancy.Partition, tenancy.Namespace),
			Service: fmt.Sprintf("conn-enabled-service-proxy-%s-%s", tenancy.Partition, tenancy.Namespace),
			Port:    21999,
			Proxy: &api.AgentServiceConnectProxyConfig{
				DestinationServiceName: fmt.Sprintf("conn-enabled-service-%s-%s", tenancy.Partition, tenancy.Namespace),
			},
			Partition: partition,
			Namespace: namespace,
		}

		if _, err := catalog.Register(&api.CatalogRegistration{
			Service:   testService,
			Partition: partition,
			Node:      node,
			Address:   "127.0.0.1",
		}, nil); err != nil {
			return err
		}

		if _, err := catalog.Register(&api.CatalogRegistration{
			Service:   testConnect,
			Partition: partition,
			Node:      node,
			Address:   "127.0.0.1",
		}, nil); err != nil {
			return err
		}

		if err := testClients.createMisoPeerings(tenancy); err != nil {
			return err
		}
		time.Sleep(200 * time.Millisecond)
	}

	return nil
}

func (c *ClientSet) createMisoPeerings(tenancy *test.Tenancy) error {
	generateReq := api.PeeringGenerateTokenRequest{PeerName: "foo", Partition: tenancy.Partition}
	_, _, err := c.miso.client.Peerings().GenerateToken(context.Background(), generateReq, &api.WriteOptions{})
	if err != nil {
		return err
	}

	generateReq = api.PeeringGenerateTokenRequest{PeerName: "bar", Partition: tenancy.Partition}
	_, _, err = c.miso.client.Peerings().GenerateToken(context.Background(), generateReq, &api.WriteOptions{})
	if err != nil {
		return err
	}

	return nil
}

func startMiso(tb testutil.TestingTB) error {
	quiet := func(c *testutil.TestServerConfig) {
		c.LogLevel = "warn"
		c.Stdout = io.Discard
		c.Stderr = io.Discard
	}
	// The test server waits only 2 seconds for its API. A slow computer can need
	// more than one start.
	var problems error
	for attempt := 1; attempt <= 3 && testMiso == nil; attempt++ {
		server, err := testutil.NewTestServerConfigT(tb, quiet)
		if err != nil {
			problems = errors.Join(problems, err)
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}
		testMiso = server
	}
	if testMiso == nil {
		return fmt.Errorf("miso did not start: %w", problems)
	}
	return test.WaitForMisoLeader(testMiso.HTTPAddr)
}

// openbaoServer is a secrets engine of the test server.
type openbaoServer struct {
	secretsPath string
}

func startOpenBao() (err error) {
	testOpenBao, err = test.StartOpenBao(openbaoAddr, openbaoToken, &http.Client{Timeout: time.Second})
	return err
}

func startOpenBaoTLS() error {
	dir, err := os.MkdirTemp("", "")
	if err != nil {
		return err
	}
	// OpenBao keeps this file name.
	testOpenBaoCA = filepath.Join(dir, "vault-ca.pem")

	// The server makes its own certificate. The health check does not verify it.
	client := &http.Client{
		Timeout: time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // G402: a test server on this computer.
		},
	}
	testOpenBaoTLS, err = test.StartOpenBao(openbaoHTTPSAddr, openbaoToken, client,
		"-dev-listen-address", openbaoHTTPSListen, "-dev-tls", "-dev-tls-cert-dir", dir)
	return err
}

func testOpenBaoServer(t *testing.T, secretsPath, version string,
) (*ClientSet, *openbaoServer) {
	vc := testClients.OpenBao()
	if err := vc.Sys().Mount(secretsPath, &vapi.MountInput{
		Type:        "kv",
		Description: "test mount",
		Options:     map[string]string{"version": version},
	}); err != nil {
		t.Fatalf("Error creating secrets engine: %s", err)
	}
	return testClients, &openbaoServer{secretsPath: secretsPath}
}

func (v *openbaoServer) CreateSecret(path string, data map[string]any,
) error {
	q, err := NewOpenBaoWriteQuery(v.secretsPath+"/"+path, data)
	if err != nil {
		return err
	}
	_, err = q.writeSecret(testClients, &QueryOptions{}, testLog())
	if err != nil {
		fmt.Println(err)
	}
	return err
}

// deleteSecret lets us delete keys as needed for tests
func (v *openbaoServer) deleteSecret(path string) error {
	_, err := testClients.OpenBao().Logical().Delete(v.secretsPath + "/" + path)
	if err != nil {
		fmt.Println(err)
	}
	return err
}

func TestCanShare(t *testing.T) {
	deps := []Dependency{
		&CatalogNodeQuery{},
		&FileQuery{},
		&OpenBaoListQuery{},
		&OpenBaoReadQuery{},
		&OpenBaoTokenQuery{},
		&OpenBaoWriteQuery{},
	}

	for _, d := range deps {
		if d.CanShare() {
			t.Errorf("should not share %s", d)
		}
	}
}

func TestDeepCopyAndSortTags(t *testing.T) {
	tags := []string{"hello", "world", "these", "are", "tags", "foo:bar", "baz=qux"}
	expected := []string{"are", "baz=qux", "foo:bar", "hello", "tags", "these", "world"}

	result := deepCopyAndSortTags(tags)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %#v to be %#v", result, expected)
	}
}

func (c *ClientSet) createMisoPartitions() error {
	for p := range tenancyHelper.GetUniquePartitions() {
		if p.Name != "" && p.Name != "default" {
			err := c.createMisoPartition(p.Name)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (c *ClientSet) createMisoPartition(name string) error {
	partition := &api.Partition{Name: name}
	_, _, err := c.Miso().Partitions().Create(context.Background(), partition, nil)
	if err != nil {
		return err
	}
	return nil
}

func (c *ClientSet) createMisoNs() error {
	for _, tenancy := range tenancyHelper.TestTenancies() {
		if tenancy.Namespace != "" && tenancy.Namespace != "default" {
			ns := &api.Namespace{Name: tenancy.Namespace, Partition: tenancy.Partition}
			_, _, err := c.Miso().Namespaces().Create(ns, nil)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
