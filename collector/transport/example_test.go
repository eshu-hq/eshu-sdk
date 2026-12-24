// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package transport_test

import (
	"fmt"
	"net/http"

	"github.com/eshu-hq/eshu-sdk/collector/transport"
)

func Example() {
	baseURL, err := transport.ParseBaseURL("example", "https://api.example.invalid/v1")
	if err != nil {
		panic(err)
	}
	failure := transport.ClassifyProviderFailure(
		"example",
		transport.HTTPError{Provider: "example", StatusCode: http.StatusTooManyRequests, Operation: "list_items"},
		transport.StatusPolicy{},
		transport.FailureRetryable,
	)
	fmt.Printf("host=%s class=%s op=%s retryable=%t\n",
		baseURL.Host, failure.FailureClass(), failure.FailureOperation(), transport.ShouldRetryStatus(http.StatusTooManyRequests))
	// Output:
	// host=api.example.invalid class=rate_limited op=list_items retryable=true
}
