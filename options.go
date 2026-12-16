// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"github.com/infrashift/miso-template/config"
	"github.com/infrashift/miso-template/signals"
	"github.com/infrashift/miso-template/version"
)

// options is the result of the command line.
type options struct {
	// config has the values of CT_LOCAL_CONFIG and of the options.
	config *config.Config

	// paths is the list of the configuration files and directories.
	paths []string

	// dry writes the templates to the output and not to files.
	dry bool

	// showVersion prints the version and stops the program.
	showVersion bool
}

// parseOptions reads the arguments of the command line, without the name of the
// program.
func parseOptions(args []string) (*options, error) {
	o := &options{config: config.DefaultConfig()}
	if text := os.Getenv("CT_LOCAL_CONFIG"); text != "" {
		local, err := config.Parse(text)
		if err != nil {
			return nil, err
		}
		o.config = o.config.Merge(local)
	}

	f := optionSet{flag.NewFlagSet(version.Name, flag.ContinueOnError)}
	f.SetOutput(io.Discard)
	f.Usage = func() {}
	f.general(o)
	f.exec(o.config.Exec)
	f.log(o.config)
	f.miso(o.config.Miso)
	f.openBao(o.config.OpenBao)
	if err := f.Parse(args); err != nil {
		return nil, err
	}
	if f.NArg() > 0 {
		return nil, fmt.Errorf("cli: extra args: %q", f.Args())
	}
	return o, nil
}

// optionSet is the set of the options. The text of the help is in usage.
type optionSet struct {
	*flag.FlagSet
}

// general adds the options that are not in a different group.
func (f optionSet) general(o *options) {
	c := o.config
	f.BoolVar(&o.dry, "dry", false, "")
	f.BoolVar(&o.showVersion, "v", false, "")
	f.BoolVar(&o.showVersion, "version", false, "")
	f.BoolVar(&c.Once, "once", c.Once, "")
	f.BoolVar(&c.ParseOnly, "parse-only", c.ParseOnly, "")
	f.list("config", &o.paths)
	f.Func("exec", "", func(text string) error {
		c.Exec.Enabled = config.Bool(true)
		c.Exec.Command = []string{text}
		return nil
	})
	f.Func("template", "", func(text string) error {
		t, err := config.ParseTemplateConfig(text)
		if err != nil {
			return err
		}
		*c.Templates = append(*c.Templates, t)
		return nil
	})
	f.Func("wait", "", func(text string) (err error) {
		c.Wait, err = config.ParseWaitConfig(text)
		return err
	})
	f.boolean("dedup", &c.Dedup.Enabled)
	f.text("default-left-delimiter", &c.DefaultDelims.Left)
	f.text("default-right-delimiter", &c.DefaultDelims.Right)
	f.signal("kill-signal", &c.KillSignal)
	f.duration("max-stale", &c.MaxStale)
	f.text("pid-file", &c.PidFile)
	f.signal("reload-signal", &c.ReloadSignal)
	f.boolean("template-error-fatal", &c.TemplateErrFatal)
}

// exec adds the options of the exec mode.
func (f optionSet) exec(c *config.ExecConfig) {
	f.signal("exec-kill-signal", &c.KillSignal)
	f.duration("exec-kill-timeout", &c.KillTimeout)
	f.signal("exec-reload-signal", &c.ReloadSignal)
	f.duration("exec-splay", &c.Splay)
	f.boolean("exec-env-pristine", &c.Env.Pristine)
	f.list("exec-env-custom", &c.Env.Custom)
	f.list("exec-env-allowlist", &c.Env.Allowlist)
	f.list("exec-env-denylist", &c.Env.Denylist)
}

// log adds the options of the log.
func (f optionSet) log(c *config.Config) {
	f.text("log-level", &c.LogLevel)
	f.text("log-file", &c.FileLog.LogFilePath)
	f.number("log-rotate-bytes", &c.FileLog.LogRotateBytes)
	f.duration("log-rotate-duration", &c.FileLog.LogRotateDuration)
	f.number("log-rotate-max-files", &c.FileLog.LogRotateMaxFiles)
	f.boolean("syslog", &c.Syslog.Enabled)
	f.text("syslog-facility", &c.Syslog.Facility)
	f.text("syslog-name", &c.Syslog.Name)
}

