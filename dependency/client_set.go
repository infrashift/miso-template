// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	rootcerts "github.com/hashicorp/go-rootcerts"
	"github.com/infrashift/miso-template/logging"
	misoapi "github.com/infrashift/openmiso/api"
	openbaokubernetesauth "github.com/openbao/openbao/api/auth/kubernetes/v2"
	openbaoapi "github.com/openbao/openbao/api/v2"
)

// ClientSet is a collection of clients that dependencies use to communicate
// with remote services like OpenMiso or OpenBao. It also keeps the logger of the
// dependencies, because each Fetch call gets the client set.
type ClientSet struct {
	lock sync.RWMutex

	openbao      *openbaoClient
	openbaoLease OpenBaoLease
	miso         *misoClient

	// logger is the logger of the program, without a component. logCtx is the
	// context of the TRACE records, because Fetch has no context.
	logger *slog.Logger
	logCtx context.Context
}

// misoClient is a wrapper around a real OpenMiso API client.
type misoClient struct {
	client    *misoapi.Client
	transport *http.Transport
}

// openbaoClient is a wrapper around a real OpenBao API client.
type openbaoClient struct {
	client     *openbaoapi.Client
	httpClient *http.Client
}

// TransportDialer is an interface that allows passing a custom dialer function
// to an HTTP client's transport config
type TransportDialer interface {
	// Dial is intended to match https://pkg.go.dev/net#Dialer.Dial
	Dial(network, address string) (net.Conn, error)

	// DialContext is intended to match https://pkg.go.dev/net#Dialer.DialContext
	DialContext(ctx context.Context, network, address string) (net.Conn, error)
}

// CreateMisoClientInput is the input of the CreateMisoClient function.
type CreateMisoClientInput struct {
	Address      string
	Namespace    string
	Token        string
	TokenFile    string
	AuthEnabled  bool
	AuthUsername string
	AuthPassword string
	SSLEnabled   bool
	SSLVerify    bool
	SSLCert      string
	SSLKey       string
	SSLCACert    string
	SSLCAPath    string
	ServerName   string

	// DisableEnvironment makes the client ignore the MISO_* variables.
	DisableEnvironment bool

	TransportDialKeepAlive       time.Duration
	TransportDialTimeout         time.Duration
	TransportDisableKeepAlives   bool
	TransportIdleConnTimeout     time.Duration
	TransportMaxIdleConns        int
	TransportMaxIdleConnsPerHost int
	TransportMaxConnsPerHost     int
	TransportTLSHandshakeTimeout time.Duration
}

// CreateOpenBaoClientInput is the input of the CreateOpenBaoClient function.
type CreateOpenBaoClientInput struct {
	Address         string
	Namespace       string
	Token           string
	UnwrapToken     bool
	SSLEnabled      bool
	SSLVerify       bool
	SSLCert         string
	SSLKey          string
	SSLCACert       string
	SSLCACertBytes  string
	SSLCAPath       string
	ServerName      string
	ClientUserAgent string

	// TLSConfig allows direct configuration of TLS settings.
	// When present, this takes precedence over SSL* fields.
	TLSConfig *tls.Config

	K8SAuthRoleName            string
	K8SServiceAccountTokenPath string
	K8SServiceAccountToken     string
	K8SServiceMountPath        string

	TransportCustomDialer        TransportDialer
	TransportDialKeepAlive       time.Duration
	TransportDialTimeout         time.Duration
	TransportDisableKeepAlives   bool
	TransportIdleConnTimeout     time.Duration
	TransportMaxIdleConns        int
	TransportMaxIdleConnsPerHost int
	TransportMaxConnsPerHost     int
	TransportTLSHandshakeTimeout time.Duration
}

