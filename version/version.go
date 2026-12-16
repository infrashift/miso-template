// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

// Package version contains the name and the version of the program.
package version

import "fmt"

const (
	// Name is the name of the program.
	Name = "miso-template"

	// Version is the SemVer number of the program.
	Version = "0.1.0"

	// Prerelease is the prerelease part of the version, for example "-dev".
	Prerelease = ""
)

// GitCommit is the commit of the build. The linker sets it.
//
//nolint:gochecknoglobals // The linker can set only a package variable.
var GitCommit string // semscope: allow(NASA-P10-06) the linker sets it

// Human gives the text that "-version" prints.
func Human() string {
	return fmt.Sprintf("%s v%s%s (%s)", Name, Version, Prerelease, GitCommit)
}
