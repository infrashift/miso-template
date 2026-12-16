// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/coreos/go-systemd/v22/daemon"
	"github.com/infrashift/miso-template/config"
	"github.com/infrashift/miso-template/logging"
	"github.com/infrashift/miso-template/manager"
	"github.com/infrashift/miso-template/service_os"
	"github.com/infrashift/miso-template/signals"
	"github.com/infrashift/miso-template/version"
)

// Exit codes are int values that represent an exit code for a particular error.
// Sub-systems may check this unique error to determine the cause of an error
// without parsing the output or help text.
//
// Errors start at 10
const (
	ExitCodeOK int = 0

	ExitCodeError = 10 + iota
	ExitCodeInterrupt
	ExitCodeParseFlagsError
	ExitCodeRunnerError
	ExitCodeConfigError
)

// CLI is the main entry point.
type CLI struct {
	sync.Mutex

	// outSteam and errStream are the standard out and standard error streams to
	// write messages from the CLI.
	outStream, errStream io.Writer

	// signalCh is the channel where the cli receives signals.
	signalCh chan os.Signal

	// stopCh is an internal channel used to trigger a shutdown of the CLI.
	stopCh  chan struct{}
	stopped bool
}

// NewCLI creates a new CLI object with the given stdout and stderr streams.
func NewCLI(out, err io.Writer) *CLI {
	return &CLI{
		outStream: out,
		errStream: err,
		signalCh:  make(chan os.Signal, 10),
		stopCh:    make(chan struct{}),
	}
}

