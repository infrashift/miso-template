// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package config

import (
	"crypto/tls"
	"fmt"
	"path/filepath"
	"time"

	"github.com/infrashift/miso-template/dependency"
	"github.com/openbao/openbao/api/v2"
)

const (
	// DefaultOpenBaoRenewToken tells the program to renew the OpenBao token.
	DefaultOpenBaoRenewToken = true

	// DefaultOpenBaoUnwrapToken tells the program that the OpenBao token has no
	// wrapper.
	DefaultOpenBaoUnwrapToken = false

	// DefaultOpenBaoRetryBase is the default value for the base time to use for
	// exponential backoff.
	DefaultOpenBaoRetryBase = 250 * time.Millisecond

	// DefaultOpenBaoRetryMaxAttempts is the default maximum number of attempts.
	DefaultOpenBaoRetryMaxAttempts = 5

	// DefaultOpenBaoLeaseDuration is the duration for a secret without a lease
	// duration.
	DefaultOpenBaoLeaseDuration = dependency.DefaultOpenBaoLeaseDuration

	// DefaultLeaseRenewalThreshold is the part of a lease that passes before the
	// program gets a new secret.
	DefaultLeaseRenewalThreshold = dependency.DefaultOpenBaoLeaseRenewalThreshold

	// DefaultK8SServiceAccountTokenPath is a default path to a file
	// with service token for the k8s auth method.
	DefaultK8SServiceAccountTokenPath = "/run/secrets/kubernetes.io/serviceaccount/token" //nolint:gosec // G101: a file path, not a credential.

	// DefaultK8SServiceMountPath is a default value of the k8s auth method
	// login path.
	DefaultK8SServiceMountPath = "kubernetes"
)

// OpenBaoConfig is the configuration of the connection to an OpenBao server.
type OpenBaoConfig struct {
	// Address is the URI to the OpenBao server.
	Address *string `mapstructure:"address"`

	// Enabled controls whether the OpenBao integration is active.
	Enabled *bool `mapstructure:"enabled"`

	// Namespace is the OpenBao namespace of the secrets. The environment variable
	// BAO_NAMESPACE can also set it.
	Namespace *string `mapstructure:"namespace"`

	// RenewToken renews the OpenBao token.
	RenewToken *bool `mapstructure:"renew_token"`

	// Retry is the configuration of the attempts after a failure.
	Retry *RetryConfig `mapstructure:"retry"`

	// SSL is the configuration of a secure connection to OpenBao.
	SSL *SSLConfig `mapstructure:"ssl"`

	// TLSConfig allows direct configuration of TLS settings for the OpenBao client.
	// Only a program can set it. A configuration file cannot set it.
	// It has priority over the SSL field.
	// It is an error to set both TLSConfig and SSL fields.
	TLSConfig *tls.Config `mapstructure:"-" json:"-"`

	// Token is the OpenBao token to communicate with for requests. It may be
	// a wrapped token or a real token. The environment variable BAO_TOKEN and the
	// OpenBaoAgentTokenFile can also set it.
	Token *string `mapstructure:"token" json:"-"`

	// OpenBaoAgentTokenFile is the path of a file with an OpenBao Agent token. If
	// you set it, the program does not renew the token. The program looks at the
	// file at regular times, and it reads the token again after each change.
	OpenBaoAgentTokenFile *string `mapstructure:"openbao_agent_token_file" json:"-"`

	// Transport configures the low-level network connection details.
	Transport *TransportConfig `mapstructure:"transport"`

	// UnwrapToken unwraps the provided OpenBao token as a wrapped token.
	UnwrapToken *bool `mapstructure:"unwrap_token"`

	// ClientUserAgent is the User-Agent header of the requests to OpenBao.
	ClientUserAgent *string `mapstructure:"client_user_agent"`

	// DefaultLeaseDuration is the duration for a secret without a lease duration.
	DefaultLeaseDuration *time.Duration `mapstructure:"default_lease_duration"`

	// LeaseRenewalThreshold is the part of a lease that passes before the program
	// gets a new secret. It applies to a lease that OpenBao cannot renew.
	LeaseRenewalThreshold *float64 `mapstructure:"lease_renewal_threshold"`

	// K8SAuthRoleName is the role for the Kubernetes auth method of OpenBao. The
	// program uses this method if you set the role and there is no token. The
	// program then gets an OpenBao token for a Kubernetes service account token.
	//
	// The environment variable BAO_K8S_AUTH_ROLE_NAME can also set it.
	K8SAuthRoleName *string `mapstructure:"k8s_auth_role_name"`
	// K8SServiceAccountTokenPath is the path of file that contains
	// a K8SServiceAccountToken. The program ignores it if you set
	// K8SServiceAccountToken.
	//
	// Default value is "/run/secrets/kubernetes.io/serviceaccount/token".
	//
	// The environment variable BAO_K8S_SERVICE_ACCOUNT_TOKEN_PATH can also set it.
	K8SServiceAccountTokenPath *string `mapstructure:"k8s_service_account_token_path"`
	// Value of an account token for k8s auth method.
	//
	// The environment variable BAO_K8S_SERVICE_ACCOUNT_TOKEN can also set it.
	K8SServiceAccountToken *string `mapstructure:"k8s_service_account_token" json:"-"`
	// K8SServiceMountPath is a part of k8s login path, by default the value is
	// "kubernetes". The full path is then "auth/kubernetes/login".
	//
	// The environment variable BAO_K8S_SERVICE_MOUNT_PATH can also set it.
	K8SServiceMountPath *string `mapstructure:"k8s_service_mount_path"`
}

