// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/hashicorp/consul/api"
	"github.com/hashicorp/consul/sdk/testutil"
	vapi "github.com/openbao/openbao/api/v2"

	"github.com/hashicorp/consul-template/test"
)

const (
	openbaoAddr        = "http://127.0.0.1:8200"
	openbaoHTTPSListen = "127.0.0.1:8210"
	openbaoHTTPSAddr   = "https://" + openbaoHTTPSListen
	openbaoToken       = "a_token"
)

var (
	testConsul     *testutil.TestServer
	testOpenBao    *test.OpenBaoServer
	testOpenBaoTLS *test.OpenBaoServer
	testOpenBaoCA  string
	testClients    *ClientSet
	tenancyHelper  *test.TenancyHelper
)

func TestMain(m *testing.M) {
	log.SetOutput(io.Discard)
	runTestOpenBao()
	runTestOpenBaoTLS()
	tb := &test.TestingTB{}
	runTestConsul(tb)
	clients := NewClientSet()

	defer func() {
		// Attempt to recover from a panic and stop the server. If we don't
		// stop it, the panic will cause the server to remain running in
		// the background. Here we catch the panic and the re-raise it.
		// This doesn't do anything if we get panics in individual test cases
		if r := recover(); r != nil {
			stopTestClients()
			panic(r)
		}
	}()

	if err := clients.CreateConsulClient(&CreateConsulClientInput{
		Address: testConsul.HTTPAddr,
	}); err != nil {
		testConsul.Stop()
		Fatalf("failed to create consul client: %v\n", err)
	}

	if t, err := test.NewTenancyHelper(clients.Consul()); err != nil {
		stopTestClients()
		Fatalf("failed to create tenancy helper: %v\n", err)
	} else {
		tenancyHelper = t
	}

	if err := clients.CreateOpenBaoClient(&CreateOpenBaoClientInput{
		Address: openbaoAddr,
		Token:   openbaoToken,
	}); err != nil {
		stopTestClients()
		Fatalf("failed to create openbao client: %v\n", err)
	}
	// The tests of the list query do not wait between two requests.
	clients.SetOpenBaoLease(testLease())
	testClients = clients

	if err := testClients.createConsulPartitions(); err != nil {
		stopTestClients()
		Fatalf("failed to create consul partitions: %v\n", err)
	}

	if err := testClients.createConsulNs(); err != nil {
		stopTestClients()
		Fatalf("failed to create consul namespaces: %v\n", err)
	}

	setupOpenBaoPKI(clients)

	if err := testClients.createConsulTestResources(); err != nil {
		stopTestClients()
		Fatalf("failed to create consul test resources: %v\n", err)
	}

	exit := m.Run()

	tb.DoCleanup()
	stopTestClients()
	os.Exit(exit)
}

func stopTestClients() {
	testConsul.Stop()
	if err := errors.Join(testOpenBao.Stop(), testOpenBaoTLS.Stop()); err != nil {
		fmt.Fprintf(os.Stderr, "failed to stop openbao: %v\n", err)
	}
}

func (c *ClientSet) createConsulTestResources() error {
	catalog := testClients.Consul().Catalog()
	for _, tenancy := range tenancyHelper.TestTenancies() {
		partition := ""
		namespace := ""
		if tenancyHelper.IsConsulEnterprise() {
			partition = tenancy.Partition
			namespace = tenancy.Namespace
		}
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
		// this is based on what `consul connect proxy` command does at
		// consul/command/connect/proxy/register.go (register method)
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

		if err := testClients.createConsulPeerings(tenancy); err != nil {
			return err
		}
		time.Sleep(200 * time.Millisecond)
	}

	return nil
}

func (c *ClientSet) createConsulSamenessGroups(name, partition, failoverPartition string) error {
	members := append([]api.SamenessGroupMember{}, api.SamenessGroupMember{
		Partition: partition,
	}, api.SamenessGroupMember{
		Partition: failoverPartition,
	})
	sg := &api.SamenessGroupConfigEntry{
		Kind:               api.SamenessGroup,
		Name:               name,
		Partition:          partition,
		DefaultForFailover: true,
		Members:            members,
	}
	_, _, err := c.consul.client.ConfigEntries().Set(sg, &api.WriteOptions{})
	if err != nil {
		return err
	}

	return nil
}

