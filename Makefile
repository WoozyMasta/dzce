GO              ?= go
LINTER          ?= golangci-lint
ALIGNER         ?= betteralign
RUMDL           ?= rumdl
VULNCHECK       ?= govulncheck
VULNCHECK_SOFT  ?= 0
LINTKIT         ?= lintkit
SCHEMADOC       ?= schemadoc
BENCHSTAT       ?= benchstat
BENCH_COUNT     ?= 6
BENCH_REF       ?= bench_baseline.txt
FUZZ_TIME       ?= 20s

.NOTPARALLEL:

.PHONY: check-fast check ci ci-debian

check-fast: markdown-lint verify tidy vet align-fix lint-fix test
check: generate check-fast test-386 test-race test-compat vulncheck fuzz
ci: download tools-ci verify tidy-check generate-check vulncheck vet align lint test-all

ci-debian:
	MSYS_NO_PATHCONV=1 docker run --rm -v "$(CURDIR):/ci" -w /ci docker.io/golang:1-trixie \
		sh -c 'make ci'

.PHONY: test-all test test-386 test-race test-compat test-integration

test-all: test test-386 test-race test-compat test-integration

test:
	$(GO) test ./...

test-386:
	GOARCH=386 $(GO) test -count=1 ./...

test-race:
	$(GO) test -race ./...

test-compat:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build ./...
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build ./...
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build ./...
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 $(GO) build ./...

test-integration:
	$(GO) test -tags=integration -count=1 ./internal/integration

.PHONY: bench bench-fast bench-reset

bench:
	@tmp=$$(mktemp); \
	$(GO) test ./... -run=^$$ -bench 'Benchmark' -benchmem -count=$(BENCH_COUNT) | tee "$$tmp"; \
	if [ -f "$(BENCH_REF)" ]; then \
		$(BENCHSTAT) "$(BENCH_REF)" "$$tmp"; \
	else \
		cp "$$tmp" "$(BENCH_REF)" && echo "Baseline saved to $(BENCH_REF)"; \
	fi; \
	rm -f "$$tmp"

bench-fast:
	$(GO) test ./... -run=^$$ -bench 'Benchmark' -benchmem

bench-reset:
	rm -f "$(BENCH_REF)"

.PHONY: fuzz

fuzz:
	$(GO) test -run='^$$' -fuzz='^FuzzCursorPrefix$$' -fuzztime=$(FUZZ_TIME) ./editor
	$(GO) test -run='^$$' -fuzz='^FuzzDecodeAreaFlagsMap$$' -fuzztime=$(FUZZ_TIME) ./areaflags
	$(GO) test -run='^$$' -fuzz='^FuzzDecodeTGAMask$$' -fuzztime=$(FUZZ_TIME) ./areaflags/mask
	$(GO) test -run='^$$' -fuzz='^FuzzPatchXML$$' -fuzztime=$(FUZZ_TIME) ./editor
	$(GO) test -run='^$$' -fuzz='^FuzzXMLRecord$$' -fuzztime=$(FUZZ_TIME) ./editor

.PHONY: download verify vet tidy tidy-check fmt fmt-check vulncheck lint lint-fix lint-names align align-fix

download:
	$(GO) mod download

verify:
	$(GO) mod verify

vet:
	$(GO) vet ./...

tidy:
	$(GO) mod tidy

tidy-check:
	$(GO) mod tidy -diff

fmt:
	$(LINTER) fmt ./...

fmt-check:
	$(LINTER) fmt --diff ./...

vulncheck:
	$(VULNCHECK) ./... $(if $(filter 1,$(VULNCHECK_SOFT)),|| test $$? -eq 3)

lint: lint-names
	$(LINTER) run ./...

lint-fix: fmt lint-names
	$(LINTER) run --fix --disable=goheader ./...
	@git grep --untracked --exclude-standard -nE '^//.*(\^20\[|\^\()' -- '*.go'; test $$? -eq 1
	$(LINTER) run --enable-only=goheader ./...

lint-names:
	@if out=$$(git grep -nP '^(?!.*//\s*nolint:fname\b)\s*func\s+\w{65,}\(' -- '*.go'); then \
		printf '%s\n' 'Function names exceed 64 characters. Shorten them:' "$$out"; \
		exit 1; \
	else test $$? -eq 1; fi

align:
	$(ALIGNER) ./...

align-fix:
	$(ALIGNER) -apply ./... || { test $$? -eq 3 && $(ALIGNER) ./...; }

.PHONY: tools tools-ci tool-golangci-lint tool-betteralign tool-benchstat tool-lintkit tool-schemadoc

tools: tools-ci tool-benchstat
tools-ci: tool-golangci-lint tool-govulncheck tool-betteralign tool-lintkit tool-schemadoc

tool-golangci-lint:
	$(GO) install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest

tool-betteralign:
	$(GO) install github.com/dkorunic/betteralign/cmd/betteralign@latest

tool-govulncheck:
	$(GO) install golang.org/x/vuln/cmd/govulncheck@latest

tool-benchstat:
	$(GO) install golang.org/x/perf/cmd/benchstat@latest

tool-lintkit:
	$(GO) install github.com/woozymasta/lintkit/cmd/lintkit@latest

tool-schemadoc:
	$(GO) install github.com/woozymasta/schemadoc/cmd/schemadoc@latest

.PHONY: generate generate-check schema-gen schema-check lint-gen lint-check

generate: schema-gen lint-gen
generate-check: schema-check lint-check

schema-gen:
	$(SCHEMADOC) build schemadoc.build.yaml
	$(GO) test ./schemas -run '^TestSchemaIndex$$' -count=1 -update-schema-index

schema-check:
	$(SCHEMADOC) build --check schemadoc.build.yaml
	$(GO) test ./schemas -run '^TestSchemaIndex$$' -count=1

lint-gen:
	$(LINTKIT) snapshot -f yaml rules.yaml
	$(LINTKIT) doc -t table -w 76 rules.yaml docs/RULES.md

lint-check:
	$(LINTKIT) snapshot -cf yaml rules.yaml
	$(LINTKIT) doc -ct table -w 76 rules.yaml docs/RULES.md

.PHONY: markdown-lint markdown-fix

define run-rumdl
	@if command -v $(RUMDL) >/dev/null 2>&1; then \
		$(RUMDL) $(1); \
	else \
		echo "WARN: $(RUMDL) not found; skipping markdown lint."; \
		echo 'WARN: Install it https://github.com/rvben/rumdl'; \
	fi
endef

markdown-lint:
	$(call run-rumdl,check --exclude '**/testdata/**')

markdown-fix:
	$(call run-rumdl,check --fix --exclude '**/testdata/**')

.PHONY: release-notes

release-notes:
	@awk '\
	/^<!--/,/^-->/ { next } \
	/^## \[[0-9]+\.[0-9]+\.[0-9]+\]/ { if (found) exit; found=1; next } \
	found { \
		if (/^## \[/) { exit } \
		if (/^$$/) { flush(); print; next } \
		if (/^\* / || /^- /) { flush(); buf=$$0; next } \
		if (/^###/ || /^\[/) { flush(); print; next } \
		sub(/^[ \t]+/, ""); sub(/[ \t]+$$/, ""); \
		if (buf != "") { buf = buf " " $$0 } else { buf = $$0 } \
		next \
	} \
	function flush() { if (buf != "") { print buf; buf = "" } } \
	END { flush() } \
	' CHANGELOG.md
