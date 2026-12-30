// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package componentgrant_test

import (
	"os/exec"
	"strings"
	"testing"
)

// Dependency guard for collector/componentgrant (eshu-sdk#190): the
// package closure must never pull in the factschema or otel SDK modules,
// golang.org/x/mod, or Eshu core internals. The collector module stays
// self-contained so satellites can adopt the grant evaluator without the
// fact-schema graph.

var forbiddenDepPrefixes = []string{
	"github.com/eshu-hq/eshu-sdk/factschema",
	"github.com/eshu-hq/eshu-sdk/otel",
	"golang.org/x/mod",
	"github.com/eshu-hq/eshu/",
}

func forbiddenDeps(deps []string) []string {
	var found []string
	for _, path := range deps {
		for _, prefix := range forbiddenDepPrefixes {
			if path == prefix || strings.HasPrefix(path, prefix+"/") || strings.HasPrefix(path, prefix) && prefix == "github.com/eshu-hq/eshu/" {
				found = append(found, path)
				break
			}
		}
	}
	return found
}

func listComponentGrantDeps(t *testing.T, testDeps bool) []string {
	t.Helper()
	args := []string{"list", "-deps"}
	if testDeps {
		args = append(args, "-test")
	}
	args = append(args, "-f", "{{.ImportPath}}", "github.com/eshu-hq/eshu-sdk/collector/componentgrant")
	cmd := exec.Command("go", args...)
	cmd.Env = append(cmd.Environ(), "GOWORK=off")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list -deps (testDeps=%t): %v", testDeps, err)
	}
	return strings.Fields(string(out))
}

func TestComponentGrantDependencyGuard(t *testing.T) {
	t.Parallel()

	for _, testDeps := range []bool{false, true} {
		deps := listComponentGrantDeps(t, testDeps)
		foundSelf := false
		for _, path := range deps {
			if path == "github.com/eshu-hq/eshu-sdk/collector/componentgrant" {
				foundSelf = true
			}
		}
		if !foundSelf {
			t.Fatalf("testDeps=%t: closure lacks the package itself; guard would pass vacuously", testDeps)
		}
		if bad := forbiddenDeps(deps); len(bad) > 0 {
			t.Fatalf("testDeps=%t: forbidden dependencies in closure: %s", testDeps, strings.Join(bad, ", "))
		}
	}
}

// TestForbiddenDepsDetection proves the guard logic fires on planted
// forbidden paths, so a green closure check is not a tautology.
func TestForbiddenDepsDetection(t *testing.T) {
	t.Parallel()

	planted := []string{
		"fmt",
		"github.com/eshu-hq/eshu-sdk/collector/componentgrant",
		"github.com/eshu-hq/eshu-sdk/factschema",
		"github.com/eshu-hq/eshu-sdk/factschema/docfacts",
		"github.com/eshu-hq/eshu-sdk/otel",
		"golang.org/x/mod/semver",
		"github.com/eshu-hq/eshu/go/internal/component",
	}
	found := forbiddenDeps(planted)
	if len(found) != 5 {
		t.Fatalf("forbiddenDeps(planted) = %v, want the five forbidden paths", found)
	}
	if clean := forbiddenDeps([]string{"fmt", "github.com/eshu-hq/eshu-sdk/collector"}); len(clean) != 0 {
		t.Fatalf("forbiddenDeps(clean) = %v, want none", clean)
	}
}
