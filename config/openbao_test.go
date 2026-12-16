// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package config

import (
	"crypto/tls"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/openbao/openbao/api/v2"
)

func TestOpenBaoConfig_Copy(t *testing.T) {
	cases := []struct {
		name string
		a    *OpenBaoConfig
	}{
		{
			"nil",
			nil,
		},
		{
			"empty",
			&OpenBaoConfig{},
		},
		{
			"same_enabled",
			&OpenBaoConfig{
				Address:    String("address"),
				Enabled:    Bool(true),
				Namespace:  String("foo"),
				RenewToken: Bool(true),
				Retry:      &RetryConfig{Enabled: Bool(true)},
				SSL:        &SSLConfig{Enabled: Bool(true)},
				Token:      String("token"),
				TLSConfig: &tls.Config{
					ServerName: "server",
				},
				Transport: &TransportConfig{
					DialKeepAlive: TimeDuration(20 * time.Second),
				},
				UnwrapToken:                Bool(true),
				OpenBaoAgentTokenFile:      String("/tmp/openbao/agent/token"),
				DefaultLeaseDuration:       TimeDuration(5 * time.Minute),
				LeaseRenewalThreshold:      Float64(0.70),
				K8SAuthRoleName:            String("default"),
				K8SServiceAccountTokenPath: String("account_token_path"),
				K8SServiceAccountToken:     String("account_token"),
				K8SServiceMountPath:        String("kubernetes"),
			},
		},
	}

	for i, tc := range cases {
		t.Run(fmt.Sprintf("%d_%s", i, tc.name), func(t *testing.T) {
			r := tc.a.Copy()
			if !reflect.DeepEqual(tc.a, r) {
				t.Errorf("\nexp: %#v\nact: %#v", tc.a, r)
			}
		})
	}
}

// test simple nil rendering (there was a bug for this)
func TestOpenBaoGoString(t *testing.T) {
	v := &OpenBaoConfig{}
	if v.GoString() == "" {
		t.Error("the text of an empty configuration must not be empty")
	}
}

