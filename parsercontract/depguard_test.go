// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package parsercontract_test

import (
	"os/exec"
	"strings"
	"testing"
)

// Dependency guard for parsercontract (eshu-sdk#159, ADR-0003), mirrored by
// scripts/ci/check-parsercontract-deps.sh and seeded RED/GREEN by
// scripts/ci/test-parsercontract-depguard.sh. This module's closure must
// contain ONLY the Go standard library, this module's own packages, and
// github.com/pelletier/go-toml/v2 (and its subpackages). It must never
// depend on Eshu core, sibling eshu-sdk modules, tree-sitter, hashicorp/hcl,
// go-cty, storage/runtime clients, or any other third-party package.

const modulePath = "github.com/eshu-hq/eshu-sdk/parsercontract"

func listDeps(t *testing.T, testDeps bool) []string {
	t.Helper()
	var cmd *exec.Cmd
	if testDeps {
		cmd = exec.Command("go", "list", "-deps", "-test", "-f", "{{.ImportPath}}", "./...")
	} else {
		cmd = exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}", "./...")
	}
	cmd.Env = append(cmd.Environ(), "GOWORK=off")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list -deps (testDeps=%t): %v", testDeps, err)
	}
	return strings.Fields(string(out))
}

func isStdlib(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	return !strings.Contains(first, ".")
}

func checkDeps(t *testing.T, deps []string) {
	t.Helper()
	named := []struct{ prefix, rule string }{
		{"github.com/eshu-hq/eshu/go/internal/parser", "core parser"},
		{"github.com/eshu-hq/eshu/go/internal/collector", "core ingestion collector"},
		{"github.com/eshu-hq/eshu/go/internal/reducer", "core reducer"},
		{"github.com/eshu-hq/eshu/go/internal/projector", "core projector"},
		{"github.com/eshu-hq/eshu/go/internal/storage", "core storage"},
		{"github.com/eshu-hq/eshu/go/internal/queue", "core queue"},
		{"github.com/eshu-hq/eshu/", "Eshu core module"},
		{"github.com/eshu-hq/eshu-sdk/apicontract", "sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/collector", "sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/collectorpack", "sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/factschema", "sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/otel", "sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/runtimecontract", "sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/terraformschema", "sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/wirecontract", "sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/workflowv1", "sibling eshu-sdk module"},
		{"github.com/hashicorp/hcl", "HCL parser"},
		{"github.com/zclconf/go-cty", "HCL parser"},
		{"github.com/jackc/pgx", "storage client"},
		{"github.com/neo4j/", "storage client"},
		{"github.com/prometheus/", "runtime client"},
		{"go.opentelemetry.io/otel", "OpenTelemetry"},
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
		// Synthetic test-main packages from go list -test.
		if strings.HasPrefix(path, "[") || path == modulePath+"_test" ||
			path == modulePath+".test" {
			continue
		}
		if isStdlib(path) || path == modulePath || strings.HasPrefix(path, modulePath+"/") {
			continue
		}
		if path == "github.com/pelletier/go-toml/v2" ||
			strings.HasPrefix(path, "github.com/pelletier/go-toml/v2/") {
			continue
		}
		t.Errorf("dependency %s is not on the allowlist", path)
	}
}

func TestDependencyGuardProductionClosure(t *testing.T) {
	t.Parallel()
	deps := listDeps(t, false)
	checkDeps(t, deps)

	foundTOML := false
	for _, path := range deps {
		if path == "github.com/pelletier/go-toml/v2" {
			foundTOML = true
		}
	}
	if !foundTOML {
		t.Fatal("expected github.com/pelletier/go-toml/v2 in the production closure")
	}
}

func TestDependencyGuardTestClosure(t *testing.T) {
	t.Parallel()
	checkDeps(t, listDeps(t, true))
}
