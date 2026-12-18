# Qrier Makefile
#
#   make run        run from source (pass flags with ARGS="--port 9000")
#   make build      build ./qrier for this machine
#   make build-all  cross-compile release binaries (plus license files) into dist/
#   make test       run the unit tests

BINARY  := qrier
DIST    := dist

# Version comes from the latest git tag (e.g. v0.1.0 -> 0.1.0). Without a tag
# it falls back to the short commit hash, and to "dev" outside a git repo.
# Override with: make build VERSION=1.2.3
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null | sed 's/^v//' || echo dev)
ifeq ($(VERSION),)
VERSION := dev
endif

# -s -w strips debug symbols for smaller binaries.
# -X sets the main.version string variable at link time.
LDFLAGS := -s -w -X main.version=$(VERSION)

# CGO_ENABLED=0 gives a fully static binary with no C toolchain needed,
# which is what makes cross-compiling from Ubuntu work.
export CGO_ENABLED := 0

PLATFORMS := linux/amd64 linux/arm64 windows/amd64

.PHONY: run build build-all test clean

run:
	go run -ldflags "$(LDFLAGS)" . $(ARGS)

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY)$(shell go env GOEXE) .

build-all:
	@mkdir -p $(DIST)
	@for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; ext=""; \
		if [ "$$os" = "windows" ]; then ext=".exe"; fi; \
		out="$(DIST)/$(BINARY)-$(VERSION)-$$os-$$arch$$ext"; \
		echo "building $$out"; \
		GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags "$(LDFLAGS)" -o "$$out" . || exit 1; \
	done
	@# The licenses of bundled third-party code must ship with the binaries.
	@cp LICENSE THIRD_PARTY_NOTICES.md README.md $(DIST)/

test:
	go test ./...

clean:
	rm -rf $(DIST) $(BINARY) $(BINARY).exe
