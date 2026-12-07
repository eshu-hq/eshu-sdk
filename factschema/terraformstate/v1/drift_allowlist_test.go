// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1

import (
	"reflect"
	"strings"
	"testing"
)

// TestDriftAllowlistContent locks the allowlist surface the host classifier
// and the extracted satellites share. Any addition or removal changes what
// drift can fire and what satellites may emit, so it must be a deliberate,
// reviewed edit to this table — not a silent drift of the map.
func TestDriftAllowlistContent(t *testing.T) {
	t.Parallel()

	want := map[string][]string{
		"aws_s3_bucket": {
			"versioning.enabled",
			"acl",
			"server_side_encryption_configuration.rule.apply_server_side_encryption_by_default.sse_algorithm",
		},
		"aws_instance": {
			"instance_type",
			"ami",
		},
		"aws_db_instance": {
			"engine",
			"engine_version",
			"instance_class",
		},
		"aws_lambda_function": {
			"runtime",
			"handler",
			"memory_size",
			"timeout",
		},
		"aws_iam_role": {
			"assume_role_policy",
		},
		"aws_iam_policy": {
			"policy",
		},
		"aws_iam_role_policy_attachment": {
			"policy_arn",
		},
		"aws_autoscaling_group": {
			"arn",
			"desired_capacity",
			"health_check_type",
			"launch_template",
			"max_size",
			"min_size",
			"name",
			"name_prefix",
			"tags",
			"target_group_arns",
			"vpc_zone_identifier",
		},
		"aws_launch_template": {
			"arn",
			"default_version",
			"iam_instance_profile",
			"id",
			"image_id",
			"instance_type",
			"latest_version",
			"metadata_options",
			"name",
			"name_prefix",
			"tags",
			"vpc_security_group_ids",
		},
		"aws_lb": {
			"access_logs",
			"arn",
			"dns_name",
			"drop_invalid_header_fields",
			"id",
			"internal",
			"load_balancer_type",
			"name",
			"name_prefix",
			"security_groups",
			"subnets",
			"tags",
		},
		"aws_lb_target_group": {
			"arn",
			"id",
			"name",
			"name_prefix",
			"port",
			"protocol",
			"tags",
			"target_type",
			"vpc_id",
		},
		"aws_lb_listener_rule": {
			"action",
			"arn",
			"condition",
			"id",
			"listener_arn",
			"priority",
			"tags",
		},
		"aws_wafv2_web_acl": {
			"arn",
			"default_action",
			"id",
			"name",
			"scope",
			"tags",
			"visibility_config",
		},
		"aws_opensearch_domain": {
			"advanced_security_options",
			"arn",
			"domain_endpoint_options",
			"domain_id",
			"domain_name",
			"encrypt_at_rest",
			"engine_version",
			"node_to_node_encryption",
			"tags",
			"vpc_options",
		},
		"data.aws_lb_target_group": {
			"arn",
			"id",
			"name",
			"port",
			"protocol",
			"tags",
			"target_type",
			"vpc_id",
		},
	}
	if !reflect.DeepEqual(driftAttributeAllowlist, want) {
		t.Fatalf("driftAttributeAllowlist = %#v, want %#v", driftAttributeAllowlist, want)
	}
	if got := DriftAllowlistResourceTypes(); !reflect.DeepEqual(got, []string{
		"aws_autoscaling_group",
		"aws_db_instance",
		"aws_iam_policy",
		"aws_iam_role",
		"aws_iam_role_policy_attachment",
		"aws_instance",
		"aws_lambda_function",
		"aws_launch_template",
		"aws_lb",
		"aws_lb_listener_rule",
		"aws_lb_target_group",
		"aws_opensearch_domain",
		"aws_s3_bucket",
		"aws_wafv2_web_acl",
		"data.aws_lb_target_group",
	}) {
		t.Fatalf("DriftAllowlistResourceTypes() = %v, want sorted coverage", got)
	}
	if got := DriftAllowlistFor("aws_made_up_thing"); got != nil {
		t.Fatalf("DriftAllowlistFor(unknown) = %v, want nil", got)
	}
	for resourceType := range want {
		got := DriftAllowlistFor(resourceType)
		if !reflect.DeepEqual(got, want[resourceType]) {
			t.Fatalf("DriftAllowlistFor(%q) = %v, want %v", resourceType, got, want[resourceType])
		}
		got[0] = "mutated"
		if driftAttributeAllowlist[resourceType][0] == "mutated" {
			t.Fatalf("DriftAllowlistFor(%q) must return a copy: caller mutated the shared table", resourceType)
		}
	}
}

// TestDriftAllowlistExcludesSecretKeys ensures sensitive Terraform state keys
// (such as launch-template user_data or OpenSearch master credentials) never
// enter any drift allowlist entry.
func TestDriftAllowlistExcludesSecretKeys(t *testing.T) {
	t.Parallel()

	forbiddenTokens := []string{
		"user_data",
		"master_user_password",
		"master_user_options",
		"password",
		"secret",
		"token",
		"private_key",
	}
	for _, resourceType := range DriftAllowlistResourceTypes() {
		for _, attr := range DriftAllowlistFor(resourceType) {
			lower := strings.ToLower(attr)
			for _, forbidden := range forbiddenTokens {
				if strings.Contains(lower, forbidden) {
					t.Errorf("drift allowlist %q contains forbidden secret-like attribute %q (matched %q)", resourceType, attr, forbidden)
				}
			}
		}
	}
}
