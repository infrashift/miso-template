// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	gatedio "github.com/hashicorp/go-gatedio"
	"github.com/infrashift/miso-template/config"
	"github.com/infrashift/miso-template/signals"
	"github.com/stretchr/testify/require"
)

func TestCLI_ParseFlags(t *testing.T) {
	source := filepath.Join(t.TempDir(), "config.cue")

	cases := []struct {
		name string
		f    []string
		e    *config.Config
		err  bool
	}{
		{
			"config",
			[]string{"-config", source},
			&config.Config{},
			false,
		},
		{
			"miso_addr",
			[]string{"-miso-addr", "1.2.3.4"},
			&config.Config{
				Miso: &config.MisoConfig{
					Address: config.String("1.2.3.4"),
				},
			},
			false,
		},
		{
			"miso_auth_empty",
			[]string{"-miso-auth", ""},
			nil,
			true,
		},
		{
			"miso_auth_username",
			[]string{"-miso-auth", "username"},
			&config.Config{
				Miso: &config.MisoConfig{
					Auth: &config.AuthConfig{
						Username: config.String("username"),
					},
				},
			},
			false,
		},
		{
			"miso_auth_username_password",
			[]string{"-miso-auth", "username:password"},
			&config.Config{
				Miso: &config.MisoConfig{
					Auth: &config.AuthConfig{
						Username: config.String("username"),
						Password: config.String("password"),
					},
				},
			},
			false,
		},
		{
			"miso-retry",
			[]string{"-miso-retry"},
			&config.Config{
				Miso: &config.MisoConfig{
					Retry: &config.RetryConfig{
						Enabled: config.Bool(true),
					},
				},
			},
			false,
		},
		{
			"miso-retry-attempts",
			[]string{"-miso-retry-attempts", "20"},
			&config.Config{
				Miso: &config.MisoConfig{
					Retry: &config.RetryConfig{
						Attempts: config.Int(20),
					},
				},
			},
			false,
		},
		{
			"miso-retry-backoff",
			[]string{"-miso-retry-backoff", "30s"},
			&config.Config{
				Miso: &config.MisoConfig{
					Retry: &config.RetryConfig{
						Backoff: config.TimeDuration(30 * time.Second),
					},
				},
			},
			false,
		},
		{
			"miso-retry-max-backoff",
			[]string{"-miso-retry-max-backoff", "60s"},
			&config.Config{
				Miso: &config.MisoConfig{
					Retry: &config.RetryConfig{
						MaxBackoff: config.TimeDuration(60 * time.Second),
					},
				},
			},
			false,
		},
		{
			"miso-ssl",
			[]string{"-miso-ssl"},
			&config.Config{
				Miso: &config.MisoConfig{
					SSL: &config.SSLConfig{
						Enabled: config.Bool(true),
					},
				},
			},
			false,
		},
		{
			"miso-ssl-ca-cert",
			[]string{"-miso-ssl-ca-cert", "ca_cert"},
			&config.Config{
				Miso: &config.MisoConfig{
					SSL: &config.SSLConfig{
						CaCert: config.String("ca_cert"),
					},
				},
			},
			false,
		},
		{
			"miso-ssl-ca-path",
			[]string{"-miso-ssl-ca-path", "ca_path"},
			&config.Config{
				Miso: &config.MisoConfig{
					SSL: &config.SSLConfig{
						CaPath: config.String("ca_path"),
					},
				},
			},
			false,
		},
		{
			"miso-ssl-cert",
			[]string{"-miso-ssl-cert", "cert"},
			&config.Config{
				Miso: &config.MisoConfig{
					SSL: &config.SSLConfig{
						Cert: config.String("cert"),
					},
				},
			},
			false,
		},
		{
			"miso-ssl-key",
			[]string{"-miso-ssl-key", "key"},
			&config.Config{
				Miso: &config.MisoConfig{
					SSL: &config.SSLConfig{
						Key: config.String("key"),
					},
				},
			},
			false,
		},
		{
			"miso-ssl-server-name",
			[]string{"-miso-ssl-server-name", "server_name"},
			&config.Config{
				Miso: &config.MisoConfig{
					SSL: &config.SSLConfig{
						ServerName: config.String("server_name"),
					},
				},
			},
			false,
		},
		{
			"miso-ssl-verify",
			[]string{"-miso-ssl-verify"},
			&config.Config{
				Miso: &config.MisoConfig{
					SSL: &config.SSLConfig{
						Verify: config.Bool(true),
					},
				},
			},
			false,
		},
		{
			"miso-token",
			[]string{"-miso-token", "token"},
			&config.Config{
				Miso: &config.MisoConfig{
					Token: config.String("token"),
				},
			},
			false,
		},
		{
			"miso-token-file",
			[]string{"-miso-token-file", "/a/very/secret/path"},
			&config.Config{
				Miso: &config.MisoConfig{
					TokenFile: config.String("/a/very/secret/path"),
				},
			},
			false,
		},
		{
			"miso-transport-dial-keep-alive",
			[]string{"-miso-transport-dial-keep-alive", "30s"},
			&config.Config{
				Miso: &config.MisoConfig{
					Transport: &config.TransportConfig{
						DialKeepAlive: config.TimeDuration(30 * time.Second),
					},
				},
			},
			false,
		},
		{
			"miso-transport-dial-timeout",
			[]string{"-miso-transport-dial-timeout", "30s"},
			&config.Config{
				Miso: &config.MisoConfig{
					Transport: &config.TransportConfig{
						DialTimeout: config.TimeDuration(30 * time.Second),
					},
				},
			},
			false,
		},
		{
			"miso-transport-disable-keep-alives",
			[]string{"-miso-transport-disable-keep-alives"},
			&config.Config{
				Miso: &config.MisoConfig{
					Transport: &config.TransportConfig{
						DisableKeepAlives: config.Bool(true),
					},
				},
			},
			false,
		},
		{
			"miso-transport-max-idle-conns-per-host",
			[]string{"-miso-transport-max-idle-conns-per-host", "100"},
			&config.Config{
				Miso: &config.MisoConfig{
					Transport: &config.TransportConfig{
						MaxIdleConnsPerHost: config.Int(100),
					},
				},
			},
			false,
		},
		{
			"miso-transport-tls-handshake-timeout",
			[]string{"-miso-transport-tls-handshake-timeout", "30s"},
			&config.Config{
				Miso: &config.MisoConfig{
					Transport: &config.TransportConfig{
						TLSHandshakeTimeout: config.TimeDuration(30 * time.Second),
					},
				},
			},
			false,
		},
		{
			"dedup",
			[]string{"-dedup"},
			&config.Config{
				Dedup: &config.DedupConfig{
					Enabled: config.Bool(true),
				},
			},
			false,
		},
		{
			"exec",
			[]string{"-exec", "command"},
			&config.Config{
				Exec: &config.ExecConfig{
					Enabled: config.Bool(true),
					Command: []string{"command"},
				},
			},
			false,
		},
		{
			"exec-kill-signal",
			[]string{"-exec-kill-signal", "SIGUSR1"},
			&config.Config{
				Exec: &config.ExecConfig{
					KillSignal: config.Signal(syscall.SIGUSR1),
				},
			},
			false,
		},
		{
			"exec-kill-timeout",
			[]string{"-exec-kill-timeout", "10s"},
			&config.Config{
				Exec: &config.ExecConfig{
					KillTimeout: config.TimeDuration(10 * time.Second),
				},
			},
			false,
		},
		{
			"exec-reload-signal",
			[]string{"-exec-reload-signal", "SIGUSR1"},
			&config.Config{
				Exec: &config.ExecConfig{
					ReloadSignal: config.Signal(syscall.SIGUSR1),
				},
			},
			false,
		},
		{
			"exec-splay",
			[]string{"-exec-splay", "10s"},
			&config.Config{
				Exec: &config.ExecConfig{
					Splay: config.TimeDuration(10 * time.Second),
				},
			},
			false,
		},
		{
			"exec-env-pristine",
			[]string{"-exec-env-pristine"},
			&config.Config{
				Exec: &config.ExecConfig{
					Env: &config.EnvConfig{
						Pristine: config.Bool(true),
					},
				},
			},
			false,
		},
		{
			"exec-env-custom",
			[]string{"-exec-env-custom", "SOME_ENV_VARIABLE=VALUE"},
			&config.Config{
				Exec: &config.ExecConfig{
					Env: &config.EnvConfig{
						Custom: []string{"SOME_ENV_VARIABLE=VALUE"},
					},
				},
			},
			false,
		},
		{
			"exec-env-custom-multiple",
			[]string{
				"-exec-env-custom", "SOME_ENV_VARIABLE=VALUE",
				"-exec-env-custom", "ANOTHER_ENV_VARIABLE=VALUE",
			},
			&config.Config{
				Exec: &config.ExecConfig{
					Env: &config.EnvConfig{
						Custom: []string{
							"SOME_ENV_VARIABLE=VALUE",
							"ANOTHER_ENV_VARIABLE=VALUE",
						},
					},
				},
			},
			false,
		},
		{
			"exec-env-allowlist",
			[]string{"-exec-env-allowlist", "SOME_*"},
			&config.Config{
				Exec: &config.ExecConfig{
					Env: &config.EnvConfig{
						Allowlist: []string{"SOME_*"},
					},
				},
			},
			false,
		},
		{
			"exec-env-allowlist-multiple",
			[]string{
				"-exec-env-allowlist", "SOME_*",
				"-exec-env-allowlist", "ANOTHER_*",
			},
			&config.Config{
				Exec: &config.ExecConfig{
					Env: &config.EnvConfig{
						Allowlist: []string{
							"SOME_*",
							"ANOTHER_*",
						},
					},
				},
			},
			false,
		},
		{
			"exec-env-denylist",
			[]string{"-exec-env-denylist", "BAO_*"},
			&config.Config{
				Exec: &config.ExecConfig{
					Env: &config.EnvConfig{
						Denylist: []string{"BAO_*"},
					},
				},
			},
			false,
		},
		{
			"exec-env-denylist-multiple",
			[]string{
				"-exec-env-denylist", "BAO_*",
				"-exec-env-denylist", "MISO_*",
			},
			&config.Config{
				Exec: &config.ExecConfig{
					Env: &config.EnvConfig{
						Denylist: []string{
							"BAO_*",
							"MISO_*",
						},
					},
				},
			},
			false,
		},
		{
			"kill-signal",
			[]string{"-kill-signal", "SIGUSR1"},
			&config.Config{
				KillSignal: config.Signal(syscall.SIGUSR1),
			},
			false,
		},
		{
			"log-level",
			[]string{"-log-level", "DEBUG"},
			&config.Config{
				LogLevel: config.String("DEBUG"),
			},
			false,
		},
		{
			"log-file",
			[]string{"-log-file", "something.log"},
			&config.Config{
				FileLog: &config.LogFileConfig{
					LogFilePath: config.String("something.log"),
				},
			},
			false,
		},
		{
			"log-rotate-bytes",
			[]string{"-log-rotate-bytes", "102400"},
			&config.Config{
				FileLog: &config.LogFileConfig{
					LogRotateBytes: config.Int(102400),
				},
			},
			false,
		},
		{
			"log-rotate-duration",
			[]string{"-log-rotate-duration", "24h"},
			&config.Config{
				FileLog: &config.LogFileConfig{
					LogRotateDuration: config.TimeDuration(24 * time.Hour),
				},
			},
			false,
		},
		{
			"log-rotate-max-files",
			[]string{"-log-rotate-max-files", "10"},
			&config.Config{
				FileLog: &config.LogFileConfig{
					LogRotateMaxFiles: config.Int(10),
				},
			},
			false,
		},
		{
			"max-stale",
			[]string{"-max-stale", "10s"},
			&config.Config{
				MaxStale: config.TimeDuration(10 * time.Second),
			},
			false,
		},
		{
			"pid-file",
			[]string{"-pid-file", "/var/pid/file"},
			&config.Config{
				PidFile: config.String("/var/pid/file"),
			},
			false,
		},
		{
			"reload-signal",
			[]string{"-reload-signal", "SIGUSR1"},
			&config.Config{
				ReloadSignal: config.Signal(syscall.SIGUSR1),
			},
			false,
		},
		{
			"reload-signal-signil",
			[]string{"-reload-signal", "SIGNULL"},
			&config.Config{
				ReloadSignal: config.Signal(signals.SIGNULL),
			},
			false,
		},
		{
			"retry",
			[]string{"-retry", "30s"},
			&config.Config{
				Miso: &config.MisoConfig{
					Retry: &config.RetryConfig{
						Backoff: config.TimeDuration(30 * time.Second),
					},
				},
			},
			false,
		},
		{
			"syslog",
			[]string{"-syslog"},
			&config.Config{
				Syslog: &config.SyslogConfig{
					Enabled: config.Bool(true),
				},
			},
			false,
		},
		{
			"syslog-facility",
			[]string{"-syslog-facility", "LOCAL0"},
			&config.Config{
				Syslog: &config.SyslogConfig{
					Facility: config.String("LOCAL0"),
				},
			},
			false,
		},
		{
			"template",
			[]string{"-template", "/tmp/in.tpl"},
			&config.Config{
				Templates: &config.TemplateConfigs{
					&config.TemplateConfig{
						Source: config.String("/tmp/in.tpl"),
					},
				},
			},
			false,
		},
		{
			"openbao-addr",
			[]string{"-openbao-addr", "openbao_addr"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					Address: config.String("openbao_addr"),
				},
			},
			false,
		},
		{
			"openbao-retry",
			[]string{"-openbao-retry"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					Retry: &config.RetryConfig{
						Enabled: config.Bool(true),
					},
				},
			},
			false,
		},
		{
			"openbao-retry-attempts",
			[]string{"-openbao-retry-attempts", "20"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					Retry: &config.RetryConfig{
						Attempts: config.Int(20),
					},
				},
			},
			false,
		},
		{
			"openbao-retry-backoff",
			[]string{"-openbao-retry-backoff", "30s"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					Retry: &config.RetryConfig{
						Backoff: config.TimeDuration(30 * time.Second),
					},
				},
			},
			false,
		},
		{
			"openbao-retry-max-backoff",
			[]string{"-openbao-retry-max-backoff", "60s"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					Retry: &config.RetryConfig{
						MaxBackoff: config.TimeDuration(60 * time.Second),
					},
				},
			},
			false,
		},
		{
			"openbao-renew-token",
			[]string{"-openbao-renew-token"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					RenewToken: config.Bool(true),
				},
			},
			false,
		},
		{
			"openbao-ssl",
			[]string{"-openbao-ssl"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					SSL: &config.SSLConfig{
						Enabled: config.Bool(true),
					},
				},
			},
			false,
		},
		{
			"openbao-ssl-ca-cert",
			[]string{"-openbao-ssl-ca-cert", "ca_cert"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					SSL: &config.SSLConfig{
						CaCert: config.String("ca_cert"),
					},
				},
			},
			false,
		},
		{
			"openbao-ssl-ca-path",
			[]string{"-openbao-ssl-ca-path", "ca_path"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					SSL: &config.SSLConfig{
						CaPath: config.String("ca_path"),
					},
				},
			},
			false,
		},
		{
			"openbao-ssl-cert",
			[]string{"-openbao-ssl-cert", "cert"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					SSL: &config.SSLConfig{
						Cert: config.String("cert"),
					},
				},
			},
			false,
		},
		{
			"openbao-ssl-key",
			[]string{"-openbao-ssl-key", "key"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					SSL: &config.SSLConfig{
						Key: config.String("key"),
					},
				},
			},
			false,
		},
		{
			"openbao-ssl-server-name",
			[]string{"-openbao-ssl-server-name", "server_name"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					SSL: &config.SSLConfig{
						ServerName: config.String("server_name"),
					},
				},
			},
			false,
		},
		{
			"openbao-ssl-verify",
			[]string{"-openbao-ssl-verify"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					SSL: &config.SSLConfig{
						Verify: config.Bool(true),
					},
				},
			},
			false,
		},
		{
			"openbao-token",
			[]string{"-openbao-token", "token"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					Token: config.String("token"),
				},
			},
			false,
		},
		{
			"openbao-agent-token-file",
			[]string{"-openbao-agent-token-file", "/tmp/openbao/agent/token"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					OpenBaoAgentTokenFile: config.String("/tmp/openbao/agent/token"),
				},
			},
			false,
		},
		{
			"openbao-transport-dial-keep-alive",
			[]string{"-openbao-transport-dial-keep-alive", "30s"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					Transport: &config.TransportConfig{
						DialKeepAlive: config.TimeDuration(30 * time.Second),
					},
				},
			},
			false,
		},
		{
			"openbao-transport-dial-timeout",
			[]string{"-openbao-transport-dial-timeout", "30s"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					Transport: &config.TransportConfig{
						DialTimeout: config.TimeDuration(30 * time.Second),
					},
				},
			},
			false,
		},
		{
			"openbao-transport-disable-keep-alives",
			[]string{"-openbao-transport-disable-keep-alives"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					Transport: &config.TransportConfig{
						DisableKeepAlives: config.Bool(true),
					},
				},
			},
			false,
		},
		{
			"openbao-transport-max-idle-conns-per-host",
			[]string{"-openbao-transport-max-idle-conns-per-host", "100"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					Transport: &config.TransportConfig{
						MaxIdleConnsPerHost: config.Int(100),
					},
				},
			},
			false,
		},
		{
			"openbao-transport-max-conns-per-host",
			[]string{"-openbao-transport-max-conns-per-host", "25"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					Transport: &config.TransportConfig{
						MaxConnsPerHost: config.Int(25),
					},
				},
			},
			false,
		},
		{
			"openbao-transport-tls-handshake-timeout",
			[]string{"-openbao-transport-tls-handshake-timeout", "30s"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					Transport: &config.TransportConfig{
						TLSHandshakeTimeout: config.TimeDuration(30 * time.Second),
					},
				},
			},
			false,
		},
		{
			"openbao-unwrap-token",
			[]string{"-openbao-unwrap-token"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					UnwrapToken: config.Bool(true),
				},
			},
			false,
		},
		{
			"openbao-default-lease-duration",
			[]string{"-openbao-default-lease-duration", "60s"},
			&config.Config{
				OpenBao: &config.OpenBaoConfig{
					DefaultLeaseDuration: config.TimeDuration(60 * time.Second),
				},
			},
			false,
		},
		{
			"wait_min",
			[]string{"-wait", "10s"},
			&config.Config{
				Wait: &config.WaitConfig{
					Min: config.TimeDuration(10 * time.Second),
					Max: config.TimeDuration(40 * time.Second),
				},
			},
			false,
		},
		{
			"wait_min_max",
			[]string{"-wait", "10s:30s"},
			&config.Config{
				Wait: &config.WaitConfig{
					Min: config.TimeDuration(10 * time.Second),
					Max: config.TimeDuration(30 * time.Second),
				},
			},
			false,
		},
		{
			"once-wait",
			[]string{"-once", "-wait", "10s"},
			&config.Config{
				Wait: &config.WaitConfig{
					Enabled: config.Bool(false),
				},
				Once: true,
			},
			false,
		},
		{
			"parse-only",
			[]string{"-parse-only"},
			&config.Config{
				ParseOnly: true,
			},
			false,
		},
	}

	for i, tc := range cases {
		t.Run(fmt.Sprintf("%d_%s", i, tc.name), func(t *testing.T) {
			o, err := parseOptions(tc.f)
			if (err != nil) != tc.err {
				t.Fatal(err)
			}
			if tc.err {
				return
			}
			a := o.config
			a.Finalize()

			var e *config.Config
			if tc.e != nil {
				e = config.DefaultConfig().Merge(tc.e)
				e.Finalize()
			}

			// these can't be compared with DeepEqual
			if e != nil {
				e.RendererFunc = nil
				e.ReaderFunc = nil
			}
			if a != nil {
				a.RendererFunc = nil
				a.ReaderFunc = nil
			}

			if !reflect.DeepEqual(e, a) {
				t.Errorf("Config diff: %s", e.Diff(a))
			}
		})
	}
}

