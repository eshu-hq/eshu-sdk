// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance_test

import (
	"testing"

	collector "github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/collector/conformance"
)

// TestRunAdmitsExplicitCollectorSDKAlpha4 proves a manifest that declares the
// streaming collector-sdk/v1alpha4 runtime passes the out-of-tree conformance
// mirror. A v1alpha4 fixture is the fully materialized stream: the same facts
// and statuses the stream frames carry, validated by the same Validator rules
// the stream reader applies. The padded variant must normalize rather than
// bypass the allowlist.
func TestRunAdmitsExplicitCollectorSDKAlpha4(t *testing.T) {
	t.Parallel()

	for _, protocol := range []string{collector.ProtocolVersionV1Alpha4, " " + collector.ProtocolVersionV1Alpha4 + " "} {
		manifest := validManifest()
		manifest.Spec.Runtime.SDKProtocol = protocol
		result := validResult()
		result.ProtocolVersion = collector.ProtocolVersionV1Alpha4
		report := conformance.Run(conformance.Request{
			Manifest: manifest,
			Fixtures: []collector.Result{result},
			Mode:     conformance.ModeFixture,
		})
		if !report.OK() {
			t.Fatalf("protocol %q: findings = %#v, want passed", protocol, report.Findings)
		}
	}
}

// TestRunRejectsPagedFixtureOnAlpha4 proves continuation pages stay a
// v1alpha3-only concept: a paged fixture on v1alpha4 fails conformance.
func TestRunRejectsPagedFixtureOnAlpha4(t *testing.T) {
	t.Parallel()

	manifest := validManifest()
	manifest.Spec.Runtime.SDKProtocol = collector.ProtocolVersionV1Alpha4
	paged := validResult()
	paged.ProtocolVersion = collector.ProtocolVersionV1Alpha4
	paged.Page = &collector.ResultPage{Cursor: "page-cursor-1", More: true}
	report := conformance.Run(conformance.Request{
		Manifest: manifest,
		Fixtures: []collector.Result{paged},
		Mode:     conformance.ModeFixture,
	})
	if report.OK() {
		t.Fatal("v1alpha4 paged fixture passed conformance, want rejection")
	}
	assertFinding(t, report, conformance.FindingFixtureContractFailed)
}

// TestRunRejectsProtocolMismatchOnAlpha4 proves a v1alpha1 fixture does not
// pass under a v1alpha4 manifest.
func TestRunRejectsProtocolMismatchOnAlpha4(t *testing.T) {
	t.Parallel()

	manifest := validManifest()
	manifest.Spec.Runtime.SDKProtocol = collector.ProtocolVersionV1Alpha4
	report := conformance.Run(conformance.Request{
		Manifest: manifest,
		Fixtures: []collector.Result{validResult()},
		Mode:     conformance.ModeFixture,
	})
	if report.OK() {
		t.Fatal("v1alpha1 fixture passed a v1alpha4 manifest, want rejection")
	}
}
