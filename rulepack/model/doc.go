// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package model defines the candidate, evidence, and rejection-reason types
// shared across declarative correlation rule packs and evaluators.
//
// Validators here enforce the minimum identity contract a candidate or
// evidence atom must satisfy before downstream evaluation; callers must not
// bypass Validate when constructing fixtures.
package model