func TestCLI_Run(t *testing.T) {
	cases := []struct {
		name string
		args []string
		f    func(*testing.T, int, string)
	}{
		{
			"help",
			[]string{"-h"},
			func(t *testing.T, i int, _ string) {
				if i != 0 {
					t.Error("expected 0 exit")
				}
			},
		},
		{
			"version",
			[]string{"-v"},
			func(t *testing.T, i int, _ string) {
				if i != 0 {
					t.Error("expected 0 exit")
				}
			},
		},
		{
			"too_many_args",
			[]string{"foo", "bar", "baz"},
			func(t *testing.T, i int, s string) {
				if i == 0 {
					t.Error("expected error")
				}
				if !strings.Contains(s, "extra args") {
					t.Errorf("\nexp: %q\nact: %q", "extra args", s)
				}
			},
		},
	}

	for i, tc := range cases {
		t.Run(fmt.Sprintf("%d_%s", i, tc.name), func(t *testing.T) {
			out := gatedio.NewByteBuffer()
			cli := NewCLI(out, out)

			tc.args = append([]string{"miso-template"}, tc.args...)
			exit := cli.Run(tc.args)
			tc.f(t, exit, out.String())
		})
	}

	t.Run("once", func(t *testing.T) {
		source, dest := filepath.Join(t.TempDir(), "in"), filepath.Join(t.TempDir(), "out")
		require.NoError(t, os.WriteFile(source, []byte(`{{ key "once-foo" }}`), 0o600))
		testMiso.SetKVString(t, "once-foo", "bar")
		_, exit, out := startCLI(t, "",
			"-once",
			"-wait", "30s", // The once mode ignores this time.
			"-openbao-renew-token=false",
			"-template", source+":"+dest)
		waitExit(t, ExitCodeOK, exit, out)
		require.Equal(t, "bar", readFile(t, dest))
	})

	t.Run("reload", func(t *testing.T) {
		source, dest := filepath.Join(t.TempDir(), "in"), filepath.Join(t.TempDir(), "out")
		require.NoError(t, os.WriteFile(source, []byte("first"), 0o600))
		cli, exit, out := startCLI(t, "", "-template", source+":"+dest)
		waitFor(t, dest, "first")

		// The program reads the source again only after the signal.
		require.NoError(t, os.WriteFile(source, []byte("second"), 0o600))
		cli.signalCh <- syscall.SIGHUP
		waitFor(t, dest, "second")
		cli.stop()
		waitExit(t, ExitCodeOK, exit, out)
	})
}

