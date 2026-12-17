// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

// Command miso-template renders templates with data from OpenMiso and OpenBao.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/coreos/go-systemd/v22/daemon"
	"github.com/infrashift/miso-template/config"
	"github.com/infrashift/miso-template/logging"
	"github.com/infrashift/miso-template/manager"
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

// CLI is the program.
type CLI struct {
	// outStream and errStream are the standard output and the standard error.
	outStream, errStream io.Writer

	// signalCh gives the signals for the program.
	signalCh chan os.Signal

	// stopCh closes when a test stops the program.
	stopCh   chan struct{}
	stopOnce sync.Once

	// baseLog is the logger of the configuration. The runner gets it. logger adds
	// the component "cli". Before the program reads the configuration, they
	// write to errStream at the default level.
	baseLog, logger *slog.Logger
}

// NewCLI makes the program with its output streams.
func NewCLI(out, err io.Writer) *CLI {
	cli := &CLI{
		outStream: out,
		errStream: err,
		signalCh:  make(chan os.Signal, 10),
		stopCh:    make(chan struct{}),
	}
	boot, setupErr := logging.Setup(&logging.Config{Level: config.DefaultLogLevel, Writer: err})
	if setupErr != nil {
		// The default level is always correct. Then this does not occur.
		boot = logging.Discard()
	}
	cli.setLogger(boot)
	return cli
}

// setLogger sets the logger of the program.
func (cli *CLI) setLogger(logger *slog.Logger) {
	cli.baseLog = logger
	cli.logger = logger.With("component", "cli")
}

// Run runs the program and gives its exit code. The first argument is the name of
// the program.
func (cli *CLI) Run(args []string) int {
	o, err := parseOptions(args[1:])
	switch {
	case errors.Is(err, flag.ErrHelp):
		return cli.print(fmt.Sprintf(usage, version.Name))
	case err != nil:
		cli.report(err.Error())
		return ExitCodeParseFlagsError
	}

	conf, err := cli.loadConfig(o)
	if err != nil {
		return cli.logError(err, ExitCodeConfigError)
	}
	cli.logger.Info("version", "version", version.Human())
	if o.showVersion {
		cli.logger.Debug("version flag was given, exiting now")
		return cli.print(version.Human() + "\n")
	}
	return cli.supervise(o, conf)
}

// print writes the answer of the program. It gives the exit code.
func (cli *CLI) print(text string) int {
	if _, err := io.WriteString(cli.outStream, text); err != nil {
		return ExitCodeError
	}
	return ExitCodeOK
}

// report writes one line to the standard error. The log can have a different
// destination.
func (cli *CLI) report(text string) {
	if _, err := fmt.Fprintln(cli.errStream, text); err != nil {
		cli.logger.Warn("failed to write to the standard error", "error", err)
	}
}

// supervise starts the runner. Then it waits for the end of the runner and for
// signals. It stops the runner in all cases. So no child process stays after the
// end of the program.
func (cli *CLI) supervise(o *options, conf *config.Config) int {
	// Do not close readyCh, because a runner can send to it during its stop.
	readyCh, done := make(chan struct{}), make(chan struct{})
	defer close(done)
	go notifyReady(readyCh, done, cli.logger)

	current, err := startInstance(o, conf, readyCh, cli.baseLog)
	if err != nil {
		return cli.logError(err, ExitCodeRunnerError)
	}
	defer func() { current.StopImmediately() }()
	signal.Notify(cli.signalCh, signals.Monitored()...)
	defer signal.Stop(cli.signalCh)

	for !isClosed(cli.stopCh) {
		select {
		case err := <-current.ErrCh:
			return cli.exitCode(err)
		case <-current.DoneCh:
			return ExitCodeOK
		case <-cli.stopCh:
			return ExitCodeOK
		case s := <-cli.signalCh:
			cli.logger.Debug("receiving signal", "signal", s.String())
			if s != *current.config.ReloadSignal {
				if stop, code := cli.handleSignal(current, s); stop {
					return code
				}
				continue
			}
			cli.report("Reloading configuration...")
			next, err := cli.prepare(o)
			if err != nil {
				cli.logger.Error("the reload failed, and the old configuration stays in use", "error", err)
				cli.report("Reload failed, the old configuration stays in use: " + err.Error())
				continue
			}
			current.Stop()
			next.SetReadyChannel(readyCh)
			go next.Start()
			current = next
		}
	}
	return ExitCodeOK
}