// NewClientSet creates a new client set that is ready to accept clients. The
// clients and the dependencies write their records to the logger. A nil logger
// writes no record.
func NewClientSet(logger *slog.Logger) *ClientSet {
	return &ClientSet{
		openbaoLease: OpenBaoLease{
			DefaultDuration:  DefaultOpenBaoLeaseDuration,
			RenewalThreshold: DefaultOpenBaoLeaseRenewalThreshold,
		},
		logger: logging.OrDiscard(logger),
		logCtx: context.Background(),
	}
}

// Logger gives the logger of the client set. Other objects that use the client
// set can use it. A client set without a logger gives a logger that writes no
// record.
func (c *ClientSet) Logger() *slog.Logger {
	if c == nil || c.logger == nil {
		return logging.Discard()
	}
	return c.logger
}

// depLog writes the records of one dependency. Each record has the component
// "dependency" and the name of the dependency.
type depLog struct {
	*slog.Logger

	ctx context.Context
}

// logFor gives the log of a dependency. A nil client set gives a log that writes
// no record.
func (c *ClientSet) logFor(d fmt.Stringer) depLog {
	if c == nil {
		return depLog{Logger: logging.Discard()}
	}
	return depLog{
		Logger: c.Logger().With("component", "dependency", "dependency", d.String()),
		ctx:    c.logCtx,
	}
}

// trace writes a record at the level TRACE.
func (l depLog) trace(msg string, args ...any) {
	logging.Trace(l.ctx, l.Logger, msg, args...)
}

// CreateMisoClient creates a new OpenMiso API client from the given input.
func (c *ClientSet) CreateMisoClient(i *CreateMisoClientInput) error {
	misoConfig := misoapi.DefaultConfig()
	if i.DisableEnvironment {
		misoConfig = misoapi.NewConfig()
	}

	if i.Address != "" {
		misoConfig.Address = i.Address
	}

	if i.Namespace != "" {
		misoConfig.Namespace = i.Namespace
	}

	if i.Token != "" {
		misoConfig.Token = i.Token
	}

	if i.TokenFile != "" {
		misoConfig.TokenFile = i.TokenFile
	}

	if i.AuthEnabled {
		misoConfig.HttpAuth = &misoapi.HttpBasicAuth{
			Username: i.AuthUsername,
			Password: i.AuthPassword,
		}
	}

	transport := newMisoTransport(i)
	if i.SSLEnabled {
		misoConfig.Scheme = "https"
		tlsConfig, err := newTLSConfig("miso", &tlsSettings{
			cert: i.SSLCert, key: i.SSLKey, caCert: i.SSLCACert, caPath: i.SSLCAPath,
			serverName: i.ServerName, verify: i.SSLVerify,
		}, c.clientLog())
		if err != nil {
			return err
		}
		transport.TLSClientConfig = tlsConfig
	}
	misoConfig.Transport = transport

	// Create the API client
	client, err := misoapi.NewClient(misoConfig)
	if err != nil {
		return fmt.Errorf("client set: miso: %w", err)
	}

	// Save the data on ourselves
	c.lock.Lock()
	c.miso = &misoClient{
		client:    client,
		transport: transport,
	}
	c.lock.Unlock()

	return nil
}

// newMisoTransport returns a transport that keeps its connections to the
// OpenMiso server open.
func newMisoTransport(i *CreateMisoClientInput) *http.Transport {
	dialer := &net.Dialer{
		Timeout:   i.TransportDialTimeout,
		KeepAlive: i.TransportDialKeepAlive,
	}
	return &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		DialContext:         dialer.DialContext,
		DisableKeepAlives:   i.TransportDisableKeepAlives,
		MaxIdleConns:        i.TransportMaxIdleConns,
		IdleConnTimeout:     i.TransportIdleConnTimeout,
		MaxIdleConnsPerHost: i.TransportMaxIdleConnsPerHost,
		MaxConnsPerHost:     i.TransportMaxConnsPerHost,
		TLSHandshakeTimeout: i.TransportTLSHandshakeTimeout,
	}
}

