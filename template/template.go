// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package template

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"text/template"
	"time"

	"github.com/Masterminds/sprig/v3"
	"github.com/ryanuber/go-glob"

	"github.com/infrashift/miso-template/config"
	dep "github.com/infrashift/miso-template/dependency"
)

var (
	// ErrTemplateContentsAndSource is the error returned when a template
	// specifies both a "source" and "content" argument, which is not valid.
	ErrTemplateContentsAndSource = errors.New("template: cannot specify both 'source' and 'contents'") // semscope: allow(NASA-P10-06) a sentinel error

	// ErrTemplateMissingContentsAndSource is the error returned when a template
	// does not specify either a "source" or "content" argument, which is not
	// valid.
	ErrTemplateMissingContentsAndSource = errors.New("template: must specify exactly one of 'source' or 'contents'") // semscope: allow(NASA-P10-06) a sentinel error

	// ErrMissingReaderFunction is the error returned when the template
	// configuration is missing a reader function.
	ErrMissingReaderFunction = errors.New("template: missing a reader function") // semscope: allow(NASA-P10-06) a sentinel error
)

// Template is the internal representation of an individual template to process.
// The template retains the relationship between its contents and is
// responsible for it's own execution.
type Template struct {
	// contents is the string contents for the template. It is either given
	// during template creation or read from disk when initialized.
	contents string

	// source is the original location of the template. This may be undefined if
	// the template was dynamically defined.
	source string

	// destination file/path to which the template is rendered
	destination string

	// leftDelim and rightDelim are the template delimiters.
	leftDelim  string
	rightDelim string

	// hash stores the hex version of the sha
	hash string

	// errMissingKey causes the template processing to exit immediately if a map
	// is indexed with a key that does not exist.
	errMissingKey bool

	// errFatal determines whether template errors should cause the process to
	// exit, or just log and continue.
	errFatal bool

	// FuncMap is a map of external functions that this template is
	// permitted to run. Allows users to add functions to the library
	// and selectively opaque existing ones.
	extFuncMap template.FuncMap

	// functionDenylist are functions not permitted to be executed
	// when we render this template
	functionDenylist []string

	// sandboxPath adds a prefix to any path provided to the `file` function
	// and causes an error if a relative path tries to traverse outside that
	// prefix.
	sandboxPath string

	// local reference to configuration for this template
	config *config.TemplateConfig
}

// NewTemplateInput is used as input when creating the template.
type NewTemplateInput struct {
	// Source is the location on disk to the file.
	Source string

	// Destination is the file on disk to render/write the template output.
	Destination string

	// Contents are the raw template contents.
	Contents string

	// ErrMissingKey causes the template parser to exit immediately with an error
	// when a map is indexed with a key that does not exist.
	ErrMissingKey bool

	// ErrFatal determines whether template errors should cause the process to
	// exit, or just log and continue.
	ErrFatal bool

	// LeftDelim and RightDelim are the template delimiters.
	LeftDelim  string
	RightDelim string

	// ExtFuncMap is a map of external functions that this template is
	// permitted to run. Allows users to add functions to the library
	// and selectively opaque existing ones.
	ExtFuncMap template.FuncMap

	// FunctionDenylist are functions not permitted to be executed
	// when we render this template
	FunctionDenylist []string

	// SandboxPath is the only directory that the functions file and writeToFile
	// can use. The template cannot start a plugin.
	SandboxPath string

	// Config keeps local reference to config struct
	Config *config.TemplateConfig

	// ReaderFunc is called to read in any source file
	ReaderFunc config.Reader
}

// NewTemplate creates and parses a new Miso Template template at the given
// path. If the template does not exist, an error is returned. During
// initialization, the template is read and is parsed for dependencies. Any
// errors that occur are returned.
func NewTemplate(i *NewTemplateInput) (*Template, error) {
	if i == nil {
		i = &NewTemplateInput{}
	}

	// Validate that we are either given the path or the explicit contents
	if i.Source != "" && i.Contents != "" {
		return nil, ErrTemplateContentsAndSource
	} else if i.Source == "" && i.Contents == "" {
		return nil, ErrTemplateMissingContentsAndSource
	}

	var t Template
	t.source = i.Source
	t.contents = i.Contents
	t.leftDelim = i.LeftDelim
	t.rightDelim = i.RightDelim
	t.errMissingKey = i.ErrMissingKey
	t.errFatal = i.ErrFatal
	t.extFuncMap = maps.Clone(i.ExtFuncMap)
	t.functionDenylist = i.FunctionDenylist
	t.sandboxPath = i.SandboxPath
	t.destination = i.Destination
	t.config = i.Config

	if i.Source != "" {
		if i.ReaderFunc == nil {
			return nil, ErrMissingReaderFunction
		}
		contents, err := i.ReaderFunc(i.Source)
		if err != nil {
			return nil, fmt.Errorf("failed to read template: %w", err)
		}
		t.contents = string(contents)
	}

	// Compute the sha256, encode as hex
	hash := sha256.Sum256([]byte(t.source + "\x00" + t.contents + "\x00" + t.destination))
	t.hash = hex.EncodeToString(hash[:])

	return &t, nil
}

