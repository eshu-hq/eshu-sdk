// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/collector/conformance"
)

const producerTestKind = "dev.example.scorecard.snapshot"

const producerTestSchema = `{
  "type": "object",
  "required": ["score", "target_url"],
  "properties": {
    "score": {"type": "number"},
    "target_url": {"type": "string"},
    "note": {"type": "string"}
  },
  "additionalProperties": true
}`

func producerFixtureManifest() conformance.Manifest {
	return conformance.Manifest{
		APIVersion: "eshu.dev/v1alpha1",
		Kind:       "ComponentPackage",
		Metadata: conformance.Metadata{
			ID:        "dev.example.collector.scorecard",
			Name:      "Scorecard Collector",
			Publisher: "example",
			Version:   "0.1.0",
		},
		Spec: conformance.Spec{
			CompatibleCore: ">=0.0.5 <0.2.0",
			ComponentType:  conformance.ComponentTypeCollector,
			CollectorKinds: []string{"scorecard"},
			Runtime: conformance.RuntimeContract{
				SDKProtocol: collector.ProtocolVersionV1Alpha1,
				Adapter:     "oci",
			},
			Artifacts: []conformance.Artifact{{
				Platform: "linux/amd64",
				Image:    "ghcr.io/example/scorecard@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			}},
			EmittedFacts: []conformance.FactFamily{{
				Kind:             producerTestKind,
				SchemaVersions:   []string{"1.0.0"},
				SourceConfidence: []string{string(collector.SourceConfidenceReported)},
			}},
			ConsumerContracts: conformance.ConsumerContracts{
				Reducer: conformance.ReducerContract{
					Phases: []string{conformance.SourceEvidenceOnlyReducerPhase},
				},
			},
			Telemetry: conformance.Telemetry{MetricsPrefix: "eshu_dp_example_scorecard_"},
		},
	}
}

func producerFixtureResult(observedAt time.Time, genID, targetURL string) collector.Result {
	scopeID := "component:scorecard-primary"
	claim := collector.Claim{
		ComponentID:   "dev.example.collector.scorecard",
		InstanceID:    "scorecard-primary",
		CollectorKind: "scorecard",
		SourceSystem:  "dev.example.collector.scorecard",
		Scope:         collector.Scope{ID: scopeID, Kind: "component"},
		SourceRunID:   "run-1",
		GenerationID:  genID,
		WorkItemID:    "work-1",
		FencingToken:  "fence-1",
		Attempt:       1,
		Deadline:      time.Date(2026, time.June, 9, 16, 0, 0, 0, time.UTC),
		ConfigHandle:  "config:scorecard",
	}
	return collector.Result{
		ProtocolVersion: collector.ProtocolVersionV1Alpha1,
		State:           collector.ResultComplete,
		Claim:           claim,
		Generation:      collector.Generation{ID: genID, ObservedAt: observedAt},
		Facts: []collector.Fact{{
			Kind:             producerTestKind,
			SchemaVersion:    "1.0.0",
			StableKey:        "scorecard:snapshot:1",
			SourceConfidence: collector.SourceConfidenceReported,
			ObservedAt:       observedAt,
			SourceRef: collector.SourceRef{
				SourceSystem: claim.SourceSystem,
				ScopeID:      scopeID,
				GenerationID: genID,
				FactKey:      "scorecard:snapshot:1",
				URI:          targetURL,
				RecordID:     "snapshot-1",
			},
			Payload: map[string]any{
				"score":         json.Number("9.80"),
				"target_url":    targetURL,
				"note":          "a < b & c > d",
				"observed_at":   "2026-05-01T12:34:56Z",
				"generation_id": "payload-gen-stays-verbatim",
				"generation":    map[string]any{"id": "payload-nested-gen-stays-verbatim"},
			},
		}},
		Statuses: []collector.Status{
			{Class: collector.StatusComplete, FactCount: 1},
			{Class: collector.StatusProgress, FactCount: 0},
		},
	}
}

func TestRecordProducerFixtureCanonicalizationAndIdempotency(t *testing.T) {
	t.Parallel()

	observed := time.Date(2026, time.June, 9, 15, 0, 0, 0, time.UTC)
	res := producerFixtureResult(observed, "ephemeral-gen-999", "https://api.example.test/v1/snapshot")
	// Add a second fact with an earlier stable key to prove deterministic sorting.
	earlierFact := res.Facts[0]
	earlierFact.StableKey = "scorecard:snapshot:0"
	earlierFact.SourceRef.FactKey = earlierFact.StableKey
	earlierFact.SourceRef.RecordID = "snapshot-0"
	earlierFact.Payload = map[string]any{
		"score":      json.Number("9007199254740993"),
		"target_url": "https://api.example.test/v1/snapshot-0",
	}
	res.Facts = append(res.Facts, earlierFact)

	manifest := producerFixtureManifest()
	contract := manifest.Contract()
	opts := conformance.ProducerFixtureOptions{
		PayloadSchemas:          map[string]json.RawMessage{producerTestKind: json.RawMessage(producerTestSchema)},
		Contract:                &contract,
		Manifest:                &manifest,
		EnforcePlaceholderHosts: true,
	}

	artifact, err := conformance.RecordProducerFixture(res, opts)
	if err != nil {
		t.Fatalf("RecordProducerFixture() error = %v", err)
	}

	if artifact.FactCount != 2 {
		t.Fatalf("FactCount = %d, want 2", artifact.FactCount)
	}
	if len(artifact.FactKinds) != 1 || artifact.FactKinds[0] != producerTestKind {
		t.Fatalf("FactKinds = %v, want [%s]", artifact.FactKinds, producerTestKind)
	}
	if !bytes.HasSuffix(artifact.CanonicalJSON, []byte("\n")) || bytes.HasSuffix(artifact.CanonicalJSON, []byte("\n\n")) {
		t.Fatalf("CanonicalJSON must end with exactly one trailing newline")
	}
	text := string(artifact.CanonicalJSON)
	if !strings.Contains(text, `"a < b & c > d"`) {
		t.Fatalf("CanonicalJSON escaped HTML characters; want raw literal:\n%s", text)
	}
	if !strings.Contains(text, `"score": 9.80`) || !strings.Contains(text, `"score": 9007199254740993`) {
		t.Fatalf("CanonicalJSON did not preserve numeric literals:\n%s", text)
	}
	if !strings.Contains(text, `"observed_at": "2026-05-01T12:34:56Z"`) ||
		!strings.Contains(text, `"generation_id": "payload-gen-stays-verbatim"`) ||
		!strings.Contains(text, `"id": "payload-nested-gen-stays-verbatim"`) {
		t.Fatalf("CanonicalJSON modified payload fields that must stay verbatim:\n%s", text)
	}

	scopeSum := sha256.Sum256([]byte("component:scorecard-primary"))
	wantGenID := "canonical-generation-" + hex.EncodeToString(scopeSum[:])[:16]
	if strings.Contains(text, "ephemeral-gen-999") {
		t.Fatalf("CanonicalJSON leaked raw generation id:\n%s", text)
	}
	if strings.Count(text, wantGenID) != 4 {
		// claim.generation_id, generation.id, and 2x facts[i].source_ref.generation_id
		t.Fatalf("expected 4 occurrences of derived generation id %q, got %d:\n%s", wantGenID, strings.Count(text, wantGenID), text)
	}
	if strings.Count(text, conformance.CanonicalObservedAt) != 3 {
		// generation.observed_at and 2x facts[i].observed_at
		t.Fatalf("expected 3 occurrences of CanonicalObservedAt, got %d:\n%s", strings.Count(text, conformance.CanonicalObservedAt), text)
	}

	// Verify facts and statuses were sorted deterministically.
	idx0 := strings.Index(text, `"scorecard:snapshot:0"`)
	idx1 := strings.Index(text, `"scorecard:snapshot:1"`)
	if idx0 < 0 || idx1 < 0 || idx0 >= idx1 {
		t.Fatalf("facts were not sorted by (kind, stable_key): idx0=%d idx1=%d", idx0, idx1)
	}
	idxComplete := strings.Index(text, `"class": "complete"`)
	idxProgress := strings.Index(text, `"class": "progress"`)
	if idxComplete < 0 || idxProgress < 0 || idxComplete >= idxProgress {
		t.Fatalf("statuses were not sorted by class: complete=%d progress=%d", idxComplete, idxProgress)
	}

	// Verify SHA256 matches CanonicalJSON and Pin() copies metadata.
	sum := sha256.Sum256(artifact.CanonicalJSON)
	if want := hex.EncodeToString(sum[:]); artifact.SHA256 != want {
		t.Fatalf("SHA256 = %q, want %q", artifact.SHA256, want)
	}
	pin := artifact.Pin(" testdata/fixture.json ")
	if pin.SchemaVersion != conformance.ProducerFixturePinSchemaVersion ||
		pin.FixturePath != "testdata/fixture.json" ||
		pin.SHA256 != artifact.SHA256 ||
		pin.FactCount != 2 ||
		len(pin.FactKinds) != 1 || pin.FactKinds[0] != producerTestKind {
		t.Fatalf("unexpected Pin: %+v", pin)
	}
	pin.FactKinds[0] = "mutated"
	if artifact.FactKinds[0] != producerTestKind {
		t.Fatal("Pin() aliased artifact.FactKinds")
	}

	// Re-canonicalizing the already-canonical result must be byte-identical.
	var roundTripped collector.Result
	dec := json.NewDecoder(bytes.NewReader(artifact.CanonicalJSON))
	dec.UseNumber()
	if err := dec.Decode(&roundTripped); err != nil {
		t.Fatalf("decode canonical JSON into Result: %v", err)
	}
	second, err := conformance.RecordProducerFixture(roundTripped, opts)
	if err != nil {
		t.Fatalf("re-recording canonicalized Result failed: %v", err)
	}
	if !bytes.Equal(artifact.CanonicalJSON, second.CanonicalJSON) {
		t.Fatalf("re-canonicalization was not idempotent:\nfirst:\n%s\nsecond:\n%s", artifact.CanonicalJSON, second.CanonicalJSON)
	}
}

func TestRecordProducerFixtureSchemaAndContractGates(t *testing.T) {
	t.Parallel()

	observed := time.Date(2026, time.June, 9, 15, 0, 0, 0, time.UTC)
	base := producerFixtureResult(observed, "gen-1", "https://api.example.test/v1")

	t.Run("missing required payload field fails closed", func(t *testing.T) {
		t.Parallel()
		bad := producerFixtureResult(observed, "gen-1", "https://api.example.test/v1")
		delete(bad.Facts[0].Payload, "score")
		_, err := conformance.RecordProducerFixture(bad, conformance.ProducerFixtureOptions{
			PayloadSchemas: map[string]json.RawMessage{producerTestKind: json.RawMessage(producerTestSchema)},
		})
		if err == nil || !strings.Contains(err.Error(), "score") {
			t.Fatalf("error = %v, want missing required field score", err)
		}
	})

	t.Run("emitted kind missing from PayloadSchemas fails closed unless allowlisted", func(t *testing.T) {
		t.Parallel()
		_, err := conformance.RecordProducerFixture(base, conformance.ProducerFixtureOptions{
			PayloadSchemas: map[string]json.RawMessage{},
		})
		if err == nil || !strings.Contains(err.Error(), "AllowUnschematizedKinds") {
			t.Fatalf("error = %v, want unschematized kind rejection", err)
		}

		artifact, err := conformance.RecordProducerFixture(base, conformance.ProducerFixtureOptions{
			PayloadSchemas:          map[string]json.RawMessage{},
			AllowUnschematizedKinds: []string{producerTestKind},
		})
		if err != nil {
			t.Fatalf("allowlisted unschematized kind failed: %v", err)
		}
		if artifact.FactCount != 1 {
			t.Fatalf("FactCount = %d, want 1", artifact.FactCount)
		}
	})

	t.Run("empty facts fail closed unless AllowEmptyFacts", func(t *testing.T) {
		t.Parallel()
		empty := producerFixtureResult(observed, "gen-1", "https://api.example.test/v1")
		empty.Facts = nil
		if _, err := conformance.RecordProducerFixture(empty, conformance.ProducerFixtureOptions{}); err == nil {
			t.Fatal("empty facts succeeded, want fail closed")
		}
		artifact, err := conformance.RecordProducerFixture(empty, conformance.ProducerFixtureOptions{
			AllowEmptyFacts: true,
		})
		if err != nil {
			t.Fatalf("AllowEmptyFacts failed: %v", err)
		}
		if artifact.FactCount != 0 || artifact.FactKinds == nil || len(artifact.FactKinds) != 0 {
			t.Fatalf("unexpected empty artifact: count=%d kinds=%#v", artifact.FactCount, artifact.FactKinds)
		}
	})

	t.Run("contract and manifest failures fail closed", func(t *testing.T) {
		t.Parallel()
		badContract := collector.Contract{ProtocolVersion: collector.ProtocolVersionV1Alpha1}
		if _, err := conformance.RecordProducerFixture(base, conformance.ProducerFixtureOptions{
			Contract: &badContract,
		}); err == nil {
			t.Fatal("undeclared contract kind succeeded, want failure")
		}

		manifest := producerFixtureManifest()
		if _, err := conformance.RecordProducerFixture(base, conformance.ProducerFixtureOptions{
			Manifest:          &manifest,
			ReservedFactKinds: []string{producerTestKind},
		}); err == nil || !strings.Contains(err.Error(), "manifest_invalid") {
			t.Fatalf("error = %v, want manifest_invalid conformance failure", err)
		}
	})
}

func TestVerifyProducerFixtureDeterminismPinsAndHostRewrites(t *testing.T) {
	t.Parallel()

	schemaMap := map[string]json.RawMessage{producerTestKind: json.RawMessage(producerTestSchema)}

	t.Run("Collect invoked twice with HostRewrites and committed pins passes", func(t *testing.T) {
		t.Parallel()
		calls := 0
		baseOpts := conformance.ProducerFixtureOptions{
			PayloadSchemas: schemaMap,
			HostRewrites: map[string]string{
				"http://127.0.0.1:41234/v2": "https://v2.example.test",
				"http://127.0.0.1:41234":    "https://api.example.test",
			},
			EnforcePlaceholderHosts: true,
		}
		collect := func() (collector.Result, error) {
			calls++
			// Varying wall clock and generation ID across calls must normalize identically.
			obs := time.Date(2026, time.June, 9, 15, calls, 0, 0, time.UTC)
			res := producerFixtureResult(obs, "gen-run-"+string(rune('0'+calls)), "http://127.0.0.1:41234/v2/snapshot")
			res.Facts[0].Payload["note"] = "fallback http://127.0.0.1:41234/health"
			return res, nil
		}

		artifact, err := conformance.VerifyProducerFixture(conformance.VerifyProducerFixtureOptions{
			ProducerFixtureOptions: baseOpts,
			Collect:                collect,
		})
		if err != nil {
			t.Fatalf("VerifyProducerFixture() error = %v", err)
		}
		if calls != 2 {
			t.Fatalf("Collect called %d times, want 2", calls)
		}
		if !strings.Contains(string(artifact.CanonicalJSON), "https://v2.example.test/snapshot") ||
			!strings.Contains(string(artifact.CanonicalJSON), "https://api.example.test/health") {
			t.Fatalf("HostRewrites did not apply longest-match-first:\n%s", artifact.CanonicalJSON)
		}

		// Verify matching CommittedJSON and CommittedSHA256 pass.
		if _, err := conformance.VerifyProducerFixture(conformance.VerifyProducerFixtureOptions{
			ProducerFixtureOptions: baseOpts,
			Collect:                collect,
			CommittedJSON:          artifact.CanonicalJSON,
			CommittedSHA256:        artifact.SHA256,
		}); err != nil {
			t.Fatalf("VerifyProducerFixture with matching pins failed: %v", err)
		}

		// CommittedJSON mismatch fails with first-line diff.
		drifted := bytes.Replace(artifact.CanonicalJSON, []byte("9.80"), []byte("7.50"), 1)
		if _, err := conformance.VerifyProducerFixture(conformance.VerifyProducerFixtureOptions{
			ProducerFixtureOptions: baseOpts,
			Collect:                collect,
			CommittedJSON:          drifted,
		}); err == nil || !strings.Contains(err.Error(), "line ") {
			t.Fatalf("error = %v, want first-line diff", err)
		}

		// CommittedSHA256 mismatch fails with got/want.
		if _, err := conformance.VerifyProducerFixture(conformance.VerifyProducerFixtureOptions{
			ProducerFixtureOptions: baseOpts,
			Collect:                collect,
			CommittedSHA256:        strings.Repeat("0", 64),
		}); err == nil || !strings.Contains(err.Error(), "sha256 mismatch") {
			t.Fatalf("error = %v, want sha256 mismatch", err)
		}
	})

	t.Run("non-deterministic Collect fails closed with diff", func(t *testing.T) {
		t.Parallel()
		calls := 0
		_, err := conformance.VerifyProducerFixture(conformance.VerifyProducerFixtureOptions{
			ProducerFixtureOptions: conformance.ProducerFixtureOptions{PayloadSchemas: schemaMap},
			Collect: func() (collector.Result, error) {
				calls++
				res := producerFixtureResult(time.Now().UTC(), "gen-1", "https://api.example.test/v1")
				res.Facts[0].Payload["note"] = "run-" + string(rune('0'+calls))
				return res, nil
			},
		})
		if err == nil || !strings.Contains(err.Error(), "non-deterministic") || !strings.Contains(err.Error(), "line ") {
			t.Fatalf("error = %v, want non-deterministic error with line diff", err)
		}
	})

	t.Run("Collect errors and invalid VerifyProducerFixtureOptions fail closed", func(t *testing.T) {
		t.Parallel()
		res := producerFixtureResult(time.Date(2026, 6, 9, 15, 0, 0, 0, time.UTC), "gen-1", "https://api.example.test/v1")
		if _, err := conformance.VerifyProducerFixture(conformance.VerifyProducerFixtureOptions{}); err == nil {
			t.Fatal("missing Result and Collect succeeded, want error")
		}
		if _, err := conformance.VerifyProducerFixture(conformance.VerifyProducerFixtureOptions{
			Result:  &res,
			Collect: func() (collector.Result, error) { return res, nil },
		}); err == nil {
			t.Fatal("both Result and Collect succeeded, want error")
		}
		if _, err := conformance.VerifyProducerFixture(conformance.VerifyProducerFixtureOptions{
			Result: &res,
			ProducerFixtureOptions: conformance.ProducerFixtureOptions{
				HostRewrites: map[string]string{"": "https://api.example.test"},
			},
		}); err == nil {
			t.Fatal("empty HostRewrites key succeeded, want error")
		}

		boom := errors.New("boom")
		if _, err := conformance.VerifyProducerFixture(conformance.VerifyProducerFixtureOptions{
			Collect: func() (collector.Result, error) { return collector.Result{}, boom },
		}); !errors.Is(err, boom) {
			t.Fatalf("error = %v, want wrapped boom", err)
		}

		call := 0
		if _, err := conformance.VerifyProducerFixture(conformance.VerifyProducerFixtureOptions{
			Collect: func() (collector.Result, error) {
				call++
				if call == 2 {
					return collector.Result{}, boom
				}
				return res, nil
			},
		}); !errors.Is(err, boom) {
			t.Fatalf("run 2 error = %v, want wrapped boom", err)
		}

		// Truncated empty committed file fails closed.
		if _, err := conformance.VerifyProducerFixture(conformance.VerifyProducerFixtureOptions{
			Result:        &res,
			CommittedJSON: []byte{},
		}); err == nil || !strings.Contains(err.Error(), "differs from committed JSON") {
			t.Fatalf("error = %v, want committed JSON mismatch on empty slice", err)
		}

		// Tie-breaking identical (kind, stable_key) facts by canonical bytes is deterministic.
		tieA := producerFixtureResult(time.Date(2026, 6, 9, 15, 0, 0, 0, time.UTC), "gen-1", "https://api.example.test/v1")
		secondFact := tieA.Facts[0]
		secondFact.Tombstone = true
		secondFact.Payload = map[string]any{"score": 1, "target_url": "https://api.example.test/v1"}
		tieB := tieA
		tieA.Facts = []collector.Fact{tieA.Facts[0], secondFact}
		tieB.Facts = []collector.Fact{secondFact, tieB.Facts[0]}
		artA, err := conformance.RecordProducerFixture(tieA, conformance.ProducerFixtureOptions{})
		if err != nil {
			t.Fatalf("tieA error = %v", err)
		}
		artB, err := conformance.RecordProducerFixture(tieB, conformance.ProducerFixtureOptions{})
		if err != nil {
			t.Fatalf("tieB error = %v", err)
		}
		if !bytes.Equal(artA.CanonicalJSON, artB.CanonicalJSON) {
			t.Fatal("facts with identical (kind, stable_key) did not tie-break deterministically")
		}

		// Prefix-matching CommittedJSON with extra trailing line hits length-diff path.
		withExtra := append(append([]byte(nil), artA.CanonicalJSON...), '\n')
		if _, err := conformance.VerifyProducerFixture(conformance.VerifyProducerFixtureOptions{
			Result:        &tieA,
			CommittedJSON: withExtra,
		}); err == nil || !strings.Contains(err.Error(), "lengths differ") {
			t.Fatalf("error = %v, want lengths differ message", err)
		}
	})
}
