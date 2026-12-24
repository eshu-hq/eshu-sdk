// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package seed

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var digest64 = strings.Repeat("ab12", 16)

const testManifest = "apiVersion: v1\nartifacts:\n  - platform: linux/amd64\n    image: ghcr.io/eshu-hq/example@sha256:" +
	"0000000000000000000000000000000000000000000000000000000000000000\n"

// hostileRefs carry characters that mean something to YAML, a regexp
// replacement template, or a shell, or break the one-trailing-newline rule.
var hostileRefs = map[string]string{
	"dollar group":       "a$1b@sha256:" + digest64,
	"dollar brace":       "a${0}b@sha256:" + digest64,
	"double quote":       `a"b@sha256:` + digest64,
	"single quote":       "a'b@sha256:" + digest64,
	"hash":               "a#b@sha256:" + digest64,
	"brackets":           "a[b]@sha256:" + digest64,
	"brace":              "a{b}@sha256:" + digest64,
	"colon space":        "a: b@sha256:" + digest64,
	"ampersand":          "a&b@sha256:" + digest64,
	"tab":                "a\tb@sha256:" + digest64,
	"carriage return":    "a@sha256:" + digest64 + "\r",
	"two trailing lines": "a@sha256:" + digest64 + "\n\n",
	"embedded newline":   "a\nb@sha256:" + digest64,
	"leading space":      " a@sha256:" + digest64,
	"trailing space":     "a@sha256:" + digest64 + " ",
	"uppercase digest":   "a@sha256:" + strings.ToUpper(digest64),
	"uppercase name":     "A@sha256:" + digest64,
	"short digest":       "a@sha256:" + digest64[:63],
	"long digest":        "a@sha256:" + digest64 + "0",
	"tag only":           "ghcr.io/eshu-hq/x:latest",
	"tag and digest":     "a:tag@sha256:" + digest64,
	"empty segment":      "a//b@sha256:" + digest64,
	"leading dash":       "-a@sha256:" + digest64,
	"double separator":   "a..b@sha256:" + digest64,
	"no name":            "@sha256:" + digest64,
}

func TestManifestForRejectsHostileRefsWithoutEchoing(t *testing.T) {
	t.Parallel()

	for name, ref := range hostileRefs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := ManifestFor([]byte(testManifest), ref)
			if !errors.Is(err, ErrInvalidImageRef) {
				t.Fatalf("ManifestFor(%q) error = %v, want ErrInvalidImageRef", ref, err)
			}
			if strings.Contains(err.Error(), ref) {
				t.Fatalf("error %q echoes the rejected reference", err)
			}
		})
	}
}

func TestManifestForStampsLiterallyAndOnlyTheImage(t *testing.T) {
	t.Parallel()

	ref := "registry.example:5000/team/collector-x@sha256:" + digest64
	got, err := ManifestFor([]byte(testManifest), ref)
	if err != nil {
		t.Fatalf("ManifestFor() error = %v", err)
	}
	want := strings.Replace(testManifest,
		"ghcr.io/eshu-hq/example@sha256:0000000000000000000000000000000000000000000000000000000000000000",
		ref, 1)
	if string(got) != want {
		t.Fatalf("stamped manifest = %q, want %q", got, want)
	}
	if unchanged, err := ManifestFor([]byte(testManifest), ""); err != nil || string(unchanged) != testManifest {
		t.Fatalf("empty ref = (%q, %v), want the manifest untouched", unchanged, err)
	}
}

func TestStampImageRefRequiresExactlyOneImage(t *testing.T) {
	t.Parallel()

	for name, manifest := range map[string]string{
		"none": "name: x\n",
		"two":  "image: a\nimage: b\n",
	} {
		if _, err := StampImageRef([]byte(manifest), "r@sha256:"+digest64); !errors.Is(err, ErrManifestImage) {
			t.Errorf("%s: error = %v, want ErrManifestImage", name, err)
		}
	}
}

