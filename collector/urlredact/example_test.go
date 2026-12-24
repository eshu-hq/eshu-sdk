// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package urlredact_test

import (
	"fmt"

	"github.com/eshu-hq/eshu-sdk/collector/urlredact"
)

func ExampleQuery() {
	fmt.Println(urlredact.Query("page=2&api_key=SECRET;token=abc", "[redacted]"))
	// Output: page=2&api_key=[redacted];token=[redacted]
}

func ExampleCarriesUserinfo() {
	fmt.Println(urlredact.CarriesUserinfo("svc:PASSWORD@h.internal:5432/tool"))
	fmt.Println(urlredact.CarriesUserinfo("mcp:tool/name"))
	// Output:
	// true
	// false
}

func ExampleDecode() {
	decoded, ok := urlredact.Decode("a%3Db")
	fmt.Println(decoded, ok)
	// Output: a=b true
}
