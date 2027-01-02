// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/eshu-hq/eshu-sdk/collector"
	collectorconformance "github.com/eshu-hq/eshu-sdk/collector/conformance"
	"github.com/eshu-hq/eshu-sdk/collectorpack"
	"github.com/eshu-hq/eshu-sdk/collectorpack/engine"
	"github.com/eshu-hq/eshu-sdk/factschema"
)

// checkPositiveEmission runs every positive case, asserts its exact per-kind
// fact counts, warnings, cursor, and keys, re-validates every payload against
// factschema, and requires every mapping kind of every valid pack to emit from
// that pack's own positive cases. Counts are keyed by resolved pack path, so a
// pack cannot borrow credit from another pack declaring the same kind.
func checkPositiveEmission(ctx context.Context, run *loadedRun) (string, error) {
	if len(run.corpus.Positive) == 0 {
		return "", errors.New("positive-emission has zero cases")
	}
	emitted := map[string]map[string]int{}
	kinds := map[string]int{}
	for _, tc := range run.corpus.Positive {
		pack, out, err := run.runCaseFile(ctx, tc, runVariant{})
		if err != nil {
			return "", err
		}
		if err := assertCase(tc, pack, out.result); err != nil {
			return "", err
		}
		if len(out.result.Facts) == 0 {
			return "", fmt.Errorf("case %s: positive case emitted zero facts", tc.ID)
		}
		if err := revalidatePayloads(pack, out.result.Facts); err != nil {
			return "", fmt.Errorf("case %s: %w", tc.ID, err)
		}
		path := run.resolvePath(tc.Pack)
		if emitted[path] == nil {
			emitted[path] = map[string]int{}
		}
		for _, f := range out.result.Facts {
			emitted[path][f.FactKind]++
			kinds[f.FactKind]++
		}
	}
	for _, rel := range run.corpus.ValidPacks {
		pack, err := run.loadPack(rel)
		if err != nil {
			return "", err
		}
		for _, m := range pack.Mappings {
			if emitted[run.resolvePath(rel)][m.Kind] == 0 {
				return "", fmt.Errorf("pack %s mapping %s (%s) never emitted in a positive case for that pack", rel, m.ID, m.Kind)
			}
		}
	}
	return fmt.Sprintf("%d positive case(s) emitted %d fact kind(s): %s",
		len(run.corpus.Positive), len(kinds), strings.Join(sortedKeys(kinds), ", ")), nil
}

// checkNegativeSuppression runs every negative case and asserts that
// predicates, degraded statuses, and unsafe inputs suppress facts rather than
// emit them.
func checkNegativeSuppression(ctx context.Context, run *loadedRun) (string, error) {
	if len(run.corpus.Negative) == 0 {
		return "", errors.New("negative-suppression has zero cases")
	}
	suppressed := 0
	for _, tc := range run.corpus.Negative {
		if !assertsSuppression(tc) {
			return "", fmt.Errorf("case %s: negative case asserts no suppression (set expect_suppressed, forbid_keys, a zero expect_facts count, or expect_warnings)", tc.ID)
		}
		pack, out, err := run.runCaseFile(ctx, tc, runVariant{})
		if err != nil {
			return "", err
		}
		if err := assertCase(tc, pack, out.result); err != nil {
			return "", err
		}
		suppressed += out.result.Stats.FactsSuppressed
	}
	return fmt.Sprintf("%d negative case(s) suppressed %d fact(s)", len(run.corpus.Negative), suppressed), nil
}

func assertsSuppression(tc Case) bool {
	if tc.ExpectSuppressed > 0 || len(tc.ForbidKeys) > 0 || len(tc.ExpectWarnings) > 0 {
		return true
	}
	for _, n := range tc.ExpectFacts {
		if n == 0 {
			return true
		}
	}
	return false
}