// defaultOpenBaoAddress is the address when the configuration has none.
const defaultOpenBaoAddress = "https://127.0.0.1:8200"

// CreateOpenBaoClient creates a new OpenBao API client from the given input.
// The client reads no environment variable. The config package reads the
// BAO_* variables. DefaultConfig of the OpenBao client also reads the VAULT_*
// variables, so this function does not use it (ADR-0003).
func (c *ClientSet) CreateOpenBaoClient(i *CreateOpenBaoClientInput) error {
	openbaoConfig := openbaoapi.NewConfig()
	openbaoConfig.Address = defaultOpenBaoAddress

	if i.Address != "" {
		openbaoConfig.Address = i.Address
	}

	transport, err := newOpenBaoTransport(i, c.clientLog())
	if err != nil {
		return err
	}
	openbaoConfig.HttpClient.Transport = transport

	// Create the client
	client, err := openbaoapi.NewClient(openbaoConfig)
	if err != nil {
		return fmt.Errorf("client set: openbao: %w", err)
	}

	if i.ClientUserAgent != "" {
		client.SetCloneHeaders(true)
		client.AddHeader("User-Agent", i.ClientUserAgent)
	}

	// Set the namespace if given.
	if i.Namespace != "" {
		client.SetNamespace(i.Namespace)
	}

	// Set token using k8s auth method.
	if i.K8SAuthRoleName != "" && i.Token == "" {
		err = prepareK8SServiceTokenAuth(i, client)
		if err != nil {
			return fmt.Errorf("client set: openbao: %w", err)
		}
	}

	if i.Token != "" {
		client.SetToken(i.Token)
	}

	// Save the data on ourselves
	c.lock.Lock()
	c.openbao = &openbaoClient{
		client:     client,
		httpClient: openbaoConfig.HttpClient,
	}
	c.lock.Unlock()

	return nil
}

// clientLog gives the logger of the clients.
func (c *ClientSet) clientLog() *slog.Logger {
	return c.Logger().With("component", "clients")
}

// newOpenBaoTransport returns a transport that keeps its connections to the
// OpenBao server open.
func newOpenBaoTransport(i *CreateOpenBaoClientInput, logger *slog.Logger) (*http.Transport, error) {
	var dialer TransportDialer = &net.Dialer{
		Timeout:   i.TransportDialTimeout,
		KeepAlive: i.TransportDialKeepAlive,
	}
	if i.TransportCustomDialer != nil {
		dialer = i.TransportCustomDialer
	}

	transport := &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		DialContext:         dialer.DialContext,
		DisableKeepAlives:   i.TransportDisableKeepAlives,
		MaxIdleConns:        i.TransportMaxIdleConns,
		IdleConnTimeout:     i.TransportIdleConnTimeout,
		MaxIdleConnsPerHost: i.TransportMaxIdleConnsPerHost,
		MaxConnsPerHost:     i.TransportMaxConnsPerHost,
		TLSHandshakeTimeout: i.TransportTLSHandshakeTimeout,
	}

	switch {
	case i.TLSConfig != nil:
		transport.TLSClientConfig = i.TLSConfig
	case i.SSLEnabled:
		tlsConfig, err := newTLSConfig("openbao", &tlsSettings{
			cert: i.SSLCert, key: i.SSLKey, caCert: i.SSLCACert, caCertBytes: i.SSLCACertBytes,
			caPath: i.SSLCAPath, serverName: i.ServerName, verify: i.SSLVerify,
		}, logger)
		if err != nil {
			return nil, err
		}
		transport.TLSClientConfig = tlsConfig
	}
	return transport, nil
}

// tlsSettings contains the SSL fields of the input of a client.
type tlsSettings struct {
	cert, key                   string
	caCert, caCertBytes, caPath string
	serverName                  string
	verify                      bool
}

