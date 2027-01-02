// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collectorpack

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

var queryNameRE = regexp.MustCompile(`^[A-Za-z0-9_.\[\]-]{1,64}$`)

// maxBodyDepth bounds POST body template nesting.
const maxBodyDepth = 8

func (v *validator) endpointsAll() error {
	eps := v.p.Endpoints
	if len(eps) == 0 {
		return errors.New("endpoints must not be empty")
	}
	if len(eps) > v.p.Limits.MaxEndpoints {
		return fmt.Errorf("endpoints has %d entries, limits.max_endpoints is %d", len(eps), v.p.Limits.MaxEndpoints)
	}
	v.endpoints = map[string]Endpoint{}
	v.caches = map[string]bool{}
	scopeCursors := 0
	for i, ep := range eps {
		if !identPattern.MatchString(ep.ID) {
			return fmt.Errorf("endpoints[%d].id %q must match %s", i, ep.ID, identPattern)
		}
		if _, dup := v.endpoints[ep.ID]; dup {
			return fmt.Errorf("duplicate endpoint id %q", ep.ID)
		}
		v.endpoints[ep.ID] = ep
		if ep.ScopeCursor != nil {
			scopeCursors++
		}
		if lc := ep.LookupCache; lc != nil {
			if v.caches[lc.Name] {
				return fmt.Errorf("duplicate lookup_cache name %q", lc.Name)
			}
			v.caches[lc.Name] = true
		}
	}
	if scopeCursors > 1 {
		return errors.New("at most one endpoint may declare scope_cursor")
	}
	for _, ep := range eps {
		if err := v.endpoint(ep); err != nil {
			return fmt.Errorf("endpoint %q: %w", ep.ID, err)
		}
	}
	return nil
}

func (v *validator) endpoint(ep Endpoint) error {
	if !ep.Method.Valid() {
		return fmt.Errorf("method %q must be GET or POST", ep.Method)
	}
	if !ep.Format.Valid() {
		return fmt.Errorf("format %q must be json or yaml", ep.Format)
	}
	if !ep.ItemsMode.Valid() {
		return fmt.Errorf("items_mode %q must be array, map_entries, or single", ep.ItemsMode)
	}
	if ep.MaxRetries < 0 || ep.MaxRetries > HardMaxRetries {
		return fmt.Errorf("max_retries %d must be in [0, %d]", ep.MaxRetries, HardMaxRetries)
	}
	itemParam := ""
	if ep.Fanout != nil {
		itemParam = ep.Fanout.Param
	}
	checks := []func() error{
		func() error { return v.checkFanout(ep) },
		func() error { return checkEndpointPath(ep.Path, itemParam) },
		func() error { return checkQuery(ep.Query, itemParam) },
		func() error { return checkBody(ep, itemParam) },
		func() error { return checkEnvelope(ep.Envelope) },
		func() error { return checkItems(ep) },
		func() error { return checkPagination(ep) },
		func() error { return checkScopeCursor(ep.ScopeCursor) },
		func() error { return checkLookupCache(ep.LookupCache) },
		func() error { return checkDegrade(ep.Degrade) },
	}
	for _, check := range checks {
		if err := check(); err != nil {
			return err
		}
	}
	return nil
}

func checkEndpointPath(path, itemParam string) error {
	if len(path) > HardMaxTextLength || !pathRE.MatchString(path) || strings.Contains(path, "..") ||
		strings.Contains(path, "//") {
		return fmt.Errorf("path %q must be an absolute path without traversal", path)
	}
	if _, err := ExpandPath(path, func(string) (string, error) { return "x", nil }); err != nil {
		return fmt.Errorf("path: %w", err)
	}
	for _, param := range pathParams(path) {
		if param != itemParam {
			return fmt.Errorf("path placeholder {%s} is not the endpoint's fanout param", param)
		}
	}
	return nil
}

