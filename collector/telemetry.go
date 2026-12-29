// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
)

const (
	// MaxTelemetrySeries caps the combined number of counter and histogram
	// series reported in one collector Result.Telemetry snapshot.
	MaxTelemetrySeries = 256
	// MaxTelemetryLabels caps the number of label key/value pairs on one series.
	MaxTelemetryLabels = 12
	// MaxTelemetryMetricNameLen caps metric name byte length.
	MaxTelemetryMetricNameLen = 128
	// MaxTelemetryLabelKeyLen caps metric label key byte length.
	MaxTelemetryLabelKeyLen = 64
	// MaxTelemetryLabelValueLen caps metric label value byte length.
	MaxTelemetryLabelValueLen = 128
	// MaxTelemetryUnitLen caps metric unit byte length.
	MaxTelemetryUnitLen = 32
	// MaxTelemetryHistogramBuckets caps explicit upper bounds on one histogram.
	MaxTelemetryHistogramBuckets = 64
	// MaxTracestateLen caps W3C tracestate header length per W3C Trace Context.
	MaxTracestateLen = 512
)

var (
	traceparentPattern         = regexp.MustCompile(`^[0-9a-f]{2}-[0-9a-f]{32}-[0-9a-f]{16}-[0-9a-f]{2}$`)
	telemetryMetricNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_.]*[a-z0-9]$`)
	telemetryLabelKeyPattern   = regexp.MustCompile(`^[a-z]([a-z0-9_.]*[a-z0-9])?$`)
	sensitiveLabelValuePattern = regexp.MustCompile(
		`(?i)(?:^|\b)(?:bearer|basic)\s+[a-z0-9._~+/=-]{8,}` +
			`|(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9_]{16,}` +
			`|github_pat_[A-Za-z0-9_]{20,}` +
			`|glpat-[A-Za-z0-9_-]{16,}` +
			`|xox[baprs]-[A-Za-z0-9-]{10,}` +
			`|(?:AKIA|ASIA)[0-9A-Z]{16}` +
			`|-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----` +
			`|://[^/\s:@]+:[^/\s@]+@` +
			`|eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}`,
	)
)

// TraceContext carries optional W3C Trace Context propagation headers from the
// host to a short-lived stdio collector. Absent when tracing is inactive, so
// requests without tracing serialize byte-identically.
type TraceContext struct {
	Traceparent string `json:"traceparent,omitempty"`
	Tracestate  string `json:"tracestate,omitempty"`
}

// Validate checks W3C traceparent and tracestate syntax and bounds. A nil
// receiver or empty TraceContext is valid.
func (tc *TraceContext) Validate() error {
	if tc == nil {
		return nil
	}
	if tc.Traceparent == "" && tc.Tracestate == "" {
		return nil
	}
	if tc.Traceparent == "" {
		return newValidationError("trace_context.traceparent", ErrInvalidRequest, "trace_context.traceparent is required when tracestate is set")
	}
	if !traceparentPattern.MatchString(tc.Traceparent) {
		return newValidationError("trace_context.traceparent", ErrInvalidRequest, "trace_context.traceparent must be a valid W3C traceparent")
	}
	if strings.HasPrefix(tc.Traceparent, "ff-") {
		return newValidationError("trace_context.traceparent", ErrInvalidRequest, "trace_context.traceparent version ff is invalid")
	}
	if tc.Traceparent[3:35] == "00000000000000000000000000000000" {
		return newValidationError("trace_context.traceparent", ErrInvalidRequest, "trace_context.traceparent trace id must not be all zeros")
	}
	if tc.Traceparent[36:52] == "0000000000000000" {
		return newValidationError("trace_context.traceparent", ErrInvalidRequest, "trace_context.traceparent span id must not be all zeros")
	}
	if len(tc.Tracestate) > MaxTracestateLen {
		return validationErrorf("trace_context.tracestate", ErrInvalidRequest, "trace_context.tracestate exceeds %d bytes", MaxTracestateLen)
	}
	if hasControlChar(tc.Tracestate) {
		return newValidationError("trace_context.tracestate", ErrInvalidRequest, "trace_context.tracestate contains control characters")
	}
	return nil
}

