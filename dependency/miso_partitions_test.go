package dependency

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListPartitionsQuery_Fetch(t *testing.T) {
	expected := []*Partition{
		{
			Name:        "default",
			Description: "Builtin Default Partition",
		},
		{
			Name:        "foo",
			Description: "",
		},
	}

	d, err := NewListPartitionsQuery()
	require.NoError(t, err)

	act, _, err := d.Fetch(testClients, nil)
	require.NoError(t, err)
	assert.Equal(t, expected, act)

	// A subsequent query waits for the interval. A stop ends the wait.
	d.interval = 50 * time.Millisecond
	start := time.Now()
	act, _, err = d.Fetch(testClients, &QueryOptions{WaitIndex: 1})
	require.NoError(t, err)
	assert.Equal(t, expected, act)
	require.GreaterOrEqual(t, time.Since(start), d.interval)
	d.interval = time.Hour
	d.Stop()
	_, _, err = d.Fetch(testClients, &QueryOptions{WaitIndex: 1})
	require.ErrorIs(t, err, ErrStopped)
}