// ID returns the identifier for this template.
func (t *Template) ID() string {
	return t.hash
}

// Contents returns the raw contents of the template.
func (t *Template) Contents() string {
	return t.contents
}

// Config returns the template's config
func (t *Template) Config() *config.TemplateConfig {
	return t.config
}

// Source returns the filepath source of this template.
func (t *Template) Source() string {
	if t.source == "" {
		return "(dynamic)"
	}
	return t.source
}

// ErrFatal indicates whether errors in this template should be fatal.
func (t *Template) ErrFatal() bool {
	return t.errFatal
}

// ExecuteInput is used as input to the template's execute function.
type ExecuteInput struct {
	// Brain is the brain where data for the template is stored.
	Brain *Brain

	// Env is a custom environment provided to the template for envvar resolution.
	// Values specified here will take precedence over any values in the
	// environment when using the `env` function.
	Env []string

	// ParseOnly makes sure that the template starts no plugin.
	ParseOnly bool

	// now is the time for the function timestamp. The default is the current time.
	now time.Time
}

// ExecuteResult is the result of the template execution.
type ExecuteResult struct {
	// Used is the set of dependencies that were used.
	Used *dep.Set

	// Missing is the set of dependencies that were missing.
	Missing *dep.Set

	// Output is the rendered result.
	Output []byte

	// Writes is the list of the files that the template writes with writeToFile.
	// Give it to WriteFiles when the template has all its data.
	Writes []FileWrite
}

// Execute evaluates this template in the provided context.
func (t *Template) Execute(i *ExecuteInput) (*ExecuteResult, error) {
	if i == nil {
		i = &ExecuteInput{}
	}

	brain := i.Brain
	if brain == nil {
		brain = NewBrain()
	}
	now := i.now
	if now.IsZero() {
		now = time.Now()
	}

	var used, missing dep.Set
	var writes []FileWrite

	tmpl := template.New("")
	tmpl.Delims(t.leftDelim, t.rightDelim)

	tmpl.Funcs(funcMap(&funcMapInput{
		newTmpl:          tmpl,
		brain:            brain,
		now:              now.UTC(),
		env:              i.Env,
		used:             &used,
		missing:          &missing,
		extFuncMap:       t.extFuncMap,
		functionDenylist: t.functionDenylist,
		sandboxPath:      t.sandboxPath,
		destination:      t.destination,
		writes:           &writes,
		parseOnly:        i.ParseOnly,
	}))

	if t.errMissingKey {
		tmpl.Option("missingkey=error")
	} else {
		tmpl.Option("missingkey=zero")
	}

	tmpl, err := tmpl.Parse(t.contents)
	if err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}

	// Execute the template into the writer
	var b bytes.Buffer
	if err := tmpl.Execute(&b, nil); err != nil {
		return nil, fmt.Errorf("execute: %w", redact(&used, brain, err))
	}

	return &ExecuteResult{
		Used:    &used,
		Missing: &missing,
		Output:  b.Bytes(),
		Writes:  writes,
	}, nil
}

// funcMapInput is input to the funcMap, which builds the template functions.
type funcMapInput struct {
	newTmpl          *template.Template
	brain            *Brain
	now              time.Time
	env              []string
	extFuncMap       template.FuncMap
	functionDenylist []string
	sandboxPath      string
	destination      string
	used             *dep.Set
	missing          *dep.Set
	writes           *[]FileWrite
	parseOnly        bool
}

// funcMap gives all the functions that the template can use.
func funcMap(i *funcMapInput) template.FuncMap {
	r := queryFuncs(i)
	maps.Copy(r, contextFuncs(i))
	maps.Copy(r, collectionFuncs())
	maps.Copy(r, textFuncs())
	maps.Copy(r, formatFuncs())
	for name, fn := range sprig.HermeticTxtFuncMap() {
		r["sprig_"+name] = fn
	}
	maps.Copy(r, i.extFuncMap)

	// A pattern in the list can deny many functions, for example sprig_*.
	for _, pattern := range i.functionDenylist {
		for name := range r {
			if glob.Glob(pattern, name) {
				r[name] = denied
			}
		}
	}
	return r
}

