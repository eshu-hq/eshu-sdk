// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"errors"
	"testing"
	"time"
)

func TestNewContract(t *testing.T) {
	t.Parallel()

	c := NewContract("", "1.0.0", "", "demo.alpha", "demo.beta")
	if c.ProtocolVersion != ProtocolVersionV1Alpha1 {
		t.Fatalf("ProtocolVersion = %q, want %q", c.ProtocolVersion, ProtocolVersionV1Alpha1)
	}
	if len(c.Facts) != 2 {
		t.Fatalf("len(Facts) = %d, want 2", len(c.Facts))
	}
	if c.Facts[0].Kind != "demo.alpha" || c.Facts[1].Kind != "demo.beta" {
		t.Fatalf("unexpected kinds: %+v", c.Facts)
	}
	if len(c.Facts[0].SchemaVersions) != 1 || c.Facts[0].SchemaVersions[0] != "1.0.0" {
		t.Fatalf("unexpected schema versions: %+v", c.Facts[0].SchemaVersions)
	}
	if len(c.Facts[0].SourceConfidence) != 1 || c.Facts[0].SourceConfidence[0] != SourceConfidenceReported {
		t.Fatalf("unexpected source confidence: %+v", c.Facts[0].SourceConfidence)
	}

	custom := NewContract(ProtocolVersionV1Alpha3, " 2.0.0 ", SourceConfidenceObserved, " demo.gamma ", "   ", "")
	if custom.ProtocolVersion != ProtocolVersionV1Alpha3 {
		t.Fatalf("ProtocolVersion = %q, want %q", custom.ProtocolVersion, ProtocolVersionV1Alpha3)
	}
	if len(custom.Facts) != 1 || custom.Facts[0].Kind != "demo.gamma" {
		t.Fatalf("Facts = %+v, want single trimmed kind demo.gamma", custom.Facts)
	}
	if len(custom.Facts[0].SchemaVersions) != 1 || custom.Facts[0].SchemaVersions[0] != "2.0.0" {
		t.Fatalf("SchemaVersions = %+v, want [2.0.0]", custom.Facts[0].SchemaVersions)
	}
	if custom.Facts[0].SourceConfidence[0] != SourceConfidenceObserved {
		t.Fatalf("SourceConfidence = %q, want %q", custom.Facts[0].SourceConfidence[0], SourceConfidenceObserved)
	}

	blankSchema := NewContract("", "   ", "", "demo.delta")
	if len(blankSchema.Facts) != 1 {
		t.Fatalf("len(blankSchema.Facts) = %d, want 1", len(blankSchema.Facts))
	}
	if len(blankSchema.Facts[0].SchemaVersions) != 0 {
		t.Fatalf("blank schemaVersion produced SchemaVersions = %+v, want empty", blankSchema.Facts[0].SchemaVersions)
	}
}

func TestMergeContractPayload(t *testing.T) {
	t.Parallel()

	if err := MergeContractPayload(nil, func() (map[string]any, error) { return nil, nil }); err == nil {
		t.Fatal("nil payload returned nil error")
	}
	if err := MergeContractPayload(map[string]any{}, nil); err == nil {
		t.Fatal("nil encoder returned nil error")
	}

	boom := errors.New("encode failed")
	if err := MergeContractPayload(map[string]any{}, func() (map[string]any, error) { return nil, boom }); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want %v", err, boom)
	}

	payload := map[string]any{"existing": "keep"}
	err := MergeContractPayload(payload, func() (map[string]any, error) {
		return map[string]any{"existing": "overwrite", "added": 42}, nil
	})
	if err != nil {
		t.Fatalf("MergeContractPayload error: %v", err)
	}
	if payload["existing"] != "keep" {
		t.Fatalf("existing key overwritten: %v", payload["existing"])
	}
	if payload["added"] != 42 {
		t.Fatalf("added key = %v, want 42", payload["added"])
	}
}

func TestValidateRequestClaim(t *testing.T) {
	t.Parallel()

	valid := Claim{
		ComponentID:   "dev.eshu.collector.demo",
		InstanceID:    "inst-1",
		CollectorKind: "demo",
		SourceSystem:  "demo",
		Scope:         Scope{ID: "scope-1", Kind: "account"},
		SourceRunID:   "run-1",
		GenerationID:  "gen-1",
		WorkItemID:    "work-1",
		FencingToken:  "fence-1",
		Attempt:       1,
		Deadline:      time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC),
		ConfigHandle:  "cfg-1",
	}
	if err := ValidateRequestClaim(valid, "demo"); err != nil {
		t.Fatalf("valid claim failed: %v", err)
	}
	if err := ValidateRequestClaim(valid, ""); err != nil {
		t.Fatalf("valid claim with empty expected kind failed: %v", err)
	}

	wrongKindErr := ValidateRequestClaim(valid, "other")
	if !errors.Is(wrongKindErr, ErrInvalidClaim) {
		t.Fatalf("wrong kind err = %v, want ErrInvalidClaim", wrongKindErr)
	}

	missingCases := []struct {
		name   string
		mutate func(*Claim)
		field  string
	}{
		{"component_id", func(c *Claim) { c.ComponentID = " " }, "claim.component_id"},
		{"instance_id", func(c *Claim) { c.InstanceID = "" }, "claim.instance_id"},
		{"collector_kind", func(c *Claim) { c.CollectorKind = "" }, "claim.collector_kind"},
		{"source_system", func(c *Claim) { c.SourceSystem = "" }, "claim.source_system"},
		{"scope.id", func(c *Claim) { c.Scope.ID = "" }, "claim.scope.id"},
		{"scope.kind", func(c *Claim) { c.Scope.Kind = "" }, "claim.scope.kind"},
		{"source_run_id", func(c *Claim) { c.SourceRunID = "" }, "claim.source_run_id"},
		{"generation_id", func(c *Claim) { c.GenerationID = "" }, "claim.generation_id"},
		{"work_item_id", func(c *Claim) { c.WorkItemID = "" }, "claim.work_item_id"},
		{"fencing_token", func(c *Claim) { c.FencingToken = "" }, "claim.fencing_token"},
		{"config_handle", func(c *Claim) { c.ConfigHandle = "" }, "claim.config_handle"},
		{"attempt", func(c *Claim) { c.Attempt = 0 }, "claim.attempt"},
		{"deadline", func(c *Claim) { c.Deadline = time.Time{} }, "claim.deadline"},
	}
	for _, tc := range missingCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := valid
			tc.mutate(&c)
			err := ValidateRequestClaim(c, "demo")
			if !errors.Is(err, ErrInvalidClaim) {
				t.Fatalf("err = %v, want ErrInvalidClaim", err)
			}
			var verr *ValidationError
			if !errors.As(err, &verr) || verr.Field != tc.field {
				t.Fatalf("ValidationError = %+v, want field %q", verr, tc.field)
			}
		})
	}
}
