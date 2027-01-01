// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package reducer

import (
	"fmt"
	"math"
	"regexp"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/truth"
)

// IntentType discriminates the three candidate-write shapes.
type IntentType string

const (
	// IntentNode proposes a node upsert or retraction.
	IntentNode IntentType = "node_intent"
	// IntentEdge proposes an edge upsert or retraction.
	IntentEdge IntentType = "edge_intent"
	// IntentFinding proposes a finding.
	IntentFinding IntentType = "finding_intent"
)

// Op is the write operation an intent proposes.
type Op string

const (
	// OpUpsert proposes creating or updating the target.
	OpUpsert Op = "upsert"
	// OpRetract proposes withdrawing every earlier assertion that shares the
	// intent's retraction key.
	OpRetract Op = "retract"
)

// Severity ranks a finding.
type Severity string

const (
	// SeverityInfo is informational.
	SeverityInfo Severity = "info"
	// SeverityLow is a low-impact finding.
	SeverityLow Severity = "low"
	// SeverityMedium is a medium-impact finding.
	SeverityMedium Severity = "medium"
	// SeverityHigh is a high-impact finding.
	SeverityHigh Severity = "high"
	// SeverityCritical is a critical finding.
	SeverityCritical Severity = "critical"
)

const (
	maxIdentityEntries = 16
	maxIdentityValue   = 512
	maxEvidence        = 32
	maxCitations       = 64
	maxSummaryBytes    = 1024
)

var identityKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

// Intent is one candidate write a reducer plugin proposes. Core admission still
// validates identity keys, ownership, the truth ceiling, and retraction before
// any writer runs; an Intent is never a write.
type Intent interface {
	// IntentType reports which candidate-write shape this is.
	IntentType() IntentType
	// Meta returns the assertion metadata shared by every intent shape.
	Meta() Assertion
	// Validate checks structure, bounds, and content safety. It does not check
	// the declared graph surface or quotas; Guard.Admit does.
	Validate() error
	// surface reports the declared-surface category and name to check.
	surface() (category, name string)
}

// Assertion is the metadata every intent carries: the operation, the keys that
// make replay and retraction exact, the truth layer, a bounded confidence, and
// the provenance, evidence, and citations that justify the claim.
type Assertion struct {
	Op Op `json:"op"`
	// IdempotencyKey names this exact intent. Replaying a claim must reproduce
	// the same keys, and one claim must never reuse a key.
	IdempotencyKey string `json:"idempotency_key"`
	// RetractionKey groups the assertions a later retract intent withdraws.
	RetractionKey string           `json:"retraction_key"`
	TruthLayer    truth.Layer      `json:"truth_layer"`
	Confidence    float64          `json:"confidence"`
	Provenance    truth.Provenance `json:"provenance"`
	Evidence      []truth.Evidence `json:"evidence,omitempty"`
	Citations     []truth.Citation `json:"citations,omitempty"`
}

// Validate checks the operation, both keys, the truth layer, the confidence
// bound, provenance, evidence, and citations.
func (a Assertion) Validate() error {
	switch a.Op {
	case OpUpsert, OpRetract:
	default:
		return fmt.Errorf("%w: op %q must be upsert or retract", ErrInvalidIntent, a.Op)
	}
	if !intentKeyShape.MatchString(a.IdempotencyKey) {
		return fmt.Errorf("%w: idempotency_key must match %s", ErrInvalidIntent, intentKeyShape)
	}
	if !intentKeyShape.MatchString(a.RetractionKey) {
		return fmt.Errorf("%w: retraction_key must match %s", ErrInvalidIntent, intentKeyShape)
	}
	if err := a.TruthLayer.Validate(); err != nil {
		return fmt.Errorf("%w: truth_layer: %w", ErrInvalidIntent, err)
	}
	if math.IsNaN(a.Confidence) || a.Confidence < 0 || a.Confidence > 1 {
		return fmt.Errorf("%w: confidence %v must be within [0,1]", ErrInvalidIntent, a.Confidence)
	}
	if err := a.Provenance.Validate(); err != nil {
		return fmt.Errorf("%w: provenance: %w", ErrInvalidIntent, err)
	}
	if len(a.Evidence) > maxEvidence || len(a.Citations) > maxCitations {
		return fmt.Errorf("%w: evidence is capped at %d and citations at %d", ErrInvalidIntent, maxEvidence, maxCitations)
	}
	for i, evidence := range a.Evidence {
		if err := evidence.Validate(); err != nil {
			return fmt.Errorf("%w: evidence[%d]: %w", ErrInvalidIntent, i, err)
		}
	}
	for i, citation := range a.Citations {
		if err := citation.Validate(); err != nil {
			return fmt.Errorf("%w: citations[%d]: %w", ErrInvalidIntent, i, err)
		}
	}
	return nil
}

// NodeRef names a node by label and identity.
type NodeRef struct {
	Label    string            `json:"label"`
	Identity map[string]string `json:"identity"`
}

