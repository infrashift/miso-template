// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"testing"

	"github.com/infrashift/openmiso/api"
	"github.com/stretchr/testify/assert"
)

func TestConnectCAQuery_Fetch(t *testing.T) {
	d := NewConnectCAQuery()
	raw, _, err := d.Fetch(testClients, nil)
	assert.NoError(t, err)
	act := cast[[]*api.CARoot](t, raw)
	if assert.Len(t, act, 1) {
		ca := act[0]
		// Root CA name can vary
		valid := []string{"OpenMiso CA Root Cert", "OpenMiso CA Primary Cert"}
		assert.Contains(t, valid, ca.Name)
		assert.True(t, ca.Active)
		assert.NotEmpty(t, ca.RootCertPEM)
	}
}
