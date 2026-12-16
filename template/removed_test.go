// SPDX-License-Identifier: MPL-2.0

package template

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestRemovedFunctions shows that a template that calls a removed function
// gives an error (ADR-0004, ADR-0007).
func TestRemovedFunctions(t *testing.T) {
	removed := []string{
		"nomadService", "nomadServices",
		"nomadVar", "nomadVarExists", "nomadVarList", "nomadVarListSafe",
		"exportedServices", "importedServices",
	}
	for _, name := range removed {
		t.Run(name, func(t *testing.T) {
			tpl, err := NewTemplate(&NewTemplateInput{Contents: `{{ ` + name + ` "a" }}`})
			require.NoError(t, err)
			_, err = tpl.Execute(&ExecuteInput{Brain: NewBrain()})
			require.ErrorContains(t, err, `function "`+name+`" not defined`)
		})
	}
}
