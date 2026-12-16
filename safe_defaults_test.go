// SPDX-License-Identifier: MPL-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	gatedio "github.com/hashicorp/go-gatedio"
)

// runTimeout is the maximum time of one run of the program in these tests.
const runTimeout = 10 * time.Second

// startCLI starts the program with a configuration. The channel gives the exit
// code.
func startCLI(t *testing.T, cfg string, args ...string) (*CLI, <-chan int, *gatedio.ByteBuffer) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.hcl")
	require.NoError(t, os.WriteFile(path, []byte(cfg), 0o600))

	out := gatedio.NewByteBuffer()
	cli := NewCLI(out, out)
	exit := make(chan int, 1)
	all := append([]string{"miso-template", "-miso-addr", testMiso.HTTPAddr, "-config", path}, args...)
	go func() { exit <- cli.Run(all) }()
	return cli, exit, out
}

// waitExit waits until the program stops, and compares the exit code.
func waitExit(t *testing.T, want int, exit <-chan int, out *gatedio.ByteBuffer) {
	t.Helper()
	select {
	case got := <-exit:
		require.Equal(t, want, got, out.String())
	case <-time.After(runTimeout):
		t.Fatalf("the program did not stop: %s", out.String())
	}
}

// runOnce runs the program in the once mode with one template, and gives the
// path of the rendered file.
func runOnce(t *testing.T, contents string, args ...string) string {
	t.Helper()
	dir := t.TempDir()
	source := filepath.Join(dir, "in.tpl")
	dest := filepath.Join(dir, "out")
	require.NoError(t, os.WriteFile(source, []byte(contents), 0o600))
	cfg := "template {\n  source = \"" + source + "\"\n  destination = \"" + dest + "\"\n}\n"
	_, exit, out := startCLI(t, cfg, append([]string{"-once"}, args...)...)
	waitExit(t, ExitCodeOK, exit, out)
	return dest
}

// A template that writes a second file must not write it before the data is
// there.
func TestSafe_writeToFile(t *testing.T) {
	testMiso.SetKVString(t, "safe/write", "DATA")
	side := func(t *testing.T) (string, string) {
		path := filepath.Join(t.TempDir(), "side")
		return path, `{{ key "safe/write" | writeToFile "` + path + `" "" "" "0600" "append,newline" }}x`
	}

	t.Run("one write with the data", func(t *testing.T) {
		path, contents := side(t)
		runOnce(t, contents)
		got := readFile(t, path)
		require.Equal(t, "DATA\n", got)
	})

	for _, option := range []string{"-dry", "-parse-only"} {
		t.Run("no write with "+option, func(t *testing.T) {
			path, contents := side(t)
			runOnce(t, contents, option)
			require.NoFileExists(t, path)
		})
	}
}

// A change of other data must not add the same text again.
func TestSafe_writeToFile_append(t *testing.T) {
	testMiso.SetKVString(t, "safe/append", "DATA")
	testMiso.SetKVString(t, "safe/other", "1")
	dir := t.TempDir()
	side, dest := filepath.Join(dir, "side"), filepath.Join(dir, "out")
	cfg := `template {
  contents = <<EOT
{{ key "safe/append" | writeToFile "` + side + `" "" "" "0600" "append,newline" }}{{ key "safe/other" }}
EOT
  destination = "` + dest + `"
}`
	cli, exit, out := startCLI(t, cfg)
	waitFor(t, dest, "1")
	testMiso.SetKVString(t, "safe/other", "2")
	waitFor(t, dest, "2")
	got := readFile(t, side)
	require.Equal(t, "DATA\n", got)

	testMiso.SetKVString(t, "safe/append", "MORE")
	waitFor(t, side, "DATA\nMORE")
	cli.stop()
	waitExit(t, ExitCodeOK, exit, out)
}

// readFile gives the contents of a file.
func readFile(t *testing.T, path string) string {
	t.Helper()
	contents, err := os.ReadFile(path) //nolint:gosec // G304: the test gives the path.
	require.NoError(t, err)
	return string(contents)
}

// waitFor waits until a file has the contents. It ignores spaces at the end.
func waitFor(t *testing.T, path, want string) {
	t.Helper()
	require.Eventually(t, func() bool {
		got, err := os.ReadFile(path) //nolint:gosec // G304: the test gives the path.
		return err == nil && strings.TrimSpace(string(got)) == want
	}, runTimeout, 20*time.Millisecond, "%s does not contain %q", path, want)
}

// A plugin must not run before the data is there.
func TestSafe_plugin(t *testing.T) {
	testMiso.SetKVString(t, "safe/plugin", "DATA")
	plugin := func(t *testing.T) (string, string) {
		dir := t.TempDir()
		calls, script := filepath.Join(dir, "calls"), filepath.Join(dir, "plugin")
		text := "#!/bin/sh\necho \"$#:$1\" >> " + calls + "\necho \"result $1\"\n"
		require.NoError(t, os.WriteFile(script, []byte(text), 0o700)) //nolint:gosec // G306: the test runs this script.
		return calls, `{{ key "safe/plugin" | plugin "` + script + `" }}`
	}

	t.Run("only calls with the data", func(t *testing.T) {
		calls, contents := plugin(t)
		dest := runOnce(t, contents)
		got := readFile(t, dest)
		require.Equal(t, "result DATA", got)
		log := readFile(t, calls)
		require.NotContains(t, log, "0:")
	})

	t.Run("no call with -parse-only", func(t *testing.T) {
		calls, _ := plugin(t)
		script := filepath.Join(filepath.Dir(calls), "plugin")
		runOnce(t, `{{ plugin "`+script+`" "x" }}`, "-parse-only")
		require.NoFileExists(t, calls)
	})
}

