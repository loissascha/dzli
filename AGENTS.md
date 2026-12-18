# Working on dzli

Read `README.md`, `docs/architecture.md`, and `CONTRIBUTING.md` first.

## Product constraints

- Native Steam on Linux and Windows; macOS is for development/tests only.
- Single Go executable; no separate helper, Python, SteamCMD, or Steamworks SDK.
- No required API keys or third-party server-directory service.
- Direct connections require explicit game and query ports; never guess/scan.
- Favorites have user-defined names and persist both ports.
- Manual subscription occurs in Steam's Workshop UI.
- Favorites may show directly queried player counts. No server browser,
  auto-unsubscribe, or mod deletion.

## Code boundaries

- `internal/server`: A2S and DayZ binary decoding.
- `internal/steam`: native installation discovery, manifests, Steam invocation.
- `internal/workshop`: local readiness and non-destructive staging.
- `internal/connect`: workflow independent of UI, with injected operations.
- `internal/cli` and `internal/tui`: command wiring and presentation.
- `internal/config`, `internal/favorites`, `internal/vdf`: persistence/parsing.

Do not collapse these into the entry point or put network/filesystem workflow in
Bubble Tea update methods. Keep changes consistent with surrounding Go code.

## Invariants

- Missing/malformed mod metadata is an error, never an empty loadout.
- An existing directory alone does not establish installation readiness.
- Local manifests cannot prove remote Workshop freshness or server compatibility.
- Do not overwrite conflicting mod paths or modify Steam-owned manifests/content.
- Use argument arrays, not shell interpolation, for Steam invocation.
- Propagate cancellation and timeouts; do not kill the shared Steam client.
- Mutating CLI sessions hold `config.Lock`; persistence is atomic and versioned.
- Update documentation when changing command behavior or schemas.

## Verification

Run `gofmt -w cmd internal *.go`, `go vet ./...`, `go test -race ./...`, and `make linux windows`
for substantial changes. Tests use synthetic fixtures, temporary directories,
and loopback UDP; do not contact live servers without explicit user direction.

Actual joining requires native Steam/DayZ. Follow `docs/linux-validation.md`
and `docs/windows-validation.md` on their respective platforms. Distinguish
cross-compilation and Wine tests from native runtime validation.
