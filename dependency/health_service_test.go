// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/infrashift/miso-template/test"

	"github.com/infrashift/openmiso/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewHealthServiceQuery(t *testing.T) {
	type testCase struct {
		name string
		i    string
		exp  *HealthServiceQuery
		err  error
	}
	cases := tenancyHelper.GenerateTenancyTests(func(tenancy *test.Tenancy) []any {
		return []any{
			testCase{
				tenancyHelper.AppendTenancyInfo("empty", tenancy),
				"",
				nil,
				fmt.Errorf(`health.service: invalid format: ""`),
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("dc_only", tenancy),
				"@dc1",
				nil,
				fmt.Errorf(`health.service: invalid format: "@dc1"`),
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("near_only", tenancy),
				"~near",
				nil,
				fmt.Errorf(`health.service: invalid format: "~near"`),
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("tag_only", tenancy),
				"tag.",
				nil,
				fmt.Errorf(`health.service: invalid format: "tag."`),
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("query_only", tenancy),
				fmt.Sprintf("?ns=%s", tenancy.Namespace),
				nil,
				fmt.Errorf(`health.service: invalid format: "?ns=%s"`, tenancy.Namespace),
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("invalid query param (unsupported key)", tenancy),
				"name?unsupported=test",
				nil,
				fmt.Errorf(`health.service: invalid query parameter key "unsupported" in query "unsupported=test": supported keys: ns,peer,partition`),
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("name", tenancy),
				"name",
				&HealthServiceQuery{
					filters: []string{"passing"},
					name:    "name",
				},
				nil,
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("name_dc", tenancy),
				"name@dc1",
				&HealthServiceQuery{
					dc:      "dc1",
					filters: []string{"passing"},
					name:    "name",
				},
				nil,
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("name_dc_near", tenancy),
				"name@dc1~near",
				&HealthServiceQuery{
					dc:      "dc1",
					filters: []string{"passing"},
					name:    "name",
					near:    "near",
				},
				nil,
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("name_near", tenancy),
				"name~near",
				&HealthServiceQuery{
					filters: []string{"passing"},
					name:    "name",
					near:    "near",
				},
				nil,
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("tag_name", tenancy),
				"tag.name",
				&HealthServiceQuery{
					filters: []string{"passing"},
					name:    "name",
					tag:     "tag",
				},
				nil,
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("tag_name_dc", tenancy),
				"tag.name@dc",
				&HealthServiceQuery{
					dc:      "dc",
					filters: []string{"passing"},
					name:    "name",
					tag:     "tag",
				},
				nil,
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("tag_name_near", tenancy),
				"tag.name~near",
				&HealthServiceQuery{
					filters: []string{"passing"},
					name:    "name",
					near:    "near",
					tag:     "tag",
				},
				nil,
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("tag_name_dc_near", tenancy),
				"tag.name@dc~near",
				&HealthServiceQuery{
					dc:      "dc",
					filters: []string{"passing"},
					name:    "name",
					near:    "near",
					tag:     "tag",
				},
				nil,
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("name_partition", tenancy),
				fmt.Sprintf("name?partition=%s", tenancy.Partition),
				&HealthServiceQuery{
					filters:   []string{"passing"},
					name:      "name",
					partition: tenancy.Partition,
				},
				nil,
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("name_peer", tenancy),
				"name?peer=foo",
				&HealthServiceQuery{
					filters: []string{"passing"},
					name:    "name",
					peer:    "foo",
				},
				nil,
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("name_ns", tenancy),
				fmt.Sprintf("name?ns=%s", tenancy.Namespace),
				&HealthServiceQuery{
					filters:   []string{"passing"},
					name:      "name",
					namespace: tenancy.Namespace,
				},
				nil,
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("name_ns_peer_partition", tenancy),
				fmt.Sprintf("name?ns=%s&peer=bar&partition=%s", tenancy.Namespace, tenancy.Partition),
				&HealthServiceQuery{
					filters:   []string{"passing"},
					name:      "name",
					namespace: tenancy.Namespace,
					peer:      "bar",
					partition: tenancy.Partition,
				},
				nil,
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("namespace set twice should use first", tenancy),
				fmt.Sprintf("name?ns=%s&ns=random", tenancy.Namespace),
				&HealthServiceQuery{
					filters:   []string{"passing"},
					name:      "name",
					namespace: tenancy.Namespace,
				},
				nil,
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("empty value in query param", tenancy),
				"name?ns=&peer=&partition=",
				&HealthServiceQuery{
					filters:   []string{"passing"},
					name:      "name",
					namespace: "",
					peer:      "",
					partition: "",
				},
				nil,
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("query with other parameters", tenancy),
				fmt.Sprintf("tag.name?peer=foo&ns=%s&partition=%s@dc2~near", tenancy.Namespace, tenancy.Partition),
				&HealthServiceQuery{
					filters:   []string{"passing"},
					tag:       "tag",
					name:      "name",
					dc:        "dc2",
					near:      "near",
					peer:      "foo",
					namespace: tenancy.Namespace,
					partition: tenancy.Partition,
				},
				nil,
			},
		}
	})

	for i, test := range cases {
		tc := cast[testCase](t, test)
		t.Run(fmt.Sprintf("%d_%s", i, tc.name), func(t *testing.T) {
			act, err := NewHealthServiceQuery(tc.i)
			assert.Equal(t, tc.err, err)

			if act != nil {
				act.stopCh = nil
			}

			assert.Equal(t, tc.exp, act)
		})
	}
	// Connect
	// all tests above also test connect, just need to check enabling it
	t.Run("connect_query", func(t *testing.T) {
		act, err := NewHealthConnectQuery("name")
		if err != nil {
			t.Fatal(err)
		}
		if act != nil {
			act.stopCh = nil
		}
		exp := &HealthServiceQuery{
			filters: []string{"passing"},
			name:    "name",
			connect: true,
		}

		assert.Equal(t, exp, act)
	})
}

