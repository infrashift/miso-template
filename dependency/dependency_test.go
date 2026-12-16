// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/hashicorp/consul/api"
	"github.com/hashicorp/consul/sdk/testutil"
	vapi "github.com/hashicorp/vault/api"

	"github.com/hashicorp/consul-template/test"
)

const (
	vaultAddr        = "http://127.0.0.1:8200"
	vaultHttpsListen = "127.0.0.1:8210"
	vaultHttpsAddr   = "https://" + vaultHttpsListen
	vaultToken       = "a_token"
)

var (
	testConsul    *testutil.TestServer
	testVault     *vaultServer
	testVaultTLS  *vaultServer
	testClients   *ClientSet
	tenancyHelper *test.TenancyHelper
)

func TestMain(m *testing.M) {
	log.SetOutput(io.Discard)
	runTestVault()
	runTestVaultTLS()
	tb := &test.TestingTB{}
	runTestConsul(tb)
	clients := NewClientSet()

	defer func() {
		// Attempt to recover from a panic and stop the server. If we don't
		// stop it, the panic will cause the server to remain running in
		// the background. Here we catch the panic and the re-raise it.
		// This doesn't do anything if we get panics in individual test cases
		if r := recover(); r != nil {
			testConsul.Stop()
			testVault.Stop()
			testVaultTLS.Stop()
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

	if err := clients.CreateVaultClient(&CreateVaultClientInput{
		Address: vaultAddr,
		Token:   vaultToken,
	}); err != nil {
		testConsul.Stop()
		testVault.Stop()
		Fatalf("failed to create vault client: %v\n", err)
	}
	testClients = clients

	if err := testClients.createConsulPartitions(); err != nil {
		stopTestClients()
		Fatalf("failed to create consul partitions: %v\n", err)
	}

	if err := testClients.createConsulNs(); err != nil {
		stopTestClients()
		Fatalf("failed to create consul namespaces: %v\n", err)
	}

	setupVaultPKI(clients)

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
	testVault.Stop()
	testVaultTLS.Stop()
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

type vaultServer struct {
	secretsPath string
	caPemPath   string
	cmd         *exec.Cmd
}

// waitForVaultReady polls addr/v1/sys/health (using client) until it responds
// or the 15-second deadline is exceeded, at which point it calls Fatalf.
func waitForVaultReady(addr string, client *http.Client) {
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := client.Get(addr + "/v1/sys/health")
		if err == nil {
			resp.Body.Close()
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	Fatalf("vault at %s did not become ready within 15s", addr)
}

func runTestVault() {
	path, err := exec.LookPath("vault")
	if err != nil || path == "" {
		Fatalf("vault not found on $PATH")
	}
	args := []string{
		"server", "-dev", "-dev-root-token-id", vaultToken,
		"-dev-no-store-token",
	}
	cmd := exec.Command("vault", args...)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard

	if err := cmd.Start(); err != nil {
		Fatalf("vault failed to start: %v", err)
	}
	testVault = &vaultServer{cmd: cmd}
	waitForVaultReady(vaultAddr, &http.Client{Timeout: 500 * time.Millisecond})
}

func runTestVaultTLS() {
	path, err := exec.LookPath("vault")
	if err != nil || path == "" {
		Fatalf("vault not found on $PATH")
	}

	tmpDir, err := os.MkdirTemp("", "")
	if err != nil {
		Fatalf("error creating temp dir: %v", err)
	}

	args := []string{
		"server", "-dev", "-dev-root-token-id", vaultToken,
		"-dev-listen-address", vaultHttpsListen,
		"-dev-no-store-token", "-dev-tls", "-dev-tls-cert-dir", tmpDir,
	}
	cmd := exec.Command("vault", args...)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard

	fmt.Println("tpmdir", tmpDir)
	if err := cmd.Start(); err != nil {
		Fatalf("vault failed to start: %v", err)
	}
	testVaultTLS = &vaultServer{
		cmd:       cmd,
		caPemPath: filepath.Join(tmpDir, "vault-ca.pem"),
	}
	// The TLS server uses a self-signed cert; skip verification for the health check.
	tlsClient := &http.Client{
		Timeout: 500 * time.Millisecond,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec
		},
	}
	waitForVaultReady(vaultHttpsAddr, tlsClient)
}

func (v vaultServer) Stop() error {
	if v.cmd != nil && v.cmd.Process != nil {
		return v.cmd.Process.Signal(os.Interrupt)
	}
	return nil
}

func testVaultServer(t *testing.T, secrets_path, version string,
) (*ClientSet, *vaultServer) {
	vc := testClients.Vault()
	if err := vc.Sys().Mount(secrets_path, &vapi.MountInput{
		Type:        "kv",
		Description: "test mount",
		Options:     map[string]string{"version": version},
	}); err != nil {
		t.Fatalf("Error creating secrets engine: %s", err)
	}
	return testClients, &vaultServer{secretsPath: secrets_path}
}

func (v *vaultServer) CreateSecret(path string, data map[string]interface{},
) error {
	q, err := NewVaultWriteQuery(v.secretsPath+"/"+path, data)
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
func (v *vaultServer) deleteSecret(path string) error {
	_, err := testClients.Vault().Logical().Delete(v.secretsPath + "/" + path)
	if err != nil {
		fmt.Println(err)
	}
	return err
}

func TestCanShare(t *testing.T) {
	deps := []Dependency{
		&CatalogNodeQuery{},
		&FileQuery{},
		&VaultListQuery{},
		&VaultReadQuery{},
		&VaultTokenQuery{},
		&VaultWriteQuery{},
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
