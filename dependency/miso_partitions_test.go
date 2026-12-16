package dependency

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	ListPartitionsQuerySleepTime = 50 * time.Millisecond
}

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
}
