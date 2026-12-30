// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stdio_test

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/collector/stdio"
)

type request struct {
	ProtocolVersion string         `json:"protocol_version"`
	Config          map[string]any `json:"config,omitempty"`
}

func ExampleDecodeRequest() {
	var req request
	err := stdio.DecodeRequest(strings.NewReader(`{"protocol_version":"collector-sdk/v1alpha1","config":{"source":{"input":"/state.json"}}}`), &req)
	fmt.Println(err)

	input, present, err := stdio.OptionalString(req.Config, "source", "input")
	fmt.Println(input, present, err)

	err = stdio.RequireProtocol(req.ProtocolVersion, collector.ProtocolVersionV1Alpha1)
	fmt.Println(err)

	err = stdio.DecodeRequest(strings.NewReader(`{} {}`), &req)
	fmt.Println(err)
	// Output:
	// <nil>
	// /state.json true <nil>
	// <nil>
	// decode SDK request: trailing JSON value
}

func ExampleOptionalLimits() {
	records := 5000
	var config map[string]any
	_ = json.Unmarshal([]byte(`{"limits":{"maxRecordsPerClaim":250}}`), &config)

	err := stdio.OptionalLimits(config, stdio.LimitField{Key: "maxRecordsPerClaim", Target: &records})
	fmt.Println(records, err)
	// Output: 250 <nil>
}

func ExampleDecodeReason() {
	var req request
	err := stdio.DecodeRequest(strings.NewReader(`{"protocol_version":"p","surprise":true}`), &req)
	fmt.Println(stdio.DecodeReason(err))

	err = stdio.DecodeRequest(strings.NewReader(`{"protocol_version":"p"} {}`), &req)
	fmt.Println(stdio.DecodeReason(err))

	fmt.Printf("%q\n", stdio.DecodeReason(nil))
	// Output:
	// unknown field
	// trailing JSON value
	// ""
}

func ExampleTerminalCause() {
	result := collector.Result{Statuses: []collector.Status{{FailureClass: "terminal_auth\nprovider said no"}}}
	fmt.Println(stdio.TerminalCause(result))
	fmt.Println(stdio.TerminalCause(collector.Result{}))
	// Output:
	// terminal_auth
	// claim-terminal
}
