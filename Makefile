GO ?= go

# Coverage floors enforced by the race lanes in CI (see coverage-floors in
# .github/workflows/ci.yml) and by `make race` below. Floors start at the
# measured baselines and only rise; neither module closes below 90% per
# epic #27. Keep the Makefile defaults in sync with the workflow inputs.
# apicontract holds zero coverable statements (one frozen const), so its
# baseline is 0.0; the floor must rise if statements are ever added.
COVERAGE_FLOOR_APICONTRACT ?= 0.0
COVERAGE_FLOOR_COLLECTOR ?= 85.0
COVERAGE_FLOOR_COLLECTORPACK ?= 90.0
COVERAGE_FLOOR_FACTSCHEMA ?= 48.3
COVERAGE_FLOOR_OTEL ?= 90.0
COVERAGE_FLOOR_PARSERCONTRACT ?= 92.0
COVERAGE_FLOOR_REGISTRY ?= 95.0
COVERAGE_FLOOR_RULEPACK ?= 90.0
COVERAGE_FLOOR_WIRECONTRACT ?= 89.0
COVERAGE_FLOOR_RUNTIMECONTRACT ?= 90.0
COVERAGE_FLOOR_REDUCER ?= 90.0
COVERAGE_FLOOR_TERRAFORMSCHEMA ?= 90.0
COVERAGE_FLOOR_WORKFLOWV1 ?= 95.0

.PHONY: build test vet lint tidy-check generate-check file-cap race coverage govulncheck shellcheck shape actionlint gosec ci pre-push

build:
	cd apicontract && GOWORK=off $(GO) build ./...
	cd collector && GOWORK=off $(GO) build ./...
	cd collectorpack && GOWORK=off CGO_ENABLED=0 $(GO) build ./...
	cd factschema && GOWORK=off $(GO) build ./...
	cd otel && GOWORK=off $(GO) build ./...
	cd parsercontract && GOWORK=off $(GO) build ./...
	cd registry && GOWORK=off CGO_ENABLED=0 $(GO) build ./...
	cd rulepack && GOWORK=off CGO_ENABLED=0 $(GO) build ./...
	cd wirecontract && GOWORK=off $(GO) build ./...
	cd runtimecontract && GOWORK=off $(GO) build ./...
	cd reducer && GOWORK=off $(GO) build ./...
	cd terraformschema && GOWORK=off CGO_ENABLED=0 $(GO) build ./...
	cd workflowv1 && GOWORK=off CGO_ENABLED=0 $(GO) build ./...

test:
	cd apicontract && GOWORK=off $(GO) test ./... -count=1
	cd collector && GOWORK=off $(GO) test ./... -count=1
	cd collectorpack && GOWORK=off CGO_ENABLED=0 $(GO) test ./... -count=1
	cd factschema && GOWORK=off $(GO) test ./... -count=1
	cd otel && GOWORK=off $(GO) test ./... -count=1
	cd parsercontract && GOWORK=off $(GO) test ./... -count=1
	cd registry && GOWORK=off CGO_ENABLED=0 $(GO) test ./... -count=1
	cd rulepack && GOWORK=off CGO_ENABLED=0 $(GO) test ./... -count=1
	cd wirecontract && GOWORK=off $(GO) test ./... -count=1
	cd runtimecontract && GOWORK=off $(GO) test ./... -count=1
	cd reducer && GOWORK=off $(GO) test ./... -count=1
	cd terraformschema && GOWORK=off CGO_ENABLED=0 $(GO) test ./... -count=1
	cd workflowv1 && GOWORK=off CGO_ENABLED=0 $(GO) test ./... -count=1

vet:
	cd apicontract && GOWORK=off $(GO) vet ./...
	cd collector && GOWORK=off $(GO) vet ./...
	cd collectorpack && GOWORK=off $(GO) vet ./...
	cd factschema && GOWORK=off $(GO) vet ./...
	cd otel && GOWORK=off $(GO) vet ./...
	cd parsercontract && GOWORK=off $(GO) vet ./...
	cd registry && GOWORK=off $(GO) vet ./...
	cd rulepack && GOWORK=off $(GO) vet ./...
	cd wirecontract && GOWORK=off $(GO) vet ./...
	cd runtimecontract && GOWORK=off $(GO) vet ./...
	cd reducer && GOWORK=off $(GO) vet ./...
	cd terraformschema && GOWORK=off $(GO) vet ./...
	cd workflowv1 && GOWORK=off $(GO) vet ./...