func TestHealthConnectServiceQuery_Fetch(t *testing.T) {
	type testCase struct {
		name string
		in   string
		exp  []*HealthService
	}
	cases := tenancyHelper.GenerateNonDefaultTenancyTests(func(tenancy *test.Tenancy) []any {
		return []any{
			testCase{
				tenancyHelper.AppendTenancyInfo("connect-service", tenancy),
				"conn-enabled-service-default-default",
				[]*HealthService{
					{
						Name:        "conn-enabled-service-proxy-default-default",
						ID:          "conn-enabled-service-proxy-default-default",
						Port:        21999,
						Status:      "passing",
						Address:     "127.0.0.1",
						NodeAddress: "127.0.0.1",
						Tags:        ServiceTags([]string{}),
						NodeMeta:    map[string]string{
							// "miso-network-segment": "",
						},
						Weights: api.AgentWeights{
							Passing: 1,
							Warning: 1,
						},
					},
				},
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("connect-service", tenancy),
				fmt.Sprintf("conn-enabled-service-%s-%s?partition=%s&ns=%s", tenancy.Partition, tenancy.Namespace, tenancy.Partition, tenancy.Namespace),
				[]*HealthService{
					{
						Name:        fmt.Sprintf("conn-enabled-service-proxy-%s-%s", tenancy.Partition, tenancy.Namespace),
						ID:          fmt.Sprintf("conn-enabled-service-proxy-%s-%s", tenancy.Partition, tenancy.Namespace),
						Port:        21999,
						Status:      "passing",
						Address:     "127.0.0.1",
						NodeAddress: "127.0.0.1",
						Tags:        ServiceTags([]string{}),
						NodeMeta:    map[string]string{
							// "miso-network-segment": "",
						},
						Weights: api.AgentWeights{
							Passing: 1,
							Warning: 1,
						},
					},
				},
			},
		}
	})

	cases = append(cases, tenancyHelper.GenerateDefaultTenancyTests(func(tenancy *test.Tenancy) []any {
		return []any{
			testCase{
				tenancyHelper.AppendTenancyInfo("connect-service", tenancy),
				"conn-enabled-service-default-default",
				[]*HealthService{
					{
						Name:        "conn-enabled-service-proxy-default-default",
						ID:          "conn-enabled-service-proxy-default-default",
						Port:        21999,
						Status:      "passing",
						Address:     "127.0.0.1",
						NodeAddress: "127.0.0.1",
						Tags:        ServiceTags([]string{}),
						NodeMeta:    map[string]string{
							// "miso-network-segment": "",
						},
						Weights: api.AgentWeights{
							Passing: 1,
							Warning: 1,
						},
					},
				},
			},
		}
	})...)

	for i, test := range cases {
		tc := cast[testCase](t, test)
		t.Run(fmt.Sprintf("%d_%s", i, tc.name), func(t *testing.T) {
			d, err := NewHealthConnectQuery(tc.in)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				d.Stop()
			}()
			res, _, err := d.Fetch(testClients, nil)
			if err != nil {
				t.Fatal(err)
			}
			var act []*HealthService
			if act = cast[[]*HealthService](t, res); len(act) != 1 {
				t.Fatal("Expected 1 result, got ", len(act))
			}
			// blank out fields we don't want to test
			inst := act[0]
			inst.Node, inst.NodeID = "", ""
			inst.Checks = nil
			inst.NodeTaggedAddresses = nil
			inst.ServiceTaggedAddresses = nil
			inst.NodeMeta = filterVersionMeta(inst.NodeMeta)

			assert.Equal(t, tc.exp, act)
		})
	}
}