func TestOpenBaoConfig_Merge(t *testing.T) {
	cases := []struct {
		name string
		a    *OpenBaoConfig
		b    *OpenBaoConfig
		r    *OpenBaoConfig
	}{
		{
			"nil_a",
			nil,
			&OpenBaoConfig{},
			&OpenBaoConfig{},
		},
		{
			"nil_b",
			&OpenBaoConfig{},
			nil,
			&OpenBaoConfig{},
		},
		{
			"nil_both",
			nil,
			nil,
			nil,
		},
		{
			"empty",
			&OpenBaoConfig{},
			&OpenBaoConfig{},
			&OpenBaoConfig{},
		},
		{
			"enabled_overrides",
			&OpenBaoConfig{Enabled: Bool(true)},
			&OpenBaoConfig{Enabled: Bool(false)},
			&OpenBaoConfig{Enabled: Bool(false)},
		},
		{
			"enabled_empty_one",
			&OpenBaoConfig{Enabled: Bool(true)},
			&OpenBaoConfig{},
			&OpenBaoConfig{Enabled: Bool(true)},
		},
		{
			"enabled_empty_two",
			&OpenBaoConfig{},
			&OpenBaoConfig{Enabled: Bool(true)},
			&OpenBaoConfig{Enabled: Bool(true)},
		},
		{
			"enabled_same",
			&OpenBaoConfig{Enabled: Bool(true)},
			&OpenBaoConfig{Enabled: Bool(true)},
			&OpenBaoConfig{Enabled: Bool(true)},
		},
		{
			"address_overrides",
			&OpenBaoConfig{Address: String("address")},
			&OpenBaoConfig{Address: String("")},
			&OpenBaoConfig{Address: String("")},
		},
		{
			"address_empty_one",
			&OpenBaoConfig{Address: String("address")},
			&OpenBaoConfig{},
			&OpenBaoConfig{Address: String("address")},
		},
		{
			"address_empty_two",
			&OpenBaoConfig{},
			&OpenBaoConfig{Address: String("address")},
			&OpenBaoConfig{Address: String("address")},
		},
		{
			"address_same",
			&OpenBaoConfig{Address: String("address")},
			&OpenBaoConfig{Address: String("address")},
			&OpenBaoConfig{Address: String("address")},
		},
		{
			"namespace_overrides",
			&OpenBaoConfig{Namespace: String("foo")},
			&OpenBaoConfig{Namespace: String("bar")},
			&OpenBaoConfig{Namespace: String("bar")},
		},
		{
			"namespace_empty_one",
			&OpenBaoConfig{Namespace: String("foo")},
			&OpenBaoConfig{},
			&OpenBaoConfig{Namespace: String("foo")},
		},
		{
			"namespace_empty_two",
			&OpenBaoConfig{},
			&OpenBaoConfig{Namespace: String("bar")},
			&OpenBaoConfig{Namespace: String("bar")},
		},
		{
			"namespace_same",
			&OpenBaoConfig{Namespace: String("foo")},
			&OpenBaoConfig{Namespace: String("foo")},
			&OpenBaoConfig{Namespace: String("foo")},
		},
		{
			"token_overrides",
			&OpenBaoConfig{Token: String("token")},
			&OpenBaoConfig{Token: String("")},
			&OpenBaoConfig{Token: String("")},
		},
		{
			"token_empty_one",
			&OpenBaoConfig{Token: String("token")},
			&OpenBaoConfig{},
			&OpenBaoConfig{Token: String("token")},
		},
		{
			"token_empty_two",
			&OpenBaoConfig{},
			&OpenBaoConfig{Token: String("token")},
			&OpenBaoConfig{Token: String("token")},
		},
		{
			"token_same",
			&OpenBaoConfig{Token: String("token")},
			&OpenBaoConfig{Token: String("token")},
			&OpenBaoConfig{Token: String("token")},
		},
		{
			"unwrap_token_overrides",
			&OpenBaoConfig{UnwrapToken: Bool(true)},
			&OpenBaoConfig{UnwrapToken: Bool(false)},
			&OpenBaoConfig{UnwrapToken: Bool(false)},
		},
		{
			"unwrap_token_empty_one",
			&OpenBaoConfig{UnwrapToken: Bool(true)},
			&OpenBaoConfig{},
			&OpenBaoConfig{UnwrapToken: Bool(true)},
		},
		{
			"unwrap_token_empty_two",
			&OpenBaoConfig{},
			&OpenBaoConfig{UnwrapToken: Bool(true)},
			&OpenBaoConfig{UnwrapToken: Bool(true)},
		},
		{
			"unwrap_token_same",
			&OpenBaoConfig{UnwrapToken: Bool(true)},
			&OpenBaoConfig{UnwrapToken: Bool(true)},
			&OpenBaoConfig{UnwrapToken: Bool(true)},
		},
		{
			"renew_token_overrides",
			&OpenBaoConfig{RenewToken: Bool(true)},
			&OpenBaoConfig{RenewToken: Bool(false)},
			&OpenBaoConfig{RenewToken: Bool(false)},
		},
		{
			"renew_token_empty_one",
			&OpenBaoConfig{RenewToken: Bool(true)},
			&OpenBaoConfig{},
			&OpenBaoConfig{RenewToken: Bool(true)},
		},
		{
			"renew_token_empty_two",
			&OpenBaoConfig{},
			&OpenBaoConfig{RenewToken: Bool(true)},
			&OpenBaoConfig{RenewToken: Bool(true)},
		},
		{
			"renew_token_same",
			&OpenBaoConfig{RenewToken: Bool(true)},
			&OpenBaoConfig{RenewToken: Bool(true)},
			&OpenBaoConfig{RenewToken: Bool(true)},
		},
		{
			"retry_overrides",
			&OpenBaoConfig{Retry: &RetryConfig{Enabled: Bool(true)}},
			&OpenBaoConfig{Retry: &RetryConfig{Enabled: Bool(false)}},
			&OpenBaoConfig{Retry: &RetryConfig{Enabled: Bool(false)}},
		},
		{
			"retry_empty_one",
			&OpenBaoConfig{Retry: &RetryConfig{Enabled: Bool(true)}},
			&OpenBaoConfig{},
			&OpenBaoConfig{Retry: &RetryConfig{Enabled: Bool(true)}},
		},
		{
			"retry_empty_two",
			&OpenBaoConfig{},
			&OpenBaoConfig{Retry: &RetryConfig{Enabled: Bool(true)}},
			&OpenBaoConfig{Retry: &RetryConfig{Enabled: Bool(true)}},
		},
		{
			"retry_same",
			&OpenBaoConfig{Retry: &RetryConfig{Enabled: Bool(true)}},
			&OpenBaoConfig{Retry: &RetryConfig{Enabled: Bool(true)}},
			&OpenBaoConfig{Retry: &RetryConfig{Enabled: Bool(true)}},
		},
		{
			"ssl_overrides",
			&OpenBaoConfig{SSL: &SSLConfig{Enabled: Bool(true)}},
			&OpenBaoConfig{SSL: &SSLConfig{Enabled: Bool(false)}},
			&OpenBaoConfig{SSL: &SSLConfig{Enabled: Bool(false)}},
		},
		{
			"ssl_empty_one",
			&OpenBaoConfig{SSL: &SSLConfig{Enabled: Bool(true)}},
			&OpenBaoConfig{},
			&OpenBaoConfig{SSL: &SSLConfig{Enabled: Bool(true)}},
		},
		{
			"ssl_empty_two",
			&OpenBaoConfig{},
			&OpenBaoConfig{SSL: &SSLConfig{Enabled: Bool(true)}},
			&OpenBaoConfig{SSL: &SSLConfig{Enabled: Bool(true)}},
		},
		{
			"ssl_same",
			&OpenBaoConfig{SSL: &SSLConfig{Enabled: Bool(true)}},
			&OpenBaoConfig{SSL: &SSLConfig{Enabled: Bool(true)}},
			&OpenBaoConfig{SSL: &SSLConfig{Enabled: Bool(true)}},
		},
		{
			"transport_overrides",
			&OpenBaoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(10 * time.Second)}},
			&OpenBaoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(20 * time.Second)}},
			&OpenBaoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(20 * time.Second)}},
		},
		{
			"transport_empty_one",
			&OpenBaoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(10 * time.Second)}},
			&OpenBaoConfig{},
			&OpenBaoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(10 * time.Second)}},
		},
		{
			"transport_empty_two",
			&OpenBaoConfig{},
			&OpenBaoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(10 * time.Second)}},
			&OpenBaoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(10 * time.Second)}},
		},
		{
			"transport_same",
			&OpenBaoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(10 * time.Second)}},
			&OpenBaoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(10 * time.Second)}},
			&OpenBaoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(10 * time.Second)}},
		},
		{
			"default_lease_duration_overrides",
			&OpenBaoConfig{DefaultLeaseDuration: TimeDuration(5 * time.Minute)},
			&OpenBaoConfig{DefaultLeaseDuration: TimeDuration(2 * time.Minute)},
			&OpenBaoConfig{DefaultLeaseDuration: TimeDuration(2 * time.Minute)},
		},
		{
			"default_lease_duration_empty_one",
			&OpenBaoConfig{DefaultLeaseDuration: TimeDuration(5 * time.Minute)},
			&OpenBaoConfig{},
			&OpenBaoConfig{DefaultLeaseDuration: TimeDuration(5 * time.Minute)},
		},
		{
			"default_lease_duration_empty_two",
			&OpenBaoConfig{},
			&OpenBaoConfig{DefaultLeaseDuration: TimeDuration(5 * time.Minute)},
			&OpenBaoConfig{DefaultLeaseDuration: TimeDuration(5 * time.Minute)},
		},
		{
			"default_lease_duration_same",
			&OpenBaoConfig{DefaultLeaseDuration: TimeDuration(5 * time.Minute)},
			&OpenBaoConfig{DefaultLeaseDuration: TimeDuration(5 * time.Minute)},
			&OpenBaoConfig{DefaultLeaseDuration: TimeDuration(5 * time.Minute)},
		},
		{
			"lease_renewal_threshold_overrides",
			&OpenBaoConfig{LeaseRenewalThreshold: Float64(0.8)},
			&OpenBaoConfig{LeaseRenewalThreshold: Float64(0.7)},
			&OpenBaoConfig{LeaseRenewalThreshold: Float64(0.7)},
		},
		{
			"lease_renewal_threshold_empty_one",
			&OpenBaoConfig{LeaseRenewalThreshold: Float64(0.7)},
			&OpenBaoConfig{},
			&OpenBaoConfig{LeaseRenewalThreshold: Float64(0.7)},
		},
		{
			"lease_renewal_threshold_empty_two",
			&OpenBaoConfig{},
			&OpenBaoConfig{LeaseRenewalThreshold: Float64(0.7)},
			&OpenBaoConfig{LeaseRenewalThreshold: Float64(0.7)},
		},
		{
			"lease_renewal_threshold_same",
			&OpenBaoConfig{LeaseRenewalThreshold: Float64(0.7)},
			&OpenBaoConfig{LeaseRenewalThreshold: Float64(0.7)},
			&OpenBaoConfig{LeaseRenewalThreshold: Float64(0.7)},
		},
		{
			"k8s_auth_role_name_overrides",
			&OpenBaoConfig{K8SAuthRoleName: String("first")},
			&OpenBaoConfig{K8SAuthRoleName: String("second")},
			&OpenBaoConfig{K8SAuthRoleName: String("second")},
		},
		{
			"k8s_auth_role_name_empty_one",
			&OpenBaoConfig{K8SAuthRoleName: String("first")},
			&OpenBaoConfig{},
			&OpenBaoConfig{K8SAuthRoleName: String("first")},
		},
		{
			"k8s_auth_role_name_empty_two",
			&OpenBaoConfig{},
			&OpenBaoConfig{K8SAuthRoleName: String("second")},
			&OpenBaoConfig{K8SAuthRoleName: String("second")},
		},
		{
			"k8s_auth_role_name_same",
			&OpenBaoConfig{K8SAuthRoleName: String("same")},
			&OpenBaoConfig{K8SAuthRoleName: String("same")},
			&OpenBaoConfig{K8SAuthRoleName: String("same")},
		},
		{
			"k8s_service_account_token_overrides",
			&OpenBaoConfig{K8SServiceAccountToken: String("first")},
			&OpenBaoConfig{K8SServiceAccountToken: String("second")},
			&OpenBaoConfig{K8SServiceAccountToken: String("second")},
		},
		{
			"k8s_service_account_token_empty_one",
			&OpenBaoConfig{K8SServiceAccountToken: String("first")},
			&OpenBaoConfig{},
			&OpenBaoConfig{K8SServiceAccountToken: String("first")},
		},
		{
			"k8s_service_account_token_empty_two",
			&OpenBaoConfig{},
			&OpenBaoConfig{K8SServiceAccountToken: String("second")},
			&OpenBaoConfig{K8SServiceAccountToken: String("second")},
		},
		{
			"k8s_service_account_token_same",
			&OpenBaoConfig{K8SServiceAccountToken: String("same")},
			&OpenBaoConfig{K8SServiceAccountToken: String("same")},
			&OpenBaoConfig{K8SServiceAccountToken: String("same")},
		},
		{
			"k8s_service_account_token_path_overrides",
			&OpenBaoConfig{K8SServiceAccountTokenPath: String("first")},
			&OpenBaoConfig{K8SServiceAccountTokenPath: String("second")},
			&OpenBaoConfig{K8SServiceAccountTokenPath: String("second")},
		},
		{
			"k8s_service_account_token_path_empty_one",
			&OpenBaoConfig{K8SServiceAccountTokenPath: String("first")},
			&OpenBaoConfig{},
			&OpenBaoConfig{K8SServiceAccountTokenPath: String("first")},
		},
		{
			"k8s_service_account_token_path_empty_two",
			&OpenBaoConfig{},
			&OpenBaoConfig{K8SServiceAccountTokenPath: String("second")},
			&OpenBaoConfig{K8SServiceAccountTokenPath: String("second")},
		},
		{
			"k8s_service_account_token_path_same",
			&OpenBaoConfig{K8SServiceAccountTokenPath: String("same")},
			&OpenBaoConfig{K8SServiceAccountTokenPath: String("same")},
			&OpenBaoConfig{K8SServiceAccountTokenPath: String("same")},
		},
		{
			"k8s_service_mount_path_overrides",
			&OpenBaoConfig{K8SServiceMountPath: String("first")},
			&OpenBaoConfig{K8SServiceMountPath: String("second")},
			&OpenBaoConfig{K8SServiceMountPath: String("second")},
		},
		{
			"k8s_service_mount_path_empty_one",
			&OpenBaoConfig{K8SServiceMountPath: String("first")},
			&OpenBaoConfig{},
			&OpenBaoConfig{K8SServiceMountPath: String("first")},
		},
		{
			"k8s_service_mount_path_empty_two",
			&OpenBaoConfig{},
			&OpenBaoConfig{K8SServiceMountPath: String("second")},
			&OpenBaoConfig{K8SServiceMountPath: String("second")},
		},
		{
			"k8s_service_mount_path_same",
			&OpenBaoConfig{K8SServiceMountPath: String("same")},
			&OpenBaoConfig{K8SServiceMountPath: String("same")},
			&OpenBaoConfig{K8SServiceMountPath: String("same")},
		},
	}

	for i, tc := range cases {
		t.Run(fmt.Sprintf("%d_%s", i, tc.name), func(t *testing.T) {
			r := tc.a.Merge(tc.b)
			if !reflect.DeepEqual(tc.r, r) {
				t.Errorf("\nexp: %#v\nact: %#v", tc.r, r)
			}
		})
	}
}