lint:
	cd apicontract && GOWORK=off golangci-lint run ./...
	cd collector && GOWORK=off golangci-lint run ./...
	cd collectorpack && GOWORK=off golangci-lint run ./...
	cd factschema && GOWORK=off golangci-lint run ./...
	cd otel && GOWORK=off golangci-lint run ./...
	cd parsercontract && GOWORK=off golangci-lint run ./...
	cd registry && GOWORK=off golangci-lint run ./...
	cd rulepack && GOWORK=off golangci-lint run ./...
	cd wirecontract && GOWORK=off golangci-lint run ./...
	cd runtimecontract && GOWORK=off golangci-lint run ./...
	cd reducer && GOWORK=off golangci-lint run ./...
	cd terraformschema && GOWORK=off golangci-lint run ./...
	cd workflowv1 && GOWORK=off golangci-lint run ./...

tidy-check:
	bash scripts/ci/tidy-check.sh apicontract
	bash scripts/ci/tidy-check.sh collector
	bash scripts/ci/tidy-check.sh collectorpack
	bash scripts/ci/tidy-check.sh factschema
	bash scripts/ci/tidy-check.sh otel
	bash scripts/ci/tidy-check.sh parsercontract
	bash scripts/ci/tidy-check.sh registry
	bash scripts/ci/tidy-check.sh rulepack
	bash scripts/ci/tidy-check.sh wirecontract
	bash scripts/ci/tidy-check.sh runtimecontract
	bash scripts/ci/tidy-check.sh reducer
	bash scripts/ci/tidy-check.sh terraformschema
	bash scripts/ci/tidy-check.sh workflowv1

generate-check:
	cd factschema && GOWORK=off $(GO) generate ./...
	@status="$$(git status --porcelain --untracked-files=all --ignored=matching -- factschema/schema)" || exit $$?; \
	if [ -n "$$status" ]; then \
		printf '%s\n' 'Generated schemas differ from committed artifacts:' "$$status" >&2; exit 1; \
	fi

file-cap:
	@bash scripts/dev/check-file-cap.sh

race:
	cd apicontract && GOWORK=off $(GO) test -race ./... -count=1 -coverprofile=coverage.out
	cd apicontract && bash ../scripts/ci/check-coverage.sh coverage.out $(COVERAGE_FLOOR_APICONTRACT)
	cd collector && GOWORK=off $(GO) test -race ./... -count=1 -coverprofile=coverage.out
	cd collector && bash ../scripts/ci/check-coverage.sh coverage.out $(COVERAGE_FLOOR_COLLECTOR)
	cd collectorpack && GOWORK=off $(GO) test -race ./... -count=1 -coverprofile=coverage.out
	cd collectorpack && bash ../scripts/ci/check-coverage.sh coverage.out $(COVERAGE_FLOOR_COLLECTORPACK)
	cd factschema && GOWORK=off $(GO) test -race ./... -count=1 -coverprofile=coverage.out
	cd factschema && bash ../scripts/ci/check-coverage.sh coverage.out $(COVERAGE_FLOOR_FACTSCHEMA)
	cd otel && GOWORK=off $(GO) test -race ./... -count=1 -coverprofile=coverage.out
	cd otel && bash ../scripts/ci/check-coverage.sh coverage.out $(COVERAGE_FLOOR_OTEL)
	cd parsercontract && GOWORK=off $(GO) test -race ./... -count=1 -coverprofile=coverage.out
	cd parsercontract && bash ../scripts/ci/check-coverage.sh coverage.out $(COVERAGE_FLOOR_PARSERCONTRACT)
	cd registry && GOWORK=off $(GO) test -race ./... -count=1 -coverprofile=coverage.out
	cd registry && bash ../scripts/ci/check-coverage.sh coverage.out $(COVERAGE_FLOOR_REGISTRY)
	cd rulepack && GOWORK=off $(GO) test -race ./... -count=1 -coverprofile=coverage.out
	cd rulepack && bash ../scripts/ci/check-coverage.sh coverage.out $(COVERAGE_FLOOR_RULEPACK)
	cd wirecontract && GOWORK=off $(GO) test -race ./... -count=1 -coverprofile=coverage.out
	cd wirecontract && bash ../scripts/ci/check-coverage.sh coverage.out $(COVERAGE_FLOOR_WIRECONTRACT)
	cd runtimecontract && GOWORK=off $(GO) test -race ./... -count=1 -coverprofile=coverage.out
	cd runtimecontract && bash ../scripts/ci/check-coverage.sh coverage.out $(COVERAGE_FLOOR_RUNTIMECONTRACT)
	cd reducer && GOWORK=off $(GO) test -race ./... -count=1 -coverprofile=coverage.out
	cd reducer && bash ../scripts/ci/check-coverage.sh coverage.out $(COVERAGE_FLOOR_REDUCER)
	cd terraformschema && GOWORK=off $(GO) test -race ./... -count=1 -coverprofile=coverage.out
	cd terraformschema && bash ../scripts/ci/check-coverage.sh coverage.out $(COVERAGE_FLOOR_TERRAFORMSCHEMA)
	cd workflowv1 && GOWORK=off $(GO) test -race ./... -count=1 -coverprofile=coverage.out
	cd workflowv1 && bash ../scripts/ci/check-coverage.sh coverage.out $(COVERAGE_FLOOR_WORKFLOWV1)

