// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package evaluator

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/eshu-hq/eshu-sdk/rulepack"
	"github.com/eshu-hq/eshu-sdk/rulepack/model"
)

// rollup folds 0..N item match records per subject into one deterministic
// matchRecord carrying a "rollup" summary map (total, count.<class>,
// first_reason, values.<collect>, value_count.<collect>). By default subjects
// are keyed by (ScopeID, FactID); when rule.GroupByKey is set, subjects and
// items are grouped by (ScopeID, Key) across facts so repeated observations of
// one logical key fold into one deterministic decision.
func (r *run) rollup(rule rulepack.Rule) []matchRecord {
	subjectKey := func(rec record) string {
		if rule.GroupByKey {
			return rec.fact.ScopeID + "\x00" + rec.key
		}
		return rec.fact.ScopeID + "\x00" + rec.fact.ID
	}
	bySubject := map[string][]matchRecord{}
	for _, item := range r.matches[rule.Items] {
		sk := subjectKey(item.left)
		bySubject[sk] = append(bySubject[sk], item)
	}
	defaultClass := rule.DefaultClass
	if defaultClass == "" {
		defaultClass = "unresolved"
	}
	defaultReason := rule.DefaultReason
	if defaultReason == "" {
		defaultReason = "unclassified"
	}

	seenSubjects := map[string]struct{}{}
	out := make([]matchRecord, 0, len(r.records[rule.Left]))
	for _, left := range r.records[rule.Left] {
		m := matchRecord{rule: rule.Name, left: left, state: model.CandidateStateAdmitted}
		switch {
		case left.problem == ReasonForEachOverflow:
			m.state, m.reason = model.CandidateStateConflict, left.problem
			out = append(out, m)
			continue
		case left.problem != "":
			m.state, m.reason = model.CandidateStateMissingEvidence, left.problem
			out = append(out, m)
			continue
		}
		sk := subjectKey(left)
		if rule.GroupByKey {
			if _, dup := seenSubjects[sk]; dup {
				continue
			}
			seenSubjects[sk] = struct{}{}
		}

		items := bySubject[sk]
		if overflow := hasForEachOverflow(items); overflow {
			m.state, m.reason = model.CandidateStateConflict, ReasonForEachOverflow
			out = append(out, m)
			continue
		}
		if rule.DedupKey != nil {
			items = r.dedupRollupItems(items, *rule.DedupKey)
		}

		counts := make(map[string]int, len(rule.Classes)+1)
		for _, c := range rule.Classes {
			counts[c.Name] = 0
		}
		counts[defaultClass] = 0
		collected := make(map[string]map[string]struct{}, len(rule.Collect))
		maxInts := make(map[string]int64, len(rule.Collect))
		hasMaxInt := make(map[string]bool, len(rule.Collect))
		for name, col := range rule.Collect {
			if col.Mode != rulepack.RollupCollectMaxInt {
				collected[name] = map[string]struct{}{}
			}
		}
		firstReason := ""

		for _, item := range items {
			m.extras = appendMatchFacts(m.extras, item, rule.GroupByKey)
			itemEnv := decisionEnv(item)
			className, reason := defaultClass, defaultReason
			for _, c := range rule.Classes {
				if evalPredicate(*c.When, itemEnv, r.rc) == triTrue {
					className, reason = c.Name, c.Reason
					break
				}
			}
			counts[className]++
			if firstReason == "" && reason != "" {
				firstReason = reason
			}
			for colName, col := range rule.Collect {
				if col.Class != "" && col.Class != className {
					continue
				}
				val, ok := evalExpr(*col.Expr, itemEnv, r.rc)
				if !ok {
					continue
				}
				if col.Mode == rulepack.RollupCollectMaxInt {
					parsed, err := strconv.ParseInt(strings.TrimSpace(val), 10, 64)
					if err != nil {
						continue
					}
					if !hasMaxInt[colName] || parsed > maxInts[colName] {
						maxInts[colName] = parsed
						hasMaxInt[colName] = true
					}
					continue
				}
				collected[colName][val] = struct{}{}
			}
		}

		countMap := make(map[string]any, len(counts))
		for name, n := range counts {
			countMap[name] = strconv.Itoa(n)
		}
		valuesMap := make(map[string]any, len(rule.Collect))
		valueCountMap := make(map[string]any, len(rule.Collect))
		for name, col := range rule.Collect {
			if col.Mode == rulepack.RollupCollectMaxInt {
				if hasMaxInt[name] {
					valuesMap[name] = strconv.FormatInt(maxInts[name], 10)
					valueCountMap[name] = "1"
				} else {
					valueCountMap[name] = "0"
				}
				continue
			}
			sorted := slices.Sorted(maps.Keys(collected[name]))
			valueCountMap[name] = strconv.Itoa(len(sorted))
			if len(sorted) > 0 {
				valuesMap[name] = strings.Join(sorted, ",")
			}
		}
		rollupMap := map[string]any{
			"total":       strconv.Itoa(len(items)),
			"count":       countMap,
			"values":      valuesMap,
			"value_count": valueCountMap,
		}
		if firstReason != "" {
			rollupMap["first_reason"] = firstReason
		}
		m.rollup = rollupMap
		out = append(out, m)
	}
	return out
}

func hasForEachOverflow(items []matchRecord) bool {
	for _, it := range items {
		if it.left.problem == ReasonForEachOverflow {
			return true
		}
	}
	return false
}

func (r *run) dedupRollupItems(items []matchRecord, keyExpr rulepack.Expr) []matchRecord {
	type keyedItem struct {
		key  string
		item matchRecord
	}
	keyed := make([]keyedItem, 0, len(items))
	for _, it := range items {
		k, ok := evalExpr(keyExpr, decisionEnv(it), r.rc)
		if !ok {
			continue
		}
		keyed = append(keyed, keyedItem{key: k, item: it})
	}
	slices.SortStableFunc(keyed, func(a, b keyedItem) int { return cmp.Compare(a.key, b.key) })
	out := make([]matchRecord, 0, len(keyed))
	for i, ki := range keyed {
		if i > 0 && keyed[i-1].key == ki.key {
			continue
		}
		out = append(out, ki.item)
	}
	return out
}

func appendMatchFacts(dst []*Fact, m matchRecord, includeLeft bool) []*Fact {
	if includeLeft && m.left.fact != nil {
		dst = append(dst, m.left.fact)
	}
	if m.right != nil {
		dst = append(dst, m.right)
	}
	for _, f := range m.joins {
		if f != nil {
			dst = append(dst, f)
		}
	}
	return dst
}
