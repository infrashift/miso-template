// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package config

import (
	"fmt"
	"log"
	"os"
	"os/user"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/infrashift/miso-template/renderer"
)

const (
	// DefaultLogLevel is the default logging level.
	DefaultLogLevel = "WARN"

	// DefaultMaxStale is the default staleness permitted. This enables stale
	// queries by default for performance reasons.
	DefaultMaxStale = 2 * time.Second

	// DefaultReloadSignal is the default signal for reload.
	DefaultReloadSignal = syscall.SIGHUP

	// DefaultKillSignal is the default signal for termination.
	DefaultKillSignal = syscall.SIGINT

	// DefaultBlockQueryWaitTime is amount of time in seconds to do a blocking query for
	DefaultBlockQueryWaitTime = 60 * time.Second
)

// Config is the configuration of Miso Template.
type Config struct {
	// Miso is the configuration of the connection to OpenMiso.
	Miso *MisoConfig `mapstructure:"miso"`

	// Dedup is used to configure the dedup settings
	Dedup *DedupConfig `mapstructure:"deduplicate"`

	// DefaultDelims is used to configure the default delimiters for templates
	DefaultDelims *DefaultDelims `mapstructure:"default_delimiters"`

	// Exec is the configuration for exec/supervise mode.
	Exec *ExecConfig `mapstructure:"exec"`

	// KillSignal is the signal to listen for a graceful terminate event.
	KillSignal *os.Signal `mapstructure:"kill_signal"`

	// LogLevel is the level with which to log for this config.
	LogLevel *string `mapstructure:"log_level"`

	// FileLog is the configuration for file logging.
	FileLog *LogFileConfig `mapstructure:"log_file"`

	// MaxStale is the maximum age of data from an OpenMiso server that is not the
	// leader. The server gives the age in LastContact. When MaxStale is not zero,
	// Miso Template can ask each server, not only the leader.
	MaxStale *time.Duration `mapstructure:"max_stale"`

	// PidFile is the path on disk where a PID file should be written containing
	// this processes PID.
	PidFile *string `mapstructure:"pid_file"`

	// ReloadSignal is the signal to listen for a reload event.
	ReloadSignal *os.Signal `mapstructure:"reload_signal"`

	// Syslog is the configuration for syslog.
	Syslog *SyslogConfig `mapstructure:"syslog"`

	// Templates is the list of templates.
	Templates *TemplateConfigs `mapstructure:"template"`

	// TemplateErrFatal determines whether template errors should cause the
	// process to exit, or just log and continue.
	TemplateErrFatal *bool `mapstructure:"template_error_fatal"`

	// OpenBao is the configuration of the connection to an OpenBao server.
	OpenBao *OpenBaoConfig `mapstructure:"openbao"`

	// Wait is the quiescence timers.
	Wait *WaitConfig `mapstructure:"wait"`

	// Additional command line options
	// Run once, executing each template exactly once, and exit
	Once bool `mapstructure:"once"`

	// ParseOnly prevents any rendering and only loads the templates for
	// checking well formedness.
	ParseOnly bool `mapstructure:"-"`

	// BlockQueryWaitTime is amount of time in seconds to do a blocking query for
	BlockQueryWaitTime *time.Duration `mapstructure:"block_query_wait"`

	// ErrOnFailedLookup, when enabled, will trigger an error if a dependency
	// fails to return a value.
	ErrOnFailedLookup bool `mapstructure:"err_on_failed_lookup"`

	// RendererFunc writes a template. The default is renderer.Render. Only a
	// program that contains this package sets it.
	RendererFunc renderer.Renderer `mapstructure:"-" json:"-"`

	// ReaderFunc reads the source of a template. The default is os.ReadFile. Only
	// a program that contains this package sets it.
	ReaderFunc Reader `mapstructure:"-" json:"-"`
}

// Reader reads a file, as os.ReadFile does. A program that contains Miso
// Template can give a different function in Config.ReaderFunc, for example to
// read a virtual file.
type Reader func(src string) ([]byte, error) // semscope: allow(NASA-P10-09) OpenRonin sets its own function

// Copy returns a deep copy of the current configuration. This is useful because
// the nested data structures may be shared.
func (c *Config) Copy() *Config {
	if c == nil {
		return nil
	}
	o := *c
	o.Miso = c.Miso.Copy()
	o.Dedup = c.Dedup.Copy()
	o.DefaultDelims = c.DefaultDelims.Copy()
	o.Exec = c.Exec.Copy()
	o.FileLog = c.FileLog.Copy()
	o.Syslog = c.Syslog.Copy()
	o.Templates = c.Templates.Copy()
	o.OpenBao = c.OpenBao.Copy()
	o.Wait = c.Wait.Copy()
	return &o
}