// Telemetry carries bounded, low-cardinality metric deltas captured in-process
// during a short-lived collector invocation for host-side cumulative replay.
type Telemetry struct {
	Counters   []CounterDelta   `json:"counters,omitempty"`
	Histograms []HistogramDelta `json:"histograms,omitempty"`
}

// CounterDelta records one non-negative counter increment observed during a
// collector invocation.
type CounterDelta struct {
	Name   string            `json:"name"`
	Unit   string            `json:"unit,omitempty"`
	Labels map[string]string `json:"labels,omitempty"`
	Value  float64           `json:"value"`
}

// HistogramDelta records one explicit-bucket histogram observation batch from
// a collector invocation. Bounds must be strictly increasing finite numbers,
// BucketCounts must have length len(Bounds)+1, and Count must equal the sum
// of BucketCounts.
type HistogramDelta struct {
	Name         string            `json:"name"`
	Unit         string            `json:"unit,omitempty"`
	Labels       map[string]string `json:"labels,omitempty"`
	Bounds       []float64         `json:"bounds"`
	BucketCounts []uint64          `json:"bucket_counts"`
	Count        uint64            `json:"count"`
	Sum          float64           `json:"sum"`
}

// Validate enforces strict structural, cardinality, numeric, and share-safety
// bounds on a collector Telemetry delta snapshot. A nil receiver is valid.
func (t *Telemetry) Validate() error {
	if t == nil {
		return nil
	}
	totalSeries := len(t.Counters) + len(t.Histograms)
	if totalSeries > MaxTelemetrySeries {
		return validationErrorf("telemetry", ErrInvalidTelemetry, "telemetry has %d series, above the limit %d", totalSeries, MaxTelemetrySeries)
	}

	seenCounters := make(map[string]struct{}, len(t.Counters))
	for i, c := range t.Counters {
		prefix := fmt.Sprintf("telemetry.counters[%d]", i)
		if err := validateTelemetryMetricIdentity(prefix, c.Name, c.Unit, c.Labels); err != nil {
			return err
		}
		if math.IsNaN(c.Value) || math.IsInf(c.Value, 0) {
			return validationErrorf(prefix+".value", ErrInvalidTelemetry, "%s.value must be finite", prefix)
		}
		if c.Value < 0 {
			return validationErrorf(prefix+".value", ErrInvalidTelemetry, "%s.value must be >= 0", prefix)
		}
		key := canonicalSeriesKey(c.Name, c.Labels)
		if _, dup := seenCounters[key]; dup {
			return validationErrorf(prefix, ErrInvalidTelemetry, "%s duplicates counter series %q", prefix, c.Name)
		}
		seenCounters[key] = struct{}{}
	}

	seenHistograms := make(map[string]struct{}, len(t.Histograms))
	for i, h := range t.Histograms {
		prefix := fmt.Sprintf("telemetry.histograms[%d]", i)
		if err := validateHistogramDelta(prefix, h); err != nil {
			return err
		}
		key := canonicalSeriesKey(h.Name, h.Labels)
		if _, dup := seenHistograms[key]; dup {
			return validationErrorf(prefix, ErrInvalidTelemetry, "%s duplicates histogram series %q", prefix, h.Name)
		}
		seenHistograms[key] = struct{}{}
	}

	return nil
}

