// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package factschema_test

import (
	"fmt"
	"time"

	"github.com/eshu-hq/eshu-sdk/factschema"
)

func Example() {
	env := factschema.Envelope{
		FactKind:         factschema.FactKindSubmodulePin,
		SchemaVersion:    "1.0.0",
		StableFactKey:    "repo-1:vendor/lib",
		ScopeID:          "repo-1",
		GenerationID:     "gen-1",
		CollectorKind:    "git",
		SourceConfidence: "observed",
		ObservedAt:       time.Date(2026, time.June, 9, 15, 0, 0, 0, time.UTC),
		SourceRef:        "git://repo-1/.gitmodules",
		Payload: map[string]any{
			"parent_repo_id": "repo-1",
			"submodule_path": "vendor/lib",
		},
	}

	pin, err := factschema.DecodeSubmodulePin(env)
	if err != nil {
		panic(err)
	}
	schemaBytes, ok := factschema.SchemaBytes(factschema.FactKindSubmodulePin)
	fmt.Printf("parent=%s path=%s has_schema=%t\n", pin.ParentRepoID, pin.SubmodulePath, ok && len(schemaBytes) > 0)
	// Output:
	// parent=repo-1 path=vendor/lib has_schema=true
}
