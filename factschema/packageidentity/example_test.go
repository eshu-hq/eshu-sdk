// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package packageidentity_test

import (
	"fmt"

	"github.com/eshu-hq/eshu-sdk/factschema/packageidentity"
)

func Example() {
	eco := packageidentity.NormalizeEcosystem(packageidentity.Ecosystem("python"))
	id, err := packageidentity.Normalize(packageidentity.RawIdentity{
		Ecosystem: eco,
		Registry:  packageidentity.DefaultRegistry(eco),
		RawName:   "Friendly_Bard",
		Version:   "1.2.3",
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("ecosystem=%s package_id=%s purl=%s\n", id.Ecosystem, id.PackageID, id.PURL)
	// Output:
	// ecosystem=pypi package_id=pypi://pypi.org/simple/friendly-bard purl=pkg:pypi/friendly-bard@1.2.3
}
