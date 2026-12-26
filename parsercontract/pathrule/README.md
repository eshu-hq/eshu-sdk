# Path Rules

Pure-Go repository-relative path classification rules shared between
`eshu-parser` and Eshu core storage/relationship readers.

## Surface

- `FixtureDirPattern`, `InFixtureDir`: ASCII-exact RE2 / POSIX ERE pattern
  matching `test`, `tests`, `fixtures`, `testdata`, or `examples` whole
  directory segments.
- `IsExcludedYAMLPath`: identifies non-Ansible YAML file conventions
  (Helm charts/values/templates, Kustomize, Atlantis, GitLab CI, Compose,
  GitHub Actions workflows, Pubspec, pnpm/yarn, Stack).
