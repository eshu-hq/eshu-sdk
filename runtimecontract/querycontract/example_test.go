// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package querycontract_test

import (
	"fmt"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/querycontract"
)

func Example() {
	querycontract.RegisterCapabilities(querycontract.CapabilityRegistration{
		Capability: "example.read",
		Support:    querycontract.HardcodedSecretSupport(),
	})
	truth := querycontract.BuildTruthEnvelope(
		querycontract.ProfileProduction, "example.read",
		querycontract.TruthBasisAuthoritativeGraph, "served from graph")
	fmt.Println(querycontract.CoreReadContractsVersion, querycontract.EnvelopeMIMEType,
		truth.Level, truth.Basis, querycontract.CapabilityUnsupported(querycontract.ProfileProduction, "example.read"))
	// Output:
	// v0 application/eshu.envelope+json derived authoritative_graph false
}
