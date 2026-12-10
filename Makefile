#
# MIT License
#
# (C) Copyright 2021-2026 Hewlett Packard Enterprise Development LP
#
# Permission is hereby granted, free of charge, to any person obtaining a
# copy of this software and associated documentation files (the "Software"),
# to deal in the Software without restriction, including without limitation
# the rights to use, copy, modify, merge, publish, distribute, sublicense,
# and/or sell copies of the Software, and to permit persons to whom the
# Software is furnished to do so, subject to the following conditions:
#
# The above copyright notice and this permission notice shall be included
# in all copies or substantial portions of the Software.
#
# THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
# IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
# FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL
# THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR
# OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE,
# ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR
# OTHER DEALINGS IN THE SOFTWARE.
#

# ──────────────────────────────────────────────────────────────────────────────
#  Project settings
# ──────────────────────────────────────────────────────────────────────────────

NAME   := cani
MODULE := github.com/Cray-HPE/$(NAME)
SHELL  := /bin/bash -o pipefail

lc = $(subst A,a,$(subst B,b,$(subst C,c,$(subst D,d,$(subst E,e,$(subst F,f,$(subst G,g,$(subst H,h,$(subst I,i,$(subst J,j,$(subst K,k,$(subst L,l,$(subst M,m,$(subst N,n,$(subst O,o,$(subst P,p,$(subst Q,q,$(subst R,r,$(subst S,s,$(subst T,t,$(subst U,u,$(subst V,v,$(subst W,w,$(subst X,x,$(subst Y,y,$(subst Z,z,$1))))))))))))))))))))))))))

# ──────────────────────────────────────────────────────────────────────────────
#  Colors  (disable with NO_COLOR=1)
# ──────────────────────────────────────────────────────────────────────────────

