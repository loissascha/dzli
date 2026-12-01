# dzli

A small DayZ connection helper for Linux. Give it a server's game address and
query port; dzli discovers the required mods, guides you through subscribing in
Steam, waits for local installation readiness, and launches DayZ.

**Status:** first implementation, awaiting real-world Steam/Proton validation.
Automated tests use synthetic server responses and Steam manifests. Building and
testing on macOS does not establish that joining a server works on Linux.

## Requirements

- Linux x86-64 with **native Steam**, signed in and online.
- DayZ installed through Steam (app ID `221100`).
- Proton enabled for DayZ and Proton BattlEye Runtime installed.
- A terminal and the server's **game port and UDP query port**.

Start DayZ through Steam once to finish first-run setup. Select the DayZ client
rather than its Windows launcher when Steam asks for a launch option. Keep Steam
running and its downloads unpaused while using dzli.

No Steam API key, SteamCMD, Python, separate helper executable, or additional
account login is needed. Flatpak Steam is outside this release's scope.

## Get the binary

When a release is published, download `dzli-linux-amd64.tar.gz` and `SHA256SUMS`
from [Releases](https://github.com/loissascha/dzli/releases), then:

```sh
sha256sum -c SHA256SUMS
tar -xzf dzli-linux-amd64.tar.gz
chmod +x dzli
./dzli setup
```

Until then, build from source with the Go version specified in `go.mod`:

```sh
make linux
# Copy dist/dzli-linux-amd64 to your Linux machine as dzli.
```

The Linux binary is built with CGO disabled. Go is needed to build, not to run it.
`make build` builds for your current machine; macOS builds support development,
help, tests, and favorite editing, but not Steam setup or game launching.

## Quick start

```sh
./dzli setup
./dzli connect dayz.example.org:2302 --query-port 27016
./dzli connect dayz.example.org:2302 --query-port 27016 --favorite
./dzli favorites
```

The example ports are illustrative, not inferred defaults. Ask the server operator
or consult the server's listing for its actual query port.

`connect` automatically opens setup when configuration is missing and it is run
in a terminal. `--favorite` first asks for a server name and saves it; a subsequent
connection failure does not remove that favorite.

### Subscribing to mods

dzli uses Steam's local item records to separate subscription guidance from
download readiness. Known items awaiting updates or installation show a status
instead of a Workshop link. If only known items need attention, dzli automatically
waits for Steam. App-wide pending updates do not mean every mod needs updating.

For items without a local Steam record, dzli displays a Workshop menu:

1. Select an item to open its Workshop page in the Steam client.
2. Click **Subscribe** yourself. Accept any dependencies Steam offers.
3. Use **Refresh local mod status** to remove items Steam has now recorded.
4. Repeat for remaining items, then choose **Wait for Steam downloads**.

Local records do not prove the current account is subscribed. Already subscribed
items can still appear before Steam records them locally. Unreadable manifests
are reported as inspection problems, not missing subscriptions. Missing files for
recorded items are reported for attention in Steam. The menu also refreshes after
opening an item, keeping the same item selected if it remains. If it disappears,
selection moves to the next item at that position, or the previous item at the end.

dzli checks Steam's local manifests and mod files, then stages links and sends a
launch request to Steam. Progress is a count/status, not a fabricated percentage.
Ctrl+C cancels dzli; Steam subscriptions and downloads continue independently.

**Readiness is based on Steam's locally recorded state.** dzli does not independently
verify remote Workshop freshness, server mod hashes, or all transitive dependencies.
Keep Steam online and let its downloads finish. A server using an older mod version
can still reject the connection.

## Commands

| Command | Purpose |
| --- | --- |
| `setup` (`init`) | Discover Steam/libraries and save a player profile name |
| `connect <host:game-port> --query-port <port>` | Prepare mods and launch |
| `connect … --favorite` | Ask for a name and save before connecting |
| `favorites` | Interactive favorites list |
| `favorites add <host:game-port> --query-port <port> [--name "Name"]` | Save or update a favorite |
| `favorites remove <host:game-port>` | Remove with confirmation |
| `doctor` | Diagnose local configuration and installation paths |
| `--version`, `--help` | Version and command help |

Favorites use arrows or `j`/`k`, Enter to connect, `d` to remove with `y`/`n`
confirmation, `r` to refresh player counts, and `q` to exit. Names are user-defined.
Player counts load asynchronously from each saved query port, without API keys or
a directory service. The list appears immediately with `Players: …`; individual
results show the server-reported current/max players, or `Unavailable` on failure.
Queries run up to four at a time with a three-second timeout each and are cancelled
when leaving the page. Counts refresh on opening the page or pressing `r`, not on
a timer. Both ports are saved, so choosing a favorite needs no flags.

Use `--wait-timeout 1h` on `connect` or `favorites` for large downloads (default:
30 minutes after subscription guidance). All commands accept `--config-dir <path>`.
`DZLI_ACCESSIBLE=1` enables Huh's accessible prompts; the favorites screen remains
a Bubble Tea UI.

## Documentation

- [Configuration and stored files](docs/configuration.md)
- [Troubleshooting](docs/troubleshooting.md)
- [Architecture and technical decisions](docs/architecture.md)
- [Linux validation procedure](docs/linux-validation.md)
- [Contributing](CONTRIBUTING.md)
- [Instructions for coding agents](AGENTS.md)

The tool intentionally has no server-list service, telemetry, account credential
storage, automatic unsubscribe, or mod deletion.
