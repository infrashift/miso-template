// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"bytes"
	"encoding/gob"
	"testing"

	"github.com/stretchr/testify/require"
)

// Each query must have the methods of a Dependency.
var (
	_ Dependency = (*CatalogDatacentersQuery)(nil)
	_ Dependency = (*CatalogNodeQuery)(nil)
	_ Dependency = (*CatalogNodesQuery)(nil)
	_ Dependency = (*CatalogServiceQuery)(nil)
	_ Dependency = (*CatalogServicesQuery)(nil)
	_ Dependency = (*ConnectCAQuery)(nil)
	_ Dependency = (*ConnectLeafQuery)(nil)
	_ Dependency = (*FileQuery)(nil)
	_ Dependency = (*HealthServiceQuery)(nil)
	_ Dependency = (*KVGetQuery)(nil)
	_ Dependency = (*KVKeysQuery)(nil)
	_ Dependency = (*KVListQuery)(nil)
	_ Dependency = (*ListPartitionsQuery)(nil)
	_ Dependency = (*ListPeeringQuery)(nil)
	_ Dependency = (*OpenBaoAgentTokenQuery)(nil)
	_ Dependency = (*OpenBaoListQuery)(nil)
	_ Dependency = (*OpenBaoPKIQuery)(nil)
	_ Dependency = (*OpenBaoReadQuery)(nil)
	_ Dependency = (*OpenBaoTokenQuery)(nil)
	_ Dependency = (*OpenBaoWriteQuery)(nil)
)

// cast gives the value with the type T. The test stops if the type is different.
func cast[T any](t *testing.T, value any) T {
	t.Helper()
	typed, ok := value.(T)
	require.True(t, ok, "the type is %T", value)
	return typed
}

// In the deduplication mode, the program writes the data of the dependencies
// with gob. Gob must know each type that a shared dependency gives.
func TestSharedTypes(t *testing.T) {
	RegisterTypes()
	for _, data := range []any{
		"text",
		[]string{"a"},
		[]*CatalogService{{Node: "a"}},
		[]*CatalogSnippet{{Name: "a"}},
		[]*HealthService{{Name: "a"}},
		[]*KeyPair{{Key: "a"}},
		[]*Node{{Node: "a"}},
		[]*Partition{{Name: "a"}},
	} {
		var out bytes.Buffer
		require.NoError(t, gob.NewEncoder(&out).Encode(map[string]any{"key": data}), "%T", data)
		var got map[string]any
		require.NoError(t, gob.NewDecoder(&out).Decode(&got), "%T", data)
		require.Equal(t, data, got["key"])
	}
}
