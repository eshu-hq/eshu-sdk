// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package redact_test

import (
	"fmt"
	"strings"

	"github.com/eshu-hq/eshu-sdk/collector/redact"
)

func Example() {
	key, err := redact.NewKey([]byte("deployment-redaction-key"))
	if err != nil {
		panic(err)
	}
	redacted := redact.Scalar(42, "sensitive_output", "db.port", key)
	fp := redact.FingerprintJoined("loki", "tenant-a")
	fmt.Printf("has_marker_prefix=%t has_fp_prefix=%t\n",
		strings.HasPrefix(redacted.Marker, redact.Prefix),
		strings.HasPrefix(fp, "sha256:"))
	// Output:
	// has_marker_prefix=true has_fp_prefix=true
}