// TestCLI_onceInFile checks that the option once also has an effect in a file.
func TestCLI_onceInFile(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "out")
	_, exit, out := startCLI(t, `once: true, template: [{contents: "x", destination: "`+dest+`"}]`)
	waitExit(t, ExitCodeOK, exit, out)
	require.Equal(t, "x", readFile(t, dest))
}

// TestCLI_errorStopsChild checks that an error of a template also stops the child
// process and removes the PID file.
func TestCLI_errorStopsChild(t *testing.T) {
	dir := t.TempDir()
	input, pid, childPID := filepath.Join(dir, "in"), filepath.Join(dir, "pid"), filepath.Join(dir, "child")
	require.NoError(t, os.WriteFile(input, []byte("good"), 0o600))
	cfg := `pid_file: "` + pid + `"
exec: command: ["/bin/sh", "-c", "echo $$ > ` + childPID + `; exec sleep 30"]
template: [{
	contents: "{{ if eq (file \"` + input + `\") \"bad\" }}{{ parseInt \"x\" }}{{ end }}"
	destination: "` + filepath.Join(dir, "out") + `"
}]`
	_, exit, out := startCLI(t, cfg)
	require.Eventually(t, func() bool {
		text, err := os.ReadFile(childPID) //nolint:gosec // G304: the test gives the path.
		return err == nil && len(text) > 0
	}, runTimeout, 20*time.Millisecond)
	child, err := strconv.Atoi(strings.TrimSpace(readFile(t, childPID)))
	require.NoError(t, err)
	require.NoError(t, syscall.Kill(child, 0))
	require.FileExists(t, pid)

	require.NoError(t, os.WriteFile(input, []byte("bad"), 0o600))
	waitExit(t, ExitCodeRunnerError, exit, out)
	require.ErrorIs(t, syscall.Kill(child, 0), syscall.ESRCH)
	require.NoFileExists(t, pid)
}

