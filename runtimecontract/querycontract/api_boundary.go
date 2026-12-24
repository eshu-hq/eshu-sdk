// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package querycontract

// CoreReadContractsVersion versions the core-owned read-contract set the
// eshu-api extraction consumes: the GraphQuery and ContentStore ports
// declared in ports.go (plus the related content models), and the Postgres
// ReadStore reader surface. Read runtimes display core truth; they never
// take direct table or queue handles. A breaking change to any named port
// must move this version in the same diff, keeping the API boundary
// explicit.
const CoreReadContractsVersion = "v0"
