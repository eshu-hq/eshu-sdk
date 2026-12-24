// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	cloudflarev1 "github.com/eshu-hq/eshu-sdk/factschema/cloudflare/v1"
)

func Example() {
	rec := cloudflarev1.DNSRecord{
		AccountID:            "acct-1",
		ZoneID:               "zone-1",
		RecordID:             "rec-1",
		RecordName:           "api.example.invalid",
		NormalizedRecordName: "api.example.invalid",
		RecordType:           "CNAME",
		Proxied:              true,
	}

	raw, err := json.Marshal(rec)
	if err != nil {
		panic(err)
	}
	var decoded cloudflarev1.DNSRecord
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("name=%s type=%s proxied=%t\n", decoded.NormalizedRecordName, decoded.RecordType, decoded.Proxied)
	// Output:
	// name=api.example.invalid type=CNAME proxied=true
}
