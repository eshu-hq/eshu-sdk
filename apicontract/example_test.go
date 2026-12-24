// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package apicontract_test

import (
	"fmt"
	"net/http"

	"github.com/eshu-hq/eshu-sdk/apicontract"
)

func Example() {
	req, err := http.NewRequest(http.MethodGet, "https://eshu.example.invalid/api/v1/repositories", nil)
	if err != nil {
		panic(err)
	}
	req.Header.Set("Accept", apicontract.EnvelopeMIMEType)
	fmt.Println(req.Header.Get("Accept"))
	// Output:
	// application/eshu.envelope+json
}
