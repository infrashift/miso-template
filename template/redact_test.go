// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package template

import (
	"errors"
	"testing"

	dep "github.com/infrashift/miso-template/dependency"
	"github.com/stretchr/testify/require"
)

// render renders a template with the data of the brain.
func render(t *testing.T, b *Brain, text string) (string, error) {
	t.Helper()
	tpl, err := NewTemplate(&NewTemplateInput{Contents: text})
	require.NoError(t, err)
	result, err := tpl.Execute(&ExecuteInput{Brain: b})
	if err != nil {
		return "", err
	}
	return string(result.Output), nil
}

// secretBrain gives a brain that has the data of the path secret/a.
func secretBrain(t *testing.T, data map[string]any) (*Brain, dep.Dependency) {
	t.Helper()
	d, err := dep.NewOpenBaoReadQuery("secret/a")
	require.NoError(t, err)
	b := NewBrain()
	b.Remember(d, &dep.Secret{Data: data})
	return b, d
}

// TestRedact_longFirst checks that a short secret at the start of a long secret
// does not keep the end of the long one in the error.
func TestRedact_longFirst(t *testing.T) {
	b, d := secretBrain(t, map[string]any{"short": "abc", "long": "abcdefgh", "more": "abcdef"})
	var used dep.Set
	used.Add(d)
	// The order of a map is random, so one test is not enough.
	for range 100 {
		require.EqualError(t, redact(&used, b, errors.New("bad abcdefgh")), "bad [redacted]")
	}
}

// TestRedact_quoted checks a secret with a line end. An error contains it as
// a Go string, and the line end is then the two characters \n.
func TestRedact_quoted(t *testing.T) {
	b, _ := secretBrain(t, map[string]any{"key": "first\nsecond \"part\""})
	_, err := render(t, b, `{{ with secret "secret/a" }}{{ .Data.key | parseInt }}{{ end }}`)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "first")
	require.NotContains(t, err.Error(), "second")
	require.Contains(t, err.Error(), redactedText)
}

// TestQuery_notPair checks that the error for an incorrect argument does not
// contain the argument.
func TestQuery_notPair(t *testing.T) {
	for _, name := range []string{"secret", "pkiCert"} {
		_, err := render(t, nil, `{{ `+name+` "path" "ttl=1h" "hidden-value" }}`)
		require.ErrorContains(t, err, "argument 3: not a k=v pair")
	}
}

// TestQuery_noBrain checks that a template without a brain gives an error or an
// empty text, and not a panic.
func TestQuery_noBrain(t *testing.T) {
	text, err := render(t, nil, `{{ key "a" }}{{ (secret "a").Data.b }}`)
	require.NoError(t, err)
	require.Equal(t, "<no value>", text)
}

// TestQuery_wrongType checks data with an incorrect type.
func TestQuery_wrongType(t *testing.T) {
	d, err := dep.NewOpenBaoListQuery("secret")
	require.NoError(t, err)
	b := NewBrain()
	b.Remember(d, 1)
	_, err = render(t, b, `{{ secrets "secret" }}`)
	require.ErrorContains(t, err, "the data has the incorrect type int")
}
