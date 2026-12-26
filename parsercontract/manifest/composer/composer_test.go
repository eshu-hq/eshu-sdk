// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package composer

import "testing"

func TestValidPackageName(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		want bool
	}{
		{"acme/logging", true},
		{"symfony/http-kernel", true},
		{"vendor_1/pkg--v2.0", true},
		{"a/b", true},
		{"0/1", true},
		{"", false},
		{"acme", false},
		{"@scope/pkg", false},
		{"Acme/Logging", false},
		{" acme/logging", false},
		{"acme/logging ", false},
		{"acme/logging/extra", false},
		{"acme/-bad", false},
		{"acme/bad-", false},
		{"acme/bad---name", false},
		{"-acme/pkg", false},
	} {
		if got := ValidPackageName(tc.name); got != tc.want {
			t.Errorf("ValidPackageName(%q) = %t, want %t", tc.name, got, tc.want)
		}
	}
}

func TestManifestName(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		content string
		want    string
	}{
		{"valid manifest", `{"name":"acme/logging","require":{"php":"^8.2"}}`, "acme/logging"},
		{"invalid json", `{"name":"acme/logging"`, ""},
		{"non-object json", `["acme/logging"]`, ""},
		{"missing name", `{"require":{"php":"^8.2"}}`, ""},
		{"non-string name", `{"name":123}`, ""},
		{"uppercase name rejected", `{"name":"Acme/Logging"}`, ""},
		{"padded name rejected", `{"name":" acme/logging "}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := ManifestName([]byte(tc.content)); got != tc.want {
				t.Fatalf("ManifestName() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestInFixtureDirMatchesWholeSegmentsInAnyASCIICase(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		path string
		want bool
	}{
		{"composer.json", false},
		{"packages/core/composer.json", false},
		{"tests/composer.json", true},
		{"Tests/Fixtures/app/composer.json", true},
		{"packages/core/tests/fixtures/app/composer.json", true},
		{"FIXTURES/composer.json", true},
		{"testdata/pkg/composer.json", true},
		{"TestData/pkg/composer.json", true},
		{"docs/examples/demo/composer.json", true},
		{"Examples/composer.json", true},
		{"test/assets/app/composer.json", true},
		{"packages/core/Test/composer.json", true},
		{"packages/testing/composer.json", false},
		{"packages/attestation/composer.json", false},
		{"packages/latests/composer.json", false},
		{"packages/contest/composer.json", false},
		{"packages/fixtures-lib/composer.json", false},
		{"packages/my-examples/composer.json", false},
		{"packages/latest/composer.json", false},
		{"packages/tester/composer.json", false},
		{"a/te\u017fts/composer.json", false},
		{"a/TE\u017fTS/composer.json", false},
		{"packages/tests", false},
	} {
		if got := InFixtureDir(tc.path); got != tc.want {
			t.Errorf("InFixtureDir(%q) = %t, want %t", tc.path, got, tc.want)
		}
	}
}
