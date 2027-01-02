// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package engine

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/collector/conformance"
	"github.com/eshu-hq/eshu-sdk/collector/urlredact"
	"github.com/eshu-hq/eshu-sdk/collectorpack"
	"github.com/eshu-hq/eshu-sdk/factschema"
)

// entry pairs an envelope with its canonical payload JSON for sorting.
type entry struct {
	env     factschema.Envelope
	payload string
}

// emit maps every item, then sorts facts canonically by (kind, key,
// payload), keeps the first fact per (kind, key), enforces max_facts, and
// validates every payload. Dropped duplicates count as suppressed.
func (r *runner) emit() ([]factschema.Envelope, error) {
	var entries []entry
	for _, m := range r.pack.Mappings {
		for _, item := range r.items[m.Endpoint] {
			env, ok := r.mapItem(m, item)
			if !ok {
				r.stats.FactsSuppressed++
				continue
			}
			data, err := json.Marshal(env.Payload)
			if err != nil {
				return nil, fmt.Errorf("%w: mapping %s payload is not JSON serializable", ErrInvalidPayload, m.ID)
			}
			entries = append(entries, entry{env: env, payload: string(data)})
		}
	}
	slices.SortStableFunc(entries, func(a, b entry) int {
		return cmp.Or(
			strings.Compare(a.env.FactKind, b.env.FactKind),
			strings.Compare(a.env.StableFactKey, b.env.StableFactKey),
			strings.Compare(a.payload, b.payload),
		)
	})
	var out []factschema.Envelope
	for i, e := range entries {
		if i > 0 && e.env.FactKind == entries[i-1].env.FactKind && e.env.StableFactKey == entries[i-1].env.StableFactKey {
			r.stats.FactsSuppressed++
			continue
		}
		out = append(out, e.env)
	}
	if len(out) > r.pack.Limits.MaxFacts {
		return nil, fmt.Errorf("%w: %d facts over a limit of %d", ErrMaxFactsExceeded, len(out), r.pack.Limits.MaxFacts)
	}
	if err := validatePayloads(out, r.pack.Metadata.SourceSystem); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *runner) mapItem(m collectorpack.Mapping, item any) (factschema.Envelope, bool) {
	if m.When != nil && r.eval(*m.When, item) != yes {
		return factschema.Envelope{}, false
	}
	key, ok := r.stableKey(m.Identity, item)
	if !ok {
		return factschema.Envelope{}, false
	}
	payload := make(map[string]any, len(m.Fields))
	for name, f := range m.Fields {
		value, ok := r.evalField(f, item)
		if !ok || (f.OmitEmpty && blank(value)) {
			continue
		}
		payload[name] = value
	}
	var sourceRef string
	if m.SourceRefURI != nil {
		value, _ := r.evalField(*m.SourceRefURI, item)
		if text, ok := toString(value); ok {
			sourceRef = urlredact.SanitizeURL(text)
		}
	}
	return factschema.Envelope{
		FactKind: m.Kind, SchemaVersion: m.SchemaVersion, StableFactKey: key,
		ScopeID: r.opts.ScopeID, GenerationID: r.opts.GenerationID,
		CollectorKind: r.pack.Metadata.CollectorKind, SourceConfidence: string(m.SourceConfidence),
		ObservedAt: r.now, SourceRef: sourceRef, Payload: payload,
	}, true
}

// validatePayloads applies the SDK share-safe key rules, the fact-aware
// payload rules, and the factschema JSON Schema for each emitted kind.
func validatePayloads(envelopes []factschema.Envelope, sourceSystem string) error {
	facts := ToCollectorFacts(envelopes, sourceSystem)
	schemas := map[string]json.RawMessage{}
	for _, fact := range facts {
		if err := collector.ValidateShareSafeKeys(fact.Payload); err != nil {
			return fmt.Errorf("%w: kind %s: %w", ErrInvalidPayload, fact.Kind, err)
		}
		if err := collector.ValidateFactPayload(fact); err != nil {
			return fmt.Errorf("%w: kind %s: %w", ErrInvalidPayload, fact.Kind, err)
		}
		if _, done := schemas[fact.Kind]; done {
			continue
		}
		raw, ok := factschema.SchemaBytes(fact.Kind)
		if !ok {
			return fmt.Errorf("%w: kind %s has no factschema schema", ErrInvalidPayload, fact.Kind)
		}
		schemas[fact.Kind] = raw
	}
	if err := conformance.ValidatePayloadSchemas(schemas, collector.Result{Facts: facts}); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}
	return nil
}

// ToCollectorFacts converts engine envelopes into SDK collector facts with a
// SourceRef whose FactKey matches the StableKey.
func ToCollectorFacts(envelopes []factschema.Envelope, sourceSystem string) []collector.Fact {
	out := make([]collector.Fact, 0, len(envelopes))
	for _, env := range envelopes {
		out = append(out, collector.Fact{
			Kind: env.FactKind, SchemaVersion: env.SchemaVersion, StableKey: env.StableFactKey,
			SourceConfidence: collector.SourceConfidence(env.SourceConfidence),
			ObservedAt:       env.ObservedAt, Tombstone: env.IsTombstone, Payload: env.Payload,
			SourceRef: collector.SourceRef{
				SourceSystem: sourceSystem, ScopeID: env.ScopeID, GenerationID: env.GenerationID,
				FactKey: env.StableFactKey, URI: env.SourceRef,
			},
		})
	}
	return out
}

// sortWarnings orders warnings canonically and collapses exact repeats, such
// as one degrade status hit by every fan-out task.
func sortWarnings(in []Warning) []Warning {
	out := slices.Clone(in)
	slices.SortFunc(out, func(a, b Warning) int {
		return cmp.Or(
			strings.Compare(a.EndpointID, b.EndpointID),
			strings.Compare(string(a.Kind), string(b.Kind)),
			cmp.Compare(a.StatusCode, b.StatusCode),
			strings.Compare(a.Detail, b.Detail),
		)
	})
	return slices.Compact(out)
}

// secretForms returns the raw, JSON-escaped, and query-escaped spellings of
// every non-empty secret. There is no length floor: a short secret that
// collides with ordinary output fails the run closed rather than leaking.
func secretForms(secrets []string) [][]byte {
	var forms [][]byte
	for _, s := range secrets {
		if s == "" {
			continue
		}
		escaped, _ := json.Marshal(s)
		forms = append(forms, []byte(s), escaped[1:len(escaped)-1], []byte(url.QueryEscape(s)))
	}
	return forms
}

// scanSecrets fails closed when any fact, warning, or the cursor contains a
// secret read through EnvLookup. The error never includes the secret.
func scanSecrets(result RunResult, secrets []string) error {
	data, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("%w: result is not JSON serializable", ErrInvalidPayload)
	}
	for _, form := range secretForms(secrets) {
		if bytes.Contains(data, form) {
			return ErrSecretLeak
		}
	}
	return nil
}

// redactedError keeps errors.Is/As on the cause while replacing any secret
// spelling in the message.
type redactedError struct {
	msg   string
	cause error
}

func (e redactedError) Error() string { return e.msg }
func (e redactedError) Unwrap() error { return e.cause }

func (r *runner) redactError(err error) error {
	msg := err.Error()
	for _, form := range secretForms(r.secrets) {
		msg = strings.ReplaceAll(msg, string(form), "[REDACTED]")
	}
	if msg == err.Error() {
		return err
	}
	return redactedError{msg: msg, cause: errors.Join(ErrSecretLeak, err)}
}
