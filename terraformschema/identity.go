// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import (
	"slices"
	"strings"
)

// identityKeyPatterns are the preferred identity attribute names, in order.
var identityKeyPatterns = []string{
	"name",
	"function_name",
	"bucket",
	"family",
	"queue_name",
	"topic_name",
	"cluster_identifier",
	"cluster_id",
	"cluster_name",
	"replication_group_id",
	"domain_name",
	"broker_name",
	"table_name",
	"repository_name",
	"project_name",
	"pipeline_name",
	"app_name",
	"service_name",
	"rule_name",
	"db_name",
	"creation_token",
	"instance_id",
}

// InferIdentityKeys picks the stable identity attributes of a resource. The
// first preferred name (name, function_name, bucket, ...) that is a string
// attribute wins alone; otherwise every string attribute ending in "_name" or
// "_identifier" is returned, sorted. Attributes that are sensitive or
// write-only, or that contain such attributes, are never identity keys. The
// result is nil when nothing qualifies.
func InferIdentityKeys(attributes map[string]AttributeSchema) []string {
	for _, pattern := range identityKeyPatterns {
		attr, ok := attributes[pattern]
		if ok && identityCandidate(attr) {
			return []string{pattern}
		}
	}
	var fallback []string
	for _, name := range sortedKeys(attributes) {
		if !identityCandidate(attributes[name]) {
			continue
		}
		if strings.HasSuffix(name, "_name") || strings.HasSuffix(name, "_identifier") {
			fallback = append(fallback, name)
		}
	}
	return fallback
}

func identityCandidate(attr AttributeSchema) bool {
	if attr.redacted() {
		return false
	}
	typeName, ok := attr.Type.(string)
	return ok && typeName == "string"
}

// mergeIdentityKeys appends keys not already present, preserving order.
func mergeIdentityKeys(dst, keys []string) []string {
	for _, k := range keys {
		if !slices.Contains(dst, k) {
			dst = append(dst, k)
		}
	}
	return dst
}