coverage: race

govulncheck:
	cd apicontract && GOWORK=off govulncheck ./...
	cd collector && GOWORK=off govulncheck ./...
	cd collectorpack && GOWORK=off govulncheck ./...
	cd factschema && GOWORK=off govulncheck ./...
	cd otel && GOWORK=off govulncheck ./...
	cd parsercontract && GOWORK=off govulncheck ./...
	cd registry && GOWORK=off govulncheck ./...
	cd rulepack && GOWORK=off govulncheck ./...
	cd wirecontract && GOWORK=off govulncheck ./...
	cd runtimecontract && GOWORK=off govulncheck ./...
	cd reducer && GOWORK=off govulncheck ./...
	cd terraformschema && GOWORK=off govulncheck ./...
	cd workflowv1 && GOWORK=off govulncheck ./...

shellcheck:
	git ls-files '*.sh' | xargs shellcheck --severity=warning

# Shape tests for the coverage gate helper and the wrapper contract: they
# run in `make ci` and in the CI `shape` job, so a gutted helper cannot go
# green by being skipped (issue #34). The lane-selection shape test is
# retired with #39: the classifier it pinned now lives in the org reusable,
# and this workflow carries no classifier left to test.
shape:
	bash scripts/ci/test-coverage-floor.sh
	bash scripts/ci/test-floors-sync.sh
	bash scripts/ci/test-wrapper-inputs.sh
	bash scripts/ci/test-wirecontract-core-pin.sh
	bash scripts/ci/test-httpwire-parity.sh
	bash scripts/ci/test-release-verify.sh
	bash scripts/ci/test-release-tag-prove.sh
	bash scripts/ci/test-runtimecontract-depguard.sh
	bash scripts/ci/test-reducer-depguard.sh
	bash scripts/ci/test-reducer-telemetry-parity.sh
	bash scripts/ci/test-otel-depguard.sh
	bash scripts/ci/test-parsercontract-depguard.sh
	bash scripts/ci/test-collectorpack-depguard.sh
	bash scripts/ci/test-registry-depguard.sh
	bash scripts/ci/test-rulepack-depguard.sh
	bash scripts/ci/test-terraformschema-depguard.sh
	bash scripts/ci/test-workflowv1-depguard.sh
	bash scripts/test-package-terraform-schemas.sh
	bash scripts/dev/test-file-cap-binary.sh

actionlint:
	actionlint -no-color .github/workflows/*.yml

# Advisory: issue #88 triaged all 4 findings as #nosec suppressions with proof; the G115
# site additionally gained an explicit early return making the pre-existing zero-on-error
# contract visible (no behaviour change; annotation still required to silence the rule).
# Stays non-blocking: unpinned dev scanner, no CI lane consumes the SARIF (records SARIF,
# never fails the local run).
gosec:
	cd collector && GOWORK=off gosec -fmt sarif -out ../gosec-collector.sarif ./... || true
	cd collectorpack && GOWORK=off gosec -fmt sarif -out ../gosec-collectorpack.sarif ./... || true
	cd factschema && GOWORK=off gosec -fmt sarif -out ../gosec-factschema.sarif ./... || true
	cd otel && GOWORK=off gosec -fmt sarif -out ../gosec-otel.sarif ./... || true
	cd parsercontract && GOWORK=off gosec -fmt sarif -out ../gosec-parsercontract.sarif ./... || true
	cd registry && GOWORK=off gosec -fmt sarif -out ../gosec-registry.sarif ./... || true
	cd rulepack && GOWORK=off gosec -fmt sarif -out ../gosec-rulepack.sarif ./... || true
	cd wirecontract && GOWORK=off gosec -fmt sarif -out ../gosec-wirecontract.sarif ./... || true
	cd runtimecontract && GOWORK=off gosec -fmt sarif -out ../gosec-runtimecontract.sarif ./... || true
	cd reducer && GOWORK=off gosec -fmt sarif -out ../gosec-reducer.sarif ./... || true
	cd terraformschema && GOWORK=off gosec -fmt sarif -out ../gosec-terraformschema.sarif ./... || true
	cd workflowv1 && GOWORK=off gosec -fmt sarif -out ../gosec-workflowv1.sarif ./... || true
	@printf '%s\n' 'gosec: advisory only, see gosec-*.sarif (untracked, do not commit)'

# Full local parity with the CI lanes (minus the satellite consumer-compat
# run, which needs network clones; run scripts/ci/consumer-compat.sh for it).
ci: build test vet lint tidy-check generate-check file-cap race govulncheck shellcheck shape actionlint gosec
	git diff --check

pre-push: build test vet lint tidy-check generate-check file-cap
	git diff --check
