# Using dzli from Go

Your application can take a new user from first launch to a DayZ connection
without installing or running the dzli CLI. Both use the same Go client and
[settings and favorites](configuration.md). A profile created in either works
in the other.

## 1. Open a client and check first-run status

From your Go module, run:

```sh
go get github.com/loissascha/dzli
```

Save this as `main.go` and run `go run .`. It only reads local state. With no
settings yet, it shows the Steam installations and DayZ libraries it finds.

```go
package main

import (
    "fmt"
    "log"

    "github.com/loissascha/dzli"
)

func main() {
    client, err := dzli.Open()
    if err != nil {
        log.Fatal(err)
    }
    configured, err := client.IsConfigured()
    if err != nil {
        log.Fatal(err)
    }
    if configured {
        cfg, err := client.Config()
        if err != nil {
            log.Fatal(err)
        }
        fmt.Println("Profile:", cfg.Profile, "Library:", cfg.Library)
        return
    }

    found := client.Discover()
    fmt.Println("Steam executable:", found.SteamExe)
    for _, root := range found.Roots {
        libraries, err := dzli.DayZLibraries(root)
        if err != nil {
            log.Printf("%s: %v", root, err)
            continue
        }
        fmt.Println("Steam root:", root, "DayZ libraries:", libraries)
    }
}
```

`Open()` uses `%APPDATA%\dzli` on Windows and `${XDG_CONFIG_HOME:-$HOME/.config}/dzli`
on Linux and macOS. For a separate profile
directory, use `dzli.OpenWithOptions(dzli.Options{ConfigDir: dir})`, equivalent to
the CLI's `--config-dir`. `client.ConfigDir()` gives the resolved directory.
Reuse the client across goroutines. It needs no `Close()` call.

`IsConfigured()` returns `false, nil` only when settings are missing. Invalid
settings return an error. A valid configuration can still point to an unmounted
drive; use `client.Doctor()` to check current paths.

## 2. Set up Steam and DayZ

Setup and launching require native Steam on Linux or Windows. Check
`dzli.RequireSupportedPlatform()` if your UI needs to enable those actions.
`RequireLinux()` still checks Linux specifically. On Linux, enable Proton and
install Proton BattlEye Runtime. On Windows, use a writable NTFS game directory
and local Workshop content. Launch the DayZ client once through Steam.
Keep Steam online with downloads enabled. Server queries and favorites work
before setup.

Ask for a player name. On a machine with one Steam root, a discoverable executable
and one DayZ installation, this is the entire setup call:

```go
func firstRun(client *dzli.Client, name string) error {
    return client.Setup(dzli.SetupOptions{Profile: name})
}
```

`Setup` resolves `~` and symlinks, checks the executable, verifies the DayZ
manifest and game directory, and saves the settings atomically. It never prompts.
If a path is missing or ambiguous, the error contains the choices. Here's a
version that lets your application supply a picker (add `errors` to the imports):

```go
func configure(client *dzli.Client, name string,
    pick func(field string, candidates []string) (string, error)) error {
    opts := dzli.SetupOptions{Profile: name}
    for {
        err := client.Setup(opts)
        var choice *dzli.SelectionError
        if !errors.As(err, &choice) {
            return err // success or a validation, storage or platform error
        }
        path, err := pick(choice.Field, choice.Candidates)
        if err != nil {
            return err
        }
        if path == "" {
            return errors.New("no path selected")
        }
        switch choice.Field {
        case "SteamRoot":
            opts.SteamRoot = path
        case "SteamExe":
            opts.SteamExe = path
        case "Library":
            opts.Library = path
        default:
            return choice
        }
    }
}
```

Offer manual entry when the candidate list is empty. The picker runs after
`Setup` returns, so no lock is held while the user decides. To show all choices
up front, populate a form with these values and pass the selections together
as `SetupOptions`:

| Field | Where to get it |
| --- | --- |
| `SteamRoot` | `client.Discover().Roots` lists native Steam directories containing `steamapps`. |
| `SteamExe` | `client.Discover().SteamExe` uses `PATH` on Linux or the single detected root's `steam.exe` on Windows. If empty, `Setup` tries the selected Windows root before requesting a path. |
| `Library` | `dzli.DayZLibraries(root)` finds libraries with DayZ, including secondary drives. `dzli.SteamLibraries(root)` lists all mounted Steam libraries. Select the directory **containing** `steamapps`, not `steamapps/common/DayZ`. |
| `Profile` | Ask the player. `dzli.ValidateProfile(name)` provides immediate input validation. |

For manual paths, `dzli.ExpandPath` resolves aliases before checking
`dzli.ValidateSteamRoot`, `dzli.ValidateSteamExecutable` or `dzli.GameDir`.
`GameDir` returns the actual game directory. A manually selected library need
not appear in Steam's library list.

## 3. Change settings and diagnose problems

Read `client.Config()` to prefill your form. Pass **only changed fields** to
`Setup` to keep the latest saved values for the rest:

```go
func changeProfile(client *dzli.Client, name string) error {
    if err := dzli.ValidateProfile(name); err != nil {
        return err
    }
    return client.Setup(dzli.SetupOptions{Profile: name})
}
```

