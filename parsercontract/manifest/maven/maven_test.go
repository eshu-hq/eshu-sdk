// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package maven

import "testing"

func TestExtractPackageCoordinateDirectParentAndPropertyResolution(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		body string
		want string
	}{
		{
			name: "direct coordinate lowercased",
			body: `<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0">
  <modelVersion>4.0.0</modelVersion>
  <groupId>Com.Acme</groupId>
  <artifactId>Core-Lib</artifactId>
  <version>1.2.0</version>
</project>`,
			want: "com.acme:core-lib",
		},
		{
			name: "parent groupId fallback",
			body: `<project xmlns="http://maven.apache.org/POM/4.0.0">
  <parent>
    <groupId>com.acme</groupId>
    <artifactId>acme-parent</artifactId>
    <version>1.0.0</version>
  </parent>
  <artifactId>shared-sdk</artifactId>
</project>`,
			want: "com.acme:shared-sdk",
		},
		{
			name: "local property resolution",
			body: `<project>
  <properties>
    <acme.group>Com.Acme.Team</acme.group>
    <acme.artifact>Widget-API</acme.artifact>
  </properties>
  <groupId>${acme.group}</groupId>
  <artifactId>${acme.artifact}</artifactId>
</project>`,
			want: "com.acme.team:widget-api",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := ExtractPackageCoordinate([]byte(tc.body)); got != tc.want {
				t.Fatalf("ExtractPackageCoordinate() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestExtractPackageCoordinateFailsClosedOnInvalidOrUnresolved(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		body string
	}{
		{name: "empty source", body: ""},
		{name: "missing groupId and parent groupId", body: `<project><artifactId>orphan-lib</artifactId></project>`},
		{name: "missing artifactId", body: `<project><groupId>com.acme</groupId></project>`},
		{name: "unresolved property in groupId", body: `<project><groupId>${external.group}</groupId><artifactId>core-lib</artifactId></project>`},
		{name: "unresolved property in artifactId", body: `<project><groupId>com.acme</groupId><artifactId>${missing.art}</artifactId></project>`},
		{name: "duplicate unresolved property", body: `<project><groupId>${x}-${x}</groupId><artifactId>core-lib</artifactId></project>`},
		{name: "invalid xml", body: `<project><groupId>com.acme`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := ExtractPackageCoordinate([]byte(tc.body)); got != "" {
				t.Fatalf("ExtractPackageCoordinate() = %q, want empty", got)
			}
		})
	}
}

func TestExtractPackageCoordinatePreservesWhitespacePropertyReference(t *testing.T) {
	t.Parallel()

	body := `<project><groupId>${ }</groupId><artifactId>core-lib</artifactId></project>`
	if got, want := ExtractPackageCoordinate([]byte(body)), "${ }:core-lib"; got != want {
		t.Fatalf("ExtractPackageCoordinate() = %q, want %q", got, want)
	}
}
