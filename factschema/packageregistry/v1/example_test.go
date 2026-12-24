// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	pkgv1 "github.com/eshu-hq/eshu-sdk/factschema/packageregistry/v1"
)

func Example() {
	ecosystem := "golang"
	pkg := pkgv1.Package{
		PackageID: "pkg:golang/github.com/example/lib",
		Ecosystem: &ecosystem,
	}

	raw, err := json.Marshal(pkg)
	if err != nil {
		panic(err)
	}
	var decoded pkgv1.Package
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("id=%s ecosystem=%s\n", decoded.PackageID, *decoded.Ecosystem)
	// Output:
	// id=pkg:golang/github.com/example/lib ecosystem=golang
}