func TestOpenBaoConfig_Finalize(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		i    *OpenBaoConfig
		r    *OpenBaoConfig
	}{
		{
			"empty",
			nil,
			&OpenBaoConfig{},
			&OpenBaoConfig{
				Address:    String(""),
				Enabled:    Bool(false),
				Namespace:  String(""),
				RenewToken: Bool(false),
				Retry: &RetryConfig{
					Backoff:    TimeDuration(DefaultRetryBackoff),
					MaxBackoff: TimeDuration(DefaultRetryMaxBackoff),
					Enabled:    Bool(true),
					Attempts:   Int(DefaultRetryAttempts),
				},
				SSL: &SSLConfig{
					CaCert:      String(""),
					CaCertBytes: String(""),
					CaPath:      String(""),
					Cert:        String(""),
					Enabled:     Bool(true),
					Key:         String(""),
					ServerName:  String(""),
					Verify:      Bool(true),
				},
				Token: String(""),
				Transport: &TransportConfig{
					DialKeepAlive:       TimeDuration(DefaultDialKeepAlive),
					DialTimeout:         TimeDuration(DefaultDialTimeout),
					DisableKeepAlives:   Bool(false),
					IdleConnTimeout:     TimeDuration(DefaultIdleConnTimeout),
					MaxIdleConns:        Int(DefaultMaxIdleConns),
					MaxIdleConnsPerHost: Int(DefaultMaxIdleConnsPerHost),
					MaxConnsPerHost:     Int(DefaultMaxConnsPerHost),
					TLSHandshakeTimeout: TimeDuration(DefaultTLSHandshakeTimeout),
				},
				UnwrapToken:                Bool(DefaultOpenBaoUnwrapToken),
				DefaultLeaseDuration:       TimeDuration(DefaultOpenBaoLeaseDuration),
				LeaseRenewalThreshold:      Float64(DefaultLeaseRenewalThreshold),
				K8SAuthRoleName:            String(""),
				K8SServiceAccountTokenPath: String(DefaultK8SServiceAccountTokenPath),
				K8SServiceAccountToken:     String(""),
				K8SServiceMountPath:        String(DefaultK8SServiceMountPath),
			},
		},
		{
			"with_address",
			nil,
			&OpenBaoConfig{
				Address: String("address"),
			},
			&OpenBaoConfig{
				Address:    String("address"),
				Enabled:    Bool(true),
				Namespace:  String(""),
				RenewToken: Bool(false),
				Retry: &RetryConfig{
					Backoff:    TimeDuration(DefaultRetryBackoff),
					MaxBackoff: TimeDuration(DefaultRetryMaxBackoff),
					Enabled:    Bool(true),
					Attempts:   Int(DefaultRetryAttempts),
				},
				SSL: &SSLConfig{
					CaCert:      String(""),
					CaCertBytes: String(""),
					CaPath:      String(""),
					Cert:        String(""),
					Enabled:     Bool(true),
					Key:         String(""),
					ServerName:  String(""),
					Verify:      Bool(true),
				},
				Token: String(""),
				Transport: &TransportConfig{
					DialKeepAlive:       TimeDuration(DefaultDialKeepAlive),
					DialTimeout:         TimeDuration(DefaultDialTimeout),
					DisableKeepAlives:   Bool(false),
					IdleConnTimeout:     TimeDuration(DefaultIdleConnTimeout),
					MaxIdleConns:        Int(DefaultMaxIdleConns),
					MaxIdleConnsPerHost: Int(DefaultMaxIdleConnsPerHost),
					MaxConnsPerHost:     Int(DefaultMaxConnsPerHost),
					TLSHandshakeTimeout: TimeDuration(DefaultTLSHandshakeTimeout),
				},
				UnwrapToken:                Bool(DefaultOpenBaoUnwrapToken),
				DefaultLeaseDuration:       TimeDuration(DefaultOpenBaoLeaseDuration),
				LeaseRenewalThreshold:      Float64(DefaultLeaseRenewalThreshold),
				K8SAuthRoleName:            String(""),
				K8SServiceAccountTokenPath: String(DefaultK8SServiceAccountTokenPath),
				K8SServiceAccountToken:     String(""),
				K8SServiceMountPath:        String(DefaultK8SServiceMountPath),
			},
		},
		{
			"with_max_conns",
			nil,
			&OpenBaoConfig{
				Address: String("address"),
				Transport: &TransportConfig{
					MaxIdleConns:        Int(20),
					MaxIdleConnsPerHost: Int(5),
					MaxConnsPerHost:     Int(100),
				},
			},
			&OpenBaoConfig{
				Address:    String("address"),
				Enabled:    Bool(true),
				Namespace:  String(""),
				RenewToken: Bool(false),
				Retry: &RetryConfig{
					Backoff:    TimeDuration(DefaultRetryBackoff),
					MaxBackoff: TimeDuration(DefaultRetryMaxBackoff),
					Enabled:    Bool(true),
					Attempts:   Int(DefaultRetryAttempts),
				},
				SSL: &SSLConfig{
					CaCert:      String(""),
					CaCertBytes: String(""),
					CaPath:      String(""),
					Cert:        String(""),
					Enabled:     Bool(true),
					Key:         String(""),
					ServerName:  String(""),
					Verify:      Bool(true),
				},
				Token: String(""),
				Transport: &TransportConfig{
					DialKeepAlive:       TimeDuration(DefaultDialKeepAlive),
					DialTimeout:         TimeDuration(DefaultDialTimeout),
					DisableKeepAlives:   Bool(false),
					IdleConnTimeout:     TimeDuration(DefaultIdleConnTimeout),
					MaxIdleConns:        Int(20),
					MaxIdleConnsPerHost: Int(5),
					MaxConnsPerHost:     Int(100),
					TLSHandshakeTimeout: TimeDuration(DefaultTLSHandshakeTimeout),
				},
				UnwrapToken:                Bool(DefaultOpenBaoUnwrapToken),
				DefaultLeaseDuration:       TimeDuration(DefaultOpenBaoLeaseDuration),
				LeaseRenewalThreshold:      Float64(DefaultLeaseRenewalThreshold),
				K8SAuthRoleName:            String(""),
				K8SServiceAccountTokenPath: String(DefaultK8SServiceAccountTokenPath),
				K8SServiceAccountToken:     String(""),
				K8SServiceMountPath:        String(DefaultK8SServiceMountPath),
			},
		},
		{
			"with_ssl_config",
			nil,
			&OpenBaoConfig{
				Address: String("address"),
				SSL: &SSLConfig{
					CaCert:      String("ca_cert"),
					CaCertBytes: String("ca_cert_bytes"),
					CaPath:      String("ca_path"),
					Cert:        String("cert"),
					Enabled:     Bool(false),
					Key:         String("key"),
					ServerName:  String("server_name"),
					Verify:      Bool(false),
				},
			},
			&OpenBaoConfig{
				Address:    String("address"),
				Enabled:    Bool(true),
				Namespace:  String(""),
				RenewToken: Bool(false),
				Retry: &RetryConfig{
					Backoff:    TimeDuration(DefaultRetryBackoff),
					MaxBackoff: TimeDuration(DefaultRetryMaxBackoff),
					Enabled:    Bool(true),
					Attempts:   Int(DefaultRetryAttempts),
				},
				SSL: &SSLConfig{
					CaCert:      String("ca_cert"),
					CaCertBytes: String("ca_cert_bytes"),
					CaPath:      String("ca_path"),
					Cert:        String("cert"),
					Enabled:     Bool(false),
					Key:         String("key"),
					ServerName:  String("server_name"),
					Verify:      Bool(false),
				},
				Token: String(""),
				Transport: &TransportConfig{
					DialKeepAlive:       TimeDuration(DefaultDialKeepAlive),
					DialTimeout:         TimeDuration(DefaultDialTimeout),
					DisableKeepAlives:   Bool(false),
					IdleConnTimeout:     TimeDuration(DefaultIdleConnTimeout),
					MaxIdleConns:        Int(DefaultMaxIdleConns),
					MaxIdleConnsPerHost: Int(DefaultMaxIdleConnsPerHost),
					MaxConnsPerHost:     Int(DefaultMaxConnsPerHost),
					TLSHandshakeTimeout: TimeDuration(DefaultTLSHandshakeTimeout),
				},
				UnwrapToken:                Bool(DefaultOpenBaoUnwrapToken),
				DefaultLeaseDuration:       TimeDuration(DefaultOpenBaoLeaseDuration),
				LeaseRenewalThreshold:      Float64(DefaultLeaseRenewalThreshold),
				K8SAuthRoleName:            String(""),
				K8SServiceAccountTokenPath: String(DefaultK8SServiceAccountTokenPath),
				K8SServiceAccountToken:     String(""),
				K8SServiceMountPath:        String(DefaultK8SServiceMountPath),
			},
		},
		{
			"with_ssl_config_env",
			map[string]string{
				api.EnvVaultCACert:        "ca_cert",
				api.EnvVaultCACertBytes:   "ca_cert_bytes",
				api.EnvVaultCAPath:        "ca_path",
				api.EnvVaultClientCert:    "cert",
				api.EnvVaultClientKey:     "key",
				api.EnvVaultTLSServerName: "server_name",
				api.EnvVaultSkipVerify:    "true",
			},
			&OpenBaoConfig{
				Address: String("address"),
			},
			&OpenBaoConfig{
				Address:    String("address"),
				Enabled:    Bool(true),
				Namespace:  String(""),
				RenewToken: Bool(false),
				Retry: &RetryConfig{
					Backoff:    TimeDuration(DefaultRetryBackoff),
					MaxBackoff: TimeDuration(DefaultRetryMaxBackoff),
					Enabled:    Bool(true),
					Attempts:   Int(DefaultRetryAttempts),
				},
				SSL: &SSLConfig{
					CaCert:      String("ca_cert"),
					CaCertBytes: String("ca_cert_bytes"),
					CaPath:      String("ca_path"),
					Cert:        String("cert"),
					Enabled:     Bool(true),
					Key:         String("key"),
					ServerName:  String("server_name"),
					Verify:      Bool(false),
				},
				Token: String(""),
				Transport: &TransportConfig{
					DialKeepAlive:       TimeDuration(DefaultDialKeepAlive),
					DialTimeout:         TimeDuration(DefaultDialTimeout),
					DisableKeepAlives:   Bool(false),
					IdleConnTimeout:     TimeDuration(DefaultIdleConnTimeout),
					MaxIdleConns:        Int(DefaultMaxIdleConns),
					MaxIdleConnsPerHost: Int(DefaultMaxIdleConnsPerHost),
					MaxConnsPerHost:     Int(DefaultMaxConnsPerHost),
					TLSHandshakeTimeout: TimeDuration(DefaultTLSHandshakeTimeout),
				},
				UnwrapToken:                Bool(DefaultOpenBaoUnwrapToken),
				DefaultLeaseDuration:       TimeDuration(DefaultOpenBaoLeaseDuration),
				LeaseRenewalThreshold:      Float64(DefaultLeaseRenewalThreshold),
				K8SAuthRoleName:            String(""),
				K8SServiceAccountTokenPath: String(DefaultK8SServiceAccountTokenPath),
				K8SServiceAccountToken:     String(""),
				K8SServiceMountPath:        String(DefaultK8SServiceMountPath),
			},
		},
		{
			"with_default_lease_duration",
			nil,
			&OpenBaoConfig{
				Address:              String("address"),
				DefaultLeaseDuration: TimeDuration(1 * time.Minute),
			},
			&OpenBaoConfig{
				Address:    String("address"),
				Enabled:    Bool(true),
				Namespace:  String(""),
				RenewToken: Bool(false),
				Retry: &RetryConfig{
					Backoff:    TimeDuration(DefaultRetryBackoff),
					MaxBackoff: TimeDuration(DefaultRetryMaxBackoff),
					Enabled:    Bool(true),
					Attempts:   Int(DefaultRetryAttempts),
				},
				SSL: &SSLConfig{
					CaCert:      String(""),
					CaCertBytes: String(""),
					CaPath:      String(""),
					Cert:        String(""),
					Enabled:     Bool(true),
					Key:         String(""),
					ServerName:  String(""),
					Verify:      Bool(true),
				},
				Token: String(""),
				Transport: &TransportConfig{
					DialKeepAlive:       TimeDuration(DefaultDialKeepAlive),
					DialTimeout:         TimeDuration(DefaultDialTimeout),
					DisableKeepAlives:   Bool(false),
					IdleConnTimeout:     TimeDuration(DefaultIdleConnTimeout),
					MaxIdleConns:        Int(DefaultMaxIdleConns),
					MaxIdleConnsPerHost: Int(DefaultMaxIdleConnsPerHost),
					MaxConnsPerHost:     Int(DefaultMaxConnsPerHost),
					TLSHandshakeTimeout: TimeDuration(DefaultTLSHandshakeTimeout),
				},
				UnwrapToken:                Bool(DefaultOpenBaoUnwrapToken),
				DefaultLeaseDuration:       TimeDuration(1 * time.Minute),
				LeaseRenewalThreshold:      Float64(DefaultLeaseRenewalThreshold),
				K8SAuthRoleName:            String(""),
				K8SServiceAccountTokenPath: String(DefaultK8SServiceAccountTokenPath),
				K8SServiceAccountToken:     String(""),
				K8SServiceMountPath:        String(DefaultK8SServiceMountPath),
			},
		},
		{
			"with_lease_renewal_threshold",
			nil,
			&OpenBaoConfig{
				Address:               String("address"),
				LeaseRenewalThreshold: Float64(0.70),
			},
			&OpenBaoConfig{
				Address:    String("address"),
				Enabled:    Bool(true),
				Namespace:  String(""),
				RenewToken: Bool(false),
				Retry: &RetryConfig{
					Backoff:    TimeDuration(DefaultRetryBackoff),
					MaxBackoff: TimeDuration(DefaultRetryMaxBackoff),
					Enabled:    Bool(true),
					Attempts:   Int(DefaultRetryAttempts),
				},
				SSL: &SSLConfig{
					CaCert:      String(""),
					CaCertBytes: String(""),
					CaPath:      String(""),
					Cert:        String(""),
					Enabled:     Bool(true),
					Key:         String(""),
					ServerName:  String(""),
					Verify:      Bool(true),
				},
				Token: String(""),
				Transport: &TransportConfig{
					DialKeepAlive:       TimeDuration(DefaultDialKeepAlive),
					DialTimeout:         TimeDuration(DefaultDialTimeout),
					DisableKeepAlives:   Bool(false),
					IdleConnTimeout:     TimeDuration(DefaultIdleConnTimeout),
					MaxIdleConns:        Int(DefaultMaxIdleConns),
					MaxIdleConnsPerHost: Int(DefaultMaxIdleConnsPerHost),
					MaxConnsPerHost:     Int(DefaultMaxConnsPerHost),
					TLSHandshakeTimeout: TimeDuration(DefaultTLSHandshakeTimeout),
				},
				UnwrapToken:                Bool(DefaultOpenBaoUnwrapToken),
				DefaultLeaseDuration:       TimeDuration(DefaultOpenBaoLeaseDuration),
				LeaseRenewalThreshold:      Float64(0.70),
				K8SAuthRoleName:            String(""),
				K8SServiceAccountTokenPath: String(DefaultK8SServiceAccountTokenPath),
				K8SServiceAccountToken:     String(""),
				K8SServiceMountPath:        String(DefaultK8SServiceMountPath),
			},
		},
		{
			"with_k8s_settings",
			nil,
			&OpenBaoConfig{
				K8SAuthRoleName:            String("K8SAuthRoleName"),
				K8SServiceAccountTokenPath: String("K8SServiceAccountTokenPath"),
				K8SServiceAccountToken:     String("K8SServiceAccountToken"),
				K8SServiceMountPath:        String("K8SServiceMountPath"),
			},
			&OpenBaoConfig{
				Address:    String(""),
				Enabled:    Bool(false),
				Namespace:  String(""),
				RenewToken: Bool(false),
				Retry: &RetryConfig{
					Backoff:    TimeDuration(DefaultRetryBackoff),
					MaxBackoff: TimeDuration(DefaultRetryMaxBackoff),
					Enabled:    Bool(true),
					Attempts:   Int(DefaultRetryAttempts),
				},
				SSL: &SSLConfig{
					CaCert:      String(""),
					CaCertBytes: String(""),
					CaPath:      String(""),
					Cert:        String(""),
					Enabled:     Bool(true),
					Key:         String(""),
					ServerName:  String(""),
					Verify:      Bool(true),
				},
				Token: String(""),
				Transport: &TransportConfig{
					DialKeepAlive:       TimeDuration(DefaultDialKeepAlive),
					DialTimeout:         TimeDuration(DefaultDialTimeout),
					DisableKeepAlives:   Bool(false),
					IdleConnTimeout:     TimeDuration(DefaultIdleConnTimeout),
					MaxIdleConns:        Int(DefaultMaxIdleConns),
					MaxIdleConnsPerHost: Int(DefaultMaxIdleConnsPerHost),
					MaxConnsPerHost:     Int(DefaultMaxConnsPerHost),
					TLSHandshakeTimeout: TimeDuration(DefaultTLSHandshakeTimeout),
				},
				UnwrapToken:                Bool(DefaultOpenBaoUnwrapToken),
				DefaultLeaseDuration:       TimeDuration(DefaultOpenBaoLeaseDuration),
				LeaseRenewalThreshold:      Float64(0.90),
				K8SAuthRoleName:            String("K8SAuthRoleName"),
				K8SServiceAccountTokenPath: String("K8SServiceAccountTokenPath"),
				K8SServiceAccountToken:     String("K8SServiceAccountToken"),
				K8SServiceMountPath:        String("K8SServiceMountPath"),
			},
		},
	}

	for i, tc := range cases {
		t.Run(fmt.Sprintf("%d_%s", i, tc.name), func(t *testing.T) {
			if tc.env != nil {
				for k, v := range tc.env {
					t.Setenv(k, v)
				}
			}
			tc.i.Finalize()
			if !reflect.DeepEqual(tc.r, tc.i) {
				t.Errorf("\nexp: %#v\nact: %#v", tc.r, tc.i)
			}
		})
	}
}

