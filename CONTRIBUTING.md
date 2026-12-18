# Contributing

## Development

Use the Go version in `go.mod`. No Steam account is needed for automated tests.

```sh
go mod download
make build
make check
make linux windows
```

`make check` runs vet and race-enabled tests. `make linux` and `make windows`
cross-compile x86-64 executables without CGO. On Windows, use `go test ./...`
and `go build -o dzli.exe ./cmd/dzli` from PowerShell. macOS is a development/test host, not a
supported DayZ runtime.

Before submitting changes:

```sh
gofmt -w cmd internal *.go
go vet ./...
go test -race ./...
```

Parser fuzz targets can be exercised separately:

```sh
go test ./internal/server -run '^$' -fuzz '^FuzzDecodeMods$' -fuzztime 20s
go test ./internal/server -run '^$' -fuzz '^FuzzParseRules$' -fuzztime 20s
go test ./internal/vdf -run '^$' -fuzz '^FuzzParse$' -fuzztime 20s
```

## Design and testing

Read [architecture](docs/architecture.md) before changing subsystem boundaries.

- Put protocols, Steam discovery, persistence, and staging outside CLI/TUI code.
- Prefer standard-library implementation when practical.
- Keep binary wire data as bytes and validate length/count fields.
- Preserve explicit game/query-port semantics.
- Test consequential behavior: corrupt packets, partial manifests, cancellations,
  conflicting paths, schema compatibility, and preventing premature launch.
- Use temporary directories and local UDP sockets. Ordinary tests must not access
  a real Steam installation or public game servers.
- Document whether new fixtures are synthetic or captured; remove private data
  from captured fixtures.
- Change user docs alongside flags, persistence, or workflow changes.
- Preserve unknown user files; never fix discovery by rewriting Steam manifests.

`connect.Runner` is the injection seam for workflow tests; no elaborate mocking
framework is required.

## Releases

CI checks Linux, Windows and macOS and uploads Linux and Windows binaries. Version tags matching
`v*` run the release workflow, creating a tarball, ZIP, checksums and a draft GitHub release.
`main.version` is injected with `-ldflags` at build time.

Follow [Linux validation](docs/linux-validation.md) and
[Windows validation](docs/windows-validation.md) before publishing. Build/test
success alone must not be described as a successful DayZ connection.
