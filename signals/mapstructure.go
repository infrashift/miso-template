// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package signals

import (
	"os"
	"reflect"

	"github.com/mitchellh/mapstructure"
)

// StringToSignalFunc changes a text to a signal when mapstructure decodes a
// configuration. An empty text gives SIGNULL.
func StringToSignalFunc() mapstructure.DecodeHookFunc {
	return func(_, to reflect.Type, data any) (any, error) {
		text, ok := data.(string)
		if !ok || to != reflect.TypeFor[os.Signal]() {
			return data, nil
		}
		if text == "" {
			return SIGNULL, nil
		}
		return Parse(text)
	}
}
