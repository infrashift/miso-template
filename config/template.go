// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package config

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"text/template"
	"time"
)

const (
	// DefaultTemplateCommandTimeout is the amount of time to wait for a command
	// to return.
	DefaultTemplateCommandTimeout = 30 * time.Second
)

// ErrTemplateStringEmpty is the error returned with the template contents
// are empty.
var ErrTemplateStringEmpty = errors.New("template: cannot be empty") // semscope: allow(NASA-P10-06) a sentinel error

// TemplateConfig is a representation of a template on disk, as well as the
// associated commands and reload instructions.
type TemplateConfig struct {
	// Backup determines if this template should retain a backup. The default
	// value is false.
	Backup *bool `mapstructure:"backup"`

	// Command is the arbitrary command to execute after a template has
	// successfully rendered. This is DEPRECATED. Use Exec instead.
	Command commandList `mapstructure:"command"`

	// CommandTimeout is the amount of time to wait for the command to finish
	// before force-killing it. This is DEPRECATED. Use Exec instead.
	CommandTimeout *time.Duration `mapstructure:"command_timeout"`

	// Contents are the raw template contents to evaluate. Either this or Source
	// must be specified, but not both.
	Contents *string `mapstructure:"contents"`

	// CreateDestDirs tells Miso Template to create the parent directories of
	// the destination path if they do not exist. The default value is true.
	CreateDestDirs *bool `mapstructure:"create_dest_dirs"`

	// Destination is the location on disk where the template should be rendered.
	// This is required unless running in debug/dry mode.
	Destination *string `mapstructure:"destination"`

	// ErrMissingKey is used to control how the template behaves when attempting
	// to index a struct or map key that does not exist.
	ErrMissingKey *bool `mapstructure:"error_on_missing_key"`

	// ErrFatal determines whether template errors should cause the process to
	// exit, or just log and continue.
	ErrFatal *bool `mapstructure:"error_fatal"`

	// Exec is the configuration for the command to run when the template renders
	// successfully.
	Exec *ExecConfig `mapstructure:"exec"`

	// Perms are the file system permissions to use when creating the file on
	// disk. This is useful for when files contain sensitive information, such as
	// secrets from OpenBao.
	Perms *os.FileMode `mapstructure:"perms"`

	// User is the username or uid that will be set when creating the file on disk.
	// Useful when simply setting Perms is not enough.
	User *string `mapstructure:"user"`

	// Uid is equivalent to User when it's a valid int and it's defined for backward compatibility with v0.28.0
	//
	//nolint:revive // var-naming: OpenRonin uses this name.
	Uid *int `mapstructure:"uid"`

	// Group is the group name or gid that will be set when creating the file on disk.
	// Useful when simply setting Perms is not enough.
	Group *string `mapstructure:"group"`

	// Gid is equivalent to Group when it's a valid int and it's defined for backward compatibility with v0.28.0
	Gid *int `mapstructure:"gid"`

	// Source is the path on disk to the template contents to evaluate. Either
	// this or Contents should be specified, but not both.
	Source *string `mapstructure:"source"`

	// Wait configures per-template quiescence timers.
	Wait *WaitConfig `mapstructure:"wait"`

	// LeftDelim and RightDelim are optional configurations to control what
	// delimiter is utilized when parsing the template.
	LeftDelim  *string `mapstructure:"left_delimiter"`
	RightDelim *string `mapstructure:"right_delimiter"`

	// ExtFuncMap is a map of external functions that this template is
	// permitted to run. Allows users to add functions to the library
	// and selectively opaque existing ones. Omitted from json output
	// to prevent errors when the configuration is marshalled for printing.
	ExtFuncMap template.FuncMap `mapstructure:"-" json:"-"`

	// FunctionDenylist is a list of functions that this template is not
	// permitted to run.
	FunctionDenylist []string `mapstructure:"function_denylist"`

	// FunctionDenylistDeprecated is the backward compatible option for
	// FunctionDenylist for configuration supported by v0.25.0 and older. This
	// should not be used directly, use FunctionDenylist instead. Values from
	// this are combined to FunctionDenylist in Finalize().
	FunctionDenylistDeprecated []string `mapstructure:"function_blacklist" json:"-"`

	// SandboxPath is the only directory that the functions file and writeToFile
	// can use. The template cannot start a plugin.
	SandboxPath *string `mapstructure:"sandbox_path"`

	// MapToEnvironmentVariable is the name of the environment variable this
	// template sets. Only a program that contains this package uses it. The
	// program then puts the result of the template in the variable, not in
	// a file. This field is mutually exclusive with `Destination`.
	MapToEnvironmentVariable *string `mapstructure:"-"`
}

// DefaultTemplateConfig returns a configuration that is populated with the
// default values.
func DefaultTemplateConfig() *TemplateConfig {
	return &TemplateConfig{
		Exec:       DefaultExecConfig(),
		Wait:       DefaultWaitConfig(),
		ExtFuncMap: make(template.FuncMap),
	}
}