func TestOpenBaoConfig_TokenRenew(t *testing.T) {
	cases := []struct {
		name   string
		act    *OpenBaoConfig
		exp    *OpenBaoConfig
		fields []string
	}{
		{
			"base_renew",
			&OpenBaoConfig{},
			&OpenBaoConfig{
				RenewToken: Bool(false),
			},
			[]string{"RenewToken"},
		},
		{
			"base_renew_w_token",
			&OpenBaoConfig{
				Token: String("a-token"),
			},
			&OpenBaoConfig{
				RenewToken: Bool(true),
			},
			[]string{"RenewToken"},
		},
		{
			"token_file_w_no_renew",
			&OpenBaoConfig{
				OpenBaoAgentTokenFile: String("foo"),
			},
			&OpenBaoConfig{
				OpenBaoAgentTokenFile: String("foo"),
				RenewToken:            Bool(false),
			},
			[]string{"RenewToken"},
		},
		{
			"token_file_w_renew",
			&OpenBaoConfig{
				OpenBaoAgentTokenFile: String("foo"),
				RenewToken:            Bool(true),
			},
			&OpenBaoConfig{
				OpenBaoAgentTokenFile: String("foo"),
				RenewToken:            Bool(true),
			},
			[]string{"RenewToken"},
		},
	}
	for i, tc := range cases {
		t.Run(fmt.Sprintf("%d_%s", i, tc.name), func(t *testing.T) {
			tc.act.Finalize()
			for _, f := range tc.fields {
				av := reflect.Indirect(reflect.ValueOf(*tc.act).FieldByName(f))
				ev := reflect.Indirect(reflect.ValueOf(*tc.exp).FieldByName(f))
				switch av.Kind() {
				case reflect.Bool:
					if ev.Bool() != av.Bool() {
						t.Errorf("\nfield:%s\nexp: %#v\nact: %#v", f, ev, av)
					}
				}
			}
		})
	}
}

