// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package docfacts_test

import (
	"os/exec"
	"strings"
	"testing"
)

// Dependency guard for factschema/docfacts (eshu-sdk#190): the package
// closure must never pull in the collector SDK module or Eshu core
// internals. That independence is why SDKFactFromEnvelope stays a local
// adapter in each collector instead of living here.

var forbiddenDepPrefixes = []string{
	"github.com/eshu-hq/eshu-sdk/collector",
	"github.com/eshu-hq/eshu-sdk/collectorpack",
	"github.com/eshu-hq/eshu-sdk/otel",
	"github.com/eshu-hq/eshu/",
}

func forbiddenDeps(deps []string) []string {
	var found []string
	for _, path := range deps {
		for _, prefix := range forbiddenDepPrefixes {
			if strings.HasPrefix(path, prefix) {
				found = append(found, path)
				break
			}
		}
	}
	return found
}

func listDocfactsDeps(t *testing.T, testDeps bool) []string {
	t.Helper()
	args := []string{"list", "-deps"}
	if testDeps {
		args = append(args, "-test")
	}
	args = append(args, "-f", "{{.ImportPath}}", "github.com/eshu-hq/eshu-sdk/factschema/docfacts")
	cmd := exec.Command("go", args...)
	cmd.Env = append(cmd.Environ(), "GOWORK=off")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list -deps (testDeps=%t): %v", testDeps, err)
	}
	return strings.Fields(string(out))
}

func TestDocfactsDependencyGuard(t *testing.T) {
	t.Parallel()

	for _, testDeps := range []bool{false, true} {
		deps := listDocfactsDeps(t, testDeps)
		foundSelf, foundIdentity := false, false
		for _, path := range deps {
			switch path {
			case "github.com/eshu-hq/eshu-sdk/factschema/docfacts":
				foundSelf = true
			case "github.com/eshu-hq/eshu-sdk/factschema/identity":
				foundIdentity = true
			}
		}
		if !foundSelf || !foundIdentity {
			t.Fatalf("testDeps=%t: closure lacks expected packages (self=%t identity=%t); guard would pass vacuously",
				testDeps, foundSelf, foundIdentity)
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
		"github.com/eshu-hq/eshu-sdk/factschema/docfacts",
		"github.com/eshu-hq/eshu-sdk/collector",
		"github.com/eshu-hq/eshu-sdk/collector/scopecursor",
		"github.com/eshu-hq/eshu-sdk/collectorpack",
		"github.com/eshu-hq/eshu/go/internal/facts",
	}
	found := forbiddenDeps(planted)
	if len(found) != 4 {
		t.Fatalf("forbiddenDeps(planted) = %v, want the four forbidden paths", found)
	}
	clean := []string{
		"fmt",
		"github.com/eshu-hq/eshu-sdk/factschema",
		"github.com/eshu-hq/eshu-sdk/factschema/identity",
	}
	if bad := forbiddenDeps(clean); len(bad) != 0 {
		t.Fatalf("forbiddenDeps(clean) = %v, want none", bad)
	}
}
