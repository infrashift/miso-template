// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package template

import (
	"math"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestMergeMap_keepsSource checks that a template does not change the data of a
// secret. All the templates use the same data.
func TestMergeMap_keepsSource(t *testing.T) {
	b, _ := secretBrain(t, map[string]any{"a": "old", "n": map[string]any{"x": "old"}})
	for _, text := range []string{
		`{{ mergeMapWithOverride .Data $new }}`,
		`{{ mergeMap .Data (parseJSON "{\"b\":1,\"n\":{\"y\":1}}") }}`,
		`{{ scratch.Set "m" .Data }}{{ scratch.MapSet "m" "a" "new" }}`,
		`{{ explodeMap (explodeMap .Data) }}`,
	} {
		_, err := render(t, b, `{{ $new := parseJSON "{\"a\":\"new\",\"n\":{\"x\":\"new\"}}" }}{{ with secret "secret/a" }}`+text+`{{ end }}`)
		require.NoError(t, err)
		after, err := render(t, b, `{{ with secret "secret/a" }}{{ .Data | toJSON }}{{ end }}`)
		require.NoError(t, err)
		require.JSONEq(t, `{"a":"old","n":{"x":"old"}}`, after, text)
	}
}

// TestLoop_break checks that a template that stops a loop leaves no goroutine.
func TestLoop_break(t *testing.T) {
	before := runtime.NumGoroutine()
	for range 50 {
		_, err := render(t, nil, `{{ range loop 5 }}{{ break }}{{ end }}`)
		require.NoError(t, err)
	}
	require.Eventually(t, func() bool { return runtime.NumGoroutine() <= before+5 }, time.Second, 10*time.Millisecond)
}

func TestLoop(t *testing.T) {
	text, err := render(t, nil, `{{ range $i, $v := loop 5 "7" }}{{ $i }}={{ $v }} {{ end }}{{ range loop 3 1 }}x{{ end }}`)
	require.NoError(t, err)
	require.Equal(t, "0=5 1=6 ", text)

	for _, limits := range [][]any{{}, {1, 2, 3}, {1.5}, {maxLoop + 1}, {int64(math.MinInt64), int64(math.MaxInt64)}, {uint64(math.MaxUint64)}} {
		_, err := loop(limits...)
		require.Error(t, err, "%v", limits)
	}
}

func TestIn_noValue(t *testing.T) {
	text, err := render(t, nil, `{{ in (parseJSON "[null,\"a\"]") (parseJSON "{}").x }} {{ in (parseJSON "[null,\"a\"]") "a" }}`)
	require.NoError(t, err)
	require.Equal(t, "false true", text)
}

// TestMath_largeUnsigned checks numbers that do not fit in an int64.
func TestMath_largeUnsigned(t *testing.T) {
	const large = uint64(math.MaxUint64)
	for _, tc := range []struct {
		act, exp any
	}{
		{first(minimum(1, large)), int64(1)},
		{first(minimum(large, 1)), int64(1)},
		{first(maximum(1, large)), large},
		{first(maximum(large, -1)), large},
		{first(maximum(2.5, 2)), 2.5},
		{first(subtract(uint(1), uint(3))), uint64(2)},
		{first(subtract(uint(3), 1)), int64(-2)},
		{first(divide(2.0, 5)), 2.5},
		{first(modulo(3, uint(5))), int64(2)},
	} {
		require.Equal(t, tc.exp, tc.act)
	}

	_, err := add(1, large)
	require.ErrorIs(t, err, errTooLarge)
	_, err = divide(0, 4)
	require.ErrorIs(t, err, errDivideByZero)
	_, err = modulo(uint(0), uint(4))
	require.ErrorIs(t, err, errDivideByZero)
	_, err = modulo(2, 4.5)
	require.Error(t, err)
	_, err = maximum("a", 4)
	require.Error(t, err)
}

// first gives the result, or the error if there is one.
func first(result any, err error) any {
	if err != nil {
		return err
	}
	return result
}

// TestPlugin_openOutput checks a plugin whose child keeps the output open. The
// program must not wait for the child.
func TestPlugin_openOutput(t *testing.T) {
	start := time.Now()
	text, err := runPlugin(10*time.Second, 100*time.Millisecond, "sh", []string{"-c", "sleep 8 & echo done"})
	require.NoError(t, err)
	require.Equal(t, "done", text)
	require.Less(t, time.Since(start), 5*time.Second)
}

func TestPlugin_timeout(t *testing.T) {
	start := time.Now()
	_, err := runPlugin(100*time.Millisecond, 100*time.Millisecond, "sh", []string{"-c", "sleep 8 & sleep 8"})
	require.ErrorContains(t, err, "did not finish in 100ms")
	require.Less(t, time.Since(start), 5*time.Second)

	_, err = runPlugin(time.Second, time.Second, "sh", []string{"-c", "echo text >&2; exit 3"})
	require.ErrorContains(t, err, "exit status 3")
	require.ErrorContains(t, err, "text")
}
