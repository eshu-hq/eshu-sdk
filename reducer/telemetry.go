// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package reducer

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
)

// Telemetry bounds. They mirror the collector-sdk Telemetry bounds value for
// value, so a host that replays collector deltas can replay reducer deltas
// through the same code path; scripts/ci/test-reducer-telemetry-parity.sh pins
// the equality.
const (
	// MaxTelemetrySeries caps the combined number of counter and histogram
	// series in one Terminal.Telemetry snapshot.
	MaxTelemetrySeries = 256
	// MaxTelemetryLabels caps the label key/value pairs on one series.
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
)

var (
	telemetryMetricNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_.]*[a-z0-9]$`)
	telemetryLabelKeyPattern   = regexp.MustCompile(`^[a-z]([a-z0-9_.]*[a-z0-9])?$`)
)

// Telemetry carries bounded, low-cardinality metric deltas captured in-process
// during one reducer plugin invocation, for host-side cumulative replay. Its
// JSON shape is identical to the collector Telemetry delta.
type Telemetry struct {
	Counters   []CounterDelta   `json:"counters,omitempty"`
	Histograms []HistogramDelta `json:"histograms,omitempty"`
}

// CounterDelta records one non-negative counter increment.
type CounterDelta struct {
	Name   string            `json:"name"`
	Unit   string            `json:"unit,omitempty"`
	Labels map[string]string `json:"labels,omitempty"`
	Value  float64           `json:"value"`
}

// HistogramDelta records one explicit-bucket histogram observation batch.
// Bounds must be strictly increasing finite numbers, BucketCounts must have
// length len(Bounds)+1, and Count must equal the sum of BucketCounts.
type HistogramDelta struct {
	Name         string            `json:"name"`
	Unit         string            `json:"unit,omitempty"`
	Labels       map[string]string `json:"labels,omitempty"`
	Bounds       []float64         `json:"bounds"`
	BucketCounts []uint64          `json:"bucket_counts"`
	Count        uint64            `json:"count"`
	Sum          float64           `json:"sum"`
}

// Validate enforces structural, cardinality, numeric, and share-safety bounds
// on a telemetry delta snapshot. A nil receiver is valid.
func (t *Telemetry) Validate() error {
	if t == nil {
		return nil
	}
	if total := len(t.Counters) + len(t.Histograms); total > MaxTelemetrySeries {
		return telemetryErr("telemetry has %d series, above the limit %d", total, MaxTelemetrySeries)
	}
	seenCounters := make(map[string]struct{}, len(t.Counters))
	for i, c := range t.Counters {
		prefix := fmt.Sprintf("counters[%d]", i)
		if err := validateMetricIdentity(prefix, c.Name, c.Unit, c.Labels); err != nil {
			return err
		}
		if math.IsNaN(c.Value) || math.IsInf(c.Value, 0) || c.Value < 0 {
			return telemetryErr("%s.value must be finite and >= 0", prefix)
		}
		key := seriesKey(c.Name, c.Labels)
		if _, dup := seenCounters[key]; dup {
			return telemetryErr("%s duplicates counter series %q", prefix, c.Name)
		}
		seenCounters[key] = struct{}{}
	}
	seenHistograms := make(map[string]struct{}, len(t.Histograms))
	for i, h := range t.Histograms {
		prefix := fmt.Sprintf("histograms[%d]", i)
		if err := validateHistogram(prefix, h); err != nil {
			return err
		}
		key := seriesKey(h.Name, h.Labels)
		if _, dup := seenHistograms[key]; dup {
			return telemetryErr("%s duplicates histogram series %q", prefix, h.Name)
		}
		seenHistograms[key] = struct{}{}
	}
	return nil
}

func telemetryErr(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidTelemetry, fmt.Sprintf(format, args...))
}

func validateHistogram(prefix string, h HistogramDelta) error {
	if err := validateMetricIdentity(prefix, h.Name, h.Unit, h.Labels); err != nil {
		return err
	}
	if h.Bounds == nil || len(h.Bounds) > MaxTelemetryHistogramBuckets {
		return telemetryErr("%s.bounds must be a non-nil slice of at most %d entries", prefix, MaxTelemetryHistogramBuckets)
	}
	for j, bound := range h.Bounds {
		if math.IsNaN(bound) || math.IsInf(bound, 0) {
			return telemetryErr("%s.bounds[%d] must be finite", prefix, j)
		}
		if j > 0 && bound <= h.Bounds[j-1] {
			return telemetryErr("%s.bounds must be strictly increasing", prefix)
		}
	}
	if len(h.BucketCounts) != len(h.Bounds)+1 {
		return telemetryErr("%s.bucket_counts has length %d, want %d", prefix, len(h.BucketCounts), len(h.Bounds)+1)
	}
	if math.IsNaN(h.Sum) || math.IsInf(h.Sum, 0) {
		return telemetryErr("%s.sum must be finite", prefix)
	}
	var total uint64
	for _, count := range h.BucketCounts {
		if count > math.MaxUint64-total {
			return telemetryErr("%s.bucket_counts sum overflows uint64", prefix)
		}
		total += count
	}
	if total != h.Count {
		return telemetryErr("%s.count (%d) does not match bucket_counts sum (%d)", prefix, h.Count, total)
	}
	return nil
}

func validateMetricIdentity(prefix, name, unit string, labels map[string]string) error {
	if name == "" || len(name) > MaxTelemetryMetricNameLen || strings.Contains(name, "..") ||
		!telemetryMetricNamePattern.MatchString(name) {
		return telemetryErr("%s.name is invalid", prefix)
	}
	if unit != "" && (len(unit) > MaxTelemetryUnitLen || !printableNoSpace(unit)) {
		return telemetryErr("%s.unit is invalid", prefix)
	}
	if len(labels) > MaxTelemetryLabels {
		return telemetryErr("%s.labels has %d entries, above the limit %d", prefix, len(labels), MaxTelemetryLabels)
	}
	for key, value := range labels {
		if key == "" || len(key) > MaxTelemetryLabelKeyLen || strings.Contains(key, "..") ||
			!telemetryLabelKeyPattern.MatchString(key) {
			return telemetryErr("%s.labels contains an invalid label key", prefix)
		}
		if isSecretKeyName(key) {
			return telemetryErr("%s.labels key %q is sensitive and not allowed", prefix, key)
		}
		if len(value) > MaxTelemetryLabelValueLen || hasControl(value) {
			return telemetryErr("%s.labels[%q] value is invalid", prefix, key)
		}
		if sensitiveValuePattern.MatchString(value) {
			return telemetryErr("%s.labels[%q] value appears to contain secret material", prefix, key)
		}
	}
	return nil
}

func seriesKey(name string, labels map[string]string) string {
	if len(labels) == 0 {
		return name
	}
	keys := make([]string, 0, len(labels))
	for key := range labels {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(name)
	for _, key := range keys {
		b.WriteByte('\x00')
		b.WriteString(key)
		b.WriteByte('=')
		b.WriteString(labels[key])
	}
	return b.String()
}

func printableNoSpace(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x21 || s[i] > 0x7e {
			return false
		}
	}
	return true
}
