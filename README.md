# dzli

A small DayZ connection helper for Linux and Windows. Give it a server's game address and
query port; dzli discovers the required mods, guides you through subscribing in
Steam, waits for local installation readiness, and launches DayZ.

## Requirements

- Linux or Windows x86-64 with **native Steam**, signed in and online.
- DayZ installed through Steam (app ID `221100`).
- Linux: Proton enabled for DayZ and Proton BattlEye Runtime installed.
- Windows 10/11: local Steam libraries and a writable NTFS DayZ directory
  for mod junctions. Native Steam/DayZ joining on Windows awaits validation.
- A terminal and the server's **game port and UDP query port**.

Start DayZ through Steam once to finish first-run setup. Select the DayZ client
rather than its Windows launcher when Steam asks for a launch option. Keep Steam
running and its downloads unpaused while using dzli.

No Steam API key, SteamCMD, Python, separate helper executable, or additional
account login is needed. 

## Get the binary

Download the standalone binary for your platform from [Releases](https://github.com/loissascha/dzli/releases).
`SHA256SUMS` contains checksums for both binaries.
For a development build, see [Contributing](CONTRIBUTING.md).

**Windows** (PowerShell in the download folder):

```powershell
Rename-Item .\dzli-windows-amd64.exe dzli.exe
.\dzli.exe setup
.\dzli.exe doctor
.\dzli.exe connect dayz.example.org:2302 --query-port 27016
```

**Linux**:

```sh
mv dzli-linux-amd64 dzli
chmod +x dzli
./dzli setup
```

## Quick start

```sh
./dzli setup
./dzli connect dayz.example.org:2302 --query-port 27016
./dzli connect dayz.example.org:2302 --query-port 27016 --favorite
./dzli favorites
```

### Subscribing to mods

dzli uses Steam's local item records to separate subscription guidance from
download readiness. Known items awaiting updates or installation show a status
instead of a Workshop link. If only known items need attention, dzli automatically
waits for Steam.

For items without a local Steam record, dzli displays a Workshop menu:

1. Select an item to open its Workshop page in the Steam client.
2. Click **Subscribe** yourself. Accept any dependencies Steam offers.
3. Use **Refresh local mod status** to remove items Steam has now recorded. This only works after the workshop item is fully downloaded, so when clicking **Subscribe** on multiple items it might take a while until all of them are removed from the list.
4. Repeat for remaining items, then choose **Wait for Steam downloads**.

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

In `favorites`, press `r` to reload saved servers and refresh player counts,
including changes made by another application using dzli.

## Documentation

- [Using dzli as a Go library](docs/library.md)
- [Configuration and stored files](docs/configuration.md)
- [Troubleshooting](docs/troubleshooting.md)
- [Architecture and technical decisions](docs/architecture.md)
- [Linux validation procedure](docs/linux-validation.md)
- [Windows validation procedure](docs/windows-validation.md)
- [Contributing](CONTRIBUTING.md)
- [Instructions for coding agents](AGENTS.md)

The tool intentionally has no server-list service, telemetry, account credential
storage, automatic unsubscribe, or mod deletion.
