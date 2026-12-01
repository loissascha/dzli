VERSION ?= dev

.PHONY: build linux test check clean

build:
	go build -trimpath -ldflags "-X main.version=$(VERSION)" -o bin/dzli ./cmd/dzli

linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o dist/dzli-linux-amd64 ./cmd/dzli

test:
	go test -race ./...

check:
	go vet ./...
	go test -race ./...

clean:
	rm -rf bin dist
