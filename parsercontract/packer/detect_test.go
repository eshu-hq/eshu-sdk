// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package packer

import "testing"

func TestIsHCLPath(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		path string
		want bool
	}{
		{"packer/web.pkr.hcl", true},
		{"PACKER/VARS.PKRVARS.HCL", true},
		{"  ami/image.pkr.hcl  ", true},
		{"infra/main.tf", false},
		{"packer/web.pkr.json", false},
		{"", false},
	} {
		if got := IsHCLPath(tc.path); got != tc.want {
			t.Errorf("IsHCLPath(%q) = %t, want %t", tc.path, got, tc.want)
		}
	}
}

func TestIsJSONDocument(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		path string
		doc  map[string]any
		want bool
	}{
		{
			name: "empty document rejected",
			path: "packer/web.pkr.json",
			doc:  nil,
			want: false,
		},
		{
			name: "pkr.json accepted",
			path: "packer/web.pkr.json",
			doc:  map[string]any{"variables": map[string]any{}},
			want: true,
		},
		{
			name: "excluded package.json rejected",
			path: "package.json",
			doc:  map[string]any{"builders": []any{map[string]any{"type": "amazon-ebs"}}},
			want: false,
		},
		{
			name: "excluded tsconfig.base.json rejected",
			path: "tsconfig.base.json",
			doc:  map[string]any{"builders": []any{map[string]any{"type": "amazon-ebs"}}},
			want: false,
		},
		{
			name: "cloudformation AWSTemplateFormatVersion rejected",
			path: "cfn.pkr.json",
			doc:  map[string]any{"AWSTemplateFormatVersion": "2010-09-09"},
			want: false,
		},
		{
			name: "cloudformation Resources+Outputs rejected",
			path: "stack.pkr.json",
			doc:  map[string]any{"Resources": map[string]any{}, "Outputs": map[string]any{}},
			want: false,
		},
		{
			name: "cloudformation Resources+Parameters rejected",
			path: "stack.pkr.json",
			doc:  map[string]any{"Resources": map[string]any{}, "Parameters": map[string]any{}},
			want: false,
		},
		{
			name: "missing builders rejected",
			path: "ami/template.json",
			doc:  map[string]any{"provisioners": []any{map[string]any{"type": "shell"}}},
			want: false,
		},
		{
			name: "legacy known builder accepted",
			path: "ami/web-image.json",
			doc: map[string]any{
				"builders":     []any{"ignored-non-map", map[string]any{"type": "amazon-ebs"}},
				"provisioners": []any{map[string]any{"type": "shell", "inline": []any{"echo ok"}}},
			},
			want: true,
		},
		{
			name: "custom builder with known provisioner accepted",
			path: "ami/custom.json",
			doc: map[string]any{
				"builders":     []any{map[string]any{"type": "custom"}},
				"provisioners": []any{"non-map", map[string]any{"type": "ansible"}},
			},
			want: true,
		},
		{
			name: "custom builder with string post-processor accepted",
			path: "ami/pp-str.json",
			doc: map[string]any{
				"builders":        []any{map[string]any{"type": "custom"}},
				"post-processors": []any{"manifest"},
			},
			want: true,
		},
		{
			name: "custom builder with nested map post-processor accepted",
			path: "ami/pp-nested.json",
			doc: map[string]any{
				"builders":        []any{map[string]any{"type": "custom"}},
				"post-processors": []any{[]any{map[string]any{"type": "docker-push"}}},
			},
			want: true,
		},
		{
			name: "non-packer pipeline json rejected",
			path: "config/pipeline.json",
			doc: map[string]any{
				"builders":        []any{map[string]any{"type": "custom-ci-builder"}},
				"provisioners":    []any{map[string]any{"name": "step1"}},
				"post-processors": []any{map[string]any{"type": "unknown-pp"}},
			},
			want: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := IsJSONDocument(tc.path, tc.doc); got != tc.want {
				t.Fatalf("IsJSONDocument(%q) = %t, want %t", tc.path, got, tc.want)
			}
		})
	}
}
