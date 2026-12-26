// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package pathrule

import "testing"

func TestInFixtureDirMatchesWholeSegmentsInAnyASCIICase(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		path string
		want bool
	}{
		{"package.json", false},
		{"packages/core/package.json", false},
		{"tests/package.json", true},
		{"Tests/Fixtures/app/package.json", true},
		{"packages/core/tests/fixtures/app/package.json", true},
		{"FIXTURES/package.json", true},
		{"testdata/pkg/package.json", true},
		{"TestData/pkg/package.json", true},
		{"docs/examples/demo/package.json", true},
		{"Examples/package.json", true},
		{"test/assets/app/package.json", true},
		{"packages/core/Test/package.json", true},
		// A substring of a segment is not a segment.
		{"packages/testing/package.json", false},
		{"packages/attestation/package.json", false},
		{"packages/latests/package.json", false},
		{"packages/contest/package.json", false},
		{"packages/fixtures-lib/package.json", false},
		{"packages/my-examples/package.json", false},
		{"packages/latest/package.json", false},
		{"packages/tester/package.json", false},
		// ASCII-exact in both dialects: Go's (?i) folds the long s (U+017F) to
		// s while PostgreSQL's ~* does not, so the pattern spells ASCII classes.
		{"a/te\u017fts/package.json", false},
		{"a/TE\u017fTS/package.json", false},
		// The file name is never a directory segment.
		{"packages/tests", false},
		{"", false},
	} {
		if got := InFixtureDir(tc.path); got != tc.want {
			t.Errorf("InFixtureDir(%q) = %t, want %t", tc.path, got, tc.want)
		}
	}
}

func TestIsExcludedYAMLPath(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		path string
		want bool
	}{
		{"deploy/Chart.yaml", true},
		{"deploy/chart.yml", true},
		{"k8s/kustomization.yaml", true},
		{"k8s/kustomization.yml", true},
		{"atlantis.yaml", true},
		{"infra/atlantis.yml", true},
		{".gitlab-ci.yml", true},
		{"sub/.gitlab-ci.yaml", true},
		{"pubspec.yaml", true},
		{"pubspec.yml", true},
		{"pubspec.lock", true},
		{"playbooks/pnpm-lock.yaml", true},
		{"playbooks/pnpm-lock.yml", true},
		{"playbooks/.yarnrc.yml", true},
		{"stack.yaml", true},
		{"charts/app/values.yaml", true},
		{"charts/app/values.yml", true},
		{"charts/app/values.prod.yaml", true},
		{"charts/app/values-staging.yml", true},
		{"compose.yaml", true},
		{"compose.yml", true},
		{"compose.prod.yaml", true},
		{"docker-compose.yml", true},
		{"docker-compose.override.yaml", true},
		{".github/workflows/ci.yml", true},
		{"templates/deployment.yaml", true},
		{"charts/app/templates/service.yaml", true},
		// Non-excluded Ansible and generic YAML paths.
		{"playbooks/site.yml", false},
		{"roles/web/tasks/main.yaml", false},
		{"group_vars/all.yml", false},
		{"config/app.yaml", false},
		{"values.txt", false},
		{"", false},
	} {
		if got := IsExcludedYAMLPath(tc.path); got != tc.want {
			t.Errorf("IsExcludedYAMLPath(%q) = %t, want %t", tc.path, got, tc.want)
		}
	}
}
