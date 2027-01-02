// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package reducer_test

import (
	"os/exec"
	"strings"
	"testing"
)

// Dependency guard, mirrored by scripts/ci/check-reducer-deps.sh and seeded
// RED/GREEN by scripts/ci/test-reducer-depguard.sh. The reducer module may
// import only the standard library, itself, and runtimecontract/truth. Every
// other eshu-sdk module (including rulepack, registry, and collectorpack) is
// rejected by default.

const (
	modulePath = "github.com/eshu-hq/eshu-sdk/reducer"
	truthPath  = "github.com/eshu-hq/eshu-sdk/runtimecontract/truth"

	// siblingPrefix is default-deny for every other eshu-sdk module, so
	// rulepack, registry, and any future module fail with a specific message.
	siblingPrefix = "github.com/eshu-hq/eshu-sdk/"
)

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
		t.Fatalf("go list deps (test=%v): %v", testDeps, err)
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n")
}

func isStdlib(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	return !strings.Contains(first, ".")
}

func checkDeps(t *testing.T, deps []string) {
	t.Helper()
	if len(deps) == 0 {
		t.Fatal("empty dependency closure")
	}
	for _, path := range deps {
		// Synthetic test-main packages from go list -test.
		path, _, _ = strings.Cut(path, " [")
		switch {
		case path == "" || isStdlib(path):
		case path == modulePath || strings.HasPrefix(path, modulePath+"/"):
		case path == modulePath+"_test" || path == modulePath+".test":
		case path == truthPath:
		case strings.HasPrefix(path, siblingPrefix):
			t.Errorf("dependency %s is an unrelated sibling eshu-sdk module (reducer may import runtimecontract/truth only)", path)
		default:
			t.Errorf("dependency %s is not on the reducer allowlist", path)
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
