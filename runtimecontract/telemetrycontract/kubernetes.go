// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package telemetrycontract

const (
	// SpanQueryKubernetesCorrelations wraps reducer-owned Kubernetes workload
	// ownership and drift correlation reads from durable facts.
	SpanQueryKubernetesCorrelations = "query.kubernetes_correlations"
	// SpanQueryKubernetesResources wraps the fleet live Kubernetes resource
	// list read over kubernetes_live_objects_current.
	SpanQueryKubernetesResources = "query.kubernetes_resources"
	// SpanQueryKubernetesResourceSummary wraps the grouped live Kubernetes
	// resource count and freshness read.
	SpanQueryKubernetesResourceSummary = "query.kubernetes_resource_summary"
	// SpanQueryKubernetesTopology wraps the bounded live Kubernetes topology
	// read: the Postgres anchor plus the Neo4j neighborhood sections.
	SpanQueryKubernetesTopology = "query.kubernetes_topology"
)