// queryFuncs gives the functions that read data from OpenMiso, from OpenBao or
// from a file.
func queryFuncs(i *funcMapInput) template.FuncMap {
	return template.FuncMap{
		"datacenters":  i.datacenters,
		"file":         i.file,
		"key":          i.key,
		"keyExists":    i.keyExists,
		"keyOrDefault": i.keyOrDefault,
		"ls":           i.ls,
		"safeLs":       i.safeLs,
		"node":         i.node,
		"nodes":        i.nodes,
		"partitions":   i.partitions,
		"peerings":     i.peerings,
		"secret":       i.secret,
		"secrets":      i.secrets,
		"service":      i.service,
		"connect":      i.connect,
		"services":     i.services,
		"tree":         i.tree,
		"safeTree":     i.safeTree,
		"caRoots":      i.caRoots,
		"caLeaf":       i.caLeaf,
		"pkiCert":      i.pkiCert,
	}
}

// contextFuncs gives the functions that use the context of the template.
func contextFuncs(i *funcMapInput) template.FuncMap {
	var scratch Scratch
	return template.FuncMap{
		"scratch":         func() *Scratch { return &scratch },
		"env":             i.getEnv,
		"mustEnv":         i.mustEnv,
		"envOrDefault":    i.envOrDefault,
		"executeTemplate": i.executeTemplate,
		"plugin":          i.plugin,
		"timestamp":       i.timestamp,
		"writeToFile":     i.writeToFile,
	}
}

// collectionFuncs gives the functions for lists and maps.
func collectionFuncs() template.FuncMap {
	return template.FuncMap{
		"byKey":                byKey,
		"byMeta":               byMeta,
		"byPort":               byPort,
		"byTag":                byTag,
		"contains":             contains,
		"containsAll":          containsAll,
		"containsAny":          containsAny,
		"containsNone":         containsNone,
		"containsNotAll":       containsNotAll,
		"explode":              explode,
		"explodeMap":           explodeMap,
		"in":                   in,
		"join":                 join,
		"loop":                 loop,
		"mergeMap":             mergeMap,
		"mergeMapWithOverride": mergeMapWithOverride,
		"split":                split,
		"splitToMap":           splitToMap,
	}
}

// textFuncs gives the functions that change a text.
func textFuncs() template.FuncMap {
	return template.FuncMap{
		"base64Decode":    base64Decode,
		"base64Encode":    base64Encode,
		"base64URLDecode": base64URLDecode,
		"base64URLEncode": base64URLEncode,
		"hmacSHA256Hex":   hmacSHA256Hex,
		"indent":          indent,
		"md5sum":          md5sum,
		"regexMatch":      regexMatch,
		"regexReplaceAll": regexReplaceAll,
		"replaceAll":      replaceAll,
		"sha256Hex":       sha256Hex,
		"sockaddr":        sockaddr,
		"toLower":         toLower,
		"toTitle":         toTitle,
		"toUpper":         toUpper,
		"trim":            trim,
		"trimPrefix":      trimPrefix,
		"trimSpace":       trimSpace,
		"trimSuffix":      trimSuffix,
	}
}

// formatFuncs gives the functions that read a format, write a format or
// calculate.
func formatFuncs() template.FuncMap {
	return template.FuncMap{
		"parseBool":             parseBool,
		"parseFloat":            parseFloat,
		"parseInt":              parseInt,
		"parseJSON":             parseJSON,
		"parseUint":             parseUint,
		"parseYAML":             parseYAML,
		"toJSON":                toJSON,
		"toJSONPretty":          toJSONPretty,
		"toTOML":                toTOML,
		"toUnescapedJSON":       toUnescapedJSON,
		"toUnescapedJSONPretty": toUnescapedJSONPretty,
		"toYAML":                toYAML,

		"add":      add,
		"subtract": subtract,
		"multiply": multiply,
		"divide":   divide,
		"modulo":   modulo,
		"minimum":  minimum,
		"maximum":  maximum,

		"spew_dump":    spewDump,
		"spew_printf":  spewPrintf,
		"spew_sdump":   spewSdump,
		"spew_sprintf": spewSprintf,
	}
}
