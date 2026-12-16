// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package manager

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"

	"github.com/infrashift/miso-template/config"
)

// templateEnv gives the variables for the template function env. They have
// priority over the environment of the program.
func (r *Runner) templateEnv() []string {
	return append(connectionEnv(r.config), r.customEnv()...)
}

// commandEnv gives the environment of a command. The lists and pristine in the
// env block apply to the connection variables, but not to the variables in
// Runner.Env. A program that contains this package sets Runner.Env.
func (r *Runner) commandEnv(c *config.EnvConfig) []string {
	env := c.Copy()
	env.Custom = append(r.customEnv(), env.Custom...)
	return env.EnvWith(connectionEnv(r.config))
}

// customEnv gives the variables in Runner.Env, in the order of their names.
func (r *Runner) customEnv() []string {
	env := make([]string, 0, len(r.Env))
	for name, value := range r.Env {
		env = append(env, name+"="+value)
	}
	sort.Strings(env)
	return env
}

// connectionEnv gives the variables that configure the miso and bao commands in
// the same way as this program. The variables contain no credentials. A command
// can read a token from the environment of the program or from a token file.
func connectionEnv(c *config.Config) []string {
	miso, bao := c.Miso, c.OpenBao
	optional := []struct {
		name  string
		value *string
	}{
		{"MISO_HTTP_ADDR", miso.Address},
		{"MISO_HTTP_TOKEN_FILE", miso.TokenFile},
		{"BAO_ADDR", bao.Address},
		{"BAO_CLIENT_CERT", bao.SSL.Cert},
		{"BAO_CLIENT_KEY", bao.SSL.Key},
		{"BAO_CAPATH", bao.SSL.CaPath},
		{"BAO_CACERT", bao.SSL.CaCert},
		{"BAO_CACERT_BYTES", bao.SSL.CaCertBytes},
		{"BAO_TLS_SERVER_NAME", bao.SSL.ServerName},
	}
	env := []string{
		"MISO_HTTP_SSL=" + strconv.FormatBool(config.BoolVal(miso.SSL.Enabled)),
		"MISO_HTTP_SSL_VERIFY=" + strconv.FormatBool(config.BoolVal(miso.SSL.Verify)),
	}
	for _, v := range optional {
		if config.StringPresent(v.value) {
			env = append(env, v.name+"="+config.StringVal(v.value))
		}
	}
	if !config.BoolVal(bao.SSL.Verify) {
		env = append(env, "BAO_SKIP_VERIFY=true")
	}
	return env
}

// storePid writes the PID file.
func (r *Runner) storePid() error {
	path := config.StringVal(r.config.PidFile)
	if path == "" {
		return nil
	}

	log.Printf("[INFO] creating pid file at %q", path)

	// Other users and tools read the PID file, but only the owner can change it.
	if err := os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())), 0o644); err != nil { //nolint:gosec // G306: see above.
		return fmt.Errorf("runner: could not write pid file: %w", err)
	}
	return nil
}

// deletePid removes the PID file.
func (r *Runner) deletePid() error {
	path := config.StringVal(r.config.PidFile)
	if path == "" {
		return nil
	}

	log.Printf("[DEBUG] removing pid file at %q", path)

	stat, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("runner: could not remove pid file: %w", err)
	}
	if stat.IsDir() {
		return fmt.Errorf("runner: specified pid file path is directory")
	}

	err = os.Remove(path)
	if err != nil {
		return fmt.Errorf("runner: could not remove pid file: %w", err)
	}
	return nil
}