func TestHealthServiceQuery_Fetch(t *testing.T) {
	type testCase struct {
		name string
		i    string
		exp  []*HealthService
	}
	cases := tenancyHelper.GenerateDefaultTenancyTests(func(tenancy *test.Tenancy) []any {
		return []any{
			testCase{
				tenancyHelper.AppendTenancyInfo("miso", tenancy),
				"miso",
				[]*HealthService{
					{
						Node:                testMiso.Config.NodeName,
						NodeAddress:         testMiso.Config.Bind,
						NodeTaggedAddresses: map[string]string{
							// "lan": "127.0.0.1",
							// "wan": "127.0.0.1",
						},
						NodeMeta: map[string]string{
							// "miso-network-segment": "",
						},
						ServiceMeta: map[string]string{},
						Address:     testMiso.Config.Bind,
						ID:          "miso",
						Name:        "miso",
						Tags:        []string{},
						Status:      "passing",
						Port:        testMiso.Config.Ports.Server,
						Weights: api.AgentWeights{
							Passing: 1,
							Warning: 1,
						},
					},
				},
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("filters", tenancy),
				"miso|warning",
				[]*HealthService{},
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("multifilter", tenancy),
				"miso|warning,passing",
				[]*HealthService{
					{
						Node:                testMiso.Config.NodeName,
						NodeAddress:         testMiso.Config.Bind,
						NodeTaggedAddresses: map[string]string{
							// "lan": "127.0.0.1",
							// "wan": "127.0.0.1",
						},
						NodeMeta: map[string]string{
							// "miso-network-segment": "",
						},
						ServiceMeta: map[string]string{},
						Address:     testMiso.Config.Bind,
						ID:          "miso",
						Name:        "miso",
						Tags:        []string{},
						Status:      "passing",
						Port:        testMiso.Config.Ports.Server,
						Weights: api.AgentWeights{
							Passing: 1,
							Warning: 1,
						},
					},
				},
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("service-meta", tenancy),
				"service-meta-default-default",
				[]*HealthService{
					{
						Node:                "node" + tenancy.Partition,
						NodeAddress:         testMiso.Config.Bind,
						NodeTaggedAddresses: map[string]string{
							// "lan": "127.0.0.1",
							// "wan": "127.0.0.1",
						},
						NodeMeta: map[string]string{
							// "miso-network-segment": "",
						},
						ServiceMeta: map[string]string{
							"meta1": "value1",
						},
						Address: testMiso.Config.Bind,
						ID:      "service-meta-default-default",
						Name:    "service-meta-default-default",
						Tags:    []string{"tag1"},
						Status:  "passing",
						Weights: api.AgentWeights{
							Passing: 1,
							Warning: 1,
						},
					},
				},
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("service-taggedAddresses", tenancy),
				"service-taggedAddresses-default-default",
				[]*HealthService{
					{
						Node:                "node" + tenancy.Partition,
						NodeAddress:         testMiso.Config.Bind,
						NodeTaggedAddresses: map[string]string{
							// "lan": "127.0.0.1",
							// "wan": "127.0.0.1",
						},
						NodeMeta: map[string]string{
							// "miso-network-segment": "",
						},
						ServiceMeta: map[string]string{},
						Address:     testMiso.Config.Bind,
						ServiceTaggedAddresses: map[string]api.ServiceAddress{
							"lan": {
								Address: "192.0.2.1",
								Port:    80,
							},
							"wan": {
								Address: "192.0.2.2",
								Port:    443,
							},
						},
						ID:     "service-taggedAddresses-default-default",
						Name:   "service-taggedAddresses-default-default",
						Tags:   []string{},
						Status: "passing",
						Weights: api.AgentWeights{
							Passing: 1,
							Warning: 1,
						},
					},
				},
			},
		}
	})

	cases = append(cases, tenancyHelper.GenerateNonDefaultTenancyTests(func(tenancy *test.Tenancy) []any {
		return []any{
			testCase{
				tenancyHelper.AppendTenancyInfo("miso", tenancy),
				"miso",
				[]*HealthService{
					{
						Node:                testMiso.Config.NodeName,
						NodeAddress:         testMiso.Config.Bind,
						NodeTaggedAddresses: map[string]string{
							// "lan": "127.0.0.1",
							// "wan": "127.0.0.1",
						},
						NodeMeta: map[string]string{
							// "miso-network-segment": "",
						},
						ServiceMeta: map[string]string{},
						Address:     testMiso.Config.Bind,
						ID:          "miso",
						Name:        "miso",
						Tags:        []string{},
						Status:      "passing",
						Port:        testMiso.Config.Ports.Server,
						Weights: api.AgentWeights{
							Passing: 1,
							Warning: 1,
						},
					},
				},
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("filters", tenancy),
				"miso|warning",
				[]*HealthService{},
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("multifilter", tenancy),
				"miso|warning,passing",
				[]*HealthService{
					{
						Node:                testMiso.Config.NodeName,
						NodeAddress:         testMiso.Config.Bind,
						NodeTaggedAddresses: map[string]string{
							// "lan": "127.0.0.1",
							// "wan": "127.0.0.1",
						},
						NodeMeta: map[string]string{
							// "miso-network-segment": "",
						},
						ServiceMeta: map[string]string{},
						Address:     testMiso.Config.Bind,
						ID:          "miso",
						Name:        "miso",
						Tags:        []string{},
						Status:      "passing",
						Port:        testMiso.Config.Ports.Server,
						Weights: api.AgentWeights{
							Passing: 1,
							Warning: 1,
						},
					},
				},
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("service-meta", tenancy),
				fmt.Sprintf("service-meta-%s-%s?partition=%s&ns=%s", tenancy.Partition, tenancy.Namespace, tenancy.Partition, tenancy.Namespace),
				[]*HealthService{
					{
						Node:                "node" + tenancy.Partition,
						NodeAddress:         testMiso.Config.Bind,
						NodeTaggedAddresses: map[string]string{
							// "lan": "127.0.0.1",
							// "wan": "127.0.0.1",
						},
						NodeMeta: map[string]string{
							// "miso-network-segment": "",
						},
						ServiceMeta: map[string]string{
							"meta1": "value1",
						},
						Address: testMiso.Config.Bind,
						ID:      fmt.Sprintf("service-meta-%s-%s", tenancy.Partition, tenancy.Namespace),
						Name:    fmt.Sprintf("service-meta-%s-%s", tenancy.Partition, tenancy.Namespace),
						Tags:    []string{"tag1"},
						Status:  "passing",
						Weights: api.AgentWeights{
							Passing: 1,
							Warning: 1,
						},
					},
				},
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("service-taggedAddresses", tenancy),
				fmt.Sprintf("service-taggedAddresses-%s-%s?partition=%s&ns=%s", tenancy.Partition, tenancy.Namespace, tenancy.Partition, tenancy.Namespace),
				[]*HealthService{
					{
						Node:                "node" + tenancy.Partition,
						NodeAddress:         testMiso.Config.Bind,
						NodeTaggedAddresses: map[string]string{
							// "lan": "127.0.0.1",
							// "wan": "127.0.0.1",
						},
						NodeMeta: map[string]string{
							// "miso-network-segment": "",
						},
						ServiceMeta: map[string]string{},
						Address:     testMiso.Config.Bind,
						ServiceTaggedAddresses: map[string]api.ServiceAddress{
							"lan": {
								Address: "192.0.2.1",
								Port:    80,
							},
							"wan": {
								Address: "192.0.2.2",
								Port:    443,
							},
						},
						ID:     fmt.Sprintf("service-taggedAddresses-%s-%s", tenancy.Partition, tenancy.Namespace),
						Name:   fmt.Sprintf("service-taggedAddresses-%s-%s", tenancy.Partition, tenancy.Namespace),
						Tags:   []string{},
						Status: "passing",
						Weights: api.AgentWeights{
							Passing: 1,
							Warning: 1,
						},
					},
				},
			},
		}
	})...)

	for i, test := range cases {
		tc := cast[testCase](t, test)
		t.Run(fmt.Sprintf("%d_%s", i, tc.name), func(t *testing.T) {
			d, err := NewHealthServiceQuery(tc.i)
			if err != nil {
				t.Fatal(err)
			}

			act, _, err := d.Fetch(testClients, nil)
			if err != nil {
				t.Fatal(err)
			}

			if act != nil {
				for _, v := range cast[[]*HealthService](t, act) {
					v.NodeID = ""
					v.Checks = nil
					// delete any version data from ServiceMeta
					v.ServiceMeta = filterVersionMeta(v.ServiceMeta)
					v.NodeTaggedAddresses = filterAddresses(
						v.NodeTaggedAddresses)
					v.NodeMeta = filterVersionMeta(v.NodeMeta)

				}
			}

			assert.Equal(t, tc.exp, act)
		})
	}
}

