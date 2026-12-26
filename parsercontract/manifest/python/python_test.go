// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package python

import (
	"strings"
	"testing"
)

func TestNormalizePEP503Name(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in   string
		want string
	}{
		{"  My_Pkg..Name---V2  ", "my-pkg-name-v2"},
		{"Acme_Core.Utils", "acme-core-utils"},
		{"requests", "requests"},
		{"   ", ""},
		{"", ""},
	} {
		if got := NormalizePEP503Name(tc.in); got != tc.want {
			t.Errorf("NormalizePEP503Name(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestExtractPyProjectPackageName(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		body string
		want string
	}{
		{
			name: "pep621 project name",
			body: "\n[project]\nname = \"Acme_Core.Utils\"\ndependencies = [\"requests>=2.0\"]\n",
			want: "acme-core-utils",
		},
		{
			name: "poetry fallback",
			body: "\n[tool.poetry]\nname = \"Acme__Data..SDK\"\nversion = \"0.1.0\"\n\n[tool.poetry.dependencies]\npython = \"^3.11\"\n",
			want: "acme-data-sdk",
		},
		{
			name: "project wins over poetry",
			body: "[tool.poetry]\nname = \"Old_Name\"\n[project]\nname = \"New_Name\"\n",
			want: "new-name",
		},
		{
			name: "empty source",
			body: "",
			want: "",
		},
		{
			name: "invalid toml",
			body: "[project\nname = \"broken\"",
			want: "",
		},
		{
			name: "missing name",
			body: "[project]\nversion = \"1.0.0\"\n",
			want: "",
		},
		{
			name: "non-string name",
			body: "[project]\nname = 123\n",
			want: "",
		},
		{
			name: "root dotted key not matched outside table header",
			body: "project.name = \"Dotted_Pkg\"\n",
			want: "",
		},
		{
			name: "quoted poetry table key",
			body: "[tool.\"poetry\"]\n\"name\" = \"Quoted_Poetry_Pkg\"\n",
			want: "quoted-poetry-pkg",
		},
		{
			name: "hostile deep nesting rejected fail-closed",
			body: "a = " + strings.Repeat("[", 100) + strings.Repeat("]", 100) + "\n[project]\nname = \"foo\"\n",
			want: "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := ExtractPyProjectPackageName([]byte(tc.body)); got != tc.want {
				t.Fatalf("ExtractPyProjectPackageName() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStripTrailingPipOptionsEdgeCases(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "hash equals", in: "click==8.5.1 --hash=sha256:abc", want: "click==8.5.1"},
		{name: "hash space", in: "click==8.5.1 --hash sha256:abc", want: "click==8.5.1"},
		{name: "hash at eol", in: "click==8.5.1 --hash", want: "click==8.5.1"},
		{name: "tab separator", in: "click==8.5.1\t--install-option=--foo", want: "click==8.5.1"},
		{name: "config settings", in: "click==8.5.1 --config-settings=k=v", want: "click==8.5.1"},
		{name: "only binary", in: "click==8.5.1 --only-binary=:all:", want: "click==8.5.1"},
		{name: "escaped quote in marker", in: `click==8.5.1 ; os_name == "a\" --hash=x" --hash=sha256:real`, want: `click==8.5.1 ; os_name == "a\" --hash=x"`},
		{name: "similar flag not pip option", in: "click==8.5.1 --hashish=1", want: "click==8.5.1 --hashish=1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := StripTrailingPipOptions(tc.in); got != tc.want {
				t.Fatalf("StripTrailingPipOptions(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestSanitizePipRequirementSpecifierCoversSpaceBareAndShortC(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "clean specifier", in: "==51.0.1", want: "==51.0.1"},
		{name: "collapsed hash equals", in: "==51.0.1--hash=sha256:abc", want: "==51.0.1"},
		{name: "collapsed hash value", in: "==51.0.1--hashsha256:abc", want: "==51.0.1"},
		{name: "space hash value", in: "==51.0.1 --hash sha256:abc", want: "==51.0.1"},
		{name: "bare hash", in: "==51.0.1 --hash", want: "==51.0.1"},
		{name: "space -C", in: "==0.34.0 -C --build-option=--pure", want: "==0.34.0"},
		{name: "collapsed -C--", in: "==0.34.0-C--build-option=--pure", want: "==0.34.0"},
		{name: "collapsed -C=", in: "==0.34.0-C=foo=bar", want: "==0.34.0"},
		{name: "bare trailing -C", in: "==0.34.0-C", want: "==0.34.0"},
		{name: "quoted literal preserved", in: `==2.2.3 ; platform_release == "--hash=quoted"`, want: `==2.2.3 ; platform_release == "--hash=quoted"`},
		{name: "quoted escaped then real", in: `==2.2.3 ; os_name == "a\"--hash=x"--hash=sha256:real`, want: `==2.2.3 ; os_name == "a\"--hash=x"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := SanitizePipRequirementSpecifier(tc.in); got != tc.want {
				t.Fatalf("SanitizePipRequirementSpecifier(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
