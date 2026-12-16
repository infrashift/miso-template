// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"fmt"
	"math/rand"
	"testing"
	"time"

	"github.com/infrashift/openmiso/api"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewConnectLeafQuery(t *testing.T) {
	act := NewConnectLeafQuery("foo")
	act.stopCh = nil
	exp := &ConnectLeafQuery{service: "foo"}
	assert.Equal(t, exp, act)
}

func TestConnectLeafQuery_Fetch(t *testing.T) {
	// leaf tests require new/unique names to generate the certs correctly
	uniqueName := func(name string) string {
		return fmt.Sprintf("%s_%d", name, rand.Int31())
	}

	t.Run("empty-service", func(t *testing.T) {
		d := NewConnectLeafQuery("")

		_, _, err := d.Fetch(testClients, nil)
		prefix := "Unexpected response code: 500 (URI must be either"
		require.ErrorContains(t, err, prefix)
	})
	t.Run("with-service", func(t *testing.T) {
		name := uniqueName("foo")
		d := NewConnectLeafQuery(name)
		raw, _, err := d.Fetch(testClients, nil)
		if err != nil {
			t.Fatal(err)
		}
		cert := cast[*api.LeafCert](t, raw)
		if cert.Service != name {
			t.Fatalf("Unexpected service: %v", cert.Service)
		}
		if cert.CertPEM == "" {
			t.Fatal("Empty cert PEM")
		}
		if cert.ValidAfter.After(time.Now()) {
			t.Fatalf("Bad cert: (bad ValidAfter: %v)", cert.ValidAfter)
		}
		if cert.ValidBefore.Before(time.Now()) {
			t.Fatalf("Bad cert: (bad ValidBefore: %v)", cert.ValidBefore)
		}
	})
	t.Run("double-check", func(t *testing.T) {
		name := uniqueName("foo")
		d1 := NewConnectLeafQuery(name)
		raw1, _, err := d1.Fetch(testClients, nil)
		if err != nil {
			t.Fatal(err)
		}
		cert1 := cast[*api.LeafCert](t, raw1)
		d2 := NewConnectLeafQuery(name)
		raw2, _, err := d2.Fetch(testClients, nil)
		if err != nil {
			t.Fatal(err)
		}
		cert2 := cast[*api.LeafCert](t, raw2)
		if cert1.CertPEM != cert2.CertPEM {
			t.Fatalf("Certs should match:\n%v\n%v",
				cert1.CertPEM, cert2.CertPEM)
		}
	})
}

func TestConnectLeafQuery_String(t *testing.T) {
	cases := []struct {
		name    string
		service string
		exp     string
	}{
		{
			"empty",
			"",
			"connect.caleaf",
		},
		{
			"service",
			"foo",
			"connect.caleaf(foo)",
		},
	}

	for i, tc := range cases {
		t.Run(fmt.Sprintf("%d_%s", i, tc.name), func(t *testing.T) {
			d := NewConnectLeafQuery(tc.service)
			assert.Equal(t, tc.exp, d.String())
		})
	}
}
