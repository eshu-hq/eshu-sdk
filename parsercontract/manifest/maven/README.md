# Maven Manifest Contract

Pure-Go Maven POM (`pom.xml`) project-coordinate extraction shared between
`eshu-parser` and Eshu core.

## Surface

- `ExtractPackageCoordinate(source []byte) string`: decodes a POM using
  `encoding/xml`, falls back to `<parent><groupId>` when top-level
  `<groupId>` is omitted, resolves local `<properties>` references, and
  returns the normalized lowercase `"groupId:artifactId"` coordinate (or `""`
  on invalid XML, missing coordinates, or unresolved property references).