// DefaultOpenBaoConfig returns a configuration with the default values.
func DefaultOpenBaoConfig() *OpenBaoConfig {
	v := &OpenBaoConfig{
		Retry:     DefaultRetryConfig(),
		SSL:       DefaultSSLConfig(),
		Transport: DefaultTransportConfig(),
	}

	// Always use SSL for the connection to OpenBao.
	v.SSL.Enabled = Bool(true)

	return v
}

// Copy returns a deep copy of this configuration.
func (c *OpenBaoConfig) Copy() *OpenBaoConfig {
	if c == nil {
		return nil
	}

	var o OpenBaoConfig
	o.Address = c.Address

	o.Enabled = c.Enabled

	o.Namespace = c.Namespace

	o.RenewToken = c.RenewToken

	if c.Retry != nil {
		o.Retry = c.Retry.Copy()
	}

	if c.SSL != nil {
		o.SSL = c.SSL.Copy()
	}

	if c.TLSConfig != nil {
		o.TLSConfig = c.TLSConfig.Clone()
	}
	o.Token = c.Token

	o.OpenBaoAgentTokenFile = c.OpenBaoAgentTokenFile

	if c.Transport != nil {
		o.Transport = c.Transport.Copy()
	}

	o.UnwrapToken = c.UnwrapToken

	o.DefaultLeaseDuration = c.DefaultLeaseDuration
	o.LeaseRenewalThreshold = c.LeaseRenewalThreshold

	o.K8SAuthRoleName = c.K8SAuthRoleName
	o.K8SServiceAccountToken = c.K8SServiceAccountToken
	o.K8SServiceAccountTokenPath = c.K8SServiceAccountTokenPath
	o.K8SServiceMountPath = c.K8SServiceMountPath

	return &o
}

