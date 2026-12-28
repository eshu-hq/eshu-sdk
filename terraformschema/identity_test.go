// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import (
	"slices"
	"testing"
)

// Parity cases ported from eshu go/internal/terraformschema/identity_test.go.
func TestInferIdentityKeysParity(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		attrs map[string]AttributeSchema
		want  []string
	}{
		{"name", map[string]AttributeSchema{"name": {Type: "string"}, "scope": {Type: "string"}}, []string{"name"}},
		{"function_name", map[string]AttributeSchema{"function_name": {Type: "string"}, "runtime": {Type: "string"}}, []string{"function_name"}},
		{"cluster_identifier", map[string]AttributeSchema{"cluster_identifier": {Type: "string"}, "engine": {Type: "string"}}, []string{"cluster_identifier"}},
		{"service_name", map[string]AttributeSchema{"service_name": {Type: "string"}, "auto_deployments_enabled": {Type: "bool"}}, []string{"service_name"}},
		{"suffix fallback", map[string]AttributeSchema{"custom_thing_name": {Type: "string"}, "enabled": {Type: "bool"}}, []string{"custom_thing_name"}},
		{"sorted fallback", map[string]AttributeSchema{
			"zeta_identifier": {Type: "string"}, "alpha_name": {Type: "string"}, "middle_name": {Type: "string"},
			"replica_count": {Type: "number"}, "deployment_label": {Type: "string"},
		}, []string{"alpha_name", "middle_name", "zeta_identifier"}},
		{"no names", map[string]AttributeSchema{"cidr_block": {Type: "string"}, "enable_dns_support": {Type: "bool"}}, nil},
		{"non-string name", map[string]AttributeSchema{"name": {Type: "bool"}, "count": {Type: "number"}}, nil},
		{"complex types", map[string]AttributeSchema{"protocols": {Type: []any{"set", "string"}}, "endpoint_type": {Type: "string"}}, nil},
		{"nil map", nil, nil},
	}
	for _, tc := range cases {
		if got := InferIdentityKeys(tc.attrs); !slices.Equal(got, tc.want) {
			t.Errorf("%s: InferIdentityKeys = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestInferIdentityKeysSkipsRedactedAttributes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		attrs map[string]AttributeSchema
		want  []string
	}{
		{"sensitive preferred name falls through", map[string]AttributeSchema{
			"name": {Type: "string", Sensitive: true}, "bucket": {Type: "string"},
		}, []string{"bucket"}},
		{"write-only preferred name", map[string]AttributeSchema{
			"name": {Type: "string", WriteOnly: true}, "db_name": {Type: "string"},
		}, []string{"db_name"}},
		{"contains-sensitive fallback", map[string]AttributeSchema{
			"a_name": {Type: "string", ContainsSensitive: true}, "b_name": {Type: "string"},
		}, []string{"b_name"}},
		{"contains-write-only fallback", map[string]AttributeSchema{
			"a_identifier": {Type: "string", ContainsWriteOnly: true},
		}, nil},
	}
	for _, tc := range cases {
		if got := InferIdentityKeys(tc.attrs); !slices.Equal(got, tc.want) {
			t.Errorf("%s: InferIdentityKeys = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestMergeIdentityKeysKeepsOrderAndDedupes(t *testing.T) {
	t.Parallel()
	got := mergeIdentityKeys([]string{"name"}, []string{"bucket", "name", "zone_name"})
	if !slices.Equal(got, []string{"name", "bucket", "zone_name"}) {
		t.Fatalf("mergeIdentityKeys = %v", got)
	}
}
