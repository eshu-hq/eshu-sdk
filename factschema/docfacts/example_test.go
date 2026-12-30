// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package docfacts_test

import (
	"fmt"
	"time"

	"github.com/eshu-hq/eshu-sdk/factschema/docfacts"
)

func Example() {
	document := docfacts.DocumentPayload{
		SourceID: "s", DocumentID: "d", ExternalID: "e", RevisionID: "r",
		Title: "Runbook",
	}
	payload, err := docfacts.EncodeDocument(document)
	if err != nil {
		panic(err)
	}

	envelope := docfacts.Envelope{
		ScopeID:          "scope-1",
		GenerationID:     "gen-1",
		FactKind:         docfacts.DocumentFactKind,
		StableFactKey:    docfacts.DocumentStableID(document),
		SchemaVersion:    docfacts.FactSchemaVersion,
		SourceConfidence: docfacts.SourceConfidenceObserved,
		ObservedAt:       time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC),
		Payload:          payload,
		SourceRef: docfacts.Ref{
			SourceSystem: "document_import", ScopeID: "scope-1",
			GenerationID: "gen-1", FactKey: docfacts.DocumentStableID(document),
		},
	}

	fmt.Println(envelope.FactKind, envelope.SchemaVersion)
	fmt.Println(envelope.StableFactKey)
	fmt.Println(envelope.ScopeGenerationKey(), payload["title"])
	fmt.Println(docfacts.ValidSourceConfidence(envelope.SourceConfidence),
		docfacts.ValidSourceConfidence(docfacts.SourceConfidenceUnknown))
	// Output:
	// documentation_document 1.0.0
	// 2bce7c3c81d83463003f0c078f3c6d7ca394a689a03979b2c0d710489c70c6b2
	// scope-1:gen-1 Runbook
	// true false
}
