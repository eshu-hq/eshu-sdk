// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package scopecursor_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"

	"github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/collector/scopecursor"
)

func Example() {
	cfg := map[string]any{
		"region": "us-east-1",
		scopecursor.HostConfigKey: map[string]any{
			"cursor_value": "sha256:abc",
			"metadata": map[string]any{
				scopecursor.MetaConfigFingerprint: "cfg-1",
				scopecursor.MetaDigestVersion:     "v1",
			},
		},
	}

	state, found, stripped, reason := scopecursor.ExtractFromConfig(cfg)
	payload, err := scopecursor.MarshalResult(collector.Result{
		ProtocolVersion: collector.ProtocolVersionV1Alpha1,
		State:           collector.ResultComplete,
	}, &scopecursor.Update{CursorValue: "sha256:def"})
	if err != nil {
		panic(err)
	}

	fmt.Printf("found=%t reason=%q stripped_keys=%d guard=%t bytes=%t\n",
		found, reason, len(stripped), scopecursor.GuardMatch(state, "cfg-1", "v1"), len(payload) > 0)
	// Output:
	// found=true reason="" stripped_keys=1 guard=true bytes=true
}

func ExampleLogDecisionContext() {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, attr slog.Attr) slog.Attr {
			if attr.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return attr
		},
	})
	scopecursor.LogDecisionContext(context.Background(), slog.New(handler),
		scopecursor.DecisionIgnoredInvalid, scopecursor.InvalidReasonNotObject)
	fmt.Print(buf.String())
	// Output: {"level":"INFO","msg":"scope_cursor","event":"scope_cursor","cursor_decision":"ignored_invalid","reason":"not_object"}
}
