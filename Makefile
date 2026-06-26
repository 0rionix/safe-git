# safe-git Makefile. Convenience targets for building, testing, and packaging.
# All cross-compilation uses only the Go toolchain; no external deps.

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
MODULE  := github.com/0rionix/safe-git
CMDS    := safe-git safe-gh sgit sgh

GO      ?= go
LDFLAGS := -s -w

.PHONY: all build test vet clean install release $(CMDS)

all: build

build:
	$(GO) build ./...

# Build all four binaries for the host platform into ./bin.
$(CMDS):
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o ./bin/$@ ./cmd/$@

vet:
	$(GO) vet ./...

test:
	$(GO) test ./...

# Install all four binaries into GOBIN / GOPATH/bin.
install:
	@for cmd in $(CMDS); do \
		echo "installing $$cmd"; \
		$(GO) install -trimpath -ldflags "$(LDFLAGS)" ./cmd/$$cmd || exit 1; \
	done

# Package release archives for every supported platform into ./dist.
# Archive naming matches install.sh / install.ps1 expectations:
#   safe-git_<version>_<os>_<arch>.{tar.gz,zip}
DIST     := dist
PLATFORMS := linux/amd64 linux/arm64 linux/arm darwin/amd64 darwin/arm64 windows/amd64 windows/arm64

release: clean
	@mkdir -p $(DIST)
	@for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; \
		echo "==> $$os/$$arch"; \
		mkdir -p $(DIST)/staging; \
		for cmd in $(CMDS); do \
			ext=""; [ $$os = windows ] && ext=".exe"; \
			GOOS=$$os GOARCH=$$arch $(GO) build -trimpath -ldflags "$(LDFLAGS)" \
				-o $(DIST)/staging/$$cmd$$ext ./cmd/$$cmd || exit 1; \
		done; \
		if [ $$os = windows ]; then \
			( cd $(DIST)/staging && zip -q "../safe-git_$(VERSION)_$${os}_$${arch}.zip" ./* ); \
		else \
			( cd $(DIST)/staging && tar -czf "../safe-git_$(VERSION)_$${os}_$${arch}.tar.gz" * ); \
		fi; \
		rm -rf $(DIST)/staging; \
	done
	@ls -lh $(DIST)

clean:
	rm -rf ./bin ./dist