// miso adds the options of the connection to OpenMiso.
func (f optionSet) miso(c *config.MisoConfig) {
	f.Func("miso-auth", "", func(text string) (err error) {
		c.Auth, err = config.ParseAuthConfig(text)
		return err
	})
	f.text("miso-addr", &c.Address)
	f.boolean("miso-retry", &c.Retry.Enabled)
	f.number("miso-retry-attempts", &c.Retry.Attempts)
	f.duration("miso-retry-backoff", &c.Retry.Backoff)
	f.duration("miso-retry-max-backoff", &c.Retry.MaxBackoff)
	f.boolean("miso-ssl", &c.SSL.Enabled)
	f.text("miso-ssl-ca-cert", &c.SSL.CaCert)
	f.text("miso-ssl-ca-path", &c.SSL.CaPath)
	f.text("miso-ssl-cert", &c.SSL.Cert)
	f.text("miso-ssl-key", &c.SSL.Key)
	f.text("miso-ssl-server-name", &c.SSL.ServerName)
	f.boolean("miso-ssl-verify", &c.SSL.Verify)
	f.text("miso-token", &c.Token)
	f.text("miso-token-file", &c.TokenFile)
	f.duration("miso-transport-dial-keep-alive", &c.Transport.DialKeepAlive)
	f.duration("miso-transport-dial-timeout", &c.Transport.DialTimeout)
	f.boolean("miso-transport-disable-keep-alives", &c.Transport.DisableKeepAlives)
	f.number("miso-transport-max-idle-conns-per-host", &c.Transport.MaxIdleConnsPerHost)
	f.duration("miso-transport-tls-handshake-timeout", &c.Transport.TLSHandshakeTimeout)
	f.duration("retry", &c.Retry.Backoff)
}

// openBao adds the options of the connection to OpenBao.
func (f optionSet) openBao(c *config.OpenBaoConfig) {
	f.text("openbao-addr", &c.Address)
	f.boolean("openbao-renew-token", &c.RenewToken)
	f.boolean("openbao-retry", &c.Retry.Enabled)
	f.number("openbao-retry-attempts", &c.Retry.Attempts)
	f.duration("openbao-retry-backoff", &c.Retry.Backoff)
	f.duration("openbao-retry-max-backoff", &c.Retry.MaxBackoff)
	f.text("openbao-client-user-agent", &c.ClientUserAgent)
	f.boolean("openbao-ssl", &c.SSL.Enabled)
	f.text("openbao-ssl-ca-cert", &c.SSL.CaCert)
	f.text("openbao-ssl-ca-path", &c.SSL.CaPath)
	f.text("openbao-ssl-cert", &c.SSL.Cert)
	f.text("openbao-ssl-key", &c.SSL.Key)
	f.text("openbao-ssl-server-name", &c.SSL.ServerName)
	f.boolean("openbao-ssl-verify", &c.SSL.Verify)
	f.duration("openbao-transport-dial-keep-alive", &c.Transport.DialKeepAlive)
	f.duration("openbao-transport-dial-timeout", &c.Transport.DialTimeout)
	f.boolean("openbao-transport-disable-keep-alives", &c.Transport.DisableKeepAlives)
	f.number("openbao-transport-max-idle-conns-per-host", &c.Transport.MaxIdleConnsPerHost)
	f.number("openbao-transport-max-conns-per-host", &c.Transport.MaxConnsPerHost)
	f.duration("openbao-transport-tls-handshake-timeout", &c.Transport.TLSHandshakeTimeout)
	f.text("openbao-token", &c.Token)
	f.text("openbao-agent-token-file", &c.OpenBaoAgentTokenFile)
	f.boolean("openbao-unwrap-token", &c.UnwrapToken)
	f.duration("openbao-default-lease-duration", &c.DefaultLeaseDuration)
}

// text adds an option for a text.
func (f optionSet) text(name string, target **string) { // semscope: allow(NASA-P10-09) a value that is not set is a nil pointer
	f.Func(name, "", func(text string) error {
		*target = &text
		return nil
	})
}

// list adds an option for a list. Each use of the option adds one text.
func (f optionSet) list(name string, target *[]string) {
	f.Func(name, "", func(text string) error {
		*target = append(*target, text)
		return nil
	})
}

// boolean adds an option that is true or false. Without a value, it is true.
func (f optionSet) boolean(name string, target **bool) { // semscope: allow(NASA-P10-09) a value that is not set is a nil pointer
	f.BoolFunc(name, "", func(text string) error {
		value, err := strconv.ParseBool(text)
		*target = &value
		return err
	})
}

// number adds an option for a whole number.
func (f optionSet) number(name string, target **int) { // semscope: allow(NASA-P10-09) a value that is not set is a nil pointer
	f.Func(name, "", func(text string) error {
		value, err := strconv.ParseInt(text, 10, 32)
		*target = config.Int(int(value))
		return err
	})
}

// duration adds an option for a time, for example 10s.
func (f optionSet) duration(name string, target **time.Duration) { // semscope: allow(NASA-P10-09) a value that is not set is a nil pointer
	f.Func(name, "", func(text string) error {
		value, err := time.ParseDuration(text)
		*target = &value
		return err
	})
}

// signal adds an option for the name of a signal.
func (f optionSet) signal(name string, target **os.Signal) { // semscope: allow(NASA-P10-09) a value that is not set is a nil pointer
	f.Func(name, "", func(text string) error {
		value, err := signals.Parse(text)
		*target = &value
		return err
	})
}