func TestSelectImageRef(t *testing.T) {
	t.Parallel()

	tests := []struct{ name, flag, env, want string }{
		{"flag wins", "flag@x\n", "env@x", "flag@x"},
		{"env fallback", "", "env@x\n", "env@x"},
		{"lone newline flag is unset", "\n", "env@x", "env@x"},
		{"only one newline trimmed", "", "env@x\n\n", "env@x\n"},
		{"padding kept", " flag", "env", " flag"},
		{"nothing", "", "", ""},
	}
	for _, tt := range tests {
		if got := SelectImageRef(tt.flag, tt.env); got != tt.want {
			t.Errorf("%s: SelectImageRef(%q, %q) = %q, want %q", tt.name, tt.flag, tt.env, got, tt.want)
		}
	}
}

func TestParseArgs(t *testing.T) {
	t.Parallel()

	env := func(key string) string {
		if key == ImageRefEnv {
			return "from-env@sha256:" + digest64 + "\n"
		}
		return ""
	}
	got, err := ParseArgs([]string{"--dest", " /out "}, env)
	if err != nil || got.Dest != "/out" || got.ImageRef != "from-env@sha256:"+digest64 {
		t.Fatalf("ParseArgs(env fallback) = (%+v, %v)", got, err)
	}
	got, err = ParseArgs([]string{"--dest", "/out", "--image-ref", "flag@sha256:" + digest64}, env)
	if err != nil || got.ImageRef != "flag@sha256:"+digest64 {
		t.Fatalf("ParseArgs(flag wins) = (%+v, %v)", got, err)
	}
	if got, err := ParseArgs([]string{"--dest", "/out"}, nil); err != nil || got.ImageRef != "" {
		t.Fatalf("ParseArgs(nil getenv) = (%+v, %v)", got, err)
	}
	for name, args := range map[string][]string{
		"missing dest":   {},
		"blank dest":     {"--dest", "  "},
		"stray argument": {"--dest", "/out", "extra"},
		"unknown flag":   {"--dest", "/out", "--bogus-SECRET"},
	} {
		_, err := ParseArgs(args, env)
		if !errors.Is(err, ErrUsage) {
			t.Errorf("%s: error = %v, want ErrUsage", name, err)
		} else if strings.Contains(err.Error(), "SECRET") {
			t.Errorf("%s: error %q echoes input", name, err)
		}
	}
}

func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "exe")
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil { // #nosec G306 -- test executable stand-in
		t.Fatal(err)
	}
	return path
}

func TestInstallIsIdempotentAndAtomic(t *testing.T) {
	t.Parallel()

	exe := writeFile(t, "binary-v1")
	dest := filepath.Join(t.TempDir(), "component")
	opts := Options{Dest: dest, ExecutablePath: exe, Manifest: []byte("manifest-v1")}

	first, err := Install(opts)
	if err != nil {
		t.Fatalf("Install() error = %v", err)
	}
	if !first.BinaryChanged || !first.ManifestChanged {
		t.Fatalf("first report = %+v, want both changed", first)
	}
	for name, mode := range map[string]os.FileMode{DefaultBinaryName: 0o755, DefaultManifestName: 0o644} {
		info, err := os.Stat(filepath.Join(dest, name))
		if err != nil || info.Mode().Perm() != mode {
			t.Errorf("%s = (%v, %v), want mode %v", name, info, err, mode)
		}
	}

	second, err := Install(opts)
	if err != nil || second.BinaryChanged || second.ManifestChanged {
		t.Fatalf("second Install() = (%+v, %v), want unchanged", second, err)
	}
	if second.BinarySHA256 != first.BinarySHA256 || len(first.BinarySHA256) != 64 {
		t.Fatalf("digests differ across runs: %q vs %q", first.BinarySHA256, second.BinarySHA256)
	}

	opts.Manifest = []byte("manifest-v2")
	third, err := Install(opts)
	if err != nil || third.BinaryChanged || !third.ManifestChanged {
		t.Fatalf("third Install() = (%+v, %v), want only the manifest changed", third, err)
	}

	// A wrong mode on identical bytes is repaired, not skipped.
	manifestPath := filepath.Join(dest, DefaultManifestName)
	if err := os.Chmod(manifestPath, 0o600); err != nil {
		t.Fatal(err)
	}
	if fourth, err := Install(opts); err != nil || !fourth.ManifestChanged {
		t.Fatalf("fourth Install() = (%+v, %v), want the mode repaired", fourth, err)
	}
	entries, _ := os.ReadDir(dest)
	if len(entries) != 2 {
		t.Fatalf("destination holds %d entries, want exactly the binary and manifest (no temp files)", len(entries))
	}
}