// Copy returns a deep copy of this configuration.
func (c *TemplateConfig) Copy() *TemplateConfig {
	if c == nil {
		return nil
	}

	o := *c
	o.Exec = c.Exec.Copy()
	o.Wait = c.Wait.Copy()
	o.ExtFuncMap = maps.Clone(c.ExtFuncMap)
	o.FunctionDenylist = slices.Clone(c.FunctionDenylist)
	o.FunctionDenylistDeprecated = slices.Clone(c.FunctionDenylistDeprecated)
	return &o
}

// Merge combines all values in this configuration with the values in the other
// configuration, with values in the other configuration taking precedence.
// Maps and slices are merged, most other values are overwritten. Complex
// structs define their own merge functionality.
func (c *TemplateConfig) Merge(o *TemplateConfig) *TemplateConfig {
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
	r.Backup = override(r.Backup, o.Backup)
	if o.Command != nil {
		r.Command = o.Command
	}
	r.CommandTimeout = override(r.CommandTimeout, o.CommandTimeout)
	r.Contents = override(r.Contents, o.Contents)
	r.CreateDestDirs = override(r.CreateDestDirs, o.CreateDestDirs)
	r.Destination = override(r.Destination, o.Destination)
	r.ErrMissingKey = override(r.ErrMissingKey, o.ErrMissingKey)
	r.ErrFatal = override(r.ErrFatal, o.ErrFatal)
	r.Exec = r.Exec.Merge(o.Exec)
	r.Perms = override(r.Perms, o.Perms)
	r.Source = override(r.Source, o.Source)
	r.User = override(r.User, o.User)
	r.Group = override(r.Group, o.Group)
	r.Uid = override(r.Uid, o.Uid)
	r.Gid = override(r.Gid, o.Gid)
	r.Wait = r.Wait.Merge(o.Wait)
	r.LeftDelim = override(r.LeftDelim, o.LeftDelim)
	r.RightDelim = override(r.RightDelim, o.RightDelim)
	r.SandboxPath = override(r.SandboxPath, o.SandboxPath)
	r.MapToEnvironmentVariable = override(r.MapToEnvironmentVariable, o.MapToEnvironmentVariable)
	r.FunctionDenylist = append(r.FunctionDenylist, o.FunctionDenylist...)
	r.FunctionDenylistDeprecated = append(r.FunctionDenylistDeprecated, o.FunctionDenylistDeprecated...)
	if o.ExtFuncMap != nil && r.ExtFuncMap == nil {
		r.ExtFuncMap = make(template.FuncMap, len(o.ExtFuncMap))
	}
	maps.Copy(r.ExtFuncMap, o.ExtFuncMap)
	return r
}

// Finalize ensures the configuration has no nil pointers and sets default
// values.
func (c *TemplateConfig) Finalize() {
	c.Backup = override(Bool(false), c.Backup)
	c.Contents = override(String(""), c.Contents)
	c.CreateDestDirs = override(Bool(true), c.CreateDestDirs)
	c.Destination = override(String(""), c.Destination)
	c.ErrMissingKey = override(Bool(false), c.ErrMissingKey)
	c.ErrFatal = override(Bool(true), c.ErrFatal)
	c.Perms = override(FileMode(0), c.Perms)
	c.Source = override(String(""), c.Source)
	c.LeftDelim = override(String(""), c.LeftDelim)
	c.RightDelim = override(String(""), c.RightDelim)
	c.SandboxPath = override(String(""), c.SandboxPath)
	c.MapToEnvironmentVariable = override(String(""), c.MapToEnvironmentVariable)

	// A number in uid or gid is an old form of user and group.
	c.User = override(numberText(c.Uid), c.User)
	c.Group = override(numberText(c.Gid), c.Group)

	c.finalizeExec()
	c.Wait = override(DefaultWaitConfig(), c.Wait)
	c.Wait.Finalize()

	if c.ExtFuncMap == nil {
		c.ExtFuncMap = make(template.FuncMap)
	}
	if c.FunctionDenylist == nil && c.FunctionDenylistDeprecated == nil {
		c.FunctionDenylist = []string{}
		c.FunctionDenylistDeprecated = []string{}
	} else {
		c.FunctionDenylist = combineLists(c.FunctionDenylist, c.FunctionDenylistDeprecated)
	}
}

// finalizeExec gives the default values to exec. The fields command and
// command_timeout are an old form of exec.
func (c *TemplateConfig) finalizeExec() {
	if c.Command == nil {
		c.Command = []string{}
	}
	c.CommandTimeout = override(TimeDuration(DefaultTemplateCommandTimeout), c.CommandTimeout)

	c.Exec = override(DefaultExecConfig(), c.Exec)
	if c.Exec.Command == nil {
		c.Exec.Command = c.Command
	}
	c.Exec.Timeout = override(c.CommandTimeout, c.Exec.Timeout)
	c.Exec.Finalize()
}

