// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"reflect"
	"testing"

	v1 "github.com/eshu-hq/eshu-sdk/factschema/kuberneteslive/v1"
)

func TestGitOpsApplicationJSONRoundTrip(t *testing.T) {
	t.Parallel()

	destName := "spoke-prod"
	destClusterID := "eks-spoke-prod"
	orig := v1.GitOpsApplication{
		ObjectID:             "argocd-app:hub:argocd:orders",
		DestinationName:      &destName,
		DestinationClusterID: &destClusterID,
		SourceRepoURLs:       []string{"https://github.com/example/charts", "https://github.com/example/orders-values"},
		Sources: []v1.GitOpsSource{
			{
				RepoURL:        "https://github.com/example/charts",
				Chart:          "orders-service",
				TargetRevision: "1.2.3",
			},
			{
				RepoURL:        "https://github.com/example/orders-values",
				Path:           "envs/prod",
				TargetRevision: "main",
				Ref:            "values",
			},
		},
	}

	raw, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var decoded v1.GitOpsApplication
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if !reflect.DeepEqual(decoded, orig) {
		t.Fatalf("round-trip mismatch:\n got: %+v\nwant: %+v", decoded, orig)
	}
}

func TestGitOpsApplicationOmitsEmptyOptionalFields(t *testing.T) {
	t.Parallel()

	raw, err := json.Marshal(v1.GitOpsApplication{ObjectID: "argocd-app:hub:argocd:minimal"})
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	for _, key := range []string{"sources", "source_repo_urls", "destination_name", "destination_cluster_id"} {
		if _, exists := fields[key]; exists {
			t.Errorf("minimal GitOpsApplication emitted unexpected key %q in %s", key, string(raw))
		}
	}
}
