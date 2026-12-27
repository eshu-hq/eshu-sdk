// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import (
	"errors"
	"testing"
)

func TestParseProviderSourceForms(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in        string
		host      string
		canonical string
	}{
		{"aws", DefaultRegistryHost, "hashicorp/aws"},
		{"  AWS  ", DefaultRegistryHost, "hashicorp/aws"},
		{"hashicorp/aws", DefaultRegistryHost, "hashicorp/aws"},
		{"HashiCorp/AWS", DefaultRegistryHost, "hashicorp/aws"},
		{"registry.terraform.io/hashicorp/aws", DefaultRegistryHost, "hashicorp/aws"},
		{"registry.opentofu.org/hashicorp/aws", OpenTofuRegistryHost, "hashicorp/aws"},
		{"tf.example.com/acme/thing", "tf.example.com", "tf.example.com/acme/thing"},
		{"tf.example.com:8443/acme/thing", "tf.example.com:8443", "tf.example.com:8443/acme/thing"},
		{`provider["registry.terraform.io/hashicorp/google-beta"]`, DefaultRegistryHost, "hashicorp/google-beta"},
		{`provider["registry.terraform.io/hashicorp/aws"].west`, DefaultRegistryHost, "hashicorp/aws"},
		{`provider["datadog/datadog"]`, DefaultRegistryHost, "datadog/datadog"},
		{"provider.aws", DefaultRegistryHost, "hashicorp/aws"},
		{"provider.aws.east_1", DefaultRegistryHost, "hashicorp/aws"},
		{"Snowflake-Labs/snowflake", DefaultRegistryHost, "snowflakedb/snowflake"},
		{"registry.opentofu.org/oktadeveloper/okta", OpenTofuRegistryHost, "okta/okta"},
		{"tf.example.com/snowflake-labs/snowflake", "tf.example.com", "tf.example.com/snowflake-labs/snowflake"},
	}
	for _, tc := range cases {
		got, err := ParseProviderSource(tc.in)
		if err != nil {
			t.Errorf("ParseProviderSource(%q): %v", tc.in, err)
			continue
		}
		if got.Hostname != tc.host || got.Canonical() != tc.canonical {
			t.Errorf("ParseProviderSource(%q) = %+v (%s), want host %s canonical %s",
				tc.in, got, got.Canonical(), tc.host, tc.canonical)
		}
		norm, err := NormalizeProviderSource(tc.in)
		if err != nil || norm != tc.canonical {
			t.Errorf("NormalizeProviderSource(%q) = %q, %v", tc.in, norm, err)
		}
	}
}

func TestParseProviderSourceAliasTracking(t *testing.T) {
	t.Parallel()
	p, err := parseSource("registry.terraform.io/Snowflake-Labs/snowflake")
	if err != nil {
		t.Fatal(err)
	}
	if p.aliasedFrom != "snowflake-labs/snowflake" || p.source.Canonical() != "snowflakedb/snowflake" {
		t.Fatalf("alias parse = %+v", p)
	}
	if p, _ := parseSource("aws"); !p.bare {
		t.Fatal("bare type not marked bare")
	}
	if p, _ := parseSource("provider.aws.west"); !p.bare {
		t.Fatal("legacy provider.<type>.<alias> not marked bare")
	}
	if p, _ := parseSource("hashicorp/aws"); p.bare {
		t.Fatal("namespaced source marked bare")
	}
}

func TestParseProviderSourceRejectsMalformed(t *testing.T) {
	t.Parallel()
	for _, in := range []string{
		"", "   ", "a/b/c/d", "/aws", "hashicorp/", "hashi corp/aws", "hashicorp/aws_v2",
		"-bad/aws", "hashicorp/aws-", "bad host!/a/b", `provider["`, `provider[""]`,
		`provider["hashicorp/aws"]x`, `provider["hashicorp/aws"].`, `provider["hashicorp/aws"].9x`,
		"provider.", "provider.aws.", "provider.aws.bad alias", "provider.a/b",
	} {
		if _, err := ParseProviderSource(in); !errors.Is(err, ErrInvalidProviderSource) {
			t.Errorf("ParseProviderSource(%q) err = %v, want ErrInvalidProviderSource", in, err)
		}
		if _, err := NormalizeProviderSource(in); err == nil {
			t.Errorf("NormalizeProviderSource(%q) accepted", in)
		}
	}
}

func TestCanonicalForEmptyHost(t *testing.T) {
	t.Parallel()
	if got := (ProviderSource{Namespace: "a", Type: "b"}).Canonical(); got != "a/b" {
		t.Fatalf("Canonical = %q", got)
	}
}

func TestParseMajorVersion(t *testing.T) {
	t.Parallel()
	ok := map[string]int{
		"5.100.0":               5,
		"v6.2.0":                6,
		"= 5.1.0":               5,
		"=5.1.0":                5,
		"~> 5.0":                5,
		"~> 5.0.1":              5,
		">= 5.0, < 6.0":         5,
		">= 5.0.0, < 6.0.0":     5,
		">= 5.2, <= 5.9":        5,
		">= 5.2, < 5.9":         5,
		"> 5.1, < 6":            5,
		"0.13.1":                0,
		"~> 0.13":               0,
		"10.6.0":                10,
		"5.0.0-beta1":           5,
		"5.0.0+build.7":         5,
		" ~> 6.0 , != 6.1.0 ":   6,
		">= 4.0, < 5.0, ~> 4.2": 4,
	}
	for in, want := range ok {
		got, found := ParseMajorVersion(in)
		if !found || got != want {
			t.Errorf("ParseMajorVersion(%q) = %d,%t want %d,true", in, got, found, want)
		}
	}
	for _, in := range []string{
		"", "   ", ">= 5.0", "~> 5", ">= 5.0, < 7.0", "< 6.0", "<= 6.1", "!= 5.0",
		"5.x", "latest", "~>", ">= 6.0, < 5.0", ">= 5.0, < 6.0.0-beta", "< 0.0.0",
		"5..0", "5.0.0-.", "5.0.0-..", "5.0.0+.", "1.2.3.4", "abc, 5.0.0",
	} {
		if got, found := ParseMajorVersion(in); found {
			t.Errorf("ParseMajorVersion(%q) = %d,true want false", in, got)
		}
	}
}
