// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package schemagen

import (
	cloudv1 "github.com/eshu-hq/eshu-sdk/factschema/cloud/v1"
)

// CloudResourceSchemaID is the checked-in JSON Schema $id for the
// schema-version-1 "cloud.resource" payload.
const CloudResourceSchemaID = schemaBaseID + "cloud/v1/resource.schema.json"

// CloudResourceSchema returns the JSON Schema bytes for cloudv1.Resource.
func CloudResourceSchema() ([]byte, error) {
	return reflectSchema(CloudResourceSchemaID, "Eshu cloud.resource Payload (schema version 1)", &cloudv1.Resource{})
}

// CloudRelationshipSchemaID is the checked-in JSON Schema $id for the
// schema-version-1 "cloud.relationship" payload.
const CloudRelationshipSchemaID = schemaBaseID + "cloud/v1/relationship.schema.json"

// CloudRelationshipSchema returns the JSON Schema bytes for
// cloudv1.Relationship.
func CloudRelationshipSchema() ([]byte, error) {
	return reflectSchema(CloudRelationshipSchemaID, "Eshu cloud.relationship Payload (schema version 1)", &cloudv1.Relationship{})
}

// CloudDNSRecordSchemaID is the checked-in JSON Schema $id for the
// schema-version-1 "cloud.dns_record" payload.
const CloudDNSRecordSchemaID = schemaBaseID + "cloud/v1/dns_record.schema.json"

// CloudDNSRecordSchema returns the JSON Schema bytes for cloudv1.DNSRecord.
func CloudDNSRecordSchema() ([]byte, error) {
	return reflectSchema(CloudDNSRecordSchemaID, "Eshu cloud.dns_record Payload (schema version 1)", &cloudv1.DNSRecord{})
}

// CloudTagObservationSchemaID is the checked-in JSON Schema $id for the
// schema-version-1 "cloud.tag_observation" payload.
const CloudTagObservationSchemaID = schemaBaseID + "cloud/v1/tag_observation.schema.json"

// CloudTagObservationSchema returns the JSON Schema bytes for
// cloudv1.TagObservation.
func CloudTagObservationSchema() ([]byte, error) {
	return reflectSchema(CloudTagObservationSchemaID, "Eshu cloud.tag_observation Payload (schema version 1)", &cloudv1.TagObservation{})
}

// CloudWarningSchemaID is the checked-in JSON Schema $id for the
// schema-version-1 "cloud.warning" payload.
const CloudWarningSchemaID = schemaBaseID + "cloud/v1/warning.schema.json"

// CloudWarningSchema returns the JSON Schema bytes for cloudv1.Warning.
func CloudWarningSchema() ([]byte, error) {
	return reflectSchema(CloudWarningSchemaID, "Eshu cloud.warning Payload (schema version 1)", &cloudv1.Warning{})
}
