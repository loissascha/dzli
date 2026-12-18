VERSION ?= $(shell git describe --tags --match 'v[0-9]*' --always --dirty 2>/dev/null || echo dev)
export VERSION
RELEASE_TARGETS := release-patch release-minor release-major

.PHONY: build linux windows test check clean version $(RELEASE_TARGETS)

build:
	go build -trimpath -ldflags "-X main.version=$$VERSION" -o bin/dzli ./cmd/dzli

linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w -X main.version=$$VERSION" -o dist/dzli-linux-amd64 ./cmd/dzli

windows:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -X main.version=$$VERSION" -o dist/dzli-windows-amd64.exe ./cmd/dzli

version:
	@echo "$$VERSION"

$(RELEASE_TARGETS):
	@set -eu; \
	changes=$$(git status --porcelain); \
	if [ -n "$$changes" ]; then \
		echo "Commit or stash your changes before releasing." >&2; exit 1; \
	fi; \
	git fetch origin --tags; \
	tags=$$(git tag --sort=-version:refname); \
	latest=$$(printf '%s\n' "$$tags" | awk '/^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$$/ {print; exit}'); \
	latest=$${latest:-v0.0.0}; \
	IFS=.; set -- $${latest#v}; \
	case "$@" in \
		release-patch) next=v$$1.$$2.$$(( $$3 + 1 )) ;; \
		release-minor) next=v$$1.$$(( $$2 + 1 )).0 ;; \
		release-major) next=v$$(( $$1 + 1 )).0.0 ;; \
	esac; \
	echo "Tagging HEAD: $$latest -> $$next"; \
	git tag -a "$$next" -m "Release $$next"; \
	git push origin "refs/tags/$$next"

test:
	go test -race ./...

check:
	go vet ./...
	go test -race ./...

clean:
	rm -rf bin dist
