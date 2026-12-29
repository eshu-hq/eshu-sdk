// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package otel

import (
	"os/exec"
	"strings"
	"testing"
)

// TestImportBoundaryExcludesCoreAndStorage proves the otel package does not
// directly import Eshu core internals, storage drivers, or parser libraries.
func TestImportBoundaryExcludesCoreAndStorage(t *testing.T) {
	cmd := exec.Command("go", "list", "-f", `{{range .Imports}}{{println .}}{{end}}`, ".")
	cmd.Env = append(cmd.Environ(), "GOWORK=off")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	for _, imp := range strings.Fields(string(out)) {
		for _, bad := range []string{
			"github.com/eshu-hq/eshu/",
			"github.com/jackc/pgx",
			"github.com/neo4j/",
			"github.com/hashicorp/hcl",
		} {
			if strings.HasPrefix(imp, bad) {
				t.Fatalf("forbidden direct import %q", imp)
			}
		}
	}
}