// Merge returns a new configuration with the values of the two configurations.
// A value of the other configuration has priority.
func (c *OpenBaoConfig) Merge(o *OpenBaoConfig) *OpenBaoConfig {
	if c == nil {
		if o == nil {
			return nil
		}
		return o.Copy()
	}

	if o == nil {
		return c.Copy()
	}

	r := c.Copy()
	r.Address = override(r.Address, o.Address)
	r.Enabled = override(r.Enabled, o.Enabled)
	r.Namespace = override(r.Namespace, o.Namespace)
	r.RenewToken = override(r.RenewToken, o.RenewToken)
	r.Retry = r.Retry.Merge(o.Retry)
	r.SSL = r.SSL.Merge(o.SSL)
	if o.TLSConfig != nil {
		r.TLSConfig = o.TLSConfig.Clone()
	}
	r.Token = override(r.Token, o.Token)
	r.OpenBaoAgentTokenFile = override(r.OpenBaoAgentTokenFile, o.OpenBaoAgentTokenFile)
	r.ClientUserAgent = override(r.ClientUserAgent, o.ClientUserAgent)
	r.Transport = r.Transport.Merge(o.Transport)
	r.UnwrapToken = override(r.UnwrapToken, o.UnwrapToken)
	r.DefaultLeaseDuration = override(r.DefaultLeaseDuration, o.DefaultLeaseDuration)
	r.LeaseRenewalThreshold = override(r.LeaseRenewalThreshold, o.LeaseRenewalThreshold)
	r.K8SAuthRoleName = override(r.K8SAuthRoleName, o.K8SAuthRoleName)
	r.K8SServiceAccountToken = override(r.K8SServiceAccountToken, o.K8SServiceAccountToken)
	r.K8SServiceAccountTokenPath = override(r.K8SServiceAccountTokenPath, o.K8SServiceAccountTokenPath)
	r.K8SServiceMountPath = override(r.K8SServiceMountPath, o.K8SServiceMountPath)
	return r
}

// override returns the second value, or the first value if the second is nil.
func override[T any](value, other *T) *T {
	if other != nil {
		return other
	}
	return value
}

// envOr returns the value of an environment variable, or def if it is empty.
func envOr(name, def string) *string {
	return stringFromEnv([]string{name}, def)
}

// Finalize gives a value to each field that is nil.
func (c *OpenBaoConfig) Finalize() {
	c.Address = override(envOr(api.EnvVaultAddress, ""), c.Address)
	c.Enabled = override(Bool(StringPresent(c.Address)), c.Enabled)
	c.Namespace = override(envOr("BAO_NAMESPACE", ""), c.Namespace)

	c.Retry = override(DefaultRetryConfig(), c.Retry)
	c.Retry.Finalize()
	c.Transport = override(DefaultTransportConfig(), c.Transport)
	c.Transport.Finalize()
	c.finalizeSSL()
	c.finalizeToken()

	c.DefaultLeaseDuration = override(TimeDuration(DefaultOpenBaoLeaseDuration), c.DefaultLeaseDuration)
	c.LeaseRenewalThreshold = override(Float64(DefaultLeaseRenewalThreshold), c.LeaseRenewalThreshold)

	c.K8SAuthRoleName = override(envOr("BAO_K8S_AUTH_ROLE_NAME", ""), c.K8SAuthRoleName)
	c.K8SServiceAccountToken = override(envOr("BAO_K8S_SERVICE_ACCOUNT_TOKEN", ""), c.K8SServiceAccountToken)
	c.K8SServiceAccountTokenPath = override(
		envOr("BAO_K8S_SERVICE_ACCOUNT_TOKEN_PATH", DefaultK8SServiceAccountTokenPath), c.K8SServiceAccountTokenPath)
	c.K8SServiceMountPath = override(
		envOr("BAO_K8S_SERVICE_MOUNT_PATH", DefaultK8SServiceMountPath), c.K8SServiceMountPath)
}