// Validate checks the label shape and identity bounds.
func (n NodeRef) Validate() error {
	if !labelPattern.MatchString(n.Label) {
		return fmt.Errorf("%w: label %q must match %s", ErrInvalidIntent, n.Label, labelPattern)
	}
	return validateIdentity(n.Identity)
}

// NodeIntent proposes a node upsert or retraction.
type NodeIntent struct {
	Assertion
	Label      string            `json:"label"`
	Identity   map[string]string `json:"identity"`
	Properties map[string]any    `json:"properties,omitempty"`
}

// EdgeIntent proposes an edge upsert or retraction.
type EdgeIntent struct {
	Assertion
	RelType    string         `json:"rel_type"`
	From       NodeRef        `json:"from"`
	To         NodeRef        `json:"to"`
	Properties map[string]any `json:"properties,omitempty"`
}

// FindingIntent proposes a finding about a subject node.
type FindingIntent struct {
	Assertion
	Kind       string         `json:"kind"`
	Subject    NodeRef        `json:"subject"`
	Severity   Severity       `json:"severity"`
	Summary    string         `json:"summary,omitempty"`
	Properties map[string]any `json:"properties,omitempty"`
}

// IntentType implements Intent.
func (NodeIntent) IntentType() IntentType { return IntentNode }

// IntentType implements Intent.
func (EdgeIntent) IntentType() IntentType { return IntentEdge }

// IntentType implements Intent.
func (FindingIntent) IntentType() IntentType { return IntentFinding }

// Meta implements Intent.
func (n NodeIntent) Meta() Assertion { return n.Assertion }

// Meta implements Intent.
func (e EdgeIntent) Meta() Assertion { return e.Assertion }

// Meta implements Intent.
func (f FindingIntent) Meta() Assertion { return f.Assertion }

func (n NodeIntent) surface() (string, string)    { return "label", n.Label }
func (e EdgeIntent) surface() (string, string)    { return "edge type", e.RelType }
func (f FindingIntent) surface() (string, string) { return "finding kind", f.Kind }

// intentScan rejects credential-like keys or values, query-named keys, and raw
// SQL or Cypher text anywhere inside an intent.
var intentScan = scanOptions{queryKeys: true, rawQueryValues: true}

// Validate checks the shared assertion, the label and identity, and content
// safety of the whole intent.
func (n NodeIntent) Validate() error {
	if err := n.Assertion.Validate(); err != nil {
		return err
	}
	if err := (NodeRef{Label: n.Label, Identity: n.Identity}).Validate(); err != nil {
		return err
	}
	return scanIntent(n)
}

// Validate checks the shared assertion, the relationship type, both endpoints,
// and content safety of the whole intent.
func (e EdgeIntent) Validate() error {
	if err := e.Assertion.Validate(); err != nil {
		return err
	}
	if !labelPattern.MatchString(e.RelType) {
		return fmt.Errorf("%w: rel_type %q must match %s", ErrInvalidIntent, e.RelType, labelPattern)
	}
	if err := e.From.Validate(); err != nil {
		return fmt.Errorf("from: %w", err)
	}
	if err := e.To.Validate(); err != nil {
		return fmt.Errorf("to: %w", err)
	}
	return scanIntent(e)
}

// Validate checks the shared assertion, the kind, subject, severity, summary
// bound, and content safety of the whole intent.
func (f FindingIntent) Validate() error {
	if err := f.Assertion.Validate(); err != nil {
		return err
	}
	if !kindPattern.MatchString(f.Kind) {
		return fmt.Errorf("%w: kind %q must match %s", ErrInvalidIntent, f.Kind, kindPattern)
	}
	if err := f.Subject.Validate(); err != nil {
		return fmt.Errorf("subject: %w", err)
	}
	switch f.Severity {
	case SeverityInfo, SeverityLow, SeverityMedium, SeverityHigh, SeverityCritical:
	default:
		return fmt.Errorf("%w: severity %q is not recognized", ErrInvalidIntent, f.Severity)
	}
	if len(f.Summary) > maxSummaryBytes || hasControl(f.Summary) {
		return fmt.Errorf("%w: summary must be printable and at most %d bytes", ErrInvalidIntent, maxSummaryBytes)
	}
	return scanIntent(f)
}

func scanIntent(in Intent) error {
	if err := scanValue(in, string(in.IntentType()), intentScan); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidIntent, err)
	}
	return nil
}

func validateIdentity(identity map[string]string) error {
	if len(identity) == 0 || len(identity) > maxIdentityEntries {
		return fmt.Errorf("%w: identity must carry 1 to %d entries", ErrInvalidIntent, maxIdentityEntries)
	}
	for key, value := range identity {
		if !identityKeyPattern.MatchString(key) {
			return fmt.Errorf("%w: identity key %q must match %s", ErrInvalidIntent, key, identityKeyPattern)
		}
		if value == "" || len(value) > maxIdentityValue || hasControl(value) {
			return fmt.Errorf("%w: identity %q must be non-empty, printable, and at most %d bytes",
				ErrInvalidIntent, key, maxIdentityValue)
		}
	}
	return nil
}
