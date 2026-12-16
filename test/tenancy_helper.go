// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/infrashift/openmiso/api"
)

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

func (t *TenancyHelper) AppendTenancyInfo(name string, tenancy *Tenancy) string {
	return fmt.Sprintf("%s_%s_Namespace_%s_Partition", name, tenancy.Namespace, tenancy.Partition)
}

func (t *TenancyHelper) RunWithTenancies(testFunc func(tenancy *Tenancy), test *testing.T, testName string) {
	for _, tenancy := range t.TestTenancies() {
		test.Run(t.AppendTenancyInfo(testName, tenancy), func(t *testing.T) {
			testFunc(tenancy)
		})
	}
}

func (t *TenancyHelper) GenerateTenancyTests(generationFunc func(tenancy *Tenancy) []interface{}) []interface{} {
	cases := make([]interface{}, 0)
	for _, tenancy := range t.TestTenancies() {
		cases = append(cases, generationFunc(tenancy)...)
	}
	return cases
}

func (t *TenancyHelper) GenerateNonDefaultTenancyTests(generationFunc func(tenancy *Tenancy) []interface{}) []interface{} {
	cases := make([]interface{}, 0)
	for _, tenancy := range t.TestTenancies() {
		if tenancy.Partition != "default" {
			cases = append(cases, generationFunc(tenancy)...)
		}
	}
	return cases
}

func (t *TenancyHelper) GenerateDefaultTenancyTests(generationFunc func(tenancy *Tenancy) []interface{}) []interface{} {
	cases := make([]interface{}, 0)
	for _, tenancy := range t.TestTenancies() {
		if tenancy.Partition == "default" {
			cases = append(cases, generationFunc(tenancy)...)
		}
	}
	return cases
}

func (t *TenancyHelper) GetUniquePartitions() map[api.Partition]interface{} {
	partitions := make(map[api.Partition]interface{})
	for _, tenancy := range t.TestTenancies() {
		partitions[api.Partition{
			Name: tenancy.Partition,
		}] = nil
	}
	return partitions
}
