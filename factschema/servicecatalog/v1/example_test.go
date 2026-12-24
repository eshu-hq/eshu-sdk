// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	servicecatalogv1 "github.com/eshu-hq/eshu-sdk/factschema/servicecatalog/v1"
)

func Example() {
	provider := "backstage"
	repoID := "github.com/example/checkout"
	link := servicecatalogv1.RepositoryLink{
		EntityRef:    "component:default/checkout",
		Provider:     &provider,
		RepositoryID: &repoID,
	}

	raw, err := json.Marshal(link)
	if err != nil {
		panic(err)
	}
	var decoded servicecatalogv1.RepositoryLink
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("entity=%s repo=%s\n", decoded.EntityRef, *decoded.RepositoryID)
	// Output:
	// entity=component:default/checkout repo=github.com/example/checkout
}