// TestUsage checks that the help has all the options and no other option.
func TestUsage(t *testing.T) {
	documented := map[string]bool{"v": true}
	for _, match := range regexp.MustCompile(`(?m)^ {2}(?:-\w, )?-([\w-]+)`).FindAllStringSubmatch(usage, -1) {
		documented[match[1]] = true
		_, err := parseOptions([]string{"-" + match[1] + "=?"})
		if err != nil {
			require.NotContains(t, err.Error(), "not defined", match[1])
		}
	}
	source, err := os.ReadFile("options.go")
	require.NoError(t, err)
	names := regexp.MustCompile(`f\.\w+\((?:&[\w.]+, )?"([\w-]+)"`).FindAllStringSubmatch(string(source), -1)
	require.Greater(t, len(names), 70)
	for _, match := range names {
		require.True(t, documented[match[1]], "the help does not have the option -%s", match[1])
	}
}

// TestCLI_reloadKeepsConfigAfterError checks that a reload with an error in the
// configuration file keeps the old configuration in use. The program does not
// stop, and a later reload with a correct file works.
func TestCLI_reloadKeepsConfigAfterError(t *testing.T) {
	dir := t.TempDir()
	source, dest, path := filepath.Join(dir, "in"), filepath.Join(dir, "out"), filepath.Join(dir, "config.cue")
	require.NoError(t, os.WriteFile(source, []byte("first"), 0o600))
	good := `template: [{source: "` + source + `", destination: "` + dest + `"}]`
	require.NoError(t, os.WriteFile(path, []byte(good), 0o600))

	out := gatedio.NewByteBuffer()
	cli := NewCLI(out, out)
	exit := make(chan int, 1)
	go func() { exit <- cli.Run([]string{"miso-template", "-miso-addr", testMiso.HTTPAddr, "-config", path}) }()
	waitFor(t, dest, "first")

	require.NoError(t, os.WriteFile(path, []byte("template: [{"), 0o600))
	cli.signalCh <- syscall.SIGHUP
	require.Eventually(t, func() bool {
		return strings.Contains(out.String(), "the old configuration stays in use")
	}, runTimeout, 20*time.Millisecond, out.String())
	select {
	case code := <-exit:
		t.Fatalf("the program stopped with the exit code %d: %s", code, out.String())
	case <-time.After(500 * time.Millisecond):
	}

	require.NoError(t, os.WriteFile(path, []byte(good), 0o600))
	require.NoError(t, os.WriteFile(source, []byte("second"), 0o600))
	cli.signalCh <- syscall.SIGHUP
	waitFor(t, dest, "second")
	cli.stop()
	waitExit(t, ExitCodeOK, exit, out)
}