func validateHistogramDelta(prefix string, h HistogramDelta) error {
	if err := validateTelemetryMetricIdentity(prefix, h.Name, h.Unit, h.Labels); err != nil {
		return err
	}
	if h.Bounds == nil {
		return validationErrorf(prefix+".bounds", ErrInvalidTelemetry, "%s.bounds must be a non-nil slice", prefix)
	}
	if len(h.Bounds) > MaxTelemetryHistogramBuckets {
		return validationErrorf(prefix+".bounds", ErrInvalidTelemetry, "%s.bounds has %d entries, above the limit %d", prefix, len(h.Bounds), MaxTelemetryHistogramBuckets)
	}
	for j, bound := range h.Bounds {
		if math.IsNaN(bound) || math.IsInf(bound, 0) {
			return validationErrorf(fmt.Sprintf("%s.bounds[%d]", prefix, j), ErrInvalidTelemetry, "%s.bounds[%d] must be finite", prefix, j)
		}
		if j > 0 && bound <= h.Bounds[j-1] {
			return validationErrorf(fmt.Sprintf("%s.bounds[%d]", prefix, j), ErrInvalidTelemetry, "%s.bounds must be strictly increasing", prefix)
		}
	}
	wantBuckets := len(h.Bounds) + 1
	if len(h.BucketCounts) != wantBuckets {
		return validationErrorf(prefix+".bucket_counts", ErrInvalidTelemetry, "%s.bucket_counts has length %d, want %d", prefix, len(h.BucketCounts), wantBuckets)
	}
	if math.IsNaN(h.Sum) || math.IsInf(h.Sum, 0) {
		return validationErrorf(prefix+".sum", ErrInvalidTelemetry, "%s.sum must be finite", prefix)
	}
	var bucketTotal uint64
	for _, count := range h.BucketCounts {
		if count > math.MaxUint64-bucketTotal {
			return validationErrorf(prefix+".bucket_counts", ErrInvalidTelemetry, "%s.bucket_counts sum overflows uint64", prefix)
		}
		bucketTotal += count
	}
	if bucketTotal != h.Count {
		return validationErrorf(prefix+".count", ErrInvalidTelemetry, "%s.count (%d) does not match bucket_counts sum (%d)", prefix, h.Count, bucketTotal)
	}
	return nil
}

func validateTelemetryMetricIdentity(prefix, name, unit string, labels map[string]string) error {
	if name == "" || len(name) > MaxTelemetryMetricNameLen || strings.Contains(name, "..") || !telemetryMetricNamePattern.MatchString(name) {
		return validationErrorf(prefix+".name", ErrInvalidTelemetry, "%s.name is invalid", prefix)
	}
	if unit != "" {
		if len(unit) > MaxTelemetryUnitLen || !isPrintableNoSpaceASCII(unit) {
			return validationErrorf(prefix+".unit", ErrInvalidTelemetry, "%s.unit is invalid", prefix)
		}
	}
	if len(labels) > MaxTelemetryLabels {
		return validationErrorf(prefix+".labels", ErrInvalidTelemetry, "%s.labels has %d entries, above the limit %d", prefix, len(labels), MaxTelemetryLabels)
	}
	for k, v := range labels {
		if k == "" || len(k) > MaxTelemetryLabelKeyLen || strings.Contains(k, "..") || !telemetryLabelKeyPattern.MatchString(k) {
			return validationErrorf(prefix+".labels", ErrInvalidTelemetry, "%s.labels contains invalid label key", prefix)
		}
		if IsSensitiveKeyName(k) {
			return validationErrorf(prefix+".labels."+k, ErrInvalidTelemetry, "%s.labels key %q is sensitive and not allowed", prefix, k)
		}
		if len(v) > MaxTelemetryLabelValueLen || hasControlChar(v) {
			return validationErrorf(prefix+".labels."+k, ErrInvalidTelemetry, "%s.labels[%q] value is invalid", prefix, k)
		}
		if sensitiveLabelValuePattern.MatchString(v) {
			return validationErrorf(prefix+".labels."+k, ErrInvalidTelemetry, "%s.labels[%q] value appears to contain secret material", prefix, k)
		}
	}
	return nil
}

func canonicalSeriesKey(name string, labels map[string]string) string {
	if len(labels) == 0 {
		return name
	}
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(name)
	for _, k := range keys {
		b.WriteByte('\x00')
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(labels[k])
	}
	return b.String()
}

func hasControlChar(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

func isPrintableNoSpaceASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x21 || s[i] > 0x7e {
			return false
		}
	}
	return true
}