// Merge merges the values in config into this config object. Values in the
// config object overwrite the values in c.
func (c *Config) Merge(o *Config) *Config {
	if c == nil {
		if o == nil {
			return nil
		}
		return o.Copy()
	}

	if o == nil {
		return c.Copy()
	}

	r := c.Copy()
	r.Miso = r.Miso.Merge(o.Miso)
	r.Dedup = r.Dedup.Merge(o.Dedup)
	r.DefaultDelims = r.DefaultDelims.Merge(o.DefaultDelims)
	r.Exec = r.Exec.Merge(o.Exec)
	r.KillSignal = override(r.KillSignal, o.KillSignal)
	r.LogLevel = override(r.LogLevel, o.LogLevel)
	r.MaxStale = override(r.MaxStale, o.MaxStale)
	r.PidFile = override(r.PidFile, o.PidFile)
	r.ReloadSignal = override(r.ReloadSignal, o.ReloadSignal)
	r.FileLog = r.FileLog.Merge(o.FileLog)
	r.Syslog = r.Syslog.Merge(o.Syslog)
	r.Templates = r.Templates.Merge(o.Templates)
	r.TemplateErrFatal = override(r.TemplateErrFatal, o.TemplateErrFatal)
	r.OpenBao = r.OpenBao.Merge(o.OpenBao)
	r.Wait = r.Wait.Merge(o.Wait)
	r.BlockQueryWaitTime = override(r.BlockQueryWaitTime, o.BlockQueryWaitTime)

	// These options have no nil value. One of the two configurations can set them.
	r.Once = r.Once || o.Once
	r.ParseOnly = r.ParseOnly || o.ParseOnly
	r.ErrOnFailedLookup = r.ErrOnFailedLookup || o.ErrOnFailedLookup

	if o.RendererFunc != nil {
		r.RendererFunc = o.RendererFunc
	}
	if o.ReaderFunc != nil {
		r.ReaderFunc = o.ReaderFunc
	}
	return r
}

// Must returns a config object that must compile. If there are any errors, this
// function will panic. This is most useful in testing or constants.
func Must(s string) *Config {
	c, err := Parse(s)
	if err != nil {
		log.Fatal(err)
	}
	return c
}

// TestConfig returns a default, finalized config, with the provided
// configuration taking precedence.
func TestConfig(c *Config) *Config {
	d := DefaultConfig().Merge(c)
	d.Finalize()
	return d
}

// FromFile reads a configuration file. Its name must end in .cue or .json.
func FromFile(path string) (*Config, error) {
	ok, err := isConfigFile(path)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("%s: the name of a configuration file must end in .cue or .json", path)
	}
	return readConfig(path)
}

