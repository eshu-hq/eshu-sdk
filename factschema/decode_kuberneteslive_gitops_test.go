// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package factschema

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/eshu-hq/eshu-sdk/factschema/fixturepack"
	kuberneteslivev1 "github.com/eshu-hq/eshu-sdk/factschema/kuberneteslive/v1"
)

func TestDecodeKubernetesLiveGitOpsApplication_LegacyPayloadWithoutMultiSourceFields(t *testing.T) {
	t.Parallel()

	legacy, ok := fixturepack.ValidPayload(FactKindKubernetesLiveGitOpsApplication)
	if !ok {
		t.Fatalf("fixturepack.ValidPayload(%q) ok = false, want true", FactKindKubernetesLiveGitOpsApplication)
	}
	for _, key := range []string{"sources", "source_repo_urls", "destination_name", "destination_cluster_id"} {
		if _, present := legacy[key]; present {
			t.Fatalf("legacy fixture payload carries %q; it must stay the pre-field bytes", key)
		}
	}
	got, err := DecodeKubernetesLiveGitOpsApplication(cloudflareEnvelope(FactKindKubernetesLiveGitOpsApplication, "1.0.0", legacy))
	if err != nil {
		t.Fatalf("DecodeKubernetesLiveGitOpsApplication(legacy) error = %v, want nil", err)
	}
	if len(got.Sources) != 0 || len(got.SourceRepoURLs) != 0 || got.DestinationName != nil || got.DestinationClusterID != nil {
		t.Fatalf("legacy decode populated new optional fields: %+v", got)
	}
}

func TestDecodeKubernetesLiveGitOpsApplication_MultiSourcePayload(t *testing.T) {
	t.Parallel()

	want := kuberneteslivev1.GitOpsApplication{
		ObjectID:             "kube-obj:demo-cluster:argoproj.io-v1alpha1-applications:argocd:checkout:bb06",
		ClusterID:            klStr("demo-cluster"),
		Namespace:            klStr("argocd"),
		Name:                 klStr("checkout"),
		ControllerKind:       klStr("argocd"),
		RepoURL:              klStr("https://github.com/example/deploy.git"),
		DestinationServer:    klStr("https://kubernetes.default.svc"),
		DestinationNamespace: klStr("payments"),
		DestinationName:      klStr("in-cluster"),
		DestinationClusterID: klStr("demo-cluster"),
		Sources: []kuberneteslivev1.GitOpsSource{
			{RepoURL: "https://github.com/example/deploy.git", Path: "apps/checkout", TargetRevision: "main"},
			{RepoURL: "https://charts.example.com", Chart: "checkout", TargetRevision: "1.2.3", Ref: "values"},
		},
		SourceRepoURLs: []string{"https://github.com/example/deploy.git", "https://charts.example.com"},
	}
	assertCloudflareRoundTrip(t, FactKindKubernetesLiveGitOpsApplication, want, EncodeKubernetesLiveGitOpsApplication, DecodeKubernetesLiveGitOpsApplication)

	// Also decode the raw wire map so the JSON key names are pinned, not only
	// the Go field names.
	wire := map[string]any{
		"object_id":              want.ObjectID,
		"destination_name":       "in-cluster",
		"destination_cluster_id": "demo-cluster",
		"sources": []any{
			map[string]any{"repo_url": "https://github.com/example/deploy.git", "path": "apps/checkout", "target_revision": "main"},
			map[string]any{"repo_url": "https://charts.example.com", "chart": "checkout", "target_revision": "1.2.3", "ref": "values"},
		},
		"source_repo_urls": []any{"https://github.com/example/deploy.git", "https://charts.example.com"},
	}
	got, err := DecodeKubernetesLiveGitOpsApplication(cloudflareEnvelope(FactKindKubernetesLiveGitOpsApplication, "1.0.0", wire))
	if err != nil {
		t.Fatalf("DecodeKubernetesLiveGitOpsApplication(wire) error = %v, want nil", err)
	}
	if !reflect.DeepEqual(got.Sources, want.Sources) {
		t.Fatalf("Sources = %+v, want %+v", got.Sources, want.Sources)
	}
	if !slices.Equal(got.SourceRepoURLs, want.SourceRepoURLs) {
		t.Fatalf("SourceRepoURLs = %v, want %v", got.SourceRepoURLs, want.SourceRepoURLs)
	}
	if got.DestinationName == nil || *got.DestinationName != "in-cluster" {
		t.Fatalf("DestinationName = %v, want in-cluster", got.DestinationName)
	}
	if got.DestinationClusterID == nil || *got.DestinationClusterID != "demo-cluster" {
		t.Fatalf("DestinationClusterID = %v, want demo-cluster", got.DestinationClusterID)
	}
}

func TestKubernetesLiveGitOpsApplicationSchema_MultiSourceFieldsOptional(t *testing.T) {
	t.Parallel()

	raw, ok := SchemaBytes(FactKindKubernetesLiveGitOpsApplication)
	if !ok {
		t.Fatalf("SchemaBytes(%q) ok = false, want true", FactKindKubernetesLiveGitOpsApplication)
	}
	var schema struct {
		Properties map[string]struct {
			Type  json.RawMessage `json:"type"`
			Items struct {
				Properties map[string]json.RawMessage `json:"properties"`
				Required   []string                   `json:"required"`
			} `json:"items"`
		} `json:"properties"`
		Required []string `json:"required"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("json.Unmarshal(schema): %v", err)
	}
	if want := []string{"object_id"}; !slices.Equal(schema.Required, want) {
		t.Fatalf("required = %v, want %v (all new fields stay optional)", schema.Required, want)
	}
	for _, name := range []string{"sources", "source_repo_urls", "destination_name", "destination_cluster_id"} {
		if _, present := schema.Properties[name]; !present {
			t.Fatalf("schema properties missing %q", name)
		}
	}
	for _, name := range []string{"repo_url", "path", "chart", "target_revision", "ref"} {
		if _, present := schema.Properties["sources"].Items.Properties[name]; !present {
			t.Fatalf("sources[] items missing %q", name)
		}
	}
	if len(schema.Properties["sources"].Items.Required) != 0 {
		t.Fatalf("sources[] required = %v, want none (every GitOpsSource field is optional)", schema.Properties["sources"].Items.Required)
	}
}
