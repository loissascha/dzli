# dzli

A small DayZ connection helper for Linux. Give it a server's game address and
query port; dzli discovers the required mods, guides you through subscribing in
Steam, waits for local installation readiness, and launches DayZ.

## Requirements

- Linux x86-64 with **native Steam**, signed in and online.
- DayZ installed through Steam (app ID `221100`).
- Proton enabled for DayZ and Proton BattlEye Runtime installed.
- A terminal and the server's **game port and UDP query port**.

Start DayZ through Steam once to finish first-run setup. Select the DayZ client
rather than its Windows launcher when Steam asks for a launch option. Keep Steam
running and its downloads unpaused while using dzli.

No Steam API key, SteamCMD, Python, separate helper executable, or additional
account login is needed. 

## Get the binary

Download `dzli` from [Releases](https://github.com/loissascha/dzli/releases), then:

```sh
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

- [Configuration and stored files](docs/configuration.md)
- [Troubleshooting](docs/troubleshooting.md)
- [Architecture and technical decisions](docs/architecture.md)
- [Linux validation procedure](docs/linux-validation.md)
- [Contributing](CONTRIBUTING.md)
- [Instructions for coding agents](AGENTS.md)

The tool intentionally has no server-list service, telemetry, account credential
storage, automatic unsubscribe, or mod deletion.

## Using dzli as a Go library

The CLI uses the same Go package you can import in your application. If you
already ran `dzli setup`, your app can use that profile and Steam installation
immediately. You don't need to install or run the CLI binary.

### 1. Open the shared favorites list

From your Go module, install a revision containing the library:

```sh
go get github.com/loissascha/dzli@main
```

For local development before publishing, point your module at your checkout
instead:

```sh
go mod edit -replace github.com/loissascha/dzli=/absolute/path/to/dzli
go get github.com/loissascha/dzli
```

Save this as `main.go` and run `go run .` to query the player counts of your
saved servers. An unreachable server doesn't prevent the next query.

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/loissascha/dzli"
)

func main() {
    client, err := dzli.Open()
    if err != nil {
        log.Fatal(err)
    }
    favorites, err := client.Favorites()
    if err != nil {
        log.Fatal(err)
    }
    for _, f := range favorites {
        info, err := client.QueryInfo(context.Background(), f.Target)
        if err != nil {
            log.Printf("%s: %v", f.Name, err)
            continue
        }
        fmt.Printf("%s: %d/%d players\n", f.Name, info.Players, info.MaxPlayers)
    }
}
```

`Open()` uses the same [settings directory](docs/configuration.md) as the CLI.
For `--config-dir`, use `dzli.OpenWithOptions(dzli.Options{ConfigDir: dir})`.
Keep the client open: `Favorites()` and `Config()` read fresh data each time.
There is no `Close()` call.

### 2. Save a server and check its mods

The following functions can go below `main`. Pass the actual game address and
UDP query port. Saving a favorite works offline; adding the same address again
updates its name and query port. Use `client.RemoveFavorite(address)` to remove it.

```go
func saveAndInspect(ctx context.Context, client *dzli.Client,
    name, address string, queryPort int) error {
    target, err := dzli.NewTarget(address, queryPort)
    if err != nil {
        return err
    }
    if err := client.AddFavorite(dzli.Favorite{Name: name, Target: target}); err != nil {
        return err
    }
    mods, err := client.QueryMods(ctx, target)
    if err != nil {
        return err
    }
    snapshot, err := client.InspectMods(ctx, mods)
    if err != nil {
        return err
    }
    for _, item := range snapshot.Items {
        fmt.Printf("%s (%d): ready=%t %s\n",
            item.Mod.Name, item.Mod.ID, item.Ready, item.Reason)
    }
    return nil
}
```

`QueryInfo` and `QueryMods` work before setup. `InspectMods` needs local settings.
If `client.Config()` returns an error matching `os.ErrNotExist`, run `dzli setup`
or offer the user `client.Discover()` and `dzli.DayZLibraries(root)` choices.
Save the selected absolute paths and player name with
`client.SaveConfig(dzli.Config{SteamRoot: root, SteamExe: exe, Library: library, Profile: name})`.
`client.Doctor()` reports local installation problems.

### 3. Connect to a favorite

`Connect` runs the CLI's preparation and launch workflow. This example returns
the items needing attention to the caller rather than prompting in a terminal:

```go
func join(ctx context.Context, client *dzli.Client, f dzli.Favorite) (dzli.Snapshot, error) {
    var status dzli.Snapshot
    err := client.Connect(ctx, f.Target, dzli.ConnectOptions{
        OnProgress: func(e dzli.Event) {
            fmt.Println(e.Phase)
            if e.Phase == dzli.Inspected || e.Phase == dzli.Waiting {
                status = e.Snapshot
            }
        },
    })
    return status, err
}
```

If `errors.Is(err, dzli.ErrSubscriptionRequired)`, show the items where
`item.NeedsSubscriptionGuidance()` is true. On user selection, call
`client.OpenWorkshop(ctx, item.Mod.ID)`. The user subscribes in Steam, then
retries. To handle this in one call, supply `ConnectOptions.OnSubscriptions`;
it receives the snapshot and functions to open a page and refresh local status.
Return `nil` to start waiting for downloads or an error to stop.

Callbacks run synchronously. Run `Connect` off your UI thread and cancel its
context to stop waiting. A successful return means Steam received the launch
request. During a connection, reads remain available; competing writes or
connections return `dzli.ErrBusy`. For all methods, run `go doc github.com/loissascha/dzli.Client`.