// Run accepts a slice of arguments and returns an int representing the exit
// status from the command.
func (cli *CLI) Run(args []string) int {
	// Parse the flags
	config, paths, dry, isVersion, err := cli.ParseFlags(args[1:])
	if err != nil {
		if err == flag.ErrHelp {
			fmt.Fprintf(cli.outStream, usage, version.Name)
			return 0
		}
		fmt.Fprintln(cli.errStream, err.Error())
		return ExitCodeParseFlagsError
	}

	// Save original config (defaults + parsed flags) for handling reloads
	cliConfig := config.Copy()

	// Load configuration paths, with CLI taking precedence
	config, err = loadConfigs(paths, cliConfig)
	if err != nil {
		return logError(err, ExitCodeConfigError)
	}

	config.Finalize()

	// Setup the config and logging
	config, err = cli.setup(config)
	if err != nil {
		return logError(err, ExitCodeConfigError)
	}

	// Print version information for debugging
	log.Printf("[INFO] %s", version.HumanVersion)

	// If the version was requested, return an "error" containing the version
	// information. This might sound weird, but most *nix applications actually
	// print their version on stderr anyway.
	if isVersion {
		log.Printf("[DEBUG] (cli) version flag was given, exiting now")
		fmt.Fprintf(cli.outStream, "%s\n", version.HumanVersion)
		return ExitCodeOK
	}

	// Create a context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create a channel for signaling readiness to the systemd init system.
	readyCh := make(chan struct{})

	// Start a goroutine that listens for signals on the readyCh channel.
	// When a signal (an empty struct) is received, it notifies systemd that
	// the application is ready by calling daemon.SdNotify with SdNotifyReady.
	// If an error occurs during the notification, it logs a warning message.
	go func() {
		for {
			select {
			case <-readyCh:
				_, err := daemon.SdNotify(false, daemon.SdNotifyReady)
				if err != nil {
					log.Printf("[WARN] failed to signal readiness to systemd: %v", err)
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	// Initial runner
	runner, err := manager.NewRunner(config, dry)
	if err != nil {
		return logError(err, ExitCodeRunnerError)
	}

	runner.SetReadyChannel(readyCh)
	go runner.Start()

	// Listen for monitored signals
	signal.Notify(cli.signalCh, signals.MonitoredSignals...)

	for !cli.isStopped() {
		select {
		case err := <-runner.ErrCh:
			// Check if the runner's error returned a specific exit status, and
			// return that value.
			// If no value was given, return a generic exit status.
			code := ExitCodeRunnerError
			if typed, ok := err.(manager.ErrExitable); ok {
				code = typed.ExitStatus()
			}
			switch code {
			case 0:
				log.Printf("[INFO] (cli) %s", err)
				return ExitCodeOK
			default:
				return logError(err, code)
			}
		case <-runner.DoneCh:
			return ExitCodeOK
		case <-service_os.Shutdown_Channel():
			fmt.Fprintf(cli.errStream, "Cleaning up...\n")
			runner.StopImmediately()
			cancel() // Cancel the context to stop the readyCh goroutine
			return ExitCodeInterrupt
		case s := <-cli.signalCh:
			log.Printf("[DEBUG] (cli) receiving signal %q", s)

			switch s {
			case *config.ReloadSignal:
				fmt.Fprintf(cli.errStream, "Reloading configuration...\n")
				runner.Stop()

				// Re-parse any configuration files or paths
				config, err = loadConfigs(paths, cliConfig)
				if err != nil {
					return logError(err, ExitCodeConfigError)
				}
				config.Finalize()

				// Load the new configuration from disk
				config, err = cli.setup(config)
				if err != nil {
					return logError(err, ExitCodeConfigError)
				}

				runner, err = manager.NewRunner(config, dry)
				if err != nil {
					return logError(err, ExitCodeRunnerError)
				}
				runner.SetReadyChannel(readyCh)
				go runner.Start()
			default:
				stop, code := stopSignal(s, *config.KillSignal)
				if !stop {
					// The child process gets each other signal.
					if err := runner.Signal(s); err != nil {
						log.Printf("[WARN] (cli) failed to send signal %q to the child process: %v", s, err)
					}
					continue
				}
				fmt.Fprintf(cli.errStream, "Cleaning up...\n")
				runner.StopImmediately()
				return code
			}
		case <-cli.stopCh:
			return ExitCodeOK
		}
	}
	return ExitCodeOK
}

// isStopped reports that a test stopped the program with stop.
func (cli *CLI) isStopped() bool {
	cli.Lock()
	defer cli.Unlock()
	return cli.stopped
}

// stopSignal reports that the signal stops the program, and gives the exit code.
// With the default kill signal SIGINT, SIGTERM also stops the program. systemd
// stops a service with SIGTERM, and an exit code that is not zero is a failure
// for it.
func stopSignal(s, kill os.Signal) (stop bool, code int) {
	switch {
	case s == syscall.SIGTERM && (kill == syscall.SIGTERM || kill == syscall.SIGINT):
		return true, ExitCodeOK
	case s == kill:
		return true, ExitCodeInterrupt
	default:
		return false, ExitCodeOK
	}
}

// stop is used internally to shutdown a running CLI
func (cli *CLI) stop() {
	cli.Lock()
	defer cli.Unlock()

	if cli.stopped {
		return
	}

	close(cli.stopCh)
	cli.stopped = true
}

// ParseFlags is a helper function for parsing command line flags using Go's
// Flag library. This is extracted into a helper to keep the main function
// small, but it also makes writing tests for parsing command line arguments
// much easier and cleaner.
func (cli *CLI) ParseFlags(args []string) (
	*config.Config, []string, bool, bool, error,
) {
	var dry, isVersion bool

	c := config.DefaultConfig()

	if s := os.Getenv("CT_LOCAL_CONFIG"); s != "" {
		envConfig, err := config.Parse(s)
		if err != nil {
			return nil, nil, false, false, err
		}
		c = c.Merge(envConfig)
	}

	// configPaths stores the list of configuration paths on disk
	configPaths := make([]string, 0, 6)

	// Parse the flags and options
	flags := flag.NewFlagSet(version.Name, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}

	flags.Var((funcVar)(func(s string) error {
		configPaths = append(configPaths, s)
		return nil
	}), "config", "")

	flags.Var((funcVar)(func(s string) error {
		c.Miso.Address = config.String(s)
		return nil
	}), "miso-addr", "")

	flags.Var((funcVar)(func(s string) error {
		a, err := config.ParseAuthConfig(s)
		if err != nil {
			return err
		}
		c.Miso.Auth = a
		return nil
	}), "miso-auth", "")

	flags.Var((funcBoolVar)(func(b bool) error {
		c.Miso.Retry.Enabled = config.Bool(b)
		return nil
	}), "miso-retry", "")

	flags.Var((funcIntVar)(func(i int) error {
		c.Miso.Retry.Attempts = config.Int(i)
		return nil
	}), "miso-retry-attempts", "")

	flags.Var((funcDurationVar)(func(d time.Duration) error {
		c.Miso.Retry.Backoff = config.TimeDuration(d)
		return nil
	}), "miso-retry-backoff", "")

	flags.Var((funcDurationVar)(func(d time.Duration) error {
		c.Miso.Retry.MaxBackoff = config.TimeDuration(d)
		return nil
	}), "miso-retry-max-backoff", "")

	flags.Var((funcBoolVar)(func(b bool) error {
		c.Miso.SSL.Enabled = config.Bool(b)
		return nil
	}), "miso-ssl", "")

	flags.Var((funcVar)(func(s string) error {
		c.Miso.SSL.CaCert = config.String(s)
		return nil
	}), "miso-ssl-ca-cert", "")

	flags.Var((funcVar)(func(s string) error {
		c.Miso.SSL.CaPath = config.String(s)
		return nil
	}), "miso-ssl-ca-path", "")

	flags.Var((funcVar)(func(s string) error {
		c.Miso.SSL.Cert = config.String(s)
		return nil
	}), "miso-ssl-cert", "")

	flags.Var((funcVar)(func(s string) error {
		c.Miso.SSL.Key = config.String(s)
		return nil
	}), "miso-ssl-key", "")

	flags.Var((funcVar)(func(s string) error {
		c.Miso.SSL.ServerName = config.String(s)
		return nil
	}), "miso-ssl-server-name", "")

	flags.Var((funcBoolVar)(func(b bool) error {
		c.Miso.SSL.Verify = config.Bool(b)
		return nil
	}), "miso-ssl-verify", "")

	flags.Var((funcVar)(func(s string) error {
		c.Miso.Token = config.String(s)
		return nil
	}), "miso-token", "")

	flags.Var((funcVar)(func(s string) error {
		c.Miso.TokenFile = config.String(s)
		return nil
	}), "miso-token-file", "")

	flags.Var((funcDurationVar)(func(d time.Duration) error {
		c.Miso.Transport.DialKeepAlive = config.TimeDuration(d)
		return nil
	}), "miso-transport-dial-keep-alive", "")

	flags.Var((funcDurationVar)(func(d time.Duration) error {
		c.Miso.Transport.DialTimeout = config.TimeDuration(d)
		return nil
	}), "miso-transport-dial-timeout", "")

	flags.Var((funcBoolVar)(func(b bool) error {
		c.Miso.Transport.DisableKeepAlives = config.Bool(b)
		return nil
	}), "miso-transport-disable-keep-alives", "")

	flags.Var((funcIntVar)(func(i int) error {
		c.Miso.Transport.MaxIdleConnsPerHost = config.Int(i)
		return nil
	}), "miso-transport-max-idle-conns-per-host", "")

	flags.Var((funcDurationVar)(func(d time.Duration) error {
		c.Miso.Transport.TLSHandshakeTimeout = config.TimeDuration(d)
		return nil
	}), "miso-transport-tls-handshake-timeout", "")

	flags.Var((funcBoolVar)(func(b bool) error {
		c.Dedup.Enabled = config.Bool(b)
		return nil
	}), "dedup", "")

	flags.Var((funcVar)(func(s string) error {
		c.DefaultDelims.Left = config.String(s)
		return nil
	}), "default-left-delimiter", "")

	flags.Var((funcVar)(func(s string) error {
		c.DefaultDelims.Right = config.String(s)
		return nil
	}), "default-right-delimiter", "")

	flags.BoolVar(&dry, "dry", false, "")

	flags.Var((funcVar)(func(s string) error {
		c.Exec.Enabled = config.Bool(true)
		c.Exec.Command = []string{s}
		return nil
	}), "exec", "")

	flags.Var((funcVar)(func(s string) error {
		sig, err := signals.Parse(s)
		if err != nil {
			return err
		}
		c.Exec.KillSignal = config.Signal(sig)
		return nil
	}), "exec-kill-signal", "")

	flags.Var((funcDurationVar)(func(d time.Duration) error {
		c.Exec.KillTimeout = config.TimeDuration(d)
		return nil
	}), "exec-kill-timeout", "")

	flags.Var((funcVar)(func(s string) error {
		sig, err := signals.Parse(s)
		if err != nil {
			return err
		}
		c.Exec.ReloadSignal = config.Signal(sig)
		return nil
	}), "exec-reload-signal", "")

	flags.Var((funcDurationVar)(func(d time.Duration) error {
		c.Exec.Splay = config.TimeDuration(d)
		return nil
	}), "exec-splay", "")

	flags.Var((funcBoolVar)(func(b bool) error {
		c.Exec.Env.Pristine = config.Bool(b)
		return nil
	}), "exec-env-pristine", "")

	flags.Var((funcVar)(func(s string) error {
		c.Exec.Env.Custom = append(c.Exec.Env.Custom, s)
		return nil
	}), "exec-env-custom", "")

	flags.Var((funcVar)(func(s string) error {
		c.Exec.Env.Allowlist = append(c.Exec.Env.Allowlist, s)
		return nil
	}), "exec-env-allowlist", "")

	flags.Var((funcVar)(func(s string) error {
		c.Exec.Env.Denylist = append(c.Exec.Env.Denylist, s)
		return nil
	}), "exec-env-denylist", "")

	flags.Var((funcVar)(func(s string) error {
		sig, err := signals.Parse(s)
		if err != nil {
			return err
		}
		c.KillSignal = config.Signal(sig)
		return nil
	}), "kill-signal", "")

	flags.Var((funcVar)(func(s string) error {
		c.LogLevel = config.String(s)
		return nil
	}), "log-level", "")

	flags.Var((funcVar)(func(s string) error {
		c.FileLog.LogFilePath = config.String(s)
		return nil
	}), "log-file", "")

	flags.Var((funcIntVar)(func(i int) error {
		c.FileLog.LogRotateBytes = config.Int(i)
		return nil
	}), "log-rotate-bytes", "")

	flags.Var((funcDurationVar)(func(d time.Duration) error {
		c.FileLog.LogRotateDuration = config.TimeDuration(d)
		return nil
	}), "log-rotate-duration", "")

	flags.Var((funcIntVar)(func(i int) error {
		c.FileLog.LogRotateMaxFiles = config.Int(i)
		return nil
	}), "log-rotate-max-files", "")

	flags.Var((funcDurationVar)(func(d time.Duration) error {
		c.MaxStale = config.TimeDuration(d)
		return nil
	}), "max-stale", "")

	flags.Var((funcBoolVar)(func(b bool) error {
		c.Once = *(config.Bool(b))
		return nil
	}), "once", "")

	flags.Var((funcBoolVar)(func(b bool) error {
		c.ParseOnly = *(config.Bool(b))
		return nil
	}), "parse-only", "")

	flags.Var((funcVar)(func(s string) error {
		c.PidFile = config.String(s)
		return nil
	}), "pid-file", "")

	flags.Var((funcVar)(func(s string) error {
		sig, err := signals.Parse(s)
		if err != nil {
			return err
		}
		c.ReloadSignal = config.Signal(sig)
		return nil
	}), "reload-signal", "")

	flags.Var((funcDurationVar)(func(d time.Duration) error {
		c.Miso.Retry.Backoff = config.TimeDuration(d)
		return nil
	}), "retry", "")

	flags.Var((funcBoolVar)(func(b bool) error {
		c.Syslog.Enabled = config.Bool(b)
		return nil
	}), "syslog", "")

	flags.Var((funcVar)(func(s string) error {
		c.Syslog.Facility = config.String(s)
		return nil
	}), "syslog-facility", "")

	flags.Var((funcVar)(func(s string) error {
		c.Syslog.Name = config.String(s)
		return nil
	}), "syslog-name", "")

	flags.Var((funcVar)(func(s string) error {
		t, err := config.ParseTemplateConfig(s)
		if err != nil {
			return err
		}
		*c.Templates = append(*c.Templates, t)
		return nil
	}), "template", "")

	flags.Var((funcBoolVar)(func(b bool) error {
		c.TemplateErrFatal = config.Bool(b)
		return nil
	}), "template-error-fatal", "")

	flags.Var((funcVar)(func(s string) error {
		c.OpenBao.Address = config.String(s)
		return nil
	}), "openbao-addr", "")

	flags.Var((funcBoolVar)(func(b bool) error {
		c.OpenBao.RenewToken = config.Bool(b)
		return nil
	}), "openbao-renew-token", "")

	flags.Var((funcBoolVar)(func(b bool) error {
		c.OpenBao.Retry.Enabled = config.Bool(b)
		return nil
	}), "openbao-retry", "")

	flags.Var((funcIntVar)(func(i int) error {
		c.OpenBao.Retry.Attempts = config.Int(i)
		return nil
	}), "openbao-retry-attempts", "")

	flags.Var((funcDurationVar)(func(d time.Duration) error {
		c.OpenBao.Retry.Backoff = config.TimeDuration(d)
		return nil
	}), "openbao-retry-backoff", "")

	flags.Var((funcDurationVar)(func(d time.Duration) error {
		c.OpenBao.Retry.MaxBackoff = config.TimeDuration(d)
		return nil
	}), "openbao-retry-max-backoff", "")

	flags.Var((funcVar)(func(s string) error {
		c.OpenBao.ClientUserAgent = config.String(s)
		return nil
	}), "openbao-client-user-agent", "")

	flags.Var((funcBoolVar)(func(b bool) error {
		c.OpenBao.SSL.Enabled = config.Bool(b)
		return nil
	}), "openbao-ssl", "")

	flags.Var((funcVar)(func(s string) error {
		c.OpenBao.SSL.CaCert = config.String(s)
		return nil
	}), "openbao-ssl-ca-cert", "")

	flags.Var((funcVar)(func(s string) error {
		c.OpenBao.SSL.CaPath = config.String(s)
		return nil
	}), "openbao-ssl-ca-path", "")

	flags.Var((funcVar)(func(s string) error {
		c.OpenBao.SSL.Cert = config.String(s)
		return nil
	}), "openbao-ssl-cert", "")

	flags.Var((funcVar)(func(s string) error {
		c.OpenBao.SSL.Key = config.String(s)
		return nil
	}), "openbao-ssl-key", "")

	flags.Var((funcVar)(func(s string) error {
		c.OpenBao.SSL.ServerName = config.String(s)
		return nil
	}), "openbao-ssl-server-name", "")

	flags.Var((funcBoolVar)(func(b bool) error {
		c.OpenBao.SSL.Verify = config.Bool(b)
		return nil
	}), "openbao-ssl-verify", "")

	flags.Var((funcDurationVar)(func(d time.Duration) error {
		c.OpenBao.Transport.DialKeepAlive = config.TimeDuration(d)
		return nil
	}), "openbao-transport-dial-keep-alive", "")

	flags.Var((funcDurationVar)(func(d time.Duration) error {
		c.OpenBao.Transport.DialTimeout = config.TimeDuration(d)
		return nil
	}), "openbao-transport-dial-timeout", "")

	flags.Var((funcBoolVar)(func(b bool) error {
		c.OpenBao.Transport.DisableKeepAlives = config.Bool(b)
		return nil
	}), "openbao-transport-disable-keep-alives", "")

	flags.Var((funcIntVar)(func(i int) error {
		c.OpenBao.Transport.MaxIdleConnsPerHost = config.Int(i)
		return nil
	}), "openbao-transport-max-idle-conns-per-host", "")

	flags.Var((funcIntVar)(func(i int) error {
		c.OpenBao.Transport.MaxConnsPerHost = config.Int(i)
		return nil
	}), "openbao-transport-max-conns-per-host", "")

	flags.Var((funcDurationVar)(func(d time.Duration) error {
		c.OpenBao.Transport.TLSHandshakeTimeout = config.TimeDuration(d)
		return nil
	}), "openbao-transport-tls-handshake-timeout", "")

	flags.Var((funcVar)(func(s string) error {
		c.OpenBao.Token = config.String(s)
		return nil
	}), "openbao-token", "")

	flags.Var((funcVar)(func(s string) error {
		c.OpenBao.OpenBaoAgentTokenFile = config.String(s)
		return nil
	}), "openbao-agent-token-file", "")

	flags.Var((funcBoolVar)(func(b bool) error {
		c.OpenBao.UnwrapToken = config.Bool(b)
		return nil
	}), "openbao-unwrap-token", "")

	flags.Var((funcDurationVar)(func(d time.Duration) error {
		c.OpenBao.DefaultLeaseDuration = config.TimeDuration(d)
		return nil
	}), "openbao-default-lease-duration", "")

	flags.Var((funcVar)(func(s string) error {
		w, err := config.ParseWaitConfig(s)
		if err != nil {
			return err
		}
		c.Wait = w
		return nil
	}), "wait", "")

	flags.BoolVar(&isVersion, "v", false, "")
	flags.BoolVar(&isVersion, "version", false, "")

	// If there was a parser error, stop
	if err := flags.Parse(args); err != nil {
		return nil, nil, false, false, err
	}

	// Error if extra arguments are present
	args = flags.Args()
	if len(args) > 0 {
		return nil, nil, false, false, fmt.Errorf("cli: extra args: %q", args)
	}

	return c, configPaths, dry, isVersion, nil
}

// loadConfigs loads the configuration from the list of paths. The optional
// configuration is the list of overrides to apply at the very end, taking
// precedence over any configurations that were loaded from the paths. If any
// errors occur when reading or parsing those sub-configs, it is returned.
func loadConfigs(paths []string, o *config.Config) (*config.Config, error) {
	finalC := config.DefaultConfig()

	for _, path := range paths {
		c, err := config.FromPath(path)
		if err != nil {
			return nil, err
		}

		finalC = finalC.Merge(c)
	}

	finalC = finalC.Merge(o)
	if o.TemplateErrFatal != nil {
		for _, tmpl := range *finalC.Templates {
			tmpl.ErrFatal = o.TemplateErrFatal
		}
	}
	finalC.Finalize()
	return finalC, nil
}

// logError logs an error message and then returns the given status.
func logError(err error, status int) int {
	log.Printf("[ERR] (cli) %s", err)
	return status
}

func (cli *CLI) setup(conf *config.Config) (*config.Config, error) {
	if err := logging.Setup(&logging.Config{
		Level:             config.StringVal(conf.LogLevel),
		LogFilePath:       config.StringVal(conf.FileLog.LogFilePath),
		LogRotateBytes:    config.IntVal(conf.FileLog.LogRotateBytes),
		LogRotateDuration: config.TimeDurationVal(conf.FileLog.LogRotateDuration),
		LogRotateMaxFiles: config.IntVal(conf.FileLog.LogRotateMaxFiles),
		Syslog:            config.BoolVal(conf.Syslog.Enabled),
		SyslogFacility:    config.StringVal(conf.Syslog.Facility),
		SyslogName:        config.StringVal(conf.Syslog.Name),
		Writer:            cli.errStream,
	}); err != nil {
		return nil, err
	}

	return conf, nil
}

const usage = `Usage: %s [options]

  Watches a series of templates on the file system, writing new changes when
  Miso is updated. It runs until an interrupt is received unless the -once
  flag is specified.

Options:

  -config=<path>
      Sets the path to a configuration file or folder on disk. This can be
      specified multiple times to load multiple files or folders. If multiple
      values are given, they are merged left-to-right, and CLI arguments take
      the top-most precedence.

  -miso-addr=<address>
      Sets the address of the Miso instance

  -miso-auth=<username[:password]>
      Set the basic authentication username and password for communicating
      with Miso.

  -miso-retry
      Use retry logic when communication with Miso fails

  -miso-retry-attempts=<int>
      The number of attempts to use when retrying failed communications

  -miso-retry-backoff=<duration>
      The base amount to use for the backoff duration. This number will be
      increased exponentially for each retry attempt.

  -miso-retry-max-backoff=<duration>
      The maximum limit of the retry backoff duration. Default is one minute.
      0 means infinite. The backoff will increase exponentially until given value.

  -miso-ssl
      Use SSL when connecting to Miso

  -miso-ssl-ca-cert=<string>
      Validate server certificate against this CA certificate file list

  -miso-ssl-ca-path=<string>
      Sets the path to the CA to use for TLS verification

  -miso-ssl-cert=<string>
      SSL client certificate to send to server

  -miso-ssl-key=<string>
      SSL/TLS private key for use in client authentication key exchange

  -miso-ssl-server-name=<string>
      Sets the name of the server to use when validating TLS.

  -miso-ssl-verify
      Verify certificates when connecting via SSL

  -miso-token=<token>
      Sets the Miso API token

  -miso-token-file=<path>
      Sets the path to a file containing the Miso API token

  -miso-transport-dial-keep-alive=<duration>
      Sets the amount of time to use for keep-alives

  -miso-transport-dial-timeout=<duration>
      Sets the amount of time to wait to establish a connection

  -miso-transport-disable-keep-alives
      Disables keep-alives (this will impact performance)

  -miso-transport-max-idle-conns-per-host=<int>
      Sets the maximum number of idle connections to permit per host

  -miso-transport-tls-handshake-timeout=<duration>
      Sets the handshake timeout

  -dedup
      Enable de-duplication mode - reduces load on Miso when many instances of
      Miso Template are rendering a common template

  -default-left-delimiter
      The default left delimiter for templating

  -default-right-delimiter
      The default right delimiter for templating

  -dry
      Print generated templates to stdout instead of rendering

  -exec=<command>
      Enable exec mode to run as a supervisor-like process - the given command
      will receive all signals provided to the parent process and will receive a
      signal when templates change

  -exec-kill-signal=<signal>
      Signal to send when gracefully killing the process

  -exec-kill-timeout=<duration>
      Amount of time to wait before force-killing the child

  -exec-reload-signal=<signal>
      Signal to send when a reload takes place

  -exec-splay=<duration>
      Amount of time to wait before sending signals

  -exec-env-pristine
      Child process should not inherit the parent process's environment.

  -exec-env-custom
      Additional custom environment variables to inject into the child's
      runtime. Even if pristine, allowlist, or denylist is specified, all
      values in this option are given to the child process. Can be specified
      multiple times.

  -exec-env-allowlist
      List of environment variables to exclusively include in the list of
      environment variables exposed to the child process. Only those environment
      variables matching the given patterns are exposed to the child process.
      Wildcards are permitted. Can be specified multiple times.

  -exec-env-denylist
      List of environment variables to exclusively prohibit in the list of
      environment variables exposed to the child process. The values in this
      option take precedence over the values in the allowlist.
      Wildcards are permitted. Can be specified multiple times.

  -kill-signal=<signal>
      Signal to listen to gracefully terminate the process. Default is SIGINT,
      and then SIGTERM also stops the process

  -log-level=<level>
      Set the logging level - values are "debug", "info", "warn", and "err"

  -log-file=<path>
      Write the log to this file. The program adds the time to the name

  -log-rotate-bytes=<int>
      The maximum size of a log file. Default is 0, which means no limit

  -log-rotate-duration=<duration>
      The maximum time that the program writes to one log file. Default is 24h

  -log-rotate-max-files=<int>
      The number of old log files to keep. Default is 0, which means all of
      them. With -1, the program keeps no old files

  -max-stale=<duration>
      Set the maximum staleness and allow stale queries to Miso which will
      distribute work among all servers instead of just the leader

  -once
      Do not run the process as a daemon. This disables wait/quiescence timers.

  -parse-only
      Do not process templates. Parse them for structure.

  -pid-file=<path>
      Path on disk to write the PID of the process

  -reload-signal=<signal>
      Signal to listen to reload configuration

  -retry=<duration>
      The amount of time to wait if Miso returns an error when communicating
      with the API

  -syslog
      Send the output to syslog instead of standard error and standard out. The
      syslog facility defaults to LOCAL0 and can be changed using a
      configuration file

  -syslog-facility=<facility>
      Set the facility where syslog should log - if this attribute is supplied,
      the -syslog flag must also be supplied

  -syslog-name=<name>
      Set the name of the application which will appear in syslog, if this
      attribute is supplied, the -syslog flag must also be supplied

  -template=<template>
      Adds a new template to watch on disk in the format 'in:out(:command)'

  -template-error-fatal=<bool>
      Control whether template errors cause miso-template to immediately exit.
      This overrides the per-template setting.

  -openbao-addr=<address>
      Sets the address of the OpenBao server

  -openbao-renew-token
      Periodically renew the provided OpenBao API token - this defaults to "true"
      and will renew the token at half of the lease duration

  -openbao-retry
      Use retry logic when communication with OpenBao fails

  -openbao-retry-attempts=<int>
      The number of attempts to use when retrying failed communications

  -openbao-retry-backoff=<duration>
      The base amount to use for the backoff duration. This number will be
      increased exponentially for each retry attempt.

  -openbao-retry-max-backoff=<duration>
      The maximum limit of the retry backoff duration. Default is one minute.
      0 means infinite. The backoff will increase exponentially until given value.

  -openbao-ssl
      Specifies whether communications with OpenBao should be done via SSL

  -openbao-ssl-ca-cert=<string>
      Sets the path to the CA certificate to use for TLS verification

  -openbao-ssl-ca-path=<string>
      Sets the path to the CA to use for TLS verification

  -openbao-ssl-cert=<string>
      Sets the path to the certificate to use for TLS verification

  -openbao-ssl-key=<string>
      Sets the path to the key to use for TLS verification

  -openbao-ssl-server-name=<string>
      Sets the name of the server to use when validating TLS.

  -openbao-ssl-verify
      Enable SSL verification for communications with OpenBao.

  -openbao-token=<token>
      Sets the OpenBao API token

  -openbao-agent-token-file=<token-file>
      File to read OpenBao API token from.

  -openbao-transport-dial-keep-alive=<duration>
      Sets the amount of time to use for keep-alives

  -openbao-transport-dial-timeout=<duration>
      Sets the amount of time to wait to establish a connection

  -openbao-transport-disable-keep-alives
      Disables keep-alives (this will impact performance)

  -openbao-transport-max-idle-conns-per-host=<int>
      Sets the maximum number of idle connections to permit per host

  -openbao-transport-max-conns-per-host=<int>
      Sets the maximum number of total connections to permit per host

  -openbao-transport-tls-handshake-timeout=<duration>
      Sets the handshake timeout

  -openbao-unwrap-token
      Unwrap the provided OpenBao API token (see OpenBao documentation for more
      information on this feature)

  -openbao-client-user-agent=<string>
      Sets the User-Agent header of the requests to OpenBao

  -openbao-default-lease-duration=<duration>
      The time after which the program reads a secret again, if the secret has
      no lease

  -wait=<duration>
      Sets the 'min(:max)' amount of time to wait before writing a template (and
      triggering a command)

  -v, -version
      Print the version of this daemon
`
