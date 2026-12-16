// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package config

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

func TestMisoConfig_Copy(t *testing.T) {
	cases := []struct {
		name string
		a    *MisoConfig
	}{
		{
			"nil",
			nil,
		},
		{
			"empty",
			&MisoConfig{},
		},
		{
			"same_enabled",
			&MisoConfig{
				Address:   String("1.2.3.4"),
				Namespace: String("foo"),
				Auth:      &AuthConfig{Enabled: Bool(true)},
				Retry:     &RetryConfig{Enabled: Bool(true)},
				SSL:       &SSLConfig{Enabled: Bool(true)},
				Token:     String("abcd1234"),
				TokenFile: String("/a/very/secret/path"),
				Transport: &TransportConfig{
					DialKeepAlive: TimeDuration(20 * time.Second),
				},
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

func TestMisoConfig_Merge(t *testing.T) {
	cases := []struct {
		name string
		a    *MisoConfig
		b    *MisoConfig
		r    *MisoConfig
	}{
		{
			"nil_a",
			nil,
			&MisoConfig{},
			&MisoConfig{},
		},
		{
			"nil_b",
			&MisoConfig{},
			nil,
			&MisoConfig{},
		},
		{
			"nil_both",
			nil,
			nil,
			nil,
		},
		{
			"empty",
			&MisoConfig{},
			&MisoConfig{},
			&MisoConfig{},
		},
		{
			"address_overrides",
			&MisoConfig{Address: String("same")},
			&MisoConfig{Address: String("different")},
			&MisoConfig{Address: String("different")},
		},
		{
			"address_empty_one",
			&MisoConfig{Address: String("same")},
			&MisoConfig{},
			&MisoConfig{Address: String("same")},
		},
		{
			"address_empty_two",
			&MisoConfig{},
			&MisoConfig{Address: String("same")},
			&MisoConfig{Address: String("same")},
		},
		{
			"address_same",
			&MisoConfig{Address: String("same")},
			&MisoConfig{Address: String("same")},
			&MisoConfig{Address: String("same")},
		},
		{
			"namespace_overrides",
			&MisoConfig{Namespace: String("foo")},
			&MisoConfig{Namespace: String("bar")},
			&MisoConfig{Namespace: String("bar")},
		},
		{
			"namespace_empty_one",
			&MisoConfig{Namespace: String("foo")},
			&MisoConfig{},
			&MisoConfig{Namespace: String("foo")},
		},
		{
			"namespace_empty_two",
			&MisoConfig{},
			&MisoConfig{Namespace: String("bar")},
			&MisoConfig{Namespace: String("bar")},
		},
		{
			"namespace_same",
			&MisoConfig{Namespace: String("foo")},
			&MisoConfig{Namespace: String("foo")},
			&MisoConfig{Namespace: String("foo")},
		},
		{
			"auth_overrides",
			&MisoConfig{Auth: &AuthConfig{Enabled: Bool(true)}},
			&MisoConfig{Auth: &AuthConfig{Enabled: Bool(false)}},
			&MisoConfig{Auth: &AuthConfig{Enabled: Bool(false)}},
		},
		{
			"auth_empty_one",
			&MisoConfig{Auth: &AuthConfig{Enabled: Bool(true)}},
			&MisoConfig{},
			&MisoConfig{Auth: &AuthConfig{Enabled: Bool(true)}},
		},
		{
			"auth_empty_two",
			&MisoConfig{},
			&MisoConfig{Auth: &AuthConfig{Enabled: Bool(true)}},
			&MisoConfig{Auth: &AuthConfig{Enabled: Bool(true)}},
		},
		{
			"auth_same",
			&MisoConfig{Auth: &AuthConfig{Enabled: Bool(true)}},
			&MisoConfig{Auth: &AuthConfig{Enabled: Bool(true)}},
			&MisoConfig{Auth: &AuthConfig{Enabled: Bool(true)}},
		},
		{
			"retry_overrides",
			&MisoConfig{Retry: &RetryConfig{Enabled: Bool(true)}},
			&MisoConfig{Retry: &RetryConfig{Enabled: Bool(false)}},
			&MisoConfig{Retry: &RetryConfig{Enabled: Bool(false)}},
		},
		{
			"retry_empty_one",
			&MisoConfig{Retry: &RetryConfig{Enabled: Bool(true)}},
			&MisoConfig{},
			&MisoConfig{Retry: &RetryConfig{Enabled: Bool(true)}},
		},
		{
			"retry_empty_two",
			&MisoConfig{},
			&MisoConfig{Retry: &RetryConfig{Enabled: Bool(true)}},
			&MisoConfig{Retry: &RetryConfig{Enabled: Bool(true)}},
		},
		{
			"retry_same",
			&MisoConfig{Retry: &RetryConfig{Enabled: Bool(true)}},
			&MisoConfig{Retry: &RetryConfig{Enabled: Bool(true)}},
			&MisoConfig{Retry: &RetryConfig{Enabled: Bool(true)}},
		},
		{
			"ssl_overrides",
			&MisoConfig{SSL: &SSLConfig{Enabled: Bool(true)}},
			&MisoConfig{SSL: &SSLConfig{Enabled: Bool(false)}},
			&MisoConfig{SSL: &SSLConfig{Enabled: Bool(false)}},
		},
		{
			"ssl_empty_one",
			&MisoConfig{SSL: &SSLConfig{Enabled: Bool(true)}},
			&MisoConfig{},
			&MisoConfig{SSL: &SSLConfig{Enabled: Bool(true)}},
		},
		{
			"ssl_empty_two",
			&MisoConfig{},
			&MisoConfig{SSL: &SSLConfig{Enabled: Bool(true)}},
			&MisoConfig{SSL: &SSLConfig{Enabled: Bool(true)}},
		},
		{
			"ssl_same",
			&MisoConfig{SSL: &SSLConfig{Enabled: Bool(true)}},
			&MisoConfig{SSL: &SSLConfig{Enabled: Bool(true)}},
			&MisoConfig{SSL: &SSLConfig{Enabled: Bool(true)}},
		},
		{
			"token_overrides",
			&MisoConfig{Token: String("same")},
			&MisoConfig{Token: String("different")},
			&MisoConfig{Token: String("different")},
		},
		{
			"token_empty_one",
			&MisoConfig{Token: String("same")},
			&MisoConfig{},
			&MisoConfig{Token: String("same")},
		},
		{
			"token_empty_two",
			&MisoConfig{},
			&MisoConfig{Token: String("same")},
			&MisoConfig{Token: String("same")},
		},
		{
			"token_same",
			&MisoConfig{Token: String("same")},
			&MisoConfig{Token: String("same")},
			&MisoConfig{Token: String("same")},
		},
		{
			"token_file_overrides",
			&MisoConfig{TokenFile: String("same")},
			&MisoConfig{TokenFile: String("different")},
			&MisoConfig{TokenFile: String("different")},
		},
		{
			"token_file_empty_one",
			&MisoConfig{TokenFile: String("same")},
			&MisoConfig{},
			&MisoConfig{TokenFile: String("same")},
		},
		{
			"token_file_empty_two",
			&MisoConfig{},
			&MisoConfig{TokenFile: String("same")},
			&MisoConfig{TokenFile: String("same")},
		},
		{
			"token_file_same",
			&MisoConfig{TokenFile: String("same")},
			&MisoConfig{TokenFile: String("same")},
			&MisoConfig{TokenFile: String("same")},
		},
		{
			"transport_overrides",
			&MisoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(10 * time.Second)}},
			&MisoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(20 * time.Second)}},
			&MisoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(20 * time.Second)}},
		},
		{
			"transport_empty_one",
			&MisoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(10 * time.Second)}},
			&MisoConfig{},
			&MisoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(10 * time.Second)}},
		},
		{
			"transport_empty_two",
			&MisoConfig{},
			&MisoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(10 * time.Second)}},
			&MisoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(10 * time.Second)}},
		},
		{
			"transport_same",
			&MisoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(10 * time.Second)}},
			&MisoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(10 * time.Second)}},
			&MisoConfig{Transport: &TransportConfig{DialKeepAlive: TimeDuration(10 * time.Second)}},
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

func TestMisoConfig_Finalize(t *testing.T) {
	cases := []struct {
		name string
		i    *MisoConfig
		r    *MisoConfig
	}{
		{
			"empty",
			&MisoConfig{},
			&MisoConfig{
				Address:   String(""),
				Namespace: String(""),
				Auth: &AuthConfig{
					Enabled:  Bool(false),
					Username: String(""),
					Password: String(""),
				},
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
					Enabled:     Bool(false),
					Key:         String(""),
					ServerName:  String(""),
					Verify:      Bool(true),
				},
				Token:     String(""),
				TokenFile: String(""),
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
			},
		},
	}

	for i, tc := range cases {
		t.Run(fmt.Sprintf("%d_%s", i, tc.name), func(t *testing.T) {
			tc.i.Finalize()
			if !reflect.DeepEqual(tc.r, tc.i) {
				t.Errorf("\nexp: %#v\nact: %#v", tc.r, tc.i)
			}
		})
	}
}