func checkQuery(query []QueryParam, itemParam string) error {
	if len(query) > HardMaxQueryParams {
		return fmt.Errorf("query exceeds %d params", HardMaxQueryParams)
	}
	for _, q := range query {
		if !queryNameRE.MatchString(q.Name) {
			return fmt.Errorf("query name %q must match %s", q.Name, queryNameRE)
		}
		if (q.Value == "") == (len(q.Values) == 0) {
			return fmt.Errorf("query %q needs exactly one of value or values", q.Name)
		}
		if len(q.Values) > HardMaxQueryParams {
			return fmt.Errorf("query %q exceeds %d values", q.Name, HardMaxQueryParams)
		}
		for _, value := range append([]string{q.Value}, q.Values...) {
			if err := checkTemplate(value, itemParam); err != nil {
				return fmt.Errorf("query %q: %w", q.Name, err)
			}
		}
	}
	return nil
}

func checkBody(ep Endpoint, itemParam string) error {
	if ep.Body == nil {
		return nil
	}
	if ep.Method != MethodPost {
		return errors.New("body is allowed only for POST")
	}
	if _, ok := ep.Body.(map[string]any); !ok {
		return errors.New("body must be a JSON object")
	}
	return walkBody(ep.Body, itemParam, 0)
}

func walkBody(node any, itemParam string, depth int) error {
	if depth > maxBodyDepth {
		return fmt.Errorf("body nesting exceeds %d levels", maxBodyDepth)
	}
	switch n := node.(type) {
	case map[string]any:
		for _, k := range slices.Sorted(maps.Keys(n)) {
			if err := walkBody(n[k], itemParam, depth+1); err != nil {
				return err
			}
		}
	case []any:
		for _, item := range n {
			if err := walkBody(item, itemParam, depth+1); err != nil {
				return err
			}
		}
	case string:
		if err := checkTemplate(n, itemParam); err != nil {
			return fmt.Errorf("body: %w", err)
		}
	case nil, bool, int, int64, float64:
	default:
		return fmt.Errorf("body holds unsupported value type %T", node)
	}
	return nil
}

func checkPathField(field, path string, required bool) error {
	if path == "" && !required {
		return nil
	}
	if !ValidFieldPath(path) {
		return fmt.Errorf("%s %q must be a dotted path of at most %d segments", field, path, HardMaxPathSegments)
	}
	return nil
}

func checkEnvelope(e *EnvelopeSpec) error {
	if e == nil {
		return nil
	}
	if e.StatusField == "" && e.ErrorField == "" {
		return errors.New("envelope needs status_field or error_field")
	}
	if (e.StatusField == "") != (e.SuccessValue == "") {
		return errors.New("envelope.status_field and envelope.success_value go together")
	}
	return errors.Join(
		checkPathField("envelope.status_field", e.StatusField, false),
		checkPathField("envelope.error_field", e.ErrorField, false),
	)
}

