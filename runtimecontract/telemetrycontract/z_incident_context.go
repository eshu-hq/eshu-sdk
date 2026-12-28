// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package telemetrycontract

const (
	// SpanQueryIncidentContext wraps incident-context evidence reads from active
	// incident source facts.
	SpanQueryIncidentContext = "query.incident_context"
	// SpanQueryIncidentList wraps the fleet incident list read over
	// incidents_current.
	SpanQueryIncidentList = "query.incident_list"
	// SpanQueryPagerDutyServicesList wraps the fleet PagerDuty services list
	// read over pagerduty_entities_current.
	SpanQueryPagerDutyServicesList = "query.pagerduty_services"
	// SpanQueryPagerDutyEscalationPoliciesList wraps the fleet PagerDuty
	// escalation policies list read over pagerduty_entities_current.
	SpanQueryPagerDutyEscalationPoliciesList = "query.pagerduty_escalation_policies"
	// SpanQueryPagerDutyOnCallRead wraps the fleet PagerDuty on-call schedule
	// read over pagerduty_entities_current.
	SpanQueryPagerDutyOnCallRead = "query.pagerduty_oncall"
)
