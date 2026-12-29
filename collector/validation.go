// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var (
	factKindPattern       = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*[a-z0-9]$|^[a-z0-9]$`)
	semverPattern         = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
	sensitiveQueryPattern = regexp.MustCompile(`(?i)(token|secret|password|credential|api[_-]?key|authorization)`)
)

// Validator validates extension results against the host-declared contract.
type Validator struct {
	protocolVersion string
	facts           map[string]factDeclaration
}

type factDeclaration struct {
	schemaVersions   map[string]struct{}
	sourceConfidence map[SourceConfidence]struct{}
	tombstoneAllowed bool
}

// NewValidator creates a validator for one host-supported collector contract.
func NewValidator(contract Contract) Validator {
	version := strings.TrimSpace(contract.ProtocolVersion)
	if version == "" {
		version = ProtocolVersionV1Alpha1
	}
	validator := Validator{
		protocolVersion: version,
		facts:           make(map[string]factDeclaration, len(contract.Facts)),
	}
	for _, declared := range contract.Facts {
		kind := strings.TrimSpace(declared.Kind)
		if kind == "" {
			continue
		}
		spec := factDeclaration{
			schemaVersions:   make(map[string]struct{}, len(declared.SchemaVersions)),
			sourceConfidence: make(map[SourceConfidence]struct{}, len(declared.SourceConfidence)),
			tombstoneAllowed: declared.TombstoneAllowed,
		}
		for _, version := range declared.SchemaVersions {
			spec.schemaVersions[strings.TrimSpace(version)] = struct{}{}
		}
		for _, confidence := range declared.SourceConfidence {
			spec.sourceConfidence[confidence] = struct{}{}
		}
		validator.facts[kind] = spec
	}
	return validator
}

// ValidateResult validates a complete extension result before host commit.
// Callers must keep the result and custom marshalers stable through validation
// and subsequent use; the report does not freeze or copy the payload.
func (v Validator) ValidateResult(result Result) (ValidationReport, error) {
	var report ValidationReport
	if err := v.validateResultEnvelope(result); err != nil {
		return report, err
	}
	if err := v.validateResultPage(result); err != nil {
		return report, err
	}
	for _, status := range result.Statuses {
		if err := validateStatus(result.State, status); err != nil {
			return report, err
		}
		report.StatusCount++
	}
	if err := validateStateFactAllowance(result.State, len(result.Facts)); err != nil {
		return report, err
	}

	seen := make(map[string]Fact, len(result.Facts))
	for _, fact := range result.Facts {
		if err := v.validateFact(result, fact); err != nil {
			return report, err
		}
		key := fact.Kind + "\x00" + fact.StableKey
		if existing, ok := seen[key]; ok {
			if !equalFact(existing, fact) {
				return report, validationErrorf("facts", ErrInvalidFact, "fact %q has conflicting duplicate stable key %q", fact.Kind, fact.StableKey)
			}
			report.DuplicateCount++
			continue
		}
		seen[key] = fact
		report.FactCount++
		if fact.Tombstone {
			report.TombstoneCount++
		}
		report.RedactionCount += len(fact.Redactions)
	}
	if err := validateStateStatuses(result.State, result.Statuses); err != nil {
		return report, err
	}
	return report, nil
}

func (v Validator) validateResultEnvelope(result Result) error {
	if strings.TrimSpace(result.ProtocolVersion) != v.protocolVersion {
		return validationErrorf("protocol_version", ErrUnsupportedProtocol, "protocol_version %q is unsupported", result.ProtocolVersion)
	}
	if !validResultState(result.State) {
		return validationErrorf("state", ErrInvalidStatus, "state %q is unsupported", result.State)
	}
	if err := validateClaim(result.Claim); err != nil {
		return err
	}
	if strings.TrimSpace(result.Generation.ID) == "" {
		return newValidationError("generation.id", ErrInvalidClaim, "generation.id is required")
	}
	if result.Generation.ObservedAt.IsZero() {
		return newValidationError("generation.observed_at", ErrInvalidClaim, "generation.observed_at is required")
	}
	if result.Generation.ID != result.Claim.GenerationID {
		return validationErrorf("generation.id", ErrInvalidClaim, "generation.id %q does not match claim generation %q", result.Generation.ID, result.Claim.GenerationID)
	}
	return result.Telemetry.Validate()
}

func validateClaim(claim Claim) error {
	required := map[string]string{
		"claim.component_id":   claim.ComponentID,
		"claim.instance_id":    claim.InstanceID,
		"claim.collector_kind": claim.CollectorKind,
		"claim.source_system":  claim.SourceSystem,
		"claim.scope.id":       claim.Scope.ID,
		"claim.scope.kind":     claim.Scope.Kind,
		"claim.source_run_id":  claim.SourceRunID,
		"claim.generation_id":  claim.GenerationID,
		"claim.work_item_id":   claim.WorkItemID,
		"claim.fencing_token":  claim.FencingToken,
		"claim.config_handle":  claim.ConfigHandle,
	}
	for field, value := range required {
		if strings.TrimSpace(value) == "" {
			return validationErrorf(field, ErrInvalidClaim, "%s is required", field)
		}
	}
	if claim.Attempt < 1 {
		return newValidationError("claim.attempt", ErrInvalidClaim, "claim.attempt must be >= 1")
	}
	if claim.Deadline.IsZero() {
		return newValidationError("claim.deadline", ErrInvalidClaim, "claim.deadline is required")
	}
	if err := validateScopeQueries(claim.ScopeQueries); err != nil {
		return err
	}
	return validateScopeCVEIDs(claim.ScopeCVEIDs)
}

// validateScopeCVEIDs holds the Go validator to the published schemas: at
// most MaxScopeCVEIDs entries, each non-blank. Shape and join validation
// against the FIRST client boundary lives satellite-side (epssCVEParam),
// mirroring how the host never validates query contents.
func validateScopeCVEIDs(ids []string) error {
	if len(ids) > MaxScopeCVEIDs {
		return validationErrorf("claim.scope_cve_ids", ErrInvalidClaim, "claim.scope_cve_ids has %d entries, above the limit %d", len(ids), MaxScopeCVEIDs)
	}
	for i, id := range ids {
		if strings.TrimSpace(id) == "" {
			return validationErrorf(fmt.Sprintf("claim.scope_cve_ids[%d]", i), ErrInvalidClaim, "claim.scope_cve_ids[%d] is required", i)
		}
	}
	return nil
}

// validateScopeQueries holds the Go validator to the published schemas: at
// most MaxScopeQueries entries, each with a non-blank package_name and version.
func validateScopeQueries(queries []ScopeQuery) error {
	if len(queries) > MaxScopeQueries {
		return validationErrorf("claim.scope_queries", ErrInvalidClaim, "claim.scope_queries has %d entries, above the limit %d", len(queries), MaxScopeQueries)
	}
	for i, query := range queries {
		if strings.TrimSpace(query.Package) == "" {
			return validationErrorf(fmt.Sprintf("claim.scope_queries[%d].package_name", i), ErrInvalidClaim, "claim.scope_queries[%d].package_name is required", i)
		}
		if strings.TrimSpace(query.Version) == "" {
			return validationErrorf(fmt.Sprintf("claim.scope_queries[%d].version", i), ErrInvalidClaim, "claim.scope_queries[%d].version is required", i)
		}
	}
	return nil
}

func (v Validator) validateFact(result Result, fact Fact) error {
	if !factKindPattern.MatchString(strings.TrimSpace(fact.Kind)) {
		return validationErrorf("fact.kind", ErrInvalidFact, "fact.kind %q is invalid", fact.Kind)
	}
	spec, ok := v.facts[fact.Kind]
	if !ok {
		return validationErrorf("fact.kind", ErrInvalidFact, "fact.kind %q is not declared by contract", fact.Kind)
	}
	if !semverPattern.MatchString(strings.TrimSpace(fact.SchemaVersion)) {
		return validationErrorf("fact.schema_version", ErrInvalidFact, "fact.schema_version %q must be semantic version", fact.SchemaVersion)
	}
	if _, ok := spec.schemaVersions[fact.SchemaVersion]; !ok {
		return validationErrorf("fact.schema_version", ErrInvalidFact, "fact %q schema_version %q is not declared", fact.Kind, fact.SchemaVersion)
	}
	if _, ok := spec.sourceConfidence[fact.SourceConfidence]; !ok || fact.SourceConfidence == SourceConfidenceUnknown {
		return validationErrorf("fact.source_confidence", ErrInvalidFact, "fact %q source_confidence %q is not declared", fact.Kind, fact.SourceConfidence)
	}
	if strings.TrimSpace(fact.StableKey) == "" {
		return validationErrorf("fact.stable_key", ErrInvalidFact, "fact %q stable_key is required", fact.Kind)
	}
	if strings.ContainsAny(fact.StableKey, "\n\r\t") {
		return validationErrorf("fact.stable_key", ErrInvalidFact, "fact %q stable_key contains whitespace control characters", fact.Kind)
	}
	if fact.ObservedAt.IsZero() {
		return validationErrorf("fact.observed_at", ErrInvalidFact, "fact %q observed_at is required", fact.Kind)
	}
	if fact.Tombstone && !spec.tombstoneAllowed {
		return validationErrorf("fact.tombstone", ErrInvalidFact, "fact %q does not allow tombstones", fact.Kind)
	}
	if err := validateSourceRef(result, fact); err != nil {
		return err
	}
	if len(fact.Payload) == 0 {
		return validationErrorf("fact.payload", ErrInvalidPayload, "fact %q payload is required", fact.Kind)
	}
	if err := validateFactPayload(fact); err != nil {
		return fmt.Errorf("fact %q payload: %w", fact.Kind, err)
	}
	for _, redaction := range fact.Redactions {
		if strings.TrimSpace(redaction.Field) == "" {
			return validationErrorf("fact.redactions.field", ErrInvalidFact, "fact %q redaction field is required", fact.Kind)
		}
		if strings.TrimSpace(redaction.Reason) == "" {
			return validationErrorf("fact.redactions.reason", ErrInvalidFact, "fact %q redaction reason is required", fact.Kind)
		}
	}
	return nil
}

func validateSourceRef(result Result, fact Fact) error {
	ref := fact.SourceRef
	required := map[string]string{
		"source_ref.source_system": ref.SourceSystem,
		"source_ref.scope_id":      ref.ScopeID,
		"source_ref.generation_id": ref.GenerationID,
		"source_ref.fact_key":      ref.FactKey,
		"source_ref.uri":           ref.URI,
		"source_ref.record_id":     ref.RecordID,
	}
	for field, value := range required {
		if strings.TrimSpace(value) == "" {
			return validationErrorf(field, ErrInvalidSourceRef, "fact %q %s is required", fact.Kind, field)
		}
	}
	if ref.SourceSystem != result.Claim.SourceSystem {
		return validationErrorf("source_ref.source_system", ErrInvalidSourceRef, "fact %q source_ref.source_system %q does not match claim source_system %q", fact.Kind, ref.SourceSystem, result.Claim.SourceSystem)
	}
	if ref.ScopeID != result.Claim.Scope.ID {
		return validationErrorf("source_ref.scope_id", ErrInvalidSourceRef, "fact %q source_ref.scope_id %q does not match claim scope %q", fact.Kind, ref.ScopeID, result.Claim.Scope.ID)
	}
	if ref.GenerationID != result.Generation.ID {
		return validationErrorf("source_ref.generation_id", ErrInvalidSourceRef, "fact %q source_ref.generation_id %q does not match generation %q", fact.Kind, ref.GenerationID, result.Generation.ID)
	}
	if ref.FactKey != fact.StableKey {
		return validationErrorf("source_ref.fact_key", ErrInvalidSourceRef, "fact %q source_ref.fact_key %q does not match stable_key %q", fact.Kind, ref.FactKey, fact.StableKey)
	}
	return validateSourceURI(ref.URI)
}

func validateSourceURI(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "/") || strings.HasPrefix(strings.ToLower(trimmed), "file:") {
		return newValidationError("source_ref.uri", ErrInvalidSourceRef, "source_ref.uri must not contain host-local file paths")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return validationErrorf("source_ref.uri", ErrInvalidSourceRef, "source_ref.uri is invalid: %v", uriErrorReason(err))
	}
	if parsed.User != nil {
		return newValidationError("source_ref.uri", ErrInvalidSourceRef, "source_ref.uri must not contain credentials")
	}
	if opaqueHasAuthority(parsed.Opaque) {
		// url.Parse only surfaces userinfo inside an authority, and a value
		// only has an authority after "//". `svc:SECRET@host/x` (the same
		// shape an operator produces by omitting "https://") parses with
		// User == nil and the credential in Opaque, so the check above read
		// a password in plain sight as no credential at all. Re-parse the
		// authority spelling and ask net/url again; net/url stays the
		// decider of what a credential is.
		authority, err := url.Parse("//" + trimmed)
		if err != nil {
			return validationErrorf("source_ref.uri", ErrInvalidSourceRef, "source_ref.uri is invalid: %v", uriErrorReason(err))
		}
		if authority.User != nil {
			return newValidationError("source_ref.uri", ErrInvalidSourceRef, "source_ref.uri must not contain credentials")
		}
	}
	for key := range parsed.Query() {
		if sensitiveQueryPattern.MatchString(key) {
			return validationErrorf("source_ref.uri", ErrInvalidSourceRef, "source_ref.uri query key %q is not allowed", key)
		}
	}
	return nil
}

// opaqueHasAuthority reports whether an opaque URL body (everything after
// "scheme:" when no "//" follows it) begins with something shaped like an
// authority: an "@" ahead of the first "/". It only selects whether there is
// an authority worth handing back to net/url — an "@" after the first "/"
// (a purl version, a path segment) is left alone. This mirrors
// go/internal/urlredact. The sdk collector/urlredact package holds the same
// rule, but it imports this package for IsSensitiveKeyName, so this package
// cannot import it back without a cycle; the two copies must change together.
func opaqueHasAuthority(opaque string) bool {
	if opaque == "" {
		return false
	}
	authority := opaque
	if slash := strings.IndexByte(opaque, '/'); slash >= 0 {
		authority = opaque[:slash]
	}
	return strings.IndexByte(authority, '@') >= 0
}

// uriErrorReason rebuilds a url.Parse failure so it keeps the operation and a
// reason but none of the parsed value. Dropping the *url.Error envelope is
// only half of that: the envelope quotes the whole URL, and the NESTED error
// can quote input again (`invalid port ":secret" after host`), so the reason
// goes through uriParseReason instead of being wrapped verbatim into a
// message that reaches collector logs.
func uriErrorReason(err error) error {
	var urlErr *url.Error
	if !errors.As(err, &urlErr) {
		return err
	}
	return fmt.Errorf("%s: %s", urlErr.Op, uriParseReason(urlErr.Err))
}

// uriParseReason returns the reason half of a net/url parse failure as text
// that carries none of the parsed input. net/url copies offending input into
// several of its messages: `invalid port %q after host` repeats an unbounded
// slice of the value, EscapeError and InvalidHostError quote input
// characters, and "invalid host:" wraps a netip error that spells out the
// whole host. So only messages known to be static constants pass through
// verbatim; the input-quoting shapes map onto fixed text, and anything
// unrecognized — including a message a future Go version adds — fails closed
// to a generic reason rather than gamble that it carries no input. This
// mirrors go/internal/urlredact.ParseErrorReason and
// collector/urlredact.ParseErrorReason; this package cannot import the latter
// (urlredact imports this package), so the copies must change together.
func uriParseReason(err error) string {
	var escapeErr url.EscapeError
	if errors.As(err, &escapeErr) {
		return "invalid URL escape"
	}
	var hostErr url.InvalidHostError
	if errors.As(err, &hostErr) {
		return "invalid character in host name"
	}
	msg := err.Error()
	switch msg {
	case "missing protocol scheme",
		"empty url",
		"invalid URI for request",
		"first path segment in URL cannot contain colon",
		"net/url: invalid control character in URL",
		"net/url: invalid userinfo",
		"invalid IP-literal",
		"missing ']' in host":
		return msg
	}
	switch {
	case strings.HasPrefix(msg, "invalid port "):
		return "invalid port after host"
	case strings.HasPrefix(msg, "invalid host:"):
		return "invalid host"
	}
	return "malformed URL"
}

func validatePayload(payload map[string]any) error {
	if _, err := json.Marshal(payload); err != nil {
		return validationErrorf("payload", ErrInvalidPayload, "must be JSON serializable: %v", err)
	}
	return validatePayloadKeys("", payload)
}

func validatePayloadKeys(prefix string, value any) error {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			path := key
			if prefix != "" {
				path = prefix + "." + key
			}
			if sensitiveQueryPattern.MatchString(key) && !redactionSafeValue(key, child) {
				return validationErrorf(path, ErrSensitivePayloadKey, "sensitive-looking key %q must be redacted before emission", path)
			}
			if err := validatePayloadKeys(path, child); err != nil {
				return err
			}
		}
	case []any:
		for _, child := range typed {
			if err := validatePayloadKeys(prefix, child); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateStatus(state ResultState, status Status) error {
	if !validStatusClass(status.Class) {
		return validationErrorf("status.class", ErrInvalidStatus, "status.class %q is unsupported", status.Class)
	}
	if status.Class == StatusFailure && strings.TrimSpace(status.FailureClass) == "" {
		return newValidationError("status.failure_class", ErrInvalidStatus, "status.failure_class is required for failure status")
	}
	if status.RetryAfterSeconds < 0 {
		return newValidationError("status.retry_after_seconds", ErrInvalidStatus, "status.retry_after_seconds must be >= 0")
	}
	if status.WarningCount < 0 || status.FactCount < 0 || status.SourceLatencyMS < 0 {
		return newValidationError("status", ErrInvalidStatus, "status counts and latency must be >= 0")
	}
	if state == ResultRetryable && status.Class == StatusFailure && status.RetryAfterSeconds == 0 {
		return newValidationError("status.retry_after_seconds", ErrInvalidStatus, "retryable status requires retry_after_seconds")
	}
	return nil
}

func validateStateFactAllowance(state ResultState, factCount int) error {
	switch state {
	case ResultUnchanged, ResultRetryable, ResultTerminal:
		if factCount > 0 {
			return validationErrorf("facts", ErrInvalidStatus, "%s result must not include facts", state)
		}
	}
	return nil
}

func validateStateStatuses(state ResultState, statuses []Status) error {
	switch state {
	case ResultRetryable, ResultTerminal:
		for _, status := range statuses {
			if status.Class == StatusFailure {
				return nil
			}
		}
		return validationErrorf("statuses", ErrInvalidStatus, "%s result requires a failure status", state)
	case ResultPartial:
		for _, status := range statuses {
			if status.Partial || status.Class == StatusWarning {
				return nil
			}
		}
		return newValidationError("statuses", ErrInvalidStatus, "partial result requires a partial or warning status")
	}
	return nil
}

func validResultState(state ResultState) bool {
	switch state {
	case ResultComplete, ResultUnchanged, ResultPartial, ResultRetryable, ResultTerminal:
		return true
	default:
		return false
	}
}

func validStatusClass(class StatusClass) bool {
	switch class {
	case StatusProgress, StatusWarning, StatusFailure, StatusComplete:
		return true
	default:
		return false
	}
}

func equalFact(left, right Fact) bool {
	leftRaw, err := json.Marshal(left)
	if err != nil {
		return false
	}
	rightRaw, err := json.Marshal(right)
	if err != nil {
		return false
	}
	return string(leftRaw) == string(rightRaw)
}