// FromPath reads a configuration file or all the files in a directory and in its
// subdirectories. In a directory, it reads the files with the suffixes .cue and
// .json, in the order of their names. A later value replaces an earlier one.
func FromPath(path string) (*Config, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("missing file/folder: %w", err)
	}
	switch {
	case info.Mode().IsRegular():
		return FromFile(path)
	case !info.IsDir():
		return nil, fmt.Errorf("%s: unknown file type %q", path, info.Mode())
	}

	// WalkDir does not follow the symbolic links to directories.
	var merged *Config
	err = filepath.WalkDir(path, func(name string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		ok, err := isConfigFile(name)
		if err != nil {
			return err
		}
		if !ok {
			log.Printf("[WARN] (config) %s is not a .cue or .json file: ignored", name)
			return nil
		}
		next, err := readConfig(name)
		if err != nil {
			return err
		}
		merged = merged.Merge(next)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return merged, nil
}

// GoString defines the printable version of this struct.
func (c *Config) GoString() string {
	if c == nil {
		return "(*Config)(nil)"
	}

	return fmt.Sprintf("&Config{"+
		"Miso:%#v, "+
		"Dedup:%#v, "+
		"DefaultDelims:%#v, "+
		"Exec:%#v, "+
		"KillSignal:%s, "+
		"LogLevel:%s, "+
		"MaxStale:%s, "+
		"PidFile:%s, "+
		"ReloadSignal:%s, "+
		"FileLog:%#v, "+
		"Syslog:%#v, "+
		"Templates:%#v, "+
		"TemplateErrFatal:%s, "+
		"OpenBao:%#v, "+
		"Wait:%#v, "+
		"Once:%#v, "+
		"BlockQueryWaitTime:%#v, "+
		"ErrOnFailedLookup:%#v"+
		"}",
		c.Miso,
		c.Dedup,
		c.DefaultDelims,
		c.Exec,
		SignalGoString(c.KillSignal),
		StringGoString(c.LogLevel),
		TimeDurationGoString(c.MaxStale),
		StringGoString(c.PidFile),
		SignalGoString(c.ReloadSignal),
		c.FileLog,
		c.Syslog,
		c.Templates,
		BoolGoString(c.TemplateErrFatal),
		c.OpenBao,
		c.Wait,
		c.Once,
		TimeDurationGoString(c.BlockQueryWaitTime),
		c.ErrOnFailedLookup,
	)
}

// Diff gives the fields that are different. It is for tests.
func (c *Config) Diff(actual *Config) string {
	var b strings.Builder
	expected, got := reflect.ValueOf(*c), reflect.ValueOf(*actual)
	for i := range expected.NumField() {
		exp, act := expected.Field(i).Interface(), got.Field(i).Interface()
		if !reflect.DeepEqual(exp, act) {
			fmt.Fprintf(&b, "\n%s:\n\texp: %#v\n\tact: %#v\n", expected.Type().Field(i).Name, exp, act)
		}
	}
	return b.String()
}

// DefaultConfig returns the default configuration struct. Certain environment
// variables may be set which control the values for the default configuration.
func DefaultConfig() *Config {
	return &Config{
		Miso:          DefaultMisoConfig(),
		Dedup:         DefaultDedupConfig(),
		DefaultDelims: DefaultDefaultDelims(),
		Exec:          DefaultExecConfig(),
		FileLog:       DefaultLogFileConfig(),
		Syslog:        DefaultSyslogConfig(),
		Templates:     DefaultTemplateConfigs(),
		OpenBao:       DefaultOpenBaoConfig(),
		Wait:          DefaultWaitConfig(),
	}
}

// Finalize ensures all configuration options have the default values, so it
// is safe to dereference the pointers later down the line. It also
// intelligently tries to activate stanzas that should be "enabled" because
// data was given, but the user did not explicitly add "Enabled: true" to the
// configuration.
func (c *Config) Finalize() {
	if c == nil {
		return
	}
	logLevel := stringFromEnv([]string{"CT_LOG", "MISO_TEMPLATE_LOG", "MISO_TEMPLATE_LOG_LEVEL"}, DefaultLogLevel)
	c.LogLevel = override(logLevel, c.LogLevel)
	c.KillSignal = override(Signal(DefaultKillSignal), c.KillSignal)
	c.ReloadSignal = override(Signal(DefaultReloadSignal), c.ReloadSignal)
	c.MaxStale = override(TimeDuration(DefaultMaxStale), c.MaxStale)
	c.PidFile = override(String(""), c.PidFile)
	c.BlockQueryWaitTime = override(TimeDuration(DefaultBlockQueryWaitTime), c.BlockQueryWaitTime)
	if c.RendererFunc == nil {
		c.RendererFunc = renderer.Render
	}
	if c.ReaderFunc == nil {
		c.ReaderFunc = os.ReadFile
	}

	c.Templates = override(DefaultTemplateConfigs(), c.Templates)
	for _, tmpl := range *c.Templates {
		tmpl.ErrFatal = override(c.TemplateErrFatal, tmpl.ErrFatal)
	}
	if c.Once {
		c.Wait = &WaitConfig{Enabled: Bool(false)}
	}
	c.finalizeSections()
}

// finalizeSections gives the default values to the sections.
func (c *Config) finalizeSections() {
	c.Miso = override(DefaultMisoConfig(), c.Miso)
	c.Miso.Finalize()
	c.Dedup = override(DefaultDedupConfig(), c.Dedup)
	c.Dedup.Finalize()
	c.DefaultDelims = override(DefaultDefaultDelims(), c.DefaultDelims)
	c.Exec = override(DefaultExecConfig(), c.Exec)
	c.Exec.Finalize()
	c.FileLog = override(DefaultLogFileConfig(), c.FileLog)
	c.FileLog.Finalize()
	c.Syslog = override(DefaultSyslogConfig(), c.Syslog)
	c.Syslog.Finalize()
	c.Templates.Finalize()
	c.OpenBao = override(DefaultOpenBaoConfig(), c.OpenBao)
	c.OpenBao.Finalize()
	c.Wait = override(DefaultWaitConfig(), c.Wait)
	c.Wait.Finalize()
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

func stringFromEnv(list []string, def string) *string {
	for _, s := range list {
		if v := os.Getenv(s); v != "" {
			return String(strings.TrimSpace(v))
		}
	}
	return String(def)
}

func stringFromFile(list []string, def string) *string {
	for _, s := range list {
		c, err := os.ReadFile(s) //nolint:gosec // G304: the configuration gives the path.
		if err == nil {
			return String(strings.TrimSpace(string(c)))
		}
	}
	return String(def)
}

func antiboolFromEnv(list []string, def bool) *bool {
	for _, s := range list {
		if v := os.Getenv(s); v != "" {
			b, err := strconv.ParseBool(v)
			if err == nil {
				return Bool(!b)
			}
		}
	}
	return Bool(def)
}

func boolFromEnv(list []string, def bool) *bool {
	for _, s := range list {
		if v := os.Getenv(s); v != "" {
			b, err := strconv.ParseBool(v)
			if err == nil {
				return Bool(b)
			}
		}
	}
	return Bool(def)
}
