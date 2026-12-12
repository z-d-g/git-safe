# git-safe — build, test, and install the git guardrail shim.
#
# The binary must be named "git" and sit earlier on PATH than the real
# git. Default install target: $(PREFIX)/bin/git with
# PREFIX=$(HOME)/.local (override with PREFIX=<dir>; DESTDIR=<dir>
# stages an install for packaging).

PREFIX ?= $(HOME)/.local
BINDIR := $(PREFIX)/bin
BINARY := git
DISTNAME := git-safe
LDFLAGS := -s -w
GOFLAGS := -buildvcs=false -trimpath
CGO_ENABLED := 0

# Version for release archives: nearest git tag, else v0.0.0.
VERSION ?= $(shell git describe --tags --abbrev=0 2>/dev/null || echo v0.0.0)
SEMVER := $(patsubst v%,%,$(VERSION))
TAG := v$(SEMVER)
PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64
DIST := dist

.PHONY: build install uninstall test test-race battery vet fmt fmt-check shell-lint ci check clean dist tag publish release

build:
	CGO_ENABLED=$(CGO_ENABLED) go build $(GOFLAGS) -ldflags="$(LDFLAGS)" -o $(BINARY) ./cmd/git

install: build
	install -d "$(DESTDIR)$(BINDIR)"
	@target="$(DESTDIR)$(BINDIR)/$(BINARY)"; \
	if [ "$$(realpath "$(BINARY)")" = "$$(realpath "$(DESTDIR)$(BINDIR)")/$(BINARY)" ]; then \
		echo "already installed: $$target"; \
	else \
		install -m 0755 "$(BINARY)" "$$target"; \
		echo "installed: $$target"; \
	fi
	@echo "verify:    PATH precedence — command -v git should print $(BINDIR)/$(BINARY)"

uninstall:
	rm -f "$(DESTDIR)$(BINDIR)/$(BINARY)"

# Unit tests: compile the test binary into the tree before running it,
# so this also works on machines with a noexec /tmp.
test:
	mkdir -p .testbin && go test $(GOFLAGS) -c -o .testbin/guard.test ./internal/guard && ./.testbin/guard.test; rc=$$?; rm -rf .testbin; exit $$rc

# Race-detector variant (needs CGO). Compiled into the tree for the
# same noexec-/tmp reason as `test`.
test-race:
	mkdir -p .testbin && CGO_ENABLED=1 go test -race $(GOFLAGS) -c -o .testbin/guard.test ./internal/guard && ./.testbin/guard.test; rc=$$?; rm -rf .testbin; exit $$rc

battery: build
	./tests/battery.sh

vet:
	go vet ./...

fmt:
	gofmt -w cmd internal

# CI gate: formatting, vet, unit tests, battery, shell lint. No mutations.
fmt-check:
	@test -z "$$(gofmt -l cmd internal)" || { echo "gofmt needed:"; gofmt -l cmd internal; exit 1; }

shell-lint:
	shellcheck -S warning tests/battery.sh
	shfmt -d -s -i 2 -ci -bn tests/battery.sh

ci: fmt-check vet test battery shell-lint

check: ci

# Cross-platform archives (linux/darwin only: the shim uses syscall.Exec).
.PHONY: dist
dist:
	@rm -rf $(DIST)
	@mkdir -p $(DIST)
	@set -e; for p in $(PLATFORMS); do \
		os=$$(echo $$p | cut -d/ -f1); arch=$$(echo $$p | cut -d/ -f2); \
		stage=$(DIST)/$(DISTNAME)_$(SEMVER)_$${os}_$${arch}; \
		mkdir -p $$stage; \
		echo "building $$os/$$arch"; \
		GOOS=$$os GOARCH=$$arch CGO_ENABLED=$(CGO_ENABLED) go build $(GOFLAGS) -ldflags="$(LDFLAGS)" \
			-o $$stage/$(BINARY) ./cmd/git; \
		cp README.md LICENSE $$stage/; \
		tar -czf $(DIST)/$(DISTNAME)_$(SEMVER)_$${os}_$${arch}.tar.gz -C $(DIST) $$(basename $$stage); \
		rm -rf $$stage; \
	done
	@cd $(DIST) && sha256sum *.tar.gz > checksums.txt 2>/dev/null || \
		(cd $(DIST) && shasum -a 256 *.tar.gz > checksums.txt)
	@echo "-> $(DIST)"
	@ls -1 $(DIST)

# Tagging: creates the annotated tag locally (checks a clean tree).
# Use `make tag VERSION=x.y.z`, then `make publish VERSION=x.y.z` to
# push the tag and trigger the GitHub release workflow.
.PHONY: tag
tag:
	@if [ "$(SEMVER)" = "0.0.0" ]; then \
		echo "VERSION required, e.g. make tag VERSION=1.0.0"; exit 1; fi
	@if ! printf '%s' "$(SEMVER)" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$$'; then \
		echo "VERSION must look like 1.0.0 or 1.0.0-rc.1"; exit 1; fi
	@if [ -n "$$(git status --porcelain)" ]; then \
		echo "working tree is dirty; commit first"; exit 1; fi
	@if git rev-parse -q --verify "refs/tags/$(TAG)" >/dev/null; then \
		echo "tag $(TAG) already exists"; exit 1; fi
	git tag -a "$(TAG)" -m "$(DISTNAME) $(SEMVER)"
	@echo "tagged $(TAG)"

.PHONY: publish
publish:
	@if [ -z "$$(git tag -l '$(TAG)')" ]; then \
		echo "tag $(TAG) does not exist; run 'make tag VERSION=$(SEMVER)'"; exit 1; fi
	git push origin "$(TAG)"
	@echo "pushed $(TAG) — GitHub Actions now builds the release"

# Full local release: verify, dist, tag. Publishing stays separate.
.PHONY: release
release: ci dist tag
	@echo ""
	@echo "release $(TAG) prepared."
	@echo "inspect $(DIST)/, then run: make publish VERSION=$(SEMVER)"

clean:
	rm -f $(BINARY)
	rm -rf .testbin $(DIST)
