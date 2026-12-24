// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	ociregistryv1 "github.com/eshu-hq/eshu-sdk/factschema/ociregistry/v1"
)

func Example() {
	obs := ociregistryv1.TagObservation{
		RepositoryID:   "ghcr.io/example/api",
		Tag:            "v1.4.2",
		ResolvedDigest: "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
	}

	raw, err := json.Marshal(obs)
	if err != nil {
		panic(err)
	}
	var decoded ociregistryv1.TagObservation
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("repo=%s tag=%s known_warning=%t\n",
		decoded.RepositoryID,
		decoded.Tag,
		ociregistryv1.IsKnownWarningCode(ociregistryv1.WarningCodeUnsupportedReferrersAPI),
	)
	// Output:
	// repo=ghcr.io/example/api tag=v1.4.2 known_warning=true
}
