// SPDX-License-Identifier: MPL-2.0

package config

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/require"
)

// The schema and the Go types must have the same keys.
func TestSchema_keys(t *testing.T) {
	schema := cuecontext.New().CompileString(schemaText)
	require.NoError(t, schema.Err())
	compareKeys(t, "config", schema.LookupPath(cue.ParsePath("#Config")), reflect.TypeOf(Config{}))
}

func compareKeys(t *testing.T, path string, schema cue.Value, typ reflect.Type) {
	t.Helper()
	// The schema of "wait" also accepts a text.
	if op, parts := cue.Dereference(schema).Expr(); op == cue.OrOp {
		schema = parts[len(parts)-1]
	}
	if schema.IncompleteKind() == cue.ListKind {
		schema = schema.LookupPath(cue.MakePath(cue.AnyIndex))
	}

	inSchema := map[string]cue.Value{}
	fields, err := schema.Fields(cue.Optional(true))
	require.NoError(t, err, path)
	for fields.Next() {
		inSchema[fields.Selector().Unquoted()] = fields.Value()
	}

	inGo := map[string]bool{}
	for i := range typ.NumField() {
		field := typ.Field(i)
		key := field.Tag.Get("mapstructure")
		require.NotEmpty(t, key, "%s.%s has no key", path, field.Name)
		if key == "-" {
			continue
		}
		inGo[key] = true
		sub := structType(field.Type)
		if value, ok := inSchema[key]; ok && sub != nil {
			compareKeys(t, path+"."+key, value, sub)
		}
	}
	require.Equal(t, sortedKeys(inGo), sortedKeys(inSchema), path)
}

// structType gives the configuration type that a field contains, or nil.
func structType(typ reflect.Type) reflect.Type {
	for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Slice {
		typ = typ.Elem()
	}
	if typ.Kind() == reflect.Struct && typ.PkgPath() == reflect.TypeOf(Config{}).PkgPath() {
		return typ
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func TestParse_errors(t *testing.T) {
	cases := []struct{ name, text, want string }{
		{"an unknown key", "log_level: \"info\"\nlog_levl: \"info\"", "log_levl: field not allowed"},
		{"an unknown key in a list", `template: [{sorce: "a"}]`, "template.0.sorce: field not allowed"},
		{"HCL", "miso {\n  address = \"a\"\n}", "config:1:6"},
		{"a block for the templates", `template: {source: "a"}`, "template"},
		{"a time without a unit", `exec: timeout: 30`, "exec.timeout"},
		{"a time that is not correct", `exec: timeout: "30x"`, "exec.timeout"},
		{"a mode as a number", `template: [{perms: 600}]`, "template.0.perms"},
		{"a mode that is not octal", `template: [{perms: "0680"}]`, "template.0.perms"},
		{"two values", "log_level: \"info\"\nlog_level: \"warn\"", "log_level: conflicting values"},
		{"no value", `log_level: string`, "log_level: incomplete value"},
		{"a variable without a value", `exec: env: custom: ["A"]`, "exec.env.custom.0"},
		{"a list", `[1]`, "conflicting values"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(tc.text)
			require.ErrorContains(t, err, tc.want)
		})
	}
}

func TestParse_values(t *testing.T) {
	c, err := Parse(`
import "strings"

_web: {
	user:  "web"
	perms: "0640"
}
let dir = "/etc/app"
wait: {enabled: true, min: "1h30m"}
exec: command: "echo a,b"
template: [
	for name in ["one", "two"] {_web, destination: "\(dir)/\(strings.ToUpper(name))"},
]
`)
	require.NoError(t, err)
	require.True(t, *c.Wait.Enabled)
	require.Equal(t, 90*time.Minute, *c.Wait.Min)
	require.Equal(t, commandList{"echo a,b"}, c.Exec.Command)
	require.Len(t, *c.Templates, 2)
	second := (*c.Templates)[1]
	require.Equal(t, "/etc/app/TWO", *second.Destination)
	require.Equal(t, os.FileMode(0o640), *second.Perms)

	c, err = Parse(`{"template": [{"contents": "a\/b é", "command": ["a", "b,c"]}]}`)
	require.NoError(t, err)
	require.Equal(t, "a/b é", *(*c.Templates)[0].Contents)
	require.Equal(t, commandList{"a", "b,c"}, (*c.Templates)[0].Command)
}

func TestFromPath_names(t *testing.T) {
	write := func(t *testing.T, files map[string]string) string {
		t.Helper()
		dir := t.TempDir()
		for name, text := range files {
			path := filepath.Join(dir, name)
			require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
			require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
		}
		return dir
	}

	dir := write(t, map[string]string{
		"a.cue":     `log_level: "info", template: [{source: "a"}]`,
		"b.json":    `{"log_level": "warn", "template": [{"source": "b"}]}`,
		"sub/c.cue": `template: [{source: "c"}]`,
		"README.md": `this is not a configuration`,
	})
	c, err := FromPath(dir, nil)
	require.NoError(t, err)
	require.Equal(t, "warn", *c.LogLevel)
	require.Len(t, *c.Templates, 3)

	_, err = FromPath(filepath.Join(dir, "README.md"), nil)
	require.ErrorContains(t, err, ".cue or .json")

	dir = write(t, map[string]string{"a.cue": ``, "old.hcl": `log_level = "info"`})
	_, err = FromPath(dir, nil)
	require.ErrorContains(t, err, "does not read HCL")

	dir = write(t, map[string]string{"a.cue": "\nmizo: {}"})
	_, err = FromPath(dir, nil)
	require.ErrorContains(t, err, filepath.Join(dir, "a.cue")+":2:1")
	require.False(t, strings.Contains(err.Error(), "schema.cue"), err)
}
