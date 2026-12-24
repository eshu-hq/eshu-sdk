// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	observabilityv1 "github.com/eshu-hq/eshu-sdk/factschema/observability/v1"
)

func Example() {
	provider := "grafana"
	src := observabilityv1.SourceInstance{
		SourceInstanceID: "grafana:prod-main",
		Provider:         &provider,
	}

	raw, err := json.Marshal(src)
	if err != nil {
		panic(err)
	}
	var decoded observabilityv1.SourceInstance
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("id=%s provider=%s\n", decoded.SourceInstanceID, *decoded.Provider)
	// Output:
	// id=grafana:prod-main provider=grafana
}
