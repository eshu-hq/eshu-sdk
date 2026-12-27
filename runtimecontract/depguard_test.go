// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package runtimecontract_test

import (
	"os/exec"
	"strings"
	"testing"
)

// AC2 dependency guard (eshu-sdk#143), mirrored by
// scripts/ci/check-runtimecontract-deps.sh and seeded RED/GREEN by
// scripts/ci/test-runtimecontract-depguard.sh. This module's closure
// must contain no Eshu core, tree-sitter, or HCL package and no core
// parser/collector/reducer/projector/storage/queue package. The words
// are matched as core/external import-path prefixes only: this module
// owns the legitimate runtimecontract/status/collector package.

const modulePath = "github.com/eshu-hq/eshu-sdk/runtimecontract"

func listDeps(t *testing.T, testDeps bool) []string {
	t.Helper()
	args := []string{"list", "-deps"}
	if testDeps {
		args = append(args, "-test")
	}
	args = append(args, "-f", "{{.ImportPath}}", "./...")
	cmd := exec.Command("go", args...) //nolint:gosec // fixed argv, no shell
	cmd.Env = append(cmd.Environ(), "GOWORK=off")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go %s: %v", strings.Join(args, " "), err)
	}
	return strings.Fields(string(out))
}

func isStdlib(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	return !strings.Contains(first, ".")
}

func checkDeps(t *testing.T, deps []string, testDeps bool) {
	t.Helper()
	named := []struct{ prefix, rule string }{
		{"github.com/eshu-hq/eshu/go/internal/parser", "core parser"},
		{"github.com/eshu-hq/eshu/go/internal/collector", "core ingestion collector"},
		{"github.com/eshu-hq/eshu/go/internal/reducer", "core reducer"},
		{"github.com/eshu-hq/eshu/go/internal/projector", "core projector"},
		{"github.com/eshu-hq/eshu/go/internal/storage", "core storage"},
		{"github.com/eshu-hq/eshu/go/internal/queue", "core queue"},
		{"github.com/eshu-hq/eshu/", "Eshu core module"},
		{"github.com/hashicorp/hcl", "HCL parser"},
		{"github.com/zclconf/go-cty", "HCL parser"},
		{"github.com/jackc/pgx", "storage client"},
		{"github.com/neo4j/", "storage client"},
		{"github.com/prometheus/", "runtime client"},
		{"go.opentelemetry.io/otel/sdk", "OTEL SDK (API only)"},
		{"go.opentelemetry.io/otel/exporters", "OTEL exporter (API only)"},
	}
	for _, path := range deps {
		for _, rule := range named {
			if strings.HasPrefix(path, rule.prefix) {
				t.Errorf("forbidden dependency %s (%s)", path, rule.rule)
			}
		}
		if strings.Contains(path, "tree-sitter") {
			t.Errorf("forbidden dependency %s (tree-sitter parser)", path)
		}
		if strings.Contains(path, "/hcl/") {
			t.Errorf("forbidden dependency %s (HCL parser)", path)
		}
		// Synthetic test-main packages from go list -test
		// (modulePath_test, modulePath.test, bracketed forms).
		if strings.HasPrefix(path, "[") || path == modulePath+"_test" ||
			path == modulePath+".test" {
			continue
		}
		if isStdlib(path) || path == modulePath || strings.HasPrefix(path, modulePath+"/") {
			continue
		}
		switch {
		case strings.HasPrefix(path, "go.opentelemetry.io/otel/") || path == "go.opentelemetry.io/otel":
		case strings.HasPrefix(path, "github.com/cespare/xxhash/"):
		case strings.HasPrefix(path, "github.com/go-logr/"):
		case testDeps && strings.HasPrefix(path, "github.com/stretchr/testify/"):
		case testDeps && strings.HasPrefix(path, "go.yaml.in/yaml/"):
		default:
			t.Errorf("dependency %s is not on the allowlist", path)
		}
	}
}

func TestDependencyGuardProductionClosure(t *testing.T) {
	t.Parallel()
	deps := listDeps(t, false)
	checkDeps(t, deps, false)

	// The trap: this module's own status/collector package is a
	// legitimate member of the closure, and the guard above must not
	// have flagged it.
	found := false
	for _, path := range deps {
		if path == modulePath+"/status/collector" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected own status/collector package in the production closure")
	}
}

func TestDependencyGuardTestClosure(t *testing.T) {
	t.Parallel()
	checkDeps(t, listDeps(t, true), true)
}

func TestExactDeadCodeStdlibOnly(t *testing.T) {
	t.Parallel()
	cmd := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}} {{len .CgoFiles}}", "./exactdeadcode")
	cmd.Env = append(cmd.Environ(), "GOWORK=off", "CGO_ENABLED=1")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list -deps ./exactdeadcode: %v", err)
	}
	const self = modulePath + "/exactdeadcode"
	foundSelf := false
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		dep, cgoCount := fields[0], fields[1]
		if dep == self {
			foundSelf = true
		}
		if dep == "runtime/cgo" || (dep == self && cgoCount != "0") {
			t.Errorf("exactdeadcode must have zero CgoFiles and no runtime/cgo dependency, found %s (CgoFiles=%s)", dep, cgoCount)
		}
		if dep == self || isStdlib(dep) {
			continue
		}
		t.Errorf("exactdeadcode must depend only on Go stdlib, found %s", dep)
	}
	if !foundSelf {
		t.Fatalf("expected %s in go list -deps output", self)
	}

	buildCmd := exec.Command("go", "build", "./exactdeadcode")
	buildCmd.Env = append(buildCmd.Environ(), "GOWORK=off", "CGO_ENABLED=0")
	if buildOut, buildErr := buildCmd.CombinedOutput(); buildErr != nil {
		t.Fatalf("CGO_ENABLED=0 go build ./exactdeadcode failed: %v\n%s", buildErr, string(buildOut))
	}
}