Empty fields mean “keep the saved value.” Changing `SteamRoot` triggers fresh
DayZ library discovery unless you specify `Library`. On Windows a changed root
also triggers fresh executable discovery unless you supply `SteamExe`. `Setup` rechecks the
installation even for a profile edit. `SaveConfig` is the lower-level option:
it writes a **complete** configuration with absolute paths and validates the
file format without checking installed files.

`client.Doctor()` returns errors in `Runtime`, `Config`, `SteamRoot`, `SteamExe`,
`Library` and `Metadata`, plus `GameDir` and `WorkshopManifests`. If `Config`
failed, installation checks were skipped. Show the problem before offering
recovery. Only after the user agrees to discard invalid settings, retry `Setup`
with `ReplaceInvalid: true` and a new profile.

## 4. Query a server and manage favorites

Create a target from the game address and **explicit UDP query port**. Neither
query adds a favorite. The remaining examples use `context` for cancellation.

```go
func query(ctx context.Context, client *dzli.Client, address string, port int) error {
    target, err := dzli.NewTarget(address, port)
    if err != nil {
        return err
    }
    info, err := client.QueryInfo(ctx, target)
    if err != nil {
        return err
    }
    fmt.Printf("%d/%d players\n", info.Players, info.MaxPlayers)
    mods, err := client.QueryMods(ctx, target)
    if err != nil {
        return err
    }
    for _, mod := range mods {
        fmt.Println(mod.ID, mod.Name)
    }
    return nil
}
```

`QueryInfo` and `QueryMods` are independent. Treat a failed mod query as unknown,
not an empty loadout. To save a server offline, use the same target constructor:

```go
func saveFavorite(client *dzli.Client, name, address string, queryPort int) error {
    target, err := dzli.NewTarget(address, queryPort)
    if err != nil {
        return err
    }
    return client.AddFavorite(dzli.Favorite{Name: name, Target: target})
}
```

- `client.Favorites()` returns the ordered saved list and an error. The first
  list is empty. Refresh by calling it again; edits from the CLI appear immediately.
- `AddFavorite` with the same game address updates the name and query port in
  place. `dzli.ValidateFavoriteName` checks a name before submission.
- After confirmation, call `client.RemoveFavorite(f.Address)`. A missing entry
  returns an error matching `dzli.ErrFavoriteNotFound`.
- To refresh counts, call `client.QueryInfo(ctx, f.Target)` for each favorite.
  The CLI limits concurrency to four queries and cancels old work on refresh.

## 5. Direct connect or join a favorite

For direct connect, call `directConnect(ctx, client, "dayz.example.org:2302", 27016)`
with your server's actual address and query port. For a saved server, call
`join(ctx, client, f.Target)`.
`Connect` does its own mod query, inspection, readiness wait, staging and launch.
You don't need to save a favorite or call any of those steps first.

```go
func directConnect(ctx context.Context, client *dzli.Client,
    address string, queryPort int) (dzli.Snapshot, error) {
    target, err := dzli.NewTarget(address, queryPort)
    if err != nil {
        return dzli.Snapshot{}, err
    }
    return join(ctx, client, target)
}

func join(ctx context.Context, client *dzli.Client, target dzli.Target) (dzli.Snapshot, error) {
    var status dzli.Snapshot
    err := client.Connect(ctx, target, dzli.ConnectOptions{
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

Run `Connect` off the UI thread. Callbacks run synchronously. Phases are
`Querying`, `Inspected`, `Waiting` (when needed), `Staging`, `Launching` and
`HandedOff`. A nil error means the launch request was handed to Steam, not
that the player joined.

### Subscriptions and downloads

If `errors.Is(err, dzli.ErrSubscriptionRequired)`, use the returned snapshot
to show items where `item.NeedsSubscriptionGuidance()` is true. When the user
selects one, call `client.OpenWorkshop(ctx, item.Mod.ID)`. The user clicks
**Subscribe** in Steam and accepts any dependencies. Retry `join` when ready.

To keep the connection open like the CLI, set `ConnectOptions.OnSubscriptions`
to a function with this signature:

```go
type SubscriptionHandler func(ctx context.Context, snapshot dzli.Snapshot,
    open func(context.Context, uint64) error, refresh func() dzli.Snapshot) error
```

Use `open(ctx, id)` on selection and `refresh()` when the user requests a new
snapshot. Return `nil` to wait for Steam or `context.Canceled` to stop. Respect
`ctx.Done()` while waiting for input. Known pending items need no subscription
prompt. Local Steam records can lag behind a click.

To display mod status independently, pass the result of `QueryMods` to
`client.InspectMods(ctx, mods)`. Each `snapshot.Items` entry includes `Mod`,
`Ready`, `Known`, `InspectionFailed`, `Reason` and `Path`. Use `snapshot.Ready()`
for overall status. `client.WaitForMods(ctx, mods, onProgress)` waits for stable
readiness without staging or launching; pass `nil` for no progress callback.
Local readiness cannot guarantee remote freshness or compatibility.

### Cancellation and shared state

Use `context.WithCancel` to stop a query, wait or connection. The default download
wait is 30 minutes. Override `ConnectOptions.WaitTimeout` or give the context
an earlier deadline. Cancellation does not kill the shared Steam client.

`Connect` holds the settings directory lock through handoff, including callbacks.
Reads remain available. If another write or connection returns `dzli.ErrBusy`,
retry after the active operation finishes. No lock is held by an idle client.

For the full API, run `go doc github.com/loissascha/dzli.Client`.
