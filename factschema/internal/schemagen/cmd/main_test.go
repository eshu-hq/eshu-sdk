// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestModuleRootContainsCloudflareSchemas(t *testing.T) {
	t.Parallel()

	root, err := moduleRootDir()
	if err != nil {
		t.Fatalf("moduleRootDir() error = %v", err)
	}

	want := []string{
		"cloudflare_zone.v1.schema.json",
		"cloudflare_dns_record.v1.schema.json",
		"cloudflare_waf_ruleset.v1.schema.json",
		"cloudflare_edge_rule.v1.schema.json",
		"cloudflare_zero_trust_tunnel.v1.schema.json",
		"cloudflare_access_app.v1.schema.json",
		"cloudflare_logpush_job.v1.schema.json",
		"cloudflare_collection_warning.v1.schema.json",
	}

	for _, name := range want {
		path := filepath.Join(root, "schema", name)
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("expected generated schema %s: %v", path, err)
			continue
		}
		if info.Size() == 0 {
			t.Errorf("generated schema %s is empty", path)
		}
	}
}

func TestModuleRootContainsAWSServiceAttemptSchema(t *testing.T) {
	t.Parallel()

	root, err := moduleRootDir()
	if err != nil {
		t.Fatalf("moduleRootDir() error = %v", err)
	}

	path := filepath.Join(root, "schema", "aws_service_attempt.v1.schema.json")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("expected generated schema %s: %v", path, err)
	}
	if info.Size() == 0 {
		t.Errorf("generated schema %s is empty", path)
	}
}

func TestModuleRootContainsAWSCloudTrailActivitySummarySchema(t *testing.T) {
	t.Parallel()

	root, err := moduleRootDir()
	if err != nil {
		t.Fatalf("moduleRootDir() error = %v", err)
	}

	path := filepath.Join(root, "schema", "aws_cloudtrail_activity_summary.v1.schema.json")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("expected generated schema %s: %v", path, err)
	}
	if info.Size() == 0 {
		t.Errorf("generated schema %s is empty", path)
	}
}

func TestModuleRootContainsAWSSSMHostSchemas(t *testing.T) {
	t.Parallel()

	root, err := moduleRootDir()
	if err != nil {
		t.Fatalf("moduleRootDir() error = %v", err)
	}

	for _, name := range []string{
		"aws_ssm_host_application.v1.schema.json",
		"aws_ssm_host_platform.v1.schema.json",
	} {
		path := filepath.Join(root, "schema", name)
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("expected generated schema %s: %v", path, err)
			continue
		}
		if info.Size() == 0 {
			t.Errorf("generated schema %s is empty", path)
		}
	}
}

func TestModuleRootContainsKubernetesLiveSchemas(t *testing.T) {
	t.Parallel()

	root, err := moduleRootDir()
	if err != nil {
		t.Fatalf("moduleRootDir() error = %v", err)
	}

	want := []string{
		"kubernetes_live.pod_template.v1.schema.json",
		"kubernetes_live.service.v1.schema.json",
		"kubernetes_live.ingress.v1.schema.json",
		"kubernetes_live.node.v1.schema.json",
		"kubernetes_live.persistent_volume_claim.v1.schema.json",
		"kubernetes_live.persistent_volume.v1.schema.json",
		"kubernetes_live.config_map_metadata.v1.schema.json",
		"kubernetes_live.secret_metadata.v1.schema.json",
		"kubernetes_live.network_policy.v1.schema.json",
		"kubernetes_live.hpa.v1.schema.json",
		"kubernetes_live.pdb.v1.schema.json",
		"kubernetes_live.external_secret.v1.schema.json",
		"kubernetes_live.gateway_route.v1.schema.json",
		"kubernetes_live.gitops_application.v1.schema.json",
		"kubernetes_live.platform_resource.v1.schema.json",
	}

	for _, name := range want {
		path := filepath.Join(root, "schema", name)
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("expected generated schema %s: %v", path, err)
			continue
		}
		if info.Size() == 0 {
			t.Errorf("generated schema %s is empty", path)
		}
	}
}

func TestModuleRootContainsSecurityFindingSchema(t *testing.T) {
	t.Parallel()

	root, err := moduleRootDir()
	if err != nil {
		t.Fatalf("moduleRootDir() error = %v", err)
	}

	want := []string{
		"cloud_security_finding.v1.schema.json",
		"cloud_resource_vulnerability_posture.v1.schema.json",
		"cloud_trusted_advisor_check.v1.schema.json",
		"cloud_trusted_advisor_resource.v1.schema.json",
	}

	for _, name := range want {
		path := filepath.Join(root, "schema", name)
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("expected generated schema %s: %v", path, err)
			continue
		}
		if info.Size() == 0 {
			t.Errorf("generated schema %s is empty", path)
		}
	}
}

func TestModuleRootContainsObservabilityAndIncidentV1NewSchemas(t *testing.T) {
	t.Parallel()

	root, err := moduleRootDir()
	if err != nil {
		t.Fatalf("moduleRootDir() error = %v", err)
	}

	want := []string{
		"observability.contact_point.v1.schema.json",
		"observability.active_alert.v1.schema.json",
		"observability.service_graph_edge.v1.schema.json",
		"incident_routing.observed_pagerduty_escalation_policy.v1.schema.json",
		"incident_routing.observed_pagerduty_schedule.v1.schema.json",
		"incident_routing.observed_pagerduty_service_dependency.v1.schema.json",
		"incident.alert.v1.schema.json",
	}

	for _, name := range want {
		path := filepath.Join(root, "schema", name)
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("expected generated schema %s: %v", path, err)
			continue
		}
		if info.Size() == 0 {
			t.Errorf("generated schema %s is empty", path)
		}
	}
}

func TestModuleRootContainsSupplyChainSchemas(t *testing.T) {
	t.Parallel()

	root, err := moduleRootDir()
	if err != nil {
		t.Fatalf("moduleRootDir() error = %v", err)
	}

	want := []string{
		"security_alert.code_scanning_alert.v1.schema.json",
		"security_alert.secret_scanning_alert.v1.schema.json",
		"security_alert.scanning_coverage.v1.schema.json",
		"vulnerability.changed_name.v1.schema.json",
	}

	for _, name := range want {
		path := filepath.Join(root, "schema", name)
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("expected generated schema %s: %v", path, err)
			continue
		}
		if info.Size() == 0 {
			t.Errorf("generated schema %s is empty", path)
		}
	}
}

func TestModuleRootContainsCanonicalCloudAndIncidentRoutingSchemas(t *testing.T) {
	t.Parallel()

	root, err := moduleRootDir()
	if err != nil {
		t.Fatalf("moduleRootDir() error = %v", err)
	}

	want := []string{
		"cloud.resource.v1.schema.json",
		"cloud.relationship.v1.schema.json",
		"cloud.dns_record.v1.schema.json",
		"cloud.tag_observation.v1.schema.json",
		"cloud.warning.v1.schema.json",
		"incident_routing.observed_service.v1.schema.json",
		"incident_routing.observed_integration.v1.schema.json",
		"incident_routing.observed_escalation_policy.v1.schema.json",
		"incident_routing.observed_schedule.v1.schema.json",
		"incident_routing.observed_service_dependency.v1.schema.json",
	}

	for _, name := range want {
		path := filepath.Join(root, "schema", name)
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("expected generated schema %s: %v", path, err)
			continue
		}
		if info.Size() == 0 {
			t.Errorf("generated schema %s is empty", path)
		}
	}
}