ifndef NO_COLOR
  CLR_RESET  := \033[0m
  CLR_BOLD   := \033[1m
  CLR_GREEN  := \033[32m
  CLR_YELLOW := \033[33m
  CLR_CYAN   := \033[36m
  CLR_RED    := \033[31m
else
  CLR_RESET  :=
  CLR_BOLD   :=
  CLR_GREEN  :=
  CLR_YELLOW :=
  CLR_CYAN   :=
  CLR_RED    :=
endif

INFO  = @printf "$(CLR_CYAN)>>> %s$(CLR_RESET)\n"
OK    = @printf "$(CLR_GREEN) ✔  %s$(CLR_RESET)\n"
WARN  = @printf "$(CLR_YELLOW) ⚠  %s$(CLR_RESET)\n"
ERR   = @printf "$(CLR_RED) ✖  %s$(CLR_RESET)\n"

# ──────────────────────────────────────────────────────────────────────────────
#  Platform detection
# ──────────────────────────────────────────────────────────────────────────────

ifeq ($(NAME),)
export NAME := $(shell basename $(shell pwd))
endif

ifeq ($(ARCH),)
export ARCH := $(shell uname -m)
endif

# The tags that name a version of cani: an optional v, then a digit, as the
# release workflows take them. git describe otherwise takes the nearest tag of
# any name, and the tag of a module nested in this one, cmd/ccl/vX.Y.Z for a
# release of ccl, is not a version of cani.
VERSION_TAGS := --match 'v[0-9]*' --match '[0-9]*'

ifeq ($(VERSION),)
export VERSION := $(shell git describe --tags $(VERSION_TAGS) 2>/dev/null | tr -s '-' '~' | sed 's/^v//')
endif

ifeq ($(GOOS),)
OS := $(shell uname)
export GOOS := $(call lc,$(OS))
endif

ifeq ($(GOARCH),)
	ifeq "$(ARCH)" "aarch64"
		export GOARCH=arm64
	else ifeq "$(ARCH)" "arm64"
		export GOARCH=arm64
	else ifeq "$(ARCH)" "x86_64"
		export GOARCH=amd64
	endif
endif

# ──────────────────────────────────────────────────────────────────────────────
#  Git / build metadata
# ──────────────────────────────────────────────────────────────────────────────

GIT_COMMIT  := $(shell git rev-parse --short HEAD)
GIT_BRANCH  := $(shell git rev-parse --abbrev-ref HEAD)
GIT_VERSION := $(shell git describe --tags $(VERSION_TAGS) 2>/dev/null || echo "$(GIT_COMMIT)")
BUILDTIME   := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

CHANGELOG_VERSION := $(shell grep -m1 ' \[[0-9]*.[0-9]*.[0-9]*\]' CHANGELOG.MD 2>/dev/null | sed -e "s/\].*$$//" -e "s/^.*\[//")

# ──────────────────────────────────────────────────────────────────────────────
#  Linker flags
# ──────────────────────────────────────────────────────────────────────────────

git_dirty := $(shell git status -s)
go_ldflags := -s -w
ifeq ($(git_dirty),)
	go_ldflags += -X $(MODULE)/cmd.GitTreeState=clean
else
	go_ldflags += -X $(MODULE)/cmd.GitTreeState=dirty
endif
go_ldflags += -X $(MODULE)/cmd.GitTag=$(VERSION)
go_ldflags += -X $(MODULE)/cmd.BuildDate=$(BUILDTIME)

# ──────────────────────────────────────────────────────────────────────────────
#  Paths
# ──────────────────────────────────────────────────────────────────────────────

BIN_DIR         := $(CURDIR)/bin
TOOLS_DIR       := $(CURDIR)/.tools
TOOLS_BIN       := $(TOOLS_DIR)/bin
BUILD_DIR       ?= $(CURDIR)/dist/rpmbuild
TEST_OUTPUT_DIR ?= $(CURDIR)/build/results
SPEC_FILE       ?= $(NAME).spec
SOURCE_NAME     ?= $(NAME)-$(VERSION)
SOURCE_PATH     := $(BUILD_DIR)/SOURCES/$(SOURCE_NAME).tar.bz2

# ──────────────────────────────────────────────────────────────────────────────
#  Default target
# ──────────────────────────────────────────────────────────────────────────────

.DEFAULT_GOAL := all

.PHONY: all
all: fmt vet bin ## Build the project (fmt → vet → compile)
	$(OK) "all targets complete"

# ──────────────────────────────────────────────────────────────────────────────
#  Build
# ──────────────────────────────────────────────────────────────────────────────

.PHONY: bin
bin: ## Compile the binary into bin/
	$(INFO) "building $(NAME) ($(GOOS)/$(GOARCH))"
	GOOS=$(GOOS) GOARCH=$(GOARCH) go build -o $(BIN_DIR)/$(NAME) -ldflags '$(go_ldflags)'
	$(OK) "$(BIN_DIR)/$(NAME)"

.PHONY: install
install: ## go install the binary
	$(INFO) "installing $(NAME)"
	go install -ldflags '$(go_ldflags)'
	$(OK) "installed"

.PHONY: clean
clean: ## Remove build artifacts
	$(INFO) "cleaning"
	go clean -i ./...
	rm -rf $(BIN_DIR) $(BUILD_DIR)
	rm -f $(CURDIR)/build/results/coverage/* $(CURDIR)/build/results/unittest/*
	$(OK) "clean"

# ──────────────────────────────────────────────────────────────────────────────
#  Code quality
# ──────────────────────────────────────────────────────────────────────────────

# cmd/ccl is a Go module of its own, which ./... of this one leaves out: the
# targets that read all the Go of this repository read it too, with go -C.
CCL_MODULE := cmd/ccl

.PHONY: fmt
fmt: ## Format Go source files
	$(INFO) "formatting"
	@go fmt ./...
	@go -C $(CCL_MODULE) fmt ./...
	$(OK) "formatted"

.PHONY: vet
vet: ## Run go vet
	$(INFO) "vetting"
	@go vet ./...
	@go -C $(CCL_MODULE) vet ./...
	$(OK) "vetted"

GOLANGCI_LINT_VERSION := v2.12.2

.PHONY: install-lint
install-lint: ## Install golangci-lint at the pinned version
	$(INFO) "installing golangci-lint $(GOLANGCI_LINT_VERSION)"
	curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b $$(go env GOPATH)/bin $(GOLANGCI_LINT_VERSION)
	$(OK) "golangci-lint $(GOLANGCI_LINT_VERSION) installed"

.PHONY: lint
lint: ## Run static analysis (requires: make install-lint)
	$(INFO) "linting"
	golangci-lint run ./cmd/... ./internal/... ./pkg/...
	cd $(CCL_MODULE) && golangci-lint run ./...
	$(OK) "linted"

# The clean-code directives (docs/development/clean_code.md). ccl, the linter
# in cmd/ccl, a Go module of its own, reads the source with the standard
# library alone, scores it, and holds every file to a baseline, so that code
# written before a directive is never made worse. It lints any Go repository;
# these targets run it on this one, whose baseline is CLEANCODE_BASELINE, with
# -nested so that it reads cmd/ccl as well. CLEANCODE_FLAGS passes flags to
# the tool:
# -advisory reports a broken gate without failing, -scout=false stops failing
# on a package touched since LINT_BASE that carries no fewer findings,
# -annotate prints GitHub Actions annotations, -findings lists what
# cleancode-score counts, and -accept lets cleancode-baseline record new debt.
LINT_BASE ?= origin/main
CLEANCODE_FLAGS ?=
CLEANCODE_BASELINE ?= tools/cleancode-baseline.txt
CCL := $(BIN_DIR)/ccl

# The targets below build ccl and run the program, not `go run`, so that its
# exit status reaches make as the tool gave it: 1 when a gate is broken, 2
# when the tool could not do its work. `go run` turns both into 1. ccl is
# built for the machine that runs make, whatever GOOS and GOARCH `make bin`
# is given, and without a VCS stamp: it is a build of the working tree that
# is never shipped.
.PHONY: ccl
ccl: ## Build ccl, the clean-code linter, into bin/
	@GOOS= GOARCH= go -C $(CCL_MODULE) build -buildvcs=false -o $(CCL) .

# Did this branch add debt, leave a gain unrecorded, or touch a package that
# carries findings and leave it no cleaner? This target is the one definition
# of the gate. It needs a baseline, and says so until one is recorded.
.PHONY: cleancode
cleancode: ccl ## The clean-code gate: no new debt, gains recorded, touched packages left cleaner (CC-01, CC-11)
	@$(CCL) check -nested -baseline $(CLEANCODE_BASELINE) -base $(LINT_BASE) -scout $(CLEANCODE_FLAGS)

# How does the code stand against every criterion? With
# CLEANCODE_FLAGS=-findings: what debt exists, file by file and line by line?
.PHONY: cleancode-score
cleancode-score: ccl ## Score the code against the clean-code directives; never fails (CLEANCODE_FLAGS=-findings lists each finding)
	@$(CCL) score -nested -baseline $(CLEANCODE_BASELINE) -base $(LINT_BASE) $(CLEANCODE_FLAGS)

# What did the change pay off? Records it in the baseline, so it cannot come
# back unnoticed.
.PHONY: cleancode-baseline
cleancode-baseline: ccl ## Record in tools/cleancode-baseline.txt the findings the code has paid off
	@$(CCL) baseline -nested -baseline $(CLEANCODE_BASELINE) $(CLEANCODE_FLAGS)

# How the probe runs the unit tests: in a random order and twice in one
# process, so that what one test leaves behind reaches another. Add -race to
# look for data races as well.
PROBE_TEST_FLAGS ?= -shuffle=on -count=2

# How many times the probe runs them. Each run draws an order of its own, and
# one order can hide what another shows.
PROBE_RUNS ?= 3

# Do the tests pass in any order, with the same verdict every run, and in time?
.PHONY: cleancode-probe
cleancode-probe: ccl ## Run the unit tests shuffled and repeated, PROBE_RUNS times; report order dependence and slow tests (CC-11)
	@(for run in $$(seq $(PROBE_RUNS)); do go test -json $(PROBE_TEST_FLAGS) ./... || true; done) | $(CCL) probe $(CLEANCODE_FLAGS)

# ──────────────────────────────────────────────────────────────────────────────
#  Developer environment
# ──────────────────────────────────────────────────────────────────────────────

# Which test tier `make doctor` treats as required: unit, func, int (or all).
TIER ?= func

.PHONY: doctor
doctor: ## Check prerequisites for a test tier (TIER=unit|func|int|all)
	@./tools/doctor.sh $(TIER)

.PHONY: hooks
hooks: ## Enable the repo git hooks (validates commit headers and trailers locally)
	$(INFO) "enabling git hooks"
	git config core.hooksPath .githooks
	$(OK) "git hooks enabled (.githooks)"

# ──────────────────────────────────────────────────────────────────────────────
#  Testing
# ──────────────────────────────────────────────────────────────────────────────

.PHONY: test
# Run every tier: unit + functional + integration (edge disabled-see below).
# Stands the simulators up itself, so external-service tests are opted in here.
test: export RUN_EXTERNAL_TESTS := 1
test: bin schema spec-setup venv sim-up utest ftest itest # etest
	$(OK) "all tests passed"

.PHONY: test-fast
test-fast: utest ftest ## Run unit + functional tests (no Docker, no Python)
	$(OK) "fast tests passed"

.PHONY: sizecheck
sizecheck: ## Enforce the file-size budgets in AGENTS.md (tools/size-exceptions.txt ratchets existing offenders)
	./tools/sizecheck.sh

.PHONY: utest
utest: bin sizecheck ## Run unit tests and enforce tools/coverage-floors.txt
	$(INFO) "running unit tests"
	GOOS=$(GOOS) GOARCH=$(GOARCH) ./tools/covercheck.sh
	GOOS=$(GOOS) GOARCH=$(GOARCH) go -C $(CCL_MODULE) test ./...
	$(OK) "unit tests passed"

.PHONY: ftest
ftest: bin ## Run functional tests (shellspec; no external services)
	$(INFO) "running functional tests"
	PATH="$(TOOLS_BIN):$$PATH" shellspec ./spec/functional -f tap
	$(OK) "functional tests passed"

.PHONY: itest
# Integration tests run against live simulators, so opt into external-service
# tests here (same as `make test`); reachability guards still skip when a
# simulator is down.
itest: export RUN_EXTERNAL_TESTS := 1
itest: bin venv ## Run integration tests (needs simulators: make sim-up)
	$(INFO) "running integration tests"
	. venv/bin/activate && PATH="$(TOOLS_BIN):$$PATH" ./spec/support/bin/cani_integrate.sh integration
	$(OK) "integration tests passed"

.PHONY: itest-nautobot
# Only the Nautobot specs, with readable output, for iterating on the provider
# or the round-trip suite against a local instance (make nautobot-up).
itest-nautobot: export RUN_EXTERNAL_TESTS := 1
itest-nautobot: bin ## Run the Nautobot integration specs against a live instance
	$(INFO) "running Nautobot integration specs"
	PATH="$(TOOLS_BIN):$$PATH" shellspec ./spec/integration/nautobot_*_spec.sh -f documentation
	$(OK) "Nautobot integration specs passed"

.PHONY: etest
# disabled in make test due to EOL CSM and slow nature, but can be run independently with `make etest`
etest: bin venv ## Run edge-case tests
	$(INFO) "running edge tests"
	SKIP_EXTERNAL_TESTS=1 PATH="$(TOOLS_BIN):$$PATH" ./spec/support/bin/cani_integrate.sh edge
	$(OK) "edge tests passed"

cover:
	$(INFO) "running tests with coverage"
	go test -coverprofile=coverage.out $$(go list ./... | grep -v -e '/pkg/nautobot$$' -e '/internal/openapi/') || true
	go tool cover -html=coverage.out -o coverage.html
	$(OK) "coverage report generated: coverage.html"

# ──────────────────────────────────────────────────────────────────────────────
#  Dependencies
# ──────────────────────────────────────────────────────────────────────────────

.PHONY: tidy
tidy: ## Tidy and vendor modules
	$(INFO) "tidying modules"
	go mod tidy
	go mod vendor
	$(OK) "modules tidied"

.PHONY: deps-guard
deps-guard: ## Fail if go.mod adds a direct dep outside tools/allowed-deps.txt
	$(INFO) "checking go.mod stdlib boundary"
	@./tools/check-go-deps.sh
	$(OK) "go.mod dependencies sanctioned"

OAPI_CODEGEN_VERSION ?= v2.8.0
# Upstream oapi-codegen/runtime API level the vendored internal/openapi/runtime
# targets. The vendored copy is a deliberate dependency-free FORK (e.g. jsonmerge
# reimplemented to avoid github.com/apapsch/go-jsonmerge), not a verbatim mirror,
# so it cannot be blindly re-synced. When bumping OAPI_CODEGEN_VERSION, the
# `go build` in generate_nautobot_client reports any newly-called runtime symbols
# as compile errors, which must then be hand-ported into internal/openapi/runtime.
OAPI_RUNTIME_VERSION ?= v1.6.0

.PHONY: tools
tools: ## Install code-generation tools
	$(INFO) "installing tools"
	go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@$(OAPI_CODEGEN_VERSION)
	$(OK) "tools installed"

# ──────────────────────────────────────────────────────────────────────────────
#  Code generation
# ──────────────────────────────────────────────────────────────────────────────

.PHONY: schema
schema: ## Regenerate the inventory JSON Schema artifact
	$(INFO) "generating inventory JSON Schema"
	go run ./tools/genschema
	$(OK) "pkg/devicetypes/schema/inventory.schema.json"

# Local Nautobot simulator (see `make nautobot-up`). NAUTOBOT_TOKEN defaults to
# the simulator superuser token (NAUTOBOT_SUPERUSER_API_TOKEN) read from
# testdata/fixtures/nautobot/env/creds.env so it is not duplicated here.
NAUTOBOT_CREDS_ENV ?= testdata/fixtures/nautobot/env/creds.env
NAUTOBOT_URL   ?= http://localhost:8081
NAUTOBOT_TOKEN ?= $(shell sed -n 's/^NAUTOBOT_SUPERUSER_API_TOKEN=//p' $(NAUTOBOT_CREDS_ENV))

# generate_nautobot_client runs oapi-codegen against an OpenAPI file and
# repoints the generated runtime imports in its output at the internal packages
# (dropping the external github.com/oapi-codegen/runtime module dependency).
# NOTE: the vendored internal/openapi/runtime is a fork (see OAPI_RUNTIME_VERSION);
# a generator bump adding new runtime call sites is caught by the `go build`
# in nautobot_client, which fails until missing symbols are hand-ported.
define generate_nautobot_client
go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@$(OAPI_CODEGEN_VERSION) -package nautobot -generate client,models,std-http -o $(2) $(1) && \
perl -i -pe 's{"github.com/oapi-codegen/runtime/types"}{"github.com/Cray-HPE/cani/internal/openapi/types"}g; s{"github.com/oapi-codegen/runtime"}{"github.com/Cray-HPE/cani/internal/openapi/runtime"}g; s{"go.yaml.in/yaml/v3"}{"gopkg.in/yaml.v3"}g; s{\s=\snull$$}{ = -1}g' $(2)
endef

.PHONY: check_nautobot_codegen_source
check_nautobot_codegen_source: ## Verify the local simulator exactly matches the pinned client source
	$(INFO) "verifying Nautobot client source is version $(NAUTOBOT_VERSION)"
	@actual_version=$$(curl -sSf -H "Authorization: Token $(NAUTOBOT_TOKEN)" $(NAUTOBOT_URL)/api/status/ | sed -n 's/.*"nautobot-version":"\([^"]*\)".*/\1/p'); \
	if [ -z "$$actual_version" ]; then \
		printf 'Nautobot at %s reported no version; expected %s\n' "$(NAUTOBOT_URL)" "$(NAUTOBOT_VERSION)" >&2; \
		exit 1; \
	fi; \
	if [ "$$actual_version" != "$(NAUTOBOT_VERSION)" ]; then \
		printf 'Nautobot at %s reports %s; reproducible client generation requires exactly %s.\n' "$(NAUTOBOT_URL)" "$$actual_version" "$(NAUTOBOT_VERSION)" >&2; \
		exit 1; \
	fi

.PHONY: check_nautobot_compatibility
check_nautobot_compatibility: ## Verify a Nautobot instance is in the supported major.minor line
	$(INFO) "verifying Nautobot runtime compatibility with $(NAUTOBOT_VERSION)"
	@actual_version=$$(curl -sSf -H "Authorization: Token $(NAUTOBOT_TOKEN)" $(NAUTOBOT_URL)/api/status/ | sed -n 's/.*"nautobot-version":"\([^"]*\)".*/\1/p'); \
	if [ -z "$$actual_version" ]; then \
		printf 'Nautobot at %s reported no version\n' "$(NAUTOBOT_URL)" >&2; \
		exit 1; \
	fi; \
	run_mm=$$(printf '%s' "$$actual_version" | cut -d. -f1,2); \
	pin_mm=$$(printf '%s' "$(NAUTOBOT_VERSION)" | cut -d. -f1,2); \
	if [ "$$run_mm" != "$$pin_mm" ]; then \
		printf 'Nautobot at %s reports %s; client supports the %s.x line\n' "$(NAUTOBOT_URL)" "$$actual_version" "$$pin_mm" >&2; \
		exit 1; \
	fi; \
	printf '$(CLR_GREEN) ✔  Nautobot %s is compatible with the %s.x client$(CLR_RESET)\n' "$$actual_version" "$$pin_mm"

.PHONY: nautobot_client
nautobot_client: check_nautobot_codegen_source ## Regenerate the Nautobot API client from the pinned local simulator
	$(INFO) "generating Nautobot client from $(NAUTOBOT_URL)"
	curl -sSf -H "Authorization: Token $(NAUTOBOT_TOKEN)" $(NAUTOBOT_URL)/api/swagger.yaml > pkg/nautobot/openapi.yml
	$(call generate_nautobot_client,pkg/nautobot/openapi.yml,pkg/nautobot/nautobot_api.go)
	$(INFO) "verifying generated client compiles against the vendored runtime fork"
	go build ./pkg/nautobot/... ./internal/openapi/...
	$(OK) "Nautobot client generated from $(NAUTOBOT_URL)"

.PHONY: nautobot_client_check
nautobot_client_check: check_nautobot_codegen_source ## Verify the committed Nautobot client matches generated output
	$(INFO) "checking generated Nautobot client for drift"
	@tmp_dir=$$(mktemp -d); \
	trap 'rm -rf "$$tmp_dir"' EXIT; \
	curl -sSf -H "Authorization: Token $(NAUTOBOT_TOKEN)" $(NAUTOBOT_URL)/api/swagger.yaml > "$$tmp_dir/openapi.yml"; \
	$(call generate_nautobot_client,$$tmp_dir/openapi.yml,$$tmp_dir/nautobot_api.go); \
	if cmp -s pkg/nautobot/nautobot_api.go "$$tmp_dir/nautobot_api.go"; then \
		printf '$(CLR_GREEN) ✔  Nautobot client check passed$(CLR_RESET)\n'; \
	else \
		printf 'pkg/nautobot/nautobot_api.go is stale; run make nautobot_client\n' >&2; \
		exit 1; \
	fi

.PHONY: generate-swagger-sls-client
generate-swagger-sls-client: bin/swagger-codegen-cli.jar ## Generate SLS client
	$(INFO) "generating SLS client"
	java -jar bin/swagger-codegen-cli.jar generate -i ./pkg/sls-client/openapi.yaml -l go -o ./pkg/sls-client/ -DpackageName=sls_client -t ./pkg/sls-client/templates
	go fmt ./pkg/sls-client/...
	goimports -w ./pkg/sls-client
	$(OK) "SLS client generated"

.PHONY: generate-swagger-hsm-client
generate-swagger-hsm-client: bin/swagger-codegen-cli.jar ## Generate HSM client
	$(INFO) "generating HSM client"
	java -jar bin/swagger-codegen-cli.jar generate -i ./pkg/hsm-client/openapi.yaml -l go -o ./pkg/hsm-client/ -DpackageName=hsm_client
	go fmt ./pkg/hsm-client/...
	goimports -w ./pkg/hsm-client
	$(OK) "HSM client generated"

.PHONY: generate-swagger-hpcm-client
generate-swagger-hpcm-client: bin/swagger-codegen-cli.jar ## Generate HPCM client
	$(INFO) "generating HPCM client"
	java -jar bin/swagger-codegen-cli.jar generate -i ./pkg/hpcm-client/openapi.yml -l go -o ./pkg/hpcm-client/ -DpackageName=hpcm_client
	go fmt ./pkg/hpcm-client/...
	goimports -w ./pkg/hpcm-client

# ──────────────────────────────────────────────────────────────────────────────
#  CSM
# ──────────────────────────────────────────────────────────────────────────────

CSM_CERTS_DIR ?= testdata/fixtures/csm/simulator/nginx/certs

.PHONY: csm-certs
csm-certs: ## Generate self-signed TLS certs for the CSM API gateway
	@if [ -f $(CSM_CERTS_DIR)/cert.crt ] && [ -f $(CSM_CERTS_DIR)/cert.key ]; then \
		echo "  certs already exist at $(CSM_CERTS_DIR), skipping"; \
	else \
		mkdir -p $(CSM_CERTS_DIR); \
		openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
			-subj "/C=US/ST=Minnesota/L=Bloomington/O=HPE/OU=Engineering/CN=hpe.com" \
			-out $(CSM_CERTS_DIR)/cert.crt \
			-keyout $(CSM_CERTS_DIR)/cert.key 2>/dev/null; \
		echo  "$(CLR_GREEN) ✔  %s$(CLR_RESET)\n" "generated TLS certs at $(CSM_CERTS_DIR)"; \
	fi

SLS_FILE ?= testdata/fixtures/csm/sls/valid_hardware_networks.json

.PHONY: csm-up
csm-up: csm-certs ## Run the CSM simulator
	$(INFO) "starting CSM simulator (use SLS_FILE=$(SLS_FILE) to specify SLS fixture)"
	docker compose -f testdata/fixtures/csm/simulator/docker-compose.yml up -d
	$(INFO) "waiting for api-gateway to become healthy"
	@until curl -kso /dev/null https://localhost:8443/apis/sls/v1/health 2>/dev/null; do sleep 2; done
	$(INFO) "loading SLS data from $(SLS_FILE)"
	curl -k -X POST -F "sls_dump=@$(SLS_FILE)" https://localhost:8443/apis/sls/v1/loadstate -i
	$(OK) "CSM simulator running with SLS data loaded"

.PHONY: csm-down
csm-down: ## Run the CSM simulator
	$(INFO) "stopping CSM simulator"
	docker compose -f testdata/fixtures/csm/simulator/docker-compose.yml down
	$(OK) "CSM simulator stopped"

SHELLSPEC_VERSION ?= 0.28.1

.PHONY: spec-setup
spec-setup: ## Install shellspec into .tools/ (no sudo required)
	$(INFO) "setting up shellspec"
	@if command -v shellspec >/dev/null 2>&1; then \
	  echo "  shellspec already on PATH ($$(command -v shellspec)), skipping"; \
	else \
	  if ! [ -d $(TOOLS_DIR)/shellspec ]; then \
	    git clone --depth 1 --branch $(SHELLSPEC_VERSION) \
	      https://github.com/shellspec/shellspec.git $(TOOLS_DIR)/shellspec; \
	  fi; \
	  mkdir -p $(TOOLS_BIN); \
	  ln -sf ../shellspec/shellspec $(TOOLS_BIN)/shellspec; \
	fi
	$(OK) "shellspec ready"

.PHONY: spec-clean
spec-clean: ## Remove the local shellspec install
	$(INFO) "cleaning shellspec"
	rm -rf $(TOOLS_DIR) ./shellspec
	$(OK) "shellspec cleaned"

# ──────────────────────────────────────────────────────────────────────────────
#  Nautobot
# ──────────────────────────────────────────────────────────────────────────────

NAUTOBOT_VERSION ?= 3.2.10
PYTHON_VER       ?= 3.12
NAUTOBOT_COMPOSE := \
	-f testdata/fixtures/nautobot/docker-compose.postgres.yml \
	-f testdata/fixtures/nautobot/docker-compose.base.yml \
	-f testdata/fixtures/nautobot/docker-compose.local.yml

.PHONY: nautobot-up
nautobot-up: ## Start Nautobot services
	$(INFO) "starting Nautobot (version: $(NAUTOBOT_VERSION), Python: $(PYTHON_VER))"
	NAUTOBOT_VERSION=$(NAUTOBOT_VERSION) PYTHON_VER=$(PYTHON_VER) \
		docker compose $(NAUTOBOT_COMPOSE) up -d
	$(OK) "Nautobot running on http://localhost:8081"

.PHONY: nautobot-ci-up
nautobot-ci-up: ## Start the minimal Nautobot stack and wait for API readiness
	$(INFO) "starting pinned Nautobot client source (version: $(NAUTOBOT_VERSION))"
	NAUTOBOT_VERSION=$(NAUTOBOT_VERSION) PYTHON_VER=$(PYTHON_VER) \
		docker compose $(NAUTOBOT_COMPOSE) up -d --wait --wait-timeout 600 db redis nautobot
	$(OK) "Nautobot API ready on http://localhost:8081"

.PHONY: nautobot-down
nautobot-down: ## Stop Nautobot services and remove volumes
	$(INFO) "stopping Nautobot"
	NAUTOBOT_VERSION=$(NAUTOBOT_VERSION) PYTHON_VER=$(PYTHON_VER) \
		docker compose $(NAUTOBOT_COMPOSE) down -v
	$(OK) "Nautobot stopped"

.PHONY: nautobot-superuser
nautobot-superuser: ## Create a Nautobot superuser interactively
	$(INFO) "creating Nautobot superuser"
	docker compose $(NAUTOBOT_COMPOSE) exec nautobot nautobot-server createsuperuser

.PHONY: nautobot-logs
nautobot-logs: ## Tail Nautobot service logs
	$(INFO) "showing Nautobot logs"
	docker compose $(NAUTOBOT_COMPOSE) logs -f

.PHONY: nautobot-shell
nautobot-shell: ## Open a bash shell in the Nautobot container
	$(INFO) "opening Nautobot shell"
	docker compose $(NAUTOBOT_COMPOSE) exec nautobot bash

.PHONY: load-sls
load-sls:
	$(INFO) "loading SLS data for simulator tests"
	spec/support/bin/setup_simulator.sh ./hms-simulation-environment ../testdata/fixtures/sls/no_hardware.json
	$(OK) "SLS data loaded"

.PHONY: sim-up
sim-up: csm-up nautobot-up ## Start every simulator the integration tests need
	$(OK) "simulators running (CSM :8443, Nautobot :8081)"

.PHONY: sim-down
sim-down: csm-down nautobot-down ## Stop every simulator
	$(OK) "simulators stopped"

# ──────────────────────────────────────────────────────────────────────────────
#  Documentation
# ──────────────────────────────────────────────────────────────────────────────

.PHONY: venv
venv: ## Create a Python virtualenv for docs
	$(INFO) "creating virtualenv"
	if [ -d venv ]; then \
		echo "venv already exists, skipping"; \
	else \
		command -v virtualenv >/dev/null 2>&1 || { \
			echo "virtualenv is required but not installed. Please install it and try again."; \
			exit 1; \
		}; \
		echo "creating virtualenv with python$(PYTHON_VER)"; \
		virtualenv -p python$(PYTHON_VER) venv; \
		. venv/bin/activate && pip install --upgrade pip setuptools wheel && pip install -r requirements.txt; \
	fi
	$(OK) "virtualenv ready"

.PHONY: gendocs
gendocs: ## Regenerate docs/commands from the command tree (the release workflow runs the same tool)
	$(INFO) "generating command docs"
	go run ./tools/gendocs
	$(OK) "command docs generated"

.PHONY: serve
serve: venv gendocs ## Serve docs locally with mkdocs
	$(INFO) "serving docs"
	mkdocs serve

# ──────────────────────────────────────────────────────────────────────────────
#  RPM packaging
# ────────────────────────────────────────────

rpm: rpm_prepare rpm_package_source rpm_build_source rpm_build ## Build RPM package
	$(OK) "RPM package built in $(BUILD_DIR)/RPMS/$(ARCH)/"

rpm_prepare:
	$(INFO) "preparing RPM workspace"
	rm -rf $(BUILD_DIR)
	mkdir -p $(BUILD_DIR)/SPECS $(BUILD_DIR)/SOURCES
	cp $(SPEC_FILE) $(BUILD_DIR)/SPECS/

.PHONY: rpm_package_source
rpm_package_source:
	$(INFO) "packaging source tarball"
	tar --transform 'flags=r;s,^,/$(SOURCE_NAME)/,' --exclude .git --exclude dist -cvjf $(SOURCE_PATH) .

.PHONY: rpm_build_source
rpm_build_source:
	$(INFO) "building source RPM"
	rpmbuild --nodeps --target $(ARCH) -ts $(SOURCE_PATH) --define "_topdir $(BUILD_DIR)"

.PHONY: rpm_build
rpm_build:
	$(INFO) "building RPM"
	rpmbuild --nodeps --target $(ARCH) -ba $(SPEC_FILE) --define "_topdir $(BUILD_DIR)"

# ──────────────────────────────────────────────────────────────────────────────
#  Misc
# ──────────────────────────────────────────────────────────────────────────────

.PHONY: license
license: ## Run the license checker
	docker run -it --rm -v $(PWD):/github/workspace artifactory.algol60.net/csm-docker/stable/license-checker .github/workflows/ cmd/ internal pkg/hardwaretypes pkg/xname spec/ --fix

.PHONY: env
env: ## Print Go environment
	@go env

.PHONY: version
version: ## Print Go version
	@go version

.PHONY: info
info: ## Show build variables
	@printf "$(CLR_BOLD)name$(CLR_RESET)     %s\n" "$(NAME)"
	@printf "$(CLR_BOLD)version$(CLR_RESET)  %s\n" "$(VERSION)"
	@printf "$(CLR_BOLD)commit$(CLR_RESET)   %s\n" "$(GIT_COMMIT)"
	@printf "$(CLR_BOLD)branch$(CLR_RESET)   %s\n" "$(GIT_BRANCH)"
	@printf "$(CLR_BOLD)os/arch$(CLR_RESET)  %s/%s\n" "$(GOOS)" "$(GOARCH)"
	@printf "$(CLR_BOLD)dirty$(CLR_RESET)    %s\n" "$(if $(git_dirty),yes,no)"

# ──────────────────────────────────────────────────────────────────────────────
#  Help
# ──────────────────────────────────────────────────────────────────────────────

.PHONY: help
help: ## Show this help
	@printf "\n$(CLR_BOLD)Usage:$(CLR_RESET)  make $(CLR_CYAN)<target>$(CLR_RESET)\n\n"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
	  awk 'BEGIN {FS = ":.*?## "}; {printf "  $(CLR_CYAN)%-28s$(CLR_RESET) %s\n", $$1, $$2}'
	@printf "\n"