func TestOpenBaoConfig_Merge_TLSConfig(t *testing.T) {
	t.Parallel()

	tlsConfig1 := &tls.Config{InsecureSkipVerify: true}
	tlsConfig2 := &tls.Config{InsecureSkipVerify: false}

	cases := []struct {
		name string
		a    *OpenBaoConfig
		b    *OpenBaoConfig
		r    *OpenBaoConfig
	}{
		{
			"nil_a",
			nil,
			&OpenBaoConfig{TLSConfig: tlsConfig1},
			&OpenBaoConfig{TLSConfig: tlsConfig1},
		},
		{
			"nil_b",
			&OpenBaoConfig{TLSConfig: tlsConfig1},
			nil,
			&OpenBaoConfig{TLSConfig: tlsConfig1},
		},
		{
			"nil_both",
			nil,
			nil,
			nil,
		},
		{
			"empty",
			&OpenBaoConfig{},
			&OpenBaoConfig{},
			&OpenBaoConfig{},
		},
		{
			"tlsconfig_overrides",
			&OpenBaoConfig{TLSConfig: tlsConfig1},
			&OpenBaoConfig{TLSConfig: tlsConfig2},
			&OpenBaoConfig{TLSConfig: tlsConfig2},
		},
		{
			"tlsconfig_empty",
			&OpenBaoConfig{TLSConfig: tlsConfig1},
			&OpenBaoConfig{},
			&OpenBaoConfig{TLSConfig: tlsConfig1},
		},
		{
			"tlsconfig_empty_one",
			&OpenBaoConfig{},
			&OpenBaoConfig{TLSConfig: tlsConfig1},
			&OpenBaoConfig{TLSConfig: tlsConfig1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := tc.a.Merge(tc.b)
			if tc.r == nil {
				if r != nil {
					t.Errorf("\nexp: %#v\nact: %#v", tc.r, r)
				}
			} else {
				if !reflect.DeepEqual(r.TLSConfig, tc.r.TLSConfig) {
					t.Errorf("\nexp: %#v\nact: %#v", tc.r.TLSConfig, r.TLSConfig)
				}
			}
		})
	}
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
