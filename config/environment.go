// SPDX-License-Identifier: MPL-2.0

package config

import (
	"log"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
)

// environment gives the settings that come from the user who starts the program.
// With the field disabled, it gives only the default values.
type environment struct {
	disabled bool
}

// text gives the value of the first variable that has one, or def.
func (e environment) text(def string, names ...string) *string {
	if e.disabled {
		return &def
	}
	for _, name := range names {
		if value := os.Getenv(name); value != "" {
			return String(strings.TrimSpace(value))
		}
	}
	return &def
}

// boolean gives the value of the variable, or def if the variable does not have the
// value true or false.
func (e environment) boolean(name string, def bool) *bool {
	value, err := strconv.ParseBool(*e.text("", name))
	if err != nil {
		return &def
	}
	return &value
}

// tokenFile gives the token that the command "bao login" wrote for the user. It is
// empty if there is no file.
func (e environment) tokenFile() *string {
	if e.disabled || homeDir() == "" {
		return String("")
	}
	return stringFromFile(filepath.Join(homeDir(), ".vault-token"))
}

// homeDir gives the home directory of the user. The result is empty if the user
// has none. A service can have no variable HOME.
func homeDir() string {
	if home := os.Getenv("HOME"); home != "" {
		return home
	}
	current, err := user.Current()
	if err != nil {
		log.Printf("[DEBUG] (config) the user has no home directory: %s", err)
		return ""
	}
	return current.HomeDir
}

// stringFromFile gives the contents of a file, or an empty text if the program
// cannot read it.
func stringFromFile(path string) *string {
	contents, err := os.ReadFile(path) //nolint:gosec // G304: the configuration gives the path.
	if err != nil {
		return String("")
	}
	return String(strings.TrimSpace(string(contents)))
}
