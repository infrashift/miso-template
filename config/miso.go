// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package config

import "fmt"

// MisoConfig is the configuration of the connection to OpenMiso.
type MisoConfig struct {
	// Address is the address of the OpenMiso server. It may be an IP or FQDN.
	Address *string `mapstructure:"address"`

	// Namespace is the OpenMiso namespace of the data. The environment variable
	// MISO_NAMESPACE can also set it.
	Namespace *string `mapstructure:"namespace"`

	// Auth is the HTTP basic authentication for OpenMiso.
	Auth *AuthConfig `mapstructure:"auth"`

	// Retry is the configuration of the attempts after a failure.
	Retry *RetryConfig `mapstructure:"retry"`

	// SSL is the configuration of a secure connection. The OpenMiso server must
	// have an HTTPS port.
	SSL *SSLConfig `mapstructure:"ssl"`

	// Token is the token to communicate with OpenMiso securely.
	Token *string `mapstructure:"token" json:"-"`

	// TokenFile is the path to a token to communicate with OpenMiso securely.
	TokenFile *string `mapstructure:"token_file"`

	// Transport configures the low-level network connection details.
	Transport *TransportConfig `mapstructure:"transport"`
}

// DefaultMisoConfig returns a configuration with the default values.
func DefaultMisoConfig() *MisoConfig {
	return &MisoConfig{
		Auth:      DefaultAuthConfig(),
		Retry:     DefaultRetryConfig(),
		SSL:       DefaultSSLConfig(),
		Transport: DefaultTransportConfig(),
	}
}

// Copy returns a deep copy of this configuration.
func (c *MisoConfig) Copy() *MisoConfig {
	if c == nil {
		return nil
	}

	var o MisoConfig

	o.Address = c.Address

	o.Namespace = c.Namespace

	if c.Auth != nil {
		o.Auth = c.Auth.Copy()
	}

	if c.Retry != nil {
		o.Retry = c.Retry.Copy()
	}

	if c.SSL != nil {
		o.SSL = c.SSL.Copy()
	}

	o.Token = c.Token
	o.TokenFile = c.TokenFile

	if c.Transport != nil {
		o.Transport = c.Transport.Copy()
	}

	return &o
}

// Merge combines all values in this configuration with the values in the other
// configuration, with values in the other configuration taking precedence.
// Maps and slices are merged, most other values are overwritten. Complex
// structs define their own merge functionality.
func (c *MisoConfig) Merge(o *MisoConfig) *MisoConfig {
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

	if o.Address != nil {
		r.Address = o.Address
	}

	if o.Namespace != nil {
		r.Namespace = o.Namespace
	}

	if o.Auth != nil {
		r.Auth = r.Auth.Merge(o.Auth)
	}

	if o.Retry != nil {
		r.Retry = r.Retry.Merge(o.Retry)
	}

	if o.SSL != nil {
		r.SSL = r.SSL.Merge(o.SSL)
	}

	if o.Token != nil {
		r.Token = o.Token
	}

	if o.TokenFile != nil {
		r.TokenFile = o.TokenFile
	}

	if o.Transport != nil {
		r.Transport = r.Transport.Merge(o.Transport)
	}

	return r
}

// Finalize ensures there no nil pointers.
func (c *MisoConfig) Finalize() {
	if c.Address == nil {
		c.Address = stringFromEnv([]string{
			"MISO_HTTP_ADDR",
		}, "")
	}

	if c.Namespace == nil {
		c.Namespace = stringFromEnv([]string{"MISO_NAMESPACE"}, "")
	}

	if c.Auth == nil {
		c.Auth = DefaultAuthConfig()
	}
	c.Auth.Finalize()

	if c.Retry == nil {
		c.Retry = DefaultRetryConfig()
	}
	c.Retry.Finalize()

	if c.SSL == nil {
		c.SSL = DefaultSSLConfig()
	}
	c.SSL.Finalize()

	if c.Token == nil {
		c.Token = stringFromEnv([]string{
			"MISO_HTTP_TOKEN",
		}, "")
	}

	if c.TokenFile == nil {
		c.TokenFile = stringFromEnv([]string{
			"MISO_HTTP_TOKEN_FILE",
		}, "")
	}

	if c.Transport == nil {
		c.Transport = DefaultTransportConfig()
	}
	c.Transport.Finalize()
}

// GoString defines the printable version of this struct.
func (c *MisoConfig) GoString() string {
	if c == nil {
		return "(*MisoConfig)(nil)"
	}

	return fmt.Sprintf("&MisoConfig{"+
		"Address:%s, "+
		"Namespace:%s, "+
		"Auth:%#v, "+
		"Retry:%#v, "+
		"SSL:%#v, "+
		"Token:%t, "+
		"TokenFile:%s, "+
		"Transport:%#v"+
		"}",
		StringGoString(c.Address),
		StringGoString(c.Namespace),
		c.Auth,
		c.Retry,
		c.SSL,
		StringPresent(c.Token),
		StringGoString(c.TokenFile),
		c.Transport,
	)
}
