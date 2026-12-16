// SPDX-License-Identifier: MPL-2.0

package config

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	cueerrors "cuelang.org/go/cue/errors"
	"github.com/mitchellh/mapstructure"

	"github.com/infrashift/miso-template/signals"
)

// schemaName is the name of the schema in the positions of CUE.
const schemaName = "schema.cue"

// schemaText is the CUE schema of a configuration file.
//
//go:embed schema.cue
var schemaText string // semscope: allow(NASA-P10-06) go:embed needs a package variable

// Parse reads the text of a configuration in CUE. JSON text is also CUE text. A
// key that is not in the schema is an error.
func Parse(s string) (*Config, error) {
	return parseNamed("config", s)
}

// parseNamed is Parse. The errors contain the name and the line of the text.
func parseNamed(name, text string) (*Config, error) {
	values, err := checkSchema(name, text)
	if err != nil {
		return nil, err
	}

	var c Config
	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		DecodeHook: mapstructure.ComposeDecodeHookFunc(
			stringToCommandFunc(),
			StringToFileModeFunc(),
			signals.StringToSignalFunc(),
			StringToWaitDurationHookFunc(),
			mapstructure.StringToTimeDurationHookFunc(),
		),
		ErrorUnused: true,
		Result:      &c,
	})
	if err != nil {
		return nil, fmt.Errorf("make the config decoder: %w", err)
	}
	if err := decoder.Decode(values); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return &c, nil
}

// checkSchema compiles the text, compares it with the schema and gives its
// values. Each value must be concrete.
func checkSchema(name, text string) (map[string]any, error) {
	ctx := cuecontext.New()
	schema := ctx.CompileString(schemaText, cue.Filename(schemaName))
	if err := schema.Err(); err != nil {
		return nil, fmt.Errorf("the schema of the configuration is not correct: %w", err)
	}
	value := ctx.CompileString(text, cue.Filename(name))
	if err := value.Err(); err != nil {
		return nil, cueError(err)
	}
	value = schema.LookupPath(cue.ParsePath("#Config")).Unify(value)
	if err := value.Validate(cue.Concrete(true), cue.Final()); err != nil {
		return nil, cueError(err)
	}
	values := make(map[string]any)
	if err := value.Decode(&values); err != nil {
		return nil, cueError(err)
	}
	return values, nil
}

// cueError gives an error with all the problems and their positions in the
// configuration. It removes the positions in the schema, because they do not help
// an operator.
func cueError(err error) error {
	lines := strings.Split(strings.TrimSpace(cueerrors.Details(err, nil)), "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), schemaName+":") {
			continue
		}
		kept = append(kept, strings.ReplaceAll(line, "#Config.", ""))
	}
	return errors.New(strings.Join(kept, "\n"))
}

// stringToCommandFunc accepts a text for a command. The text is one command for
// the shell.
func stringToCommandFunc() mapstructure.DecodeHookFunc {
	return func(from, to reflect.Type, data any) (any, error) {
		if from.Kind() != reflect.String || to != reflect.TypeOf(commandList{}) {
			return data, nil
		}
		return []any{data}, nil
	}
}

// isConfigFile reports that the program reads the file. A file with HCL is an
// error, so the program does not ignore an old configuration.
func isConfigFile(path string) (bool, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".cue", ".json":
		return true, nil
	case ".hcl":
		return false, fmt.Errorf("%s: the program does not read HCL. Change the file to CUE: see docs/configuration.md", path)
	default:
		return false, nil
	}
}

// readConfig reads one configuration file.
func readConfig(path string) (*Config, error) {
	text, err := os.ReadFile(path) //nolint:gosec // G304: the operator gives the path.
	if err != nil {
		return nil, fmt.Errorf("from file: %w", err)
	}
	return parseNamed(path, string(text))
}
