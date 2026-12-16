# Miso Template build for GNU Make. The ZMakefile has the same targets in
# zmake task syntax. "zmake parity" proves that the two files agree.
# SPDX-License-Identifier: MPL-2.0

# The pinned toolchain from tools.lock is in .tools/ (zmake tools-install).
# Set a variable on the command line to use another binary.
SHELL := bash
TOOLS ?= $(shell pwd)/.tools
GO ?= $(TOOLS)/go/bin/go
GOLANGCI_LINT ?= $(TOOLS)/bin/golangci-lint
OKFW ?= $(TOOLS)/bin/okfw
SEMSCOPE ?= $(TOOLS)/bin/semscope
LEXISCOPE ?= $(TOOLS)/bin/lexiscope
ZMAKE ?= $(TOOLS)/bin/zmake
WHAC ?= $(TOOLS)/bin/whac
SHELLCHECK ?= $(TOOLS)/bin/shellcheck
GOVULNCHECK ?= $(TOOLS)/bin/govulncheck
GOTESTSUM ?= $(TOOLS)/bin/gotestsum
export PATH := $(TOOLS)/go/bin:$(TOOLS)/bin:$(PATH)
export GOTOOLCHAIN := local

# BINARY is the name of the program. Phase 3 changes it to miso-template
# (ADR-0002).
BINARY := consul-template
GO_MODULE := github.com/hashicorp/consul-template
GIT_COMMIT := $(shell git rev-parse HEAD)
GIT_DIRTY := $(if $(shell git status --porcelain),+CHANGES)
# CALVER is the CalVer number of a release (YYYYMM.N). The default is the
# CalVer tag on HEAD. "dist" puts it in the version as SemVer build metadata.
CALVER ?= $(shell scripts/calver.sh current)
GO_LDFLAGS := -X $(GO_MODULE)/version.GitCommit=$(GIT_COMMIT)$(GIT_DIRTY)
GO_TAGS ?=
CGO_ENABLED ?= 0
# DIST_ARCHES are the Linux architectures of a release (ADR-0005).
DIST_ARCHES := amd64 arm64
# TEST_PKGS selects the Go packages of the main module for "test".
TEST_PKGS ?= ./...
# VULN_STRICT=1 makes "vuln" fail on a reachable vulnerability. With 0, it only
# reports.
VULN_STRICT ?= 1
# VULN_MODE=binary makes "vuln" scan the built program, not the source of the
# main module.
VULN_MODE ?= source
HELP_FILE := Makefile

.DEFAULT_GOAL := help

.PHONY: help tools tools-install parity shellcheck fmt vet lint-go lint-code
.PHONY: lint-docs secrets licenses vuln wiki changelog calver tidy tidy-check
.PHONY: dev test loc clean version verify ci dist

## help: list the targets
help:
	@grep -E '^## ' $(HELP_FILE) | sed -e 's/^## /  /'

## tools: compare the installed tools with tools.lock
tools:
	scripts/check-tools.sh

## tools-install: install the pinned toolchain from tools.lock into .tools/ (Linux amd64)
tools-install:
	scripts/install-tools.sh

## parity: prove that the Makefile and the ZMakefile agree
parity:
	MAKE_CMD=make ZMAKE_CMD="$(ZMAKE)" scripts/check-make-parity.sh

## shellcheck: lint the shell scripts
shellcheck:
	$(SHELLCHECK) -x scripts/*.sh

## fmt: fail if gofmt would change a Go file
fmt:
	GO="$(GO)" scripts/check-gofmt.sh

## vet: run go vet on each Go module
vet:
	GO="$(GO)" scripts/vet.sh

## lint-go: run strict golangci-lint on the changed lines of each Go module
lint-go:
	GO="$(GO)" GOLANGCI_LINT="$(GOLANGCI_LINT)" scripts/lint-go.sh

## lint-code: check Go code against NASA Power of 10 with semscope (ratchet)
lint-code:
	GO="$(GO)" SEMSCOPE="$(SEMSCOPE)" scripts/lint-code.sh

## lint-docs: check Markdown, the wiki and Go comments against ASD-STE100 with lexiscope (ratchet)
lint-docs:
	GO="$(GO)" LEXISCOPE="$(LEXISCOPE)" scripts/lint-docs.sh

## secrets: scan changed lines and the fork history for secrets with whac; write SARIF to bin/reports
secrets:
	GO="$(GO)" WHAC="$(WHAC)" scripts/secrets.sh

## licenses: check that each Go module dependency has an open source license (ADR-0001); write the list to bin/reports
licenses:
	GO="$(GO)" scripts/licenses.sh

## vuln: report reachable vulnerabilities with govulncheck (VULN_STRICT=1, the default, fails on one)
vuln:
	GO="$(GO)" GOVULNCHECK="$(GOVULNCHECK)" VULN_STRICT=$(VULN_STRICT) VULN_MODE=$(VULN_MODE) scripts/vuln.sh

## wiki: check the OKF wiki schema and links
wiki:
	$(OKFW) validate --all
	scripts/check-wiki-links.sh

## changelog: check that CHANGELOG.md obeys Keep a Changelog 1.1.0 and the version rules
changelog:
	scripts/check-changelog.sh CHANGELOG.md

## calver: print the CalVer number for a release in this month
calver:
	@scripts/calver.sh next

## tidy: tidy the go.mod files of each module
tidy:
	GO="$(GO)" scripts/tidy.sh

## tidy-check: fail if go mod tidy would change a go.mod or go.sum file
tidy-check:
	GO="$(GO)" scripts/check-tidy.sh

## dev: build bin/$(BINARY) for this machine
dev:
	CGO_ENABLED=$(CGO_ENABLED) $(GO) build -trimpath -ldflags "$(GO_LDFLAGS)" -tags "$(GO_TAGS)" -o bin/$(BINARY) .

## test: run the unit tests of each Go module with the race detector (TEST_PKGS selects packages)
test:
	GOTESTSUM="$(GOTESTSUM)" GO_TAGS="$(GO_TAGS)" scripts/test.sh $(TEST_PKGS)

## loc: count the lines of code by group
loc:
	scripts/loc-report.sh

## clean: remove build artifacts
clean:
	rm -rf bin/ pkg/

## version: print the version that a build puts in the binary
version:
	@scripts/version.sh $(CALVER)

## verify: run every local quality gate
verify: tools parity shellcheck fmt vet lint-go lint-code lint-docs secrets licenses wiki changelog tidy-check dev test

## ci: the CI workflow: every quality gate and the vulnerability report (run tools-install first)
ci: verify vuln

## dist: build the Linux release archives (tar.gz) and their SHA256SUMS in pkg/dist (ADR-0005)
dist:
	for arch in $(DIST_ARCHES); do CGO_ENABLED=$(CGO_ENABLED) GOOS=linux GOARCH=$$arch $(GO) build -trimpath -ldflags "$(GO_LDFLAGS)" -tags "$(GO_TAGS)" -o pkg/linux_$$arch/$(BINARY) . || exit 1; done
	scripts/dist.sh $(BINARY) "$$(scripts/version.sh $(CALVER))" $(DIST_ARCHES)

# pkg/linux_ARCH/$(BINARY) builds a release binary for Linux on ARCH.
pkg/linux_%/$(BINARY):
	CGO_ENABLED=$(CGO_ENABLED) GOOS=linux GOARCH=$* $(GO) build -trimpath -ldflags "$(GO_LDFLAGS)" -tags "$(GO_TAGS)" -o $@ .