func TestInstallReportUsesConfiguredNames(t *testing.T) {
	t.Parallel()

	dest := filepath.Join(t.TempDir(), "out")
	report, err := Install(Options{
		Dest: dest, ExecutablePath: writeFile(t, "b"), Manifest: []byte("m"),
		BinaryName: "eshu-loki", ManifestName: "loki.yaml",
	})
	if err != nil {
		t.Fatalf("Install() error = %v", err)
	}
	for _, name := range []string{"eshu-loki", "loki.yaml"} {
		if _, err := os.Stat(filepath.Join(dest, name)); err != nil {
			t.Errorf("expected %s installed: %v", name, err)
		}
		if !strings.Contains(report.String(), "seeded "+name+" sha256:") {
			t.Errorf("report %q does not name %s", report.String(), name)
		}
	}
}

func TestInstallErrorsNeverEchoPaths(t *testing.T) {
	t.Parallel()

	secretDir := filepath.Join(t.TempDir(), "secret-token-dir")
	_, err := Install(Options{Dest: secretDir, ExecutablePath: filepath.Join(secretDir, "missing"), Manifest: nil})
	if err == nil || strings.Contains(err.Error(), "secret-token-dir") {
		t.Fatalf("Install() error = %v, want a failure without the path", err)
	}
	if _, err := Install(Options{ExecutablePath: "x"}); err == nil {
		t.Fatal("Install() with no destination succeeded")
	}
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(Options{Dest: filepath.Join(blocker, "sub"), ExecutablePath: "x"}); err == nil {
		t.Fatal("Install() under a file succeeded")
	}
}

func TestRunWritesReportAndMapsErrors(t *testing.T) {
	t.Parallel()

	exe := writeFile(t, "binary")
	dest := filepath.Join(t.TempDir(), "out")
	ref := "ghcr.io/eshu-hq/x@sha256:" + digest64
	var out bytes.Buffer
	if err := Run([]string{"--dest", dest, "--image-ref", ref}, &out, nil, exe, []byte(testManifest)); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !strings.Contains(out.String(), "seeded collector sha256:") || !strings.Contains(out.String(), "changed=true") {
		t.Fatalf("Run() output = %q", out.String())
	}
	stamped, _ := os.ReadFile(filepath.Join(dest, DefaultManifestName))
	if !strings.Contains(string(stamped), "image: "+ref) {
		t.Fatalf("manifest = %q, want the stamped reference", stamped)
	}

	if err := Run(nil, &out, nil, exe, nil); !errors.Is(err, ErrUsage) {
		t.Errorf("no args error = %v, want ErrUsage", err)
	}
	if err := Run([]string{"--dest", dest, "--image-ref", "bad"}, &out, nil, exe, []byte(testManifest)); !errors.Is(err, ErrInvalidImageRef) {
		t.Errorf("bad ref error = %v, want ErrInvalidImageRef", err)
	}
	if err := Run([]string{"--dest", dest}, &out, nil, filepath.Join(dest, "absent"), nil); err == nil {
		t.Error("missing executable succeeded")
	}
}

func TestRunRejectsBadRefBeforeTouchingDestination(t *testing.T) {
	t.Parallel()

	dest := filepath.Join(t.TempDir(), "never")
	err := Run([]string{"--dest", dest, "--image-ref", "bad"}, &bytes.Buffer{}, nil, writeFile(t, "b"), []byte(testManifest))
	if !errors.Is(err, ErrInvalidImageRef) {
		t.Fatalf("Run() error = %v", err)
	}
	if _, statErr := os.Stat(dest); !os.IsNotExist(statErr) {
		t.Fatalf("destination exists after a rejected reference (stat err %v)", statErr)
	}
}
