// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package marker_test

import (
	"fmt"
	"strings"

	"github.com/eshu-hq/eshu-sdk/collector/marker"
)

func Example() {
	key, err := marker.NewKey([]byte("example-32-byte-hmac-key-0123456"))
	if err != nil {
		panic(err)
	}
	first := marker.String("sensitive-value", "sensitive_output", "db.password", key)
	second := marker.String("sensitive-value", "sensitive_output", "db.password", key)

	fmt.Printf("deterministic=%t prefixed=%t reason=%s source=%s\n",
		first.Marker == second.Marker,
		strings.HasPrefix(first.Marker, marker.Prefix),
		first.Reason,
		first.Source,
	)
	// Output:
	// deterministic=true prefixed=true reason=sensitive_output source=db.password
}
