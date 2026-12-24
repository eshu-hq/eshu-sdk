// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package fixturepack_test

import (
	"fmt"

	"github.com/eshu-hq/eshu-sdk/factschema"
	"github.com/eshu-hq/eshu-sdk/factschema/fixturepack"
)

func Example() {
	schema, hasSchema := fixturepack.SchemaFor(factschema.FactKindSubmodulePin)
	payload, hasValid := fixturepack.ValidPayload(factschema.FactKindSubmodulePin)
	fmt.Printf("has_schema=%t has_valid=%t has_parent=%t\n",
		hasSchema && len(schema) > 0,
		hasValid,
		payload["parent_repo_id"] != nil,
	)
	// Output:
	// has_schema=true has_valid=true has_parent=true
}