// assertCase checks a run result against a case's declared expectations.
func assertCase(tc Case, pack collectorpack.Pack, res engine.RunResult) error {
	got := map[string]int{}
	keys := map[string]struct{}{}
	for _, f := range res.Facts {
		got[f.FactKind]++
		keys[f.StableFactKey] = struct{}{}
		if f.ScopeID != conformanceScopeID || f.GenerationID != conformanceGenerationID || f.StableFactKey == "" {
			return fmt.Errorf("case %s: fact %s missing scope, generation, or stable key", tc.ID, f.FactKind)
		}
		if !slices.ContainsFunc(pack.Mappings, func(m collectorpack.Mapping) bool { return m.Kind == f.FactKind }) {
			return fmt.Errorf("case %s: emitted kind %s is not mapped by the pack", tc.ID, f.FactKind)
		}
	}
	for _, kind := range sortedKeys(got) {
		if _, ok := tc.ExpectFacts[kind]; !ok {
			return fmt.Errorf("case %s: emitted %d unexpected %s fact(s)", tc.ID, got[kind], kind)
		}
	}
	for _, kind := range sortedKeys(tc.ExpectFacts) {
		if got[kind] != tc.ExpectFacts[kind] {
			return fmt.Errorf("case %s: %s emitted %d fact(s), want %d", tc.ID, kind, got[kind], tc.ExpectFacts[kind])
		}
	}
	if res.Stats.FactsSuppressed < tc.ExpectSuppressed {
		return fmt.Errorf("case %s: suppressed %d fact(s), want at least %d", tc.ID, res.Stats.FactsSuppressed, tc.ExpectSuppressed)
	}
	if want, have := warningSet(tc.ExpectWarnings), warningKinds(res.Warnings); !slices.Equal(want, have) {
		return fmt.Errorf("case %s: warnings %v, want %v", tc.ID, have, want)
	}
	if tc.ExpectNextCursor != "" && res.NextCursor != tc.ExpectNextCursor {
		return fmt.Errorf("case %s: next cursor %q, want %q", tc.ID, res.NextCursor, tc.ExpectNextCursor)
	}
	for _, k := range tc.ExpectKeys {
		if _, ok := keys[k]; !ok {
			return fmt.Errorf("case %s: expected stable key %s was not emitted", tc.ID, k)
		}
	}
	for _, k := range tc.ForbidKeys {
		if _, ok := keys[k]; ok {
			return fmt.Errorf("case %s: forbidden stable key %s was emitted", tc.ID, k)
		}
	}
	return nil
}

func warningSet(in []collectorpack.WarningKind) []string {
	out := make([]string, 0, len(in))
	for _, w := range in {
		out = append(out, string(w))
	}
	sort.Strings(out)
	return slices.Compact(out)
}

func warningKinds(in []engine.Warning) []string {
	out := make([]string, 0, len(in))
	for _, w := range in {
		out = append(out, string(w.Kind))
	}
	sort.Strings(out)
	return slices.Compact(out)
}

// revalidatePayloads independently re-checks every emitted payload against
// SDK share-safe key rules and the factschema JSON Schema for its kind.
func revalidatePayloads(pack collectorpack.Pack, envelopes []factschema.Envelope) error {
	facts := engine.ToCollectorFacts(envelopes, pack.Metadata.SourceSystem)
	schemas := map[string]json.RawMessage{}
	for _, f := range facts {
		raw, ok := factschema.SchemaBytes(f.Kind)
		if !ok {
			return fmt.Errorf("kind %s has no factschema schema", f.Kind)
		}
		schemas[f.Kind] = raw
		if err := collector.ValidateShareSafeKeys(f.Payload); err != nil {
			return fmt.Errorf("kind %s payload is not share-safe: %w", f.Kind, err)
		}
		if err := collector.ValidateFactPayload(f); err != nil {
			return fmt.Errorf("kind %s payload: %w", f.Kind, err)
		}
	}
	if err := collectorconformance.ValidatePayloadSchemas(schemas, collector.Result{Facts: facts}); err != nil {
		return fmt.Errorf("factschema validation: %w", err)
	}
	return nil
}

// checkDeterminism reruns every case three ways (baseline, identical replay,
// and replay with every response object's keys reversed) and requires
// byte-identical canonical JSON and equal SHA-256 digests.
func checkDeterminism(ctx context.Context, run *loadedRun, mutant string) (string, error) {
	cases := slices.Concat(run.corpus.Positive, run.corpus.Negative)
	if len(cases) == 0 {
		return "", errors.New("determinism has zero cases")
	}
	for _, tc := range cases {
		var digests [3]string
		var docs [3][]byte
		for i, v := range []runVariant{{}, {}, {permute: true}} {
			_, out, err := run.runCaseFile(ctx, tc, v)
			if err != nil {
				return "", err
			}
			if mutant == mutantUnstableOrder && v.permute {
				slices.Reverse(out.result.Facts)
			}
			doc, err := json.Marshal(out.result)
			if err != nil {
				return "", fmt.Errorf("case %s: marshal result: %w", tc.ID, err)
			}
			sum := sha256.Sum256(doc)
			docs[i], digests[i] = doc, hex.EncodeToString(sum[:])
		}
		for i := 1; i < len(docs); i++ {
			if digests[i] != digests[0] || string(docs[i]) != string(docs[0]) {
				return "", fmt.Errorf("case %s: run %d digest sha256:%s != baseline sha256:%s", tc.ID, i, digests[i], digests[0])
			}
		}
	}
	return fmt.Sprintf("%d case(s) byte-identical across replay and key-order permutation", len(cases)), nil
}
