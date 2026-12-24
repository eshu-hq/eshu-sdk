// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package contracttest_test

import (
	"fmt"

	"github.com/eshu-hq/eshu-sdk/factschema"
	"github.com/eshu-hq/eshu-sdk/factschema/contracttest"
)

func Example() {
	envelopes := []factschema.Envelope{
		{FactKind: factschema.FactKindSubmodulePin, CollectorKind: "git"},
		{FactKind: factschema.FactKindSubmodulePin, CollectorKind: "git"},
	}
	counts := contracttest.EnvelopeCounts(envelopes)
	fmt.Printf("kind=%s count=%d\n", factschema.FactKindSubmodulePin, counts[factschema.FactKindSubmodulePin])
	// Output:
	// kind=submodule.pin count=2
}