func (c *ClientSet) createConsulPeerings(tenancy *test.Tenancy) error {
	generateReq := api.PeeringGenerateTokenRequest{PeerName: "foo", Partition: tenancy.Partition}
	_, _, err := c.consul.client.Peerings().GenerateToken(context.Background(), generateReq, &api.WriteOptions{})
	if err != nil {
		return err
	}

	generateReq = api.PeeringGenerateTokenRequest{PeerName: "bar", Partition: tenancy.Partition}
	_, _, err = c.consul.client.Peerings().GenerateToken(context.Background(), generateReq, &api.WriteOptions{})
	if err != nil {
		return err
	}

	return nil
}

func runTestConsul(tb testutil.TestingTB) {
	cfg := func(c *testutil.TestServerConfig) {
		c.LogLevel = "warn"
		c.Stdout = io.Discard
		c.Stderr = io.Discard
	}
	// Retry up to 3 times; the SDK's waitForAPI has only a 2-second window
	// which can be exceeded on slow CI runners.
	var (
		consul *testutil.TestServer
		err    error
	)
	for attempt := 1; attempt <= 3; attempt++ {
		consul, err = testutil.NewTestServerConfigT(tb, cfg)
		if err == nil {
			break
		}
		fmt.Printf("consul start attempt %d/3 failed: %v — retrying\n", attempt, err)
		time.Sleep(time.Duration(attempt) * time.Second)
	}
	if err != nil {
		Fatalf("failed to start consul server: %v", err)
	}
	testConsul = consul
}

// openbaoServer is a secrets engine of the test server.
type openbaoServer struct {
	secretsPath string
}

func runTestOpenBao() {
	server, err := test.StartOpenBao(openbaoAddr, openbaoToken, &http.Client{Timeout: time.Second})
	if err != nil {
		Fatalf("%v", err)
	}
	testOpenBao = server
}

func runTestOpenBaoTLS() {
	dir, err := os.MkdirTemp("", "")
	if err != nil {
		Fatalf("error creating temp dir: %v", err)
	}

	// The server makes its own certificate. The health check does not verify it.
	client := &http.Client{
		Timeout: time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // G402: a test server on this computer.
		},
	}
	server, err := test.StartOpenBao(openbaoHTTPSAddr, openbaoToken, client,
		"-dev-listen-address", openbaoHTTPSListen, "-dev-tls", "-dev-tls-cert-dir", dir)
	if err != nil {
		Fatalf("%v", err)
	}
	testOpenBaoTLS = server
	// OpenBao keeps this file name.
	testOpenBaoCA = filepath.Join(dir, "vault-ca.pem")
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

func (v *openbaoServer) CreateSecret(path string, data map[string]interface{},
) error {
	q, err := NewOpenBaoWriteQuery(v.secretsPath+"/"+path, data)
	if err != nil {
		return err
	}
	_, err = q.writeSecret(testClients, &QueryOptions{})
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

func Fatalf(format string, args ...interface{}) {
	fmt.Printf(format, args...)
	os.Exit(1)
}

func (c *ClientSet) createConsulPartitions() error {
	for p := range tenancyHelper.GetUniquePartitions() {
		if p.Name != "" && p.Name != "default" {
			err := c.createConsulPartition(p.Name)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (c *ClientSet) createConsulPartition(name string) error {
	partition := &api.Partition{Name: name}
	_, _, err := c.Consul().Partitions().Create(context.Background(), partition, nil)
	if err != nil {
		return err
	}
	return nil
}

func (c *ClientSet) createConsulNs() error {
	for _, tenancy := range tenancyHelper.TestTenancies() {
		if tenancy.Namespace != "" && tenancy.Namespace != "default" {
			ns := &api.Namespace{Name: tenancy.Namespace, Partition: tenancy.Partition}
			_, _, err := c.Consul().Namespaces().Create(ns, nil)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
