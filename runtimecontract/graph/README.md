# graph (read-side leaf)

Ported from Eshu core `go/internal/graph` (`cypher.go`, `entity.go`,
`schema_infra_search_key.go` minus the DDL builder, and the constraint
label sets from `schema_tables.go` / `schema_id_constraint.go`).

Query code (`internal/query/infra/fulltext`, `internal/query/entity`)
consumes `InfraSearchKey*`, `HasUIDUniquenessConstraint`,
`HasIDUniquenessConstraint`, and the label enumerations from this
package. Schema DDL and writers remain core-owned; see `doc.go`.