// numberText gives the number as text. The result is nil if there is no number.
func numberText(number *int) *string {
	if number == nil {
		return nil
	}
	return String(strconv.Itoa(*number))
}

// GoString defines the printable version of this struct.
func (c *TemplateConfig) GoString() string {
	if c == nil {
		return "(*TemplateConfig)(nil)"
	}

	return fmt.Sprintf("&TemplateConfig{"+
		"Backup:%s, "+
		"Command:%s, "+
		"CommandTimeout:%s, "+
		"Contents:%s, "+
		"CreateDestDirs:%s, "+
		"Destination:%s, "+
		"ErrMissingKey:%s, "+
		"ErrFatal:%s, "+
		"Exec:%#v, "+
		"Perms:%s, "+
		"Source:%s, "+
		"Wait:%#v, "+
		"LeftDelim:%s, "+
		"RightDelim:%s, "+
		"ExtFuncMap:%s, "+
		"FunctionDenylist:%s, "+
		"SandboxPath:%s "+
		"MapToEnvironmentVariable:%s"+
		"}",
		BoolGoString(c.Backup),
		c.Command,
		TimeDurationGoString(c.CommandTimeout),
		StringGoString(c.Contents),
		BoolGoString(c.CreateDestDirs),
		StringGoString(c.Destination),
		BoolGoString(c.ErrMissingKey),
		BoolGoString(c.ErrFatal),
		c.Exec,
		FileModeGoString(c.Perms),
		StringGoString(c.Source),
		c.Wait,
		StringGoString(c.LeftDelim),
		StringGoString(c.RightDelim),
		slices.Sorted(maps.Keys(c.ExtFuncMap)),
		combineLists(c.FunctionDenylist, c.FunctionDenylistDeprecated),
		StringGoString(c.SandboxPath),
		StringGoString(c.MapToEnvironmentVariable),
	)
}

// Display is the human-friendly form of this configuration. It tries to
// describe this template in as much detail as possible in a single line, so
// log consumers can uniquely identify it.
func (c *TemplateConfig) Display() string {
	if c == nil {
		return ""
	}

	source := c.Source
	if StringPresent(c.Contents) {
		source = String("(dynamic)")
	}

	destination := c.Destination
	if StringPresent(c.MapToEnvironmentVariable) {
		destination = c.MapToEnvironmentVariable
	}

	return fmt.Sprintf("%q => %q",
		StringVal(source),
		StringVal(destination),
	)
}

// TemplateConfigs is a collection of TemplateConfigs
type TemplateConfigs []*TemplateConfig

// DefaultTemplateConfigs returns a configuration that is populated with the
// default values.
func DefaultTemplateConfigs() *TemplateConfigs {
	return &TemplateConfigs{}
}

// Copy returns a deep copy of this configuration.
func (c *TemplateConfigs) Copy() *TemplateConfigs {
	if c == nil {
		return nil
	}
	o := make(TemplateConfigs, len(*c))
	for i, t := range *c {
		o[i] = t.Copy()
	}
	return &o
}

// Merge combines all values in this configuration with the values in the other
// configuration, with values in the other configuration taking precedence.
// Maps and slices are merged, most other values are overwritten. Complex
// structs define their own merge functionality.
func (c *TemplateConfigs) Merge(o *TemplateConfigs) *TemplateConfigs {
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

	*r = append(*r, *o.Copy()...)

	return r
}

// Finalize ensures the configuration has no nil pointers and sets default
// values.
func (c *TemplateConfigs) Finalize() {
	if c == nil {
		return
	}

	for _, t := range *c {
		t.Finalize()
	}
}

// GoString defines the printable version of this struct.
func (c *TemplateConfigs) GoString() string {
	if c == nil {
		return "(*TemplateConfigs)(nil)"
	}

	s := make([]string, len(*c))
	for i, t := range *c {
		s[i] = t.GoString()
	}

	return "{" + strings.Join(s, ", ") + "}"
}

// ParseTemplateConfig parses a string in the form source:destination:command
// into a TemplateConfig. The command can contain more colons. The destination and
// the command are optional.
func ParseTemplateConfig(s string) (*TemplateConfig, error) {
	parts := strings.SplitN(strings.TrimSpace(s), ":", 3)
	if parts[0] == "" {
		return nil, ErrTemplateStringEmpty
	}
	result := &TemplateConfig{Source: &parts[0]}
	if len(parts) > 1 && parts[1] != "" {
		result.Destination = &parts[1]
	}
	if len(parts) > 2 && parts[2] != "" {
		result.Command = []string{parts[2]}
	}
	return result, nil
}
