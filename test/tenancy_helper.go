// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/infrashift/openmiso/api"
)

// Tenancy is a partition and a namespace.
type Tenancy struct {
	Partition string
	Namespace string
}

// TenancyHelper makes the partitions and the namespaces of the tests.
type TenancyHelper struct{}

// TestTenancies returns the combinations of partitions and namespaces that the
// tests use. OpenMiso always has partitions and namespaces.
func (t *TenancyHelper) TestTenancies() []*Tenancy {
	return []*Tenancy{
		t.Tenancy("default.default"),
		t.Tenancy("default.bar"),
		t.Tenancy("foo.default"),
		t.Tenancy("foo.bar"),
	}
}

// Tenancy constructs a Tenancy from a concise string representation
// suitable for use in unit tests.
//
// - ""        : partition=""    namespace=""
// - "foo"     : partition="foo" namespace=""
// - "foo.bar" : partition="foo" namespace="bar"
// - <others>  : partition="BAD" namespace="BAD"
func (t *TenancyHelper) Tenancy(s string) *Tenancy {
	parts := strings.Split(s, ".")
	switch len(parts) {
	case 0:
		return &Tenancy{}
	case 1:
		return &Tenancy{
			Partition: parts[0],
		}
	case 2:
		return &Tenancy{
			Partition: parts[0],
			Namespace: parts[1],
		}
	default:
		return &Tenancy{Partition: "BAD", Namespace: "BAD"}
	}
}

// AppendTenancyInfo adds the namespace and the partition to the name of a test.
func (t *TenancyHelper) AppendTenancyInfo(name string, tenancy *Tenancy) string {
	return fmt.Sprintf("%s_%s_Namespace_%s_Partition", name, tenancy.Namespace, tenancy.Partition)
}

// RunWithTenancies runs a test for each tenancy.
func (t *TenancyHelper) RunWithTenancies(testFunc func(tenancy *Tenancy), test *testing.T, testName string) { // semscope: allow(NASA-P10-09) a test is a function
	for _, tenancy := range t.TestTenancies() {
		test.Run(t.AppendTenancyInfo(testName, tenancy), func(*testing.T) {
			testFunc(tenancy)
		})
	}
}

// CaseFunc gives the test cases for a tenancy.
type CaseFunc func(tenancy *Tenancy) []any // semscope: allow(NASA-P10-09) the cases of a test are different for each tenancy

// GenerateTenancyTests gives the test cases for all the tenancies.
func (t *TenancyHelper) GenerateTenancyTests(cases CaseFunc) []any {
	return append(t.GenerateDefaultTenancyTests(cases), t.GenerateNonDefaultTenancyTests(cases)...)
}

// GenerateNonDefaultTenancyTests gives the test cases for the tenancies that are
// not in the default partition.
func (t *TenancyHelper) GenerateNonDefaultTenancyTests(cases CaseFunc) []any {
	return t.generate(cases, false)
}

// GenerateDefaultTenancyTests gives the test cases for the tenancies in the
// default partition.
func (t *TenancyHelper) GenerateDefaultTenancyTests(cases CaseFunc) []any {
	return t.generate(cases, true)
}

func (t *TenancyHelper) generate(cases CaseFunc, inDefault bool) []any {
	var all []any
	for _, tenancy := range t.TestTenancies() {
		if (tenancy.Partition == "default") == inDefault {
			all = append(all, cases(tenancy)...)
		}
	}
	return all
}

// GetUniquePartitions gives each partition of the tenancies one time.
func (t *TenancyHelper) GetUniquePartitions() map[api.Partition]any {
	partitions := make(map[api.Partition]any)
	for _, tenancy := range t.TestTenancies() {
		partitions[api.Partition{Name: tenancy.Partition}] = nil
	}
	return partitions
}
