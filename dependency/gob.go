// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import "encoding/gob"

// RegisterTypes tells gob about the types of the dependencies that the program
// can share in the deduplication mode. A caller can use it more than one time.
func RegisterTypes() {
	gob.Register([]*CatalogService{})
	gob.Register([]*CatalogSnippet{})
	gob.Register([]*HealthService{})
	gob.Register([]*KeyPair{})
	gob.Register([]*Node{})
	gob.Register([]*Partition{})
}
