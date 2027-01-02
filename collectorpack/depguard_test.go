// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collectorpack_test

import (
	"os/exec"
	"strings"
	"testing"
)

// Dependency guard for collectorpack. The guard is default-deny: this module's
// closure must contain ONLY the Go standard library, this module's own
// packages, github.com/eshu-hq/eshu-sdk/collector (the exact path or a
// collector/ subpackage, never a collector* prefix glob, which would also
// admit this module and any future collector-named sibling),
// github.com/eshu-hq/eshu-sdk/factschema, and gopkg.in/yaml.v3. It must never
// depend on Eshu core, companion service repositories, any other sibling
// eshu-sdk module, tree-sitter, hashicorp/hcl, storage/runtime clients, or any
// other unlisted third-party package, and it must build with CGO_ENABLED=0.

const (
	modulePath     = "github.com/eshu-hq/eshu-sdk/collectorpack"
	collectorPath  = "github.com/eshu-hq/eshu-sdk/collector"
	factschemaPath = "github.com/eshu-hq/eshu-sdk/factschema"
)

// allowed reports whether a non-stdlib import path is on the allowlist.
func allowed(path string) bool {
	for _, root := range []string{modulePath, collectorPath, factschemaPath} {
		if path == root || strings.HasPrefix(path, root+"/") {
			return true
		}
	}
	return path == "gopkg.in/yaml.v3"
}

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
		{"github.com/eshu-hq/eshu-sdk/otel", "unrelated sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/parsercontract", "unrelated sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/reducer", "unrelated sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/rulepack", "unrelated sibling eshu-sdk module"},
		{"github.com/eshu-hq/eshu-sdk/registry", "unrelated sibling eshu-sdk module"},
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
		if isStdlib(path) || allowed(path) {
			continue
		}
		t.Errorf("dependency %s is not on the allowlist", path)
	}
}

func TestAllowlistIsExactNotPrefixGlob(t *testing.T) {
	t.Parallel()
	for path, want := range map[string]bool{
		collectorPath:                                  true,
		collectorPath + "/transport":                   true,
		modulePath + "/engine":                         true,
		factschemaPath + "/identity":                   true,
		"gopkg.in/yaml.v3":                             true,
		"github.com/eshu-hq/eshu-sdk/collectorx":       false,
		"github.com/eshu-hq/eshu-sdk/collector-extras": false,
		"github.com/eshu-hq/eshu-sdk/factschemax":      false,
		"github.com/eshu-hq/eshu-sdk/rulepack":         false,
		"github.com/eshu-hq/eshu-sdk/registry":         false,
		"gopkg.in/yaml.v2":                             false,
	} {
		if got := allowed(path); got != want {
			t.Errorf("allowed(%q) = %t, want %t", path, got, want)
		}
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
