// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package registry_test

import (
	"os/exec"
	"strings"
	"testing"
)

// Dependency guard for registry, mirrored by scripts/ci/check-registry-deps.sh
// and seeded RED/GREEN by scripts/ci/test-registry-depguard.sh. This module's
// closure must contain ONLY the Go standard library, this module's own
// packages, github.com/eshu-hq/eshu-sdk/factschema (for docfacts),
// golang.org/x/mod, and gopkg.in/yaml.v3. It must never depend on Eshu core,
// companion service repositories, unrelated sibling eshu-sdk modules
// (collector, otel, rulepack, etc.), tree-sitter, hashicorp/hcl, storage or
// runtime clients, or any other unlisted third-party package, and it must
// build with CGO_ENABLED=0.

const modulePath = "github.com/eshu-hq/eshu-sdk/registry"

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
		{"github.com/eshu-hq/eshu-workflow", "eshu-workflow service module"},
		{"github.com/eshu-hq/eshu-api", "eshu-api service module"},
		{"github.com/eshu-hq/eshu-mcp", "eshu-mcp service module"},
		{"github.com/eshu-hq/eshu-cli", "eshu-cli module"},
		{"github.com/eshu-hq/eshu-parser", "eshu-parser module"},
		{"github.com/eshu-hq/eshu-webhook", "eshu-webhook service module"},
		{"github.com/eshu-hq/eshu-extension-host", "eshu-extension-host service module"},
		{"github.com/eshu-hq/eshu-scanner-worker", "eshu-scanner-worker module"},
		{"github.com/eshu-hq/eshu-sdk/apicontract", "unrelated sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/collector", "unrelated sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/collectorpack", "unrelated sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/otel", "unrelated sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/parsercontract", "unrelated sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/reducer", "unrelated sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/rulepack", "unrelated sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/runtimecontract", "unrelated sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/terraformschema", "unrelated sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/wirecontract", "unrelated sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/workflowv1", "unrelated sibling eshu-sdk module"},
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
		if strings.HasPrefix(path, "[") || strings.HasSuffix(path, ".test") || strings.HasSuffix(path, "_test") {
			continue
		}
		if isStdlib(path) ||
			path == modulePath || strings.HasPrefix(path, modulePath+"/") ||
			path == "github.com/eshu-hq/eshu-sdk/factschema" || strings.HasPrefix(path, "github.com/eshu-hq/eshu-sdk/factschema/") ||
			path == "golang.org/x/mod" || strings.HasPrefix(path, "golang.org/x/mod/") ||
			path == "gopkg.in/yaml.v3" {
			continue
		}
		t.Errorf("dependency %s is not on the allowlist", path)
	}
}

func TestDependencyGuardProductionClosure(t *testing.T) {
	t.Parallel()
	checkDeps(t, listDeps(t, false))
}

func TestDependencyGuardTestClosure(t *testing.T) {
	t.Parallel()
	checkDeps(t, listDeps(t, true))
}

func TestBuildsWithoutCGO(t *testing.T) {
	t.Parallel()
	cmd := exec.Command("go", "build", "./...")
	cmd.Env = append(cmd.Environ(), "GOWORK=off", "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("CGO_ENABLED=0 go build ./...: %v\n%s", err, out)
	}
}

func TestNoCgoImports(t *testing.T) {
	t.Parallel()
	cmd := exec.Command("go", "list", "-f", "{{.ImportPath}} {{join .CgoFiles \",\"}}", "./...")
	cmd.Env = append(cmd.Environ(), "GOWORK=off")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if pkg, files, _ := strings.Cut(line, " "); files != "" {
			t.Errorf("package %s has cgo files %s", pkg, files)
		}
	}
}