// instance is a runner with its configuration.
type instance struct {
	*manager.Runner
	config *config.Config
}

// startInstance makes a runner and starts it. The runner writes its records to
// the logger.
func startInstance(o *options, conf *config.Config, readyCh chan struct{}, logger *slog.Logger) (*instance, error) {
	runner, err := manager.NewRunner(conf, o.dry, logger)
	if err != nil {
		return nil, err
	}
	runner.SetReadyChannel(readyCh)
	go runner.Start()
	return &instance{runner, conf}, nil
}

// prepare reads the configuration again and makes a new runner, but does not
// start it. After an error, the old runner can continue with the old
// configuration.
func (cli *CLI) prepare(o *options) (*instance, error) {
	conf, err := cli.loadConfig(o)
	if err != nil {
		return nil, err
	}
	runner, err := manager.NewRunner(conf, o.dry, cli.baseLog)
	if err != nil {
		return nil, err
	}
	return &instance{runner, conf}, nil
}

// notifyReady tells systemd that the program is ready, for each message in
// readyCh. It returns when done closes. It writes the errors to the logger.
func notifyReady(readyCh, done <-chan struct{}, logger *slog.Logger) {
	for !isClosed(done) {
		select {
		case <-readyCh:
			if _, err := daemon.SdNotify(false, daemon.SdNotifyReady); err != nil {
				logger.Warn("failed to signal readiness to systemd", "error", err)
			}
		case <-done:
		}
	}
}

// isClosed reports the end of the channel. The channel must have no data.
func isClosed(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

// exitCode writes the error of the runner to the log and gives the exit code. The
// error can contain the exit code of the child process.
func (cli *CLI) exitCode(err error) int {
	var exitable manager.ErrExitable
	if !errors.As(err, &exitable) {
		return cli.logError(err, ExitCodeRunnerError)
	}
	if exitable.ExitStatus() == 0 {
		cli.logger.Info("the runner stopped", "reason", err.Error())
		return ExitCodeOK
	}
	return cli.logError(err, exitable.ExitStatus())
}

// handleSignal tells if the signal stops the program, and gives the exit code. The
// child process gets each other signal.
func (cli *CLI) handleSignal(current *instance, s os.Signal) (stop bool, code int) {
	stop, code = stopSignal(s, *current.config.KillSignal)
	if stop {
		cli.report("Cleaning up...")
		return true, code
	}
	if err := current.Signal(s); err != nil {
		cli.logger.Warn("failed to send the signal to the child process", "signal", s.String(), "error", err)
	}
	return false, 0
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

// stop stops the program. Only the tests use it.
func (cli *CLI) stop() {
	cli.stopOnce.Do(func() { close(cli.stopCh) })
}

// loadConfig reads the configuration and starts the log. Until the end of the
// function, the logger of the last configuration gets the records.
func (cli *CLI) loadConfig(o *options) (*config.Config, error) {
	conf, err := loadConfigs(o.paths, o.config, cli.baseLog)
	if err != nil {
		return nil, err
	}
	logger, err := logging.Setup(&logging.Config{
		Level:             config.StringVal(conf.LogLevel),
		LogFilePath:       config.StringVal(conf.FileLog.LogFilePath),
		LogRotateBytes:    config.IntVal(conf.FileLog.LogRotateBytes),
		LogRotateDuration: config.TimeDurationVal(conf.FileLog.LogRotateDuration),
		LogRotateMaxFiles: config.IntVal(conf.FileLog.LogRotateMaxFiles),
		Syslog:            config.BoolVal(conf.Syslog.Enabled),
		SyslogFacility:    config.StringVal(conf.Syslog.Facility),
		SyslogName:        config.StringVal(conf.Syslog.Name),
		Writer:            cli.errStream,
	})
	if err != nil {
		return nil, err
	}
	cli.setLogger(logger)
	return conf, nil
}

// loadConfigs reads the configuration from the list of paths. Then it applies
// the overrides in o, which have priority over the files. The function returns
// the first error of the files. The logger gets the warnings.
func loadConfigs(paths []string, o *config.Config, logger *slog.Logger) (*config.Config, error) {
	finalC := config.DefaultConfig()

	for _, path := range paths {
		c, err := config.FromPath(path, logger)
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
func (cli *CLI) logError(err error, status int) int {
	cli.logger.Error("the program stops", "error", err)
	return status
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
      Set the logging level - values are "trace", "debug", "info", "warn",
      "err" and "error"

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