// A new file can contain secrets, so only its owner can read it.
func TestSafe_fileMode(t *testing.T) {
	dest := runOnce(t, "secret")
	info, err := os.Stat(dest)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

// A command must not get the credentials from the configuration.
func TestSafe_commandEnvironment(t *testing.T) {
	const credentials = `miso {
  token = "SECRET-TOKEN"
  auth {
    username = "user"
    password = "SECRET-PASSWORD"
  }
}
`
	run := func(t *testing.T, env string) string {
		t.Helper()
		dir := t.TempDir()
		list := filepath.Join(dir, "env")
		cfg := credentials + `template {
  contents    = "x"
  destination = "` + filepath.Join(dir, "out") + `"
  exec {
    command = ["/bin/sh", "-c", "/usr/bin/env > ` + list + `"]
    env {
      ` + env + `
    }
  }
}`
		_, exit, out := startCLI(t, cfg, "-once")
		waitExit(t, ExitCodeOK, exit, out)
		got := readFile(t, list)
		require.NotContains(t, got, "SECRET")
		return got
	}

	t.Run("default", func(t *testing.T) {
		require.Contains(t, run(t, ""), "MISO_HTTP_ADDR="+testMiso.HTTPAddr)
	})
	t.Run("denylist", func(t *testing.T) {
		got := run(t, `denylist = ["MISO_*"]`)
		require.NotContains(t, got, "MISO_")
		require.Contains(t, got, "PATH=")
	})
	t.Run("allowlist", func(t *testing.T) {
		got := run(t, `allowlist = ["PATH", "MISO_HTTP_ADDR"]`)
		require.Contains(t, got, "MISO_HTTP_ADDR=")
		require.NotContains(t, got, "MISO_HTTP_SSL")
	})
	t.Run("pristine", func(t *testing.T) {
		got := run(t, "pristine = true\n      custom = [\"MINE=1\"]")
		require.Contains(t, got, "MINE=1")
		require.NotContains(t, got, "MISO_")
	})
}

// systemd stops a program with SIGTERM and expects the exit code 0.
func TestSafe_stopSignals(t *testing.T) {
	cases := []struct {
		name, cfg string
		signal    syscall.Signal
		want      int
	}{
		{"SIGTERM", "", syscall.SIGTERM, ExitCodeOK},
		{"SIGINT", "", syscall.SIGINT, ExitCodeInterrupt},
		{"kill_signal", `kill_signal = "SIGTERM"`, syscall.SIGTERM, ExitCodeOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dest := filepath.Join(t.TempDir(), "out")
			cfg := tc.cfg + "\ntemplate {\n  contents = \"x\"\n  destination = \"" + dest + "\"\n}\n"
			cli, exit, out := startCLI(t, cfg)
			defer cli.stop()
			waitFor(t, dest, "x")
			cli.signalCh <- tc.signal
			waitExit(t, tc.want, exit, out)
		})
	}

	t.Run("a different kill_signal", func(t *testing.T) {
		dest := filepath.Join(t.TempDir(), "out")
		cfg := "kill_signal = \"SIGQUIT\"\ntemplate {\n  contents = \"x\"\n  destination = \"" + dest + "\"\n}\n"
		cli, exit, out := startCLI(t, cfg)
		waitFor(t, dest, "x")
		cli.signalCh <- syscall.SIGTERM
		select {
		case <-exit:
			t.Fatalf("SIGTERM stopped the program: %s", out.String())
		case <-time.After(300 * time.Millisecond):
		}
		cli.signalCh <- syscall.SIGQUIT
		waitExit(t, ExitCodeInterrupt, exit, out)
	})
}

// A change of one file must not add the text to a different file again.
func TestSafe_writeToFile_twoFiles(t *testing.T) {
	testMiso.SetKVString(t, "safe/first", "1")
	dir := t.TempDir()
	logFile, other, dest := filepath.Join(dir, "log"), filepath.Join(dir, "other"), filepath.Join(dir, "out")
	cfg := `template {
  contents = <<EOT
{{ "line" | writeToFile "` + logFile + `" "" "" "0600" "append,newline" }}{{ key "safe/first" | writeToFile "` + other + `" "" "" "0600" }}{{ key "safe/first" }}
EOT
  destination = "` + dest + `"
}`
	cli, exit, out := startCLI(t, cfg)
	waitFor(t, dest, "1")
	testMiso.SetKVString(t, "safe/first", "2")
	waitFor(t, dest, "2")
	require.Equal(t, "2", readFile(t, other))
	require.Equal(t, "line\n", readFile(t, logFile))
	cli.stop()
	waitExit(t, ExitCodeOK, exit, out)
}