func checkItems(ep Endpoint) error {
	if err := checkPathField("items_path", ep.ItemsPath, false); err != nil {
		return err
	}
	if len(ep.Unwind) > HardMaxUnwindDepth {
		return fmt.Errorf("unwind exceeds %d steps", HardMaxUnwindDepth)
	}
	for i, step := range ep.Unwind {
		if err := checkPathField(fmt.Sprintf("unwind[%d].path", i), step.Path, true); err != nil {
			return err
		}
		for _, key := range slices.Sorted(maps.Keys(step.CarryKeys)) {
			if !identPattern.MatchString(key) {
				return fmt.Errorf("unwind[%d].carry_keys key %q must match %s", i, key, identPattern)
			}
			if err := checkPathField("unwind carry_keys path", step.CarryKeys[key], true); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkScopeCursor(sc *ScopeCursorSpec) error {
	if sc == nil {
		return nil
	}
	if !sc.Strategy.Valid() {
		return fmt.Errorf("scope_cursor.strategy %q is not max_rfc3339, max_lex, or last_value", sc.Strategy)
	}
	return checkPathField("scope_cursor.field", sc.Field, true)
}

func checkLookupCache(lc *LookupCacheSpec) error {
	if lc == nil {
		return nil
	}
	if !identPattern.MatchString(lc.Name) {
		return fmt.Errorf("lookup_cache.name %q must match %s", lc.Name, identPattern)
	}
	return errors.Join(
		checkPathField("lookup_cache.key_path", lc.KeyPath, true),
		checkPathField("lookup_cache.value_path", lc.ValuePath, true),
	)
}

func (v *validator) checkFanout(ep Endpoint) error {
	fo := ep.Fanout
	if fo == nil {
		return nil
	}
	if !identPattern.MatchString(fo.Param) {
		return fmt.Errorf("fanout.param %q must match %s", fo.Param, identPattern)
	}
	if (fo.FromEndpoint == "") == (fo.FromConfig == "") {
		return errors.New("fanout needs exactly one of from_endpoint or from_config")
	}
	if fo.FromEndpoint != "" {
		parent, ok := v.endpoints[fo.FromEndpoint]
		switch {
		case !ok:
			return fmt.Errorf("fanout.from_endpoint %q is not a declared endpoint", fo.FromEndpoint)
		case fo.FromEndpoint == ep.ID:
			return errors.New("fanout.from_endpoint must not be the endpoint itself")
		case parent.Fanout != nil:
			return fmt.Errorf("fanout.from_endpoint %q itself fans out; fan-out is one level deep", fo.FromEndpoint)
		}
		if err := checkPathField("fanout.item_path", fo.ItemPath, true); err != nil {
			return err
		}
	} else {
		if !identPattern.MatchString(fo.FromConfig) {
			return fmt.Errorf("fanout.from_config %q must match %s", fo.FromConfig, identPattern)
		}
		if fo.ItemPath != "" {
			return errors.New("fanout.item_path is only valid with from_endpoint")
		}
	}
	if fo.Concurrency < 0 || fo.Concurrency > HardMaxFanoutConcurrency {
		return fmt.Errorf("fanout.concurrency %d must be in [0, %d]", fo.Concurrency, HardMaxFanoutConcurrency)
	}
	if r := *fo.DeadlineRatio; !(r > 0 && r <= MaxDeadlineRatio) {
		return fmt.Errorf("fanout.deadline_ratio %v must be in (0, %v]", r, MaxDeadlineRatio)
	}
	if !fanoutParamUsed(ep) {
		return fmt.Errorf("fanout.param %q is not used by path, query, or body", fo.Param)
	}
	return nil
}

func fanoutParamUsed(ep Endpoint) bool {
	param := ep.Fanout.Param
	if slices.Contains(pathParams(ep.Path), param) {
		return true
	}
	for _, q := range ep.Query {
		for _, value := range append([]string{q.Value}, q.Values...) {
			if usesItemParam(value, param) {
				return true
			}
		}
	}
	return bodyUsesParam(ep.Body, param)
}

func bodyUsesParam(node any, param string) bool {
	switch n := node.(type) {
	case map[string]any:
		for _, child := range n {
			if bodyUsesParam(child, param) {
				return true
			}
		}
	case []any:
		for _, child := range n {
			if bodyUsesParam(child, param) {
				return true
			}
		}
	case string:
		return usesItemParam(n, param)
	}
	return false
}

func checkDegrade(rules []DegradeRule) error {
	if len(rules) > HardMaxDegradeRules {
		return fmt.Errorf("degrade exceeds %d rules", HardMaxDegradeRules)
	}
	seen := map[int]bool{}
	for _, r := range rules {
		if r.Status < 400 || r.Status > 599 {
			return fmt.Errorf("degrade status %d must be in [400, 599]", r.Status)
		}
		if seen[r.Status] {
			return fmt.Errorf("duplicate degrade status %d", r.Status)
		}
		seen[r.Status] = true
		if !r.Warning.Degradable() {
			return fmt.Errorf("degrade warning %q is not a degrade warning kind", r.Warning)
		}
	}
	return nil
}
