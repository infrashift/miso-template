// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"crypto/x509"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// A reload makes a new client set. It must use the new settings, not the
// settings of the first client set.
func TestClientSet_OpenBaoLease(t *testing.T) {
	first, second := NewClientSet(nil), NewClientSet(nil)
	require.Equal(t, DefaultOpenBaoLeaseDuration, first.OpenBaoLease().DefaultDuration)

	first.SetOpenBaoLease(OpenBaoLease{DefaultDuration: time.Minute, RenewalThreshold: .5})
	second.SetOpenBaoLease(OpenBaoLease{DefaultDuration: time.Hour, RenewalThreshold: .7})
	second.SetOpenBaoLease(OpenBaoLease{DefaultDuration: 2 * time.Hour, RenewalThreshold: .8})

	require.Equal(t, OpenBaoLease{DefaultDuration: time.Minute, RenewalThreshold: .5}, first.OpenBaoLease())
	require.Equal(t, OpenBaoLease{DefaultDuration: 2 * time.Hour, RenewalThreshold: .8}, second.OpenBaoLease())
}

func TestOpenBaoLease_WaitUsesTheSettings(t *testing.T) {
	lease := OpenBaoLease{DefaultDuration: time.Hour, RenewalThreshold: .5}
	wait, err := lease.wait(&Secret{}, testLog())
	require.NoError(t, err)
	require.InDelta(t, (30 * time.Minute).Seconds(), wait.Seconds(), (3*time.Minute).Seconds()+1)

	// A number with an incorrect type must not stop the program.
	wait, err = lease.wait(&Secret{LeaseDuration: 100, Data: map[string]any{
		"certificate": "x", "expiration": "tomorrow",
	}}, testLog())
	require.NoError(t, err)
	require.InDelta(t, 50, wait.Seconds(), 5.1)
}

func TestOpenBaoLease_RenewalStaysInTheLease(t *testing.T) {
	const runs = 1000
	lease := OpenBaoLease{RenewalThreshold: .99}
	for range runs {
		part := lease.renewalPart(leaseSpread)
		require.Greater(t, part, 0.0)
		require.Less(t, part, 1.0)
	}
}

// The renewal times of equal certificates must be different, so that many
// clients do not call OpenBao at the same time.
func TestGoodFor_SpreadsTheRenewals(t *testing.T) {
	const runs = 50
	start := time.Now()
	cert := &x509.Certificate{NotBefore: start, NotAfter: start.Add(1000 * time.Hour)}
	shortest, longest := 1000*time.Hour, time.Duration(0)
	for range runs {
		wait, ok := goodFor(cert, testLease())
		require.True(t, ok)
		shortest, longest = min(shortest, wait), max(longest, wait)
	}
	require.Greater(t, longest-shortest, time.Hour)
}

func TestRotationTTL(t *testing.T) {
	data := map[string]any{"rotation_period": json.Number("60"), "ttl": json.Number("0")}
	_, _, err := rotationTTL(&Secret{Data: data}, testLog())
	require.ErrorContains(t, err, "ttl=0")

	_, rotates, err := rotationTTL(&Secret{LeaseID: "a", Data: data}, testLog())
	require.NoError(t, err)
	require.False(t, rotates)
}