func TestHealthServiceQuery_String(t *testing.T) {
	type testCase struct {
		name string
		i    string
		exp  string
	}
	cases := tenancyHelper.GenerateTenancyTests(func(tenancy *test.Tenancy) []any {
		return []any{
			testCase{
				tenancyHelper.AppendTenancyInfo("name", tenancy),
				"name",
				"health.service(name|passing)",
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("name_dc", tenancy),
				"name@dc",
				"health.service(name@dc|passing)",
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("name_filter", tenancy),
				"name|any",
				"health.service(name|any)",
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("name_multifilter", tenancy),
				"name|warning,passing",
				"health.service(name|passing,warning)",
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("name_near", tenancy),
				"name~near",
				"health.service(name~near|passing)",
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("name_near_filter", tenancy),
				"name~near|any",
				"health.service(name~near|any)",
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("name_dc_near", tenancy),
				"name@dc~near",
				"health.service(name@dc~near|passing)",
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("name_dc_near_filter", tenancy),
				"name@dc~near|any",
				"health.service(name@dc~near|any)",
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("tag_name", tenancy),
				"tag.name",
				"health.service(tag.name|passing)",
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("tag_name_dc", tenancy),
				"tag.name@dc",
				"health.service(tag.name@dc|passing)",
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("tag_name_near", tenancy),
				"tag.name~near",
				"health.service(tag.name~near|passing)",
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("tag_name_dc_near", tenancy),
				"tag.name@dc~near",
				"health.service(tag.name@dc~near|passing)",
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("tag_name_dc_near_partition", tenancy),
				fmt.Sprintf("tag.name?partition=%s@dc~near", tenancy.Partition),
				fmt.Sprintf("health.service(tag.name@dc@partition=%s~near|passing)", tenancy.Partition),
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("tag_name_dc_near_partition_ns", tenancy),
				fmt.Sprintf("tag.name?partition=%s&ns=%s@dc~near", tenancy.Partition, tenancy.Namespace),
				fmt.Sprintf("health.service(tag.name@dc@partition=%s@ns=%s~near|passing)", tenancy.Partition, tenancy.Namespace),
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("partition_ns", tenancy),
				fmt.Sprintf("tag.name?partition=%s&ns=%s", tenancy.Partition, tenancy.Namespace),
				fmt.Sprintf("health.service(tag.name@partition=%s@ns=%s|passing)", tenancy.Partition, tenancy.Namespace),
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("peer", tenancy),
				"tag.name?peer=peer-name",
				"health.service(tag.name@peer=peer-name|passing)",
			},
		}
	})

	for i, test := range cases {
		tc := cast[testCase](t, test)
		t.Run(fmt.Sprintf("%d_%s", i, tc.name), func(t *testing.T) {
			d, err := NewHealthServiceQuery(tc.i)
			if err != nil {
				t.Fatal(err)
			}
			assert.Equal(t, tc.exp, d.String())
		})
	}
}

