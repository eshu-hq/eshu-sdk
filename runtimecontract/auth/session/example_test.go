// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package session_test

import (
	"fmt"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/auth"
	"github.com/eshu-hq/eshu-sdk/runtimecontract/auth/session"
)

func Example() {
	mode, err := session.ValidateCookieSecureMode("always")
	resp := session.BrowserSessionAuthResponseFor(auth.AuthContext{Mode: auth.AuthModeScoped, TenantID: "tenant-1"})
	fmt.Println(mode, err == nil, resp.Mode, session.BrowserSessionSecretHash("") == "")
	// Output: always true browser_session true
}