// newTLSConfig makes a TLS configuration from the SSL fields. The service is
// the name of the server for the messages.
func newTLSConfig(service string, i *tlsSettings, logger *slog.Logger) (*tls.Config, error) {
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: i.serverName}

	if i.cert != "" {
		// One file can contain the certificate and the key.
		key := i.key
		if key == "" {
			key = i.cert
		}
		cert, err := tls.LoadX509KeyPair(i.cert, key)
		if err != nil {
			return nil, fmt.Errorf("client set: %s: %w", service, err)
		}
		tlsConfig.Certificates = []tls.Certificate{cert}
	}

	if i.caCert != "" || i.caPath != "" || i.caCertBytes != "" {
		rootConfig := &rootcerts.Config{
			CAFile:        i.caCert,
			CACertificate: []byte(i.caCertBytes),
			CAPath:        i.caPath,
		}
		if err := rootcerts.ConfigureTLS(tlsConfig, rootConfig); err != nil {
			return nil, fmt.Errorf("client set: %s configuring TLS failed: %w", service, err)
		}
	}

	if !i.verify {
		logger.Warn("disabling SSL verification", "service", service)
		tlsConfig.InsecureSkipVerify = true //nolint:gosec // G402: the user turns off the verification in the configuration.
	}
	return tlsConfig, nil
}

// Miso returns the OpenMiso client for this set.
func (c *ClientSet) Miso() *misoapi.Client {
	c.lock.RLock()
	defer c.lock.RUnlock()
	return c.miso.client
}

// OpenBao returns the OpenBao client for this set.
func (c *ClientSet) OpenBao() *openbaoapi.Client {
	c.lock.RLock()
	defer c.lock.RUnlock()
	return c.openbao.client
}

// CopyOpenBaoClient gives a copy of the client with the same connections, headers
// and token. The caller can change the copy while other queries use the client.
// Clone of the OpenBao client reads the environment, so this function does not
// use it (ADR-0003).
func CopyOpenBaoClient(client *openbaoapi.Client) (*openbaoapi.Client, error) {
	config := client.CloneConfig()
	config.DisableEnvironment = true
	clone, err := openbaoapi.NewClient(config)
	if err != nil {
		return nil, err
	}
	clone.SetHeaders(client.Headers())
	clone.SetToken(client.Token())
	return clone, nil
}

// Stop closes all idle connections for any attached clients.
func (c *ClientSet) Stop() {
	c.lock.Lock()
	defer c.lock.Unlock()

	if c.miso != nil {
		c.miso.transport.CloseIdleConnections()
	}

	if c.openbao != nil {
		c.openbao.httpClient.CloseIdleConnections()
	}
}

func prepareK8SServiceTokenAuth(
	i *CreateOpenBaoClientInput,
	client *openbaoapi.Client,
) (err error) {
	opts := make([]openbaokubernetesauth.LoginOption, 0, 2)

	switch {
	case i.K8SServiceAccountToken != "":
		opts = append(opts, openbaokubernetesauth.WithServiceAccountToken(
			i.K8SServiceAccountToken,
		))
	case i.K8SServiceAccountTokenPath != "":
		opts = append(opts, openbaokubernetesauth.WithServiceAccountTokenPath(
			i.K8SServiceAccountTokenPath,
		))
	default:
		// The Kubernetes service account token JWT will be retrieved
		// from /run/secrets/kubernetes.io/serviceaccount/token.
	}

	if i.K8SServiceMountPath != "" {
		opts = append(opts, openbaokubernetesauth.WithMountPath(
			i.K8SServiceMountPath,
		))
	}

	k8sAuth, err := openbaokubernetesauth.NewKubernetesAuth(i.K8SAuthRoleName, opts...)
	if err != nil {
		return fmt.Errorf("k8s auth: new kubernetes auth: %w", err)
	}

	ctx := context.TODO()
	sec, err := client.Auth().Login(ctx, k8sAuth)
	if err != nil {
		return fmt.Errorf("k8s auth: login: %w", err)
	}

	i.Token = sec.Auth.ClientToken

	return nil
}
