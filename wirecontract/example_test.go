// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package wirecontract_test

import (
	"encoding/json"
	"fmt"

	"github.com/eshu-hq/eshu-sdk/wirecontract"
)

func Example() {
	raw := []byte(`{
		"data": {"count": 2},
		"truth": {
			"level": "exact",
			"profile": "production",
			"basis": "authoritative_graph",
			"backend": "neo4j",
			"freshness": {"state": "fresh"}
		},
		"error": null
	}`)

	var env wirecontract.ResponseEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		panic(err)
	}
	profile, err := wirecontract.ParseQueryProfile(string(env.Truth.Profile))
	if err != nil {
		panic(err)
	}

	reg, err := wirecontract.NewRegistry(wirecontract.ClientEntries())
	if err != nil {
		panic(err)
	}
	findings := reg.Validate(map[string]string{
		"ESHU_QUERY_PROFILE": string(profile),
	}, false)

	fmt.Printf("level=%s profile=%s freshness=%s findings=%d\n",
		env.Truth.Level, profile, env.Truth.Freshness.State, len(findings))
	// Output:
	// level=exact profile=production freshness=fresh findings=0
}
