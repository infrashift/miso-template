// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package version

import "fmt"

const (
	// Name is the name of the program.
	Name = "miso-template"

	// Version is the SemVer number of the program.
	Version = "0.1.0"

	// VersionPrerelease is the prerelease part of the version, for example "-dev".
	VersionPrerelease = ""
)

var (
	// GitCommit is the commit of the build. The linker sets it.
	GitCommit string

	// HumanVersion is the text that "-version" prints.
	HumanVersion = fmt.Sprintf("%s v%s%s (%s)",
		Name, Version, VersionPrerelease, GitCommit)
)