// finalizeSSL gives a value to each SSL field that is nil. The connection uses
// SSL if the configuration does not turn it off.
func (c *OpenBaoConfig) finalizeSSL() {
	c.SSL = override(DefaultSSLConfig(), c.SSL)
	c.SSL.Enabled = override(Bool(true), c.SSL.Enabled)
	c.SSL.CaCert = override(envOr(api.EnvVaultCACert, ""), c.SSL.CaCert)
	c.SSL.CaCertBytes = override(envOr(api.EnvVaultCACertBytes, ""), c.SSL.CaCertBytes)
	c.SSL.CaPath = override(envOr(api.EnvVaultCAPath, ""), c.SSL.CaPath)
	c.SSL.Cert = override(envOr(api.EnvVaultClientCert, ""), c.SSL.Cert)
	c.SSL.Key = override(envOr(api.EnvVaultClientKey, ""), c.SSL.Key)
	c.SSL.ServerName = override(envOr(api.EnvVaultTLSServerName, ""), c.SSL.ServerName)
	c.SSL.Verify = override(antiboolFromEnv([]string{api.EnvVaultSkipVerify}, true), c.SSL.Verify)
	c.SSL.Finalize()
}

// finalizeToken finds the token. These sources have priority in this order:
//
//  1. The file in openbao_agent_token_file.
//  2. The token in the configuration.
//  3. The environment variable BAO_TOKEN.
//  4. The file .vault-token in the home directory. The command "bao login"
//     writes this file and keeps its old name.
func (c *OpenBaoConfig) finalizeToken() {
	c.Token = override(stringFromEnv([]string{"BAO_TOKEN"}, ""), c.Token)
	switch {
	case c.OpenBaoAgentTokenFile != nil:
		c.Token = stringFromFile([]string{*c.OpenBaoAgentTokenFile}, "")
	case StringVal(c.Token) == "" && homeDir() != "":
		c.Token = stringFromFile([]string{filepath.Join(homeDir(), ".vault-token")}, "")
	}

	// An agent renews the token in its file. An empty token needs no renewal.
	renew := DefaultOpenBaoRenewToken && c.OpenBaoAgentTokenFile == nil && StringVal(c.Token) != ""
	c.RenewToken = override(boolFromEnv([]string{"BAO_RENEW_TOKEN"}, renew), c.RenewToken)
	c.UnwrapToken = override(boolFromEnv([]string{"BAO_UNWRAP_TOKEN"}, DefaultOpenBaoUnwrapToken), c.UnwrapToken)
}

// GoString defines the printable version of this struct.
func (c *OpenBaoConfig) GoString() string {
	if c == nil {
		return "(*OpenBaoConfig)(nil)"
	}

	return fmt.Sprintf("&OpenBaoConfig{"+
		"Address:%s, "+
		"Enabled:%s, "+
		"Namespace:%s,"+
		"RenewToken:%s, "+
		"Retry:%#v, "+
		"SSL:%#v, "+
		"TLSConfig:%t, "+
		"Token:%t, "+
		"OpenBaoAgentTokenFile:%t, "+
		"Transport:%#v, "+
		"UnwrapToken:%s, "+
		"DefaultLeaseDuration:%s, "+
		"LeaseRenewalThreshold:%s, "+
		"K8SAuthRoleName:%s, "+
		"K8SServiceAccountToken:%t, "+
		"K8SServiceAccountTokenPath:%s, "+
		"K8SServiceMountPath:%s, "+
		"}",
		StringGoString(c.Address),
		BoolGoString(c.Enabled),
		StringGoString(c.Namespace),
		BoolGoString(c.RenewToken),
		c.Retry,
		c.SSL,
		c.TLSConfig != nil,
		StringPresent(c.Token),
		StringPresent(c.OpenBaoAgentTokenFile),
		c.Transport,
		BoolGoString(c.UnwrapToken),
		TimeDurationGoString(c.DefaultLeaseDuration),
		FloatGoString(c.LeaseRenewalThreshold),
		StringGoString(c.K8SAuthRoleName),
		StringPresent(c.K8SServiceAccountToken),
		StringGoString(c.K8SServiceAccountTokenPath),
		StringGoString(c.K8SServiceMountPath),
	)
}
