package dependency

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/infrashift/openmiso/api"
	"github.com/stretchr/testify/require"

	"github.com/stretchr/testify/assert"
)

func TestListPeeringsQuery(t *testing.T) {
	cases := []struct {
		name string
		i    string
		exp  *ListPeeringQuery
		err  bool
	}{
		{
			"empty",
			"",
			&ListPeeringQuery{},
			false,
		},
		{
			"invalid query param (unsupported key)",
			"?unsupported=foo",
			nil,
			true,
		},
		{
			"peerings",
			"peerings",
			nil,
			true,
		},
		{
			"partition",
			"?partition=foo",
			&ListPeeringQuery{
				partition: "foo",
			},
			false,
		},
	}

	for i, tc := range cases {
		t.Run(fmt.Sprintf("%d_%s", i, tc.name), func(t *testing.T) {
			act, err := NewListPeeringQuery(tc.i)
			if (err != nil) != tc.err {
				t.Fatal(err)
			}

			if act != nil {
				act.stopCh = nil
			}

			assert.Equal(t, tc.exp, act)
		})
	}
}

func TestListPeeringsQuery_Fetch(t *testing.T) {
	// the peering generated has random IDs,
	// we can't assert on the full response,
	// we can assert on the peering names though.
	expectedPeerNames := []string{
		"bar",
		"foo",
	}

	p, err := NewListPeeringQuery("")
	if err != nil {
		t.Fatal(err)
	}

	res, meta, err := p.Fetch(testClients, nil)
	require.NoError(t, err)
	require.NotNil(t, res)
	peerNames := make([]string, 0, 2)
	for _, peering := range cast[[]*Peering](t, res) {
		peerNames = append(peerNames, peering.Name)
	}
	assert.Equal(t, expectedPeerNames, peerNames)

	client := testClients.Miso()
	// Start a query that waits for a change.
	type result struct {
		data any
		err  error
	}
	resultCh := make(chan result, 1)
	go func() {
		data, _, fetchErr := p.Fetch(testClients, &QueryOptions{WaitIndex: meta.LastIndex})
		resultCh <- result{data: data, err: fetchErr}
	}()

	request := api.PeeringGenerateTokenRequest{PeerName: "baz"}
	_, _, err = client.Peerings().GenerateToken(t.Context(), request, nil)
	require.NoError(t, err)
	t.Cleanup(func() {
		// The test context ends before this function starts.
		_, deleteErr := client.Peerings().Delete(context.Background(), request.PeerName, nil)
		assert.NoError(t, deleteErr)
	})

	select {
	case got := <-resultCh:
		require.NoError(t, got.err)
		require.Len(t, got.data, 3)
	case <-time.After(1 * time.Minute):
		t.Error("the query did not return after the change")
	}
}

func TestListPeeringsQuery_String(t *testing.T) {
	cases := []struct {
		name string
		i    string
		exp  string
	}{
		{
			"empty",
			"",
			"list.peerings",
		},
		{
			"partition",
			"?partition=foo",
			"list.peerings?partition=foo",
		},
	}

	for i, tc := range cases {
		t.Run(fmt.Sprintf("%d_%s", i, tc.name), func(t *testing.T) {
			d, err := NewListPeeringQuery(tc.i)
			if err != nil {
				t.Fatal(err)
			}
			str := d.String()
			assert.Equal(t, tc.exp, str)
		})
	}
}
