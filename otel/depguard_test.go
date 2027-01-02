// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package otel_test

import (
	"os/exec"
	"strings"
	"testing"
)

// Dependency guard for github.com/eshu-hq/eshu-sdk/otel (ADR-0006), mirrored by
// scripts/ci/check-otel-deps.sh and seeded RED/GREEN by
// scripts/ci/test-otel-depguard.sh. This module may import sibling SDK modules
// collector and runtimecontract, OpenTelemetry SDK/exporters/otelhttp, and
// Prometheus client_golang, but must never import Eshu core, companion service
// repositories, database/graph drivers (pgx, neo4j), tree-sitter/HCL parsers,
// or other sibling SDK modules. Sibling modules are default-deny: anything under
// github.com/eshu-hq/eshu-sdk/ other than otel, collector, and runtimecontract
// fails, so a future module cannot slip in unnamed. The test
// TestSiblingGuardNamesReducerRulepackRegistry pins the modules that exist
// today, including reducer, rulepack, and registry.

const modulePath = "github.com/eshu-hq/eshu-sdk/otel"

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

func checkDeps(t *testing.T, deps []string) {
	t.Helper()
	forbidden := []struct{ prefix, rule string }{
		{"github.com/eshu-hq/eshu/go/internal/", "Eshu core internal"},
		{"github.com/eshu-hq/eshu/", "Eshu core module"},
		{"github.com/eshu-hq/eshu-api", "eshu-api service module"},
		{"github.com/eshu-hq/eshu-mcp", "eshu-mcp service module"},
		{"github.com/eshu-hq/eshu-workflow", "eshu-workflow service module"},
		{"github.com/eshu-hq/eshu-cli", "eshu-cli module"},
		{"github.com/eshu-hq/eshu-parser", "eshu-parser module"},
		{"github.com/eshu-hq/eshu-webhook", "eshu-webhook service module"},
		{"github.com/eshu-hq/eshu-extension-host", "eshu-extension-host service module"},
		{"github.com/eshu-hq/eshu-scanner-worker", "eshu-scanner-worker module"},
		{"github.com/hashicorp/hcl", "HCL parser"},
		{"github.com/zclconf/go-cty", "HCL parser"},
		{"github.com/jackc/pgx", "storage client"},
		{"github.com/neo4j/", "graph storage client"},
	}
	for _, path := range deps {
		for _, rule := range forbidden {
			if strings.HasPrefix(path, rule.prefix) {
				t.Errorf("forbidden dependency %s (%s)", path, rule.rule)
			}
		}
		if strings.HasPrefix(path, "github.com/eshu-hq/eshu-sdk/") && !isAllowedSDKModule(path) {
			t.Errorf("forbidden dependency %s (unrelated sibling eshu-sdk module)", path)
		}
		if strings.Contains(path, "tree-sitter") {
			t.Errorf("forbidden dependency %s (tree-sitter parser)", path)
		}
		if strings.Contains(path, "/hcl/") {
			t.Errorf("forbidden dependency %s (HCL parser)", path)
		}
	}
}

func isAllowedSDKModule(path string) bool {
	if path == modulePath+"_test" || path == modulePath+".test" {
		return true
	}
	for _, allowed := range []string{
		"github.com/eshu-hq/eshu-sdk/otel",
		"github.com/eshu-hq/eshu-sdk/collector",
		"github.com/eshu-hq/eshu-sdk/runtimecontract",
	} {
		if path == allowed || strings.HasPrefix(path, allowed+"/") {
			return true
		}
	}
	return false
}

// TestSiblingGuardNamesReducerRulepackRegistry pins the default-deny rule for
// the siblings that exist today. reducer, rulepack, registry, and collectorpack
// must be rejected, a module nobody has written yet must be rejected, and only
// otel, collector, and runtimecontract (with their subpackages) may pass.
func TestSiblingGuardNamesReducerRulepackRegistry(t *testing.T) {
	t.Parallel()
	const sdk = "github.com/eshu-hq/eshu-sdk/"
	cases := []struct {
		path    string
		allowed bool
	}{
		{sdk + "otel", true},
		{sdk + "otel/internal/x", true},
		{sdk + "collector", true},
		{sdk + "collector/stream", true},
		{sdk + "runtimecontract", true},
		{sdk + "runtimecontract/truth", true},
		{sdk + "reducer", false},
		{sdk + "reducer/stream", false},
		{sdk + "registry", false},
		{sdk + "rulepack", false},
		{sdk + "rulepack/evaluator", false},
		{sdk + "collectorpack", false},
		{sdk + "collectorpack/engine", false},
		{sdk + "factschema", false},
		{sdk + "futuremod", false},
		{sdk + "otelx", false},
	}
	for _, tc := range cases {
		if got := isAllowedSDKModule(tc.path); got != tc.allowed {
			t.Errorf("isAllowedSDKModule(%q) = %t, want %t", tc.path, got, tc.allowed)
		}
	}
}

func TestDependencyGuardProductionClosure(t *testing.T) {
	t.Parallel()
	deps := listDeps(t, false)
	checkDeps(t, deps)

	// Confirm this module and its expected sibling SDK contracts are in the closure.
	var sawSelf, sawCollector, sawTelemetryContract bool
	for _, path := range deps {
		switch path {
		case modulePath:
			sawSelf = true
		case "github.com/eshu-hq/eshu-sdk/collector":
			sawCollector = true
		case "github.com/eshu-hq/eshu-sdk/runtimecontract/telemetrycontract":
			sawTelemetryContract = true
		}
	}
	if !sawSelf || !sawCollector || !sawTelemetryContract {
		t.Fatalf("missing expected closure members (self=%t, collector=%t, telemetrycontract=%t)", sawSelf, sawCollector, sawTelemetryContract)
	}
}

func TestDependencyGuardTestClosure(t *testing.T) {
	t.Parallel()
	checkDeps(t, listDeps(t, true))
}