func TestHealthServiceQueryConnect_String(t *testing.T) {
	type testCase struct {
		name string
		fact func(string) (*HealthServiceQuery, error)
		in   string
		exp  string
	}
	cases := tenancyHelper.GenerateTenancyTests(func(tenancy *test.Tenancy) []any {
		return []any{
			testCase{
				tenancyHelper.AppendTenancyInfo("name", tenancy),
				NewHealthServiceQuery,
				"name",
				"health.service(name|passing)",
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("name", tenancy),
				NewHealthConnectQuery,
				"name",
				"health.connect(name|passing)",
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("name_ns_partition", tenancy),
				NewHealthServiceQuery,
				fmt.Sprintf("name?ns=%s&partition=%s", tenancy.Namespace, tenancy.Partition),
				fmt.Sprintf("health.service(name@partition=%s@ns=%s|passing)", tenancy.Partition, tenancy.Namespace),
			},
			testCase{
				tenancyHelper.AppendTenancyInfo("name_ns_partition", tenancy),
				NewHealthConnectQuery,
				fmt.Sprintf("name?ns=%s&partition=%s", tenancy.Namespace, tenancy.Partition),
				fmt.Sprintf("health.connect(name@partition=%s@ns=%s|passing)", tenancy.Partition, tenancy.Namespace),
			},
		}
	})

	for i, test := range cases {
		tc := cast[testCase](t, test)
		t.Run(fmt.Sprintf("%d_%s", i, tc.name), func(t *testing.T) {
			d, err := tc.fact(tc.in)
			if err != nil {
				t.Fatal(err)
			}
			assert.Equal(t, tc.exp, d.String())
		})
	}
}

// The name of the query is the key of its data, so each field must change the
// name. If you add a field to the query, also add a case here and change String.
func TestHealthServiceQuery_String_fields(t *testing.T) {
	queries := []HealthServiceQuery{
		{},
		{dc: "a"},
		{filters: []string{"a"}},
		{name: "a"},
		{near: "a"},
		{tag: "a"},
		{connect: true},
		{partition: "a"},
		{peer: "a"},
		{namespace: "a"},
	}
	// The first query has no field. The field stopCh does not change the data.
	require.Equal(t, len(queries), reflect.TypeFor[HealthServiceQuery]().NumField())
	names := make(map[string]bool)
	for _, query := range queries {
		require.False(t, names[query.String()], query.String())
		names[query.String()] = true
	}
}
