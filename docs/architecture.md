# Architecture

## Scope and decisions

The CLI and library target native Steam on Linux and Windows x86-64. The CLI is a single Go
executable with no helper process other than invoking the user's Steam executable.
The CLI uses Cobra; setup/subscription forms use Huh v2; favorites use Bubble Tea
v2 with Lip Gloss v2. Dependencies are pinned in `go.mod`/`go.sum`.

Important decisions:

1. **Explicit query ports.** `host:port` always means the game endpoint.
   `--query-port` is required for direct connections and new favorites. There is
   no scanning, guessing, directory service, or required API key.
2. **Direct server mod discovery.** A2S_RULES carries DayZ's binary protocol-v2
   metadata. Removing live server statistics does not remove this dependency.
3. **Manual Workshop subscription.** Open Steam's community-file URL; the user
   subscribes. No Steamworks SDK, browser-cookie access, or SteamCMD.
4. **Steam remains the installer.** dzli reads manifests and files and creates
   its own mod links; it never edits Steam's state.
5. **Explicit uncertainty.** A local readiness check is not remote version/hash
   verification. A launch request is not proof of game startup or server admission.
6. **Small, inspectable persistence.** Versioned TOML settings and JSON favorites,
   same-directory replacement, and an OS-released lock (`flock` or `LockFileEx`).

## Package map

```text
dzli           public Go client, shared settings, operations and callbacks
cmd/dzli       process entry, signal context, version, exit codes
internal/cli   command parsing, setup/discovery choices, service wiring
internal/tui   forms, subscription menu, favorites screen
internal/connect   connection workflow and readiness wait
internal/server    target validation, A2S transport, DayZ rules decoding
internal/steam     native installation discovery and Steam invocation
internal/workshop  local installation checks and mod staging
internal/launch    pure launch-argument construction
internal/config    settings, atomic file writes, session lock
internal/favorites favorites schema and updates
internal/vdf       bounded-depth text KeyValues parser
```

The CLI and TUI consume the root `dzli` package, which has no terminal dependencies.
`Open` resolves a directory; reads reload state and writes take the advisory lock.
`IsConfigured` distinguishes missing settings from invalid data. `Setup` merges
changes under lock, discovers omitted paths, validates the installation and saves
atomically. Missing or ambiguous paths return a `SelectionError` before prompting
in the caller. See the [Go library guide](library.md).
`Connect` holds that lock from configuration load through Steam handoff.
`connect.Runner` accepts injectable query, inspection, staging, and Steam functions,
plus a small UI interface adapted to synchronous progress and subscription callbacks.
The CLI formats structured events into terminal messages. Tests exercise failed queries, download transitions,
timeouts, cancelled prompts, and staging errors without running Steam.

The TUI does not own networking or Steam state. The favorites program exits before
connection work starts; subscription menus run before the polling wait and receive
an injected inspection callback for refreshing local status. Progress
uses ordinary lines so it remains readable in logs and does not compete with Steam
output. Only changed statuses are printed.

Favorites query A2S_INFO directly at saved query endpoints through an injected
operation. The list renders before results arrive; asynchronous commands run up
to four queries at once, each with a three-second overall deadline. Results are
keyed by target, not row index, and stale refresh generations and removed targets
are ignored. Pressing `r` reloads the saved list before refreshing counts; refresh and exit
cancel outstanding work. User-defined names and ordering are preserved. No
directory service or API key is involved; displayed counts are server-reported.

## Connection lifecycle

1. Validate game endpoint and explicit query port.
2. If requested, ask for a favorite name and save it.
3. Load configuration, or run interactive first-time setup.
4. Discover usable libraries and the selected DayZ install.
5. Query the supplied UDP query endpoint, retrying up to three complete exchanges.
6. Decode required Workshop IDs, preserving order and deduplicating IDs.
7. Inspect local Workshop state across libraries.
8. Guide manual subscriptions for items without local records; show status for
   known items and inspection failures, automatically waiting when no subscription
   guidance is needed.
9. Poll at two-second intervals, with a configurable overall wait deadline.
10. Require two consecutive ready observations for modded launches.
11. Stage `@dzli-<ID>` links inside the game directory. Linux creates symlinks.
    Windows creates each NTFS directory exclusively and sets the junction on
    that same handle. Reuse requires an existing
    link to the same filesystem object.
12. Invoke Steam with `-applaunch 221100`, `-nolauncher`, `-world=empty`,
    `-connect=<game endpoint>`, `-name=<profile>`, and one semicolon-separated
    `-mod=` argument when needed.

There is no shell interpolation. Steam is given an argument array. Its process may
remain alive when starting the client; dzli waits briefly for immediate errors and
then treats the request as handed off. Cancelling dzli never deliberately kills
the shared Steam process.

## Protocol details

The A2S implementation supports:

- Challenge-token replies, including replacement challenges.
- Source split responses, out-of-order fragments, and duplicate fragments.
- Compressed split responses via Go's bzip2 reader, size bounds, and CRC checking.
- Deadline/cancellation on the entire exchange, not just individual reads.
- Raw byte rules values (binary content must not be Unicode-decoded first).

DayZ's binary chunks are sorted by their little-endian two-byte keys, joined, and
unescaped. The decoder reads protocol version, metadata flags, DLC hashes, mod
records, and signature records. It accepts flags `0x00` and `0x08` only. MAG
advertised `0x08` with complete mod and signature records; the bit's meaning
is unconfirmed. Both values require the same validation. Truncated payloads,
unsupported versions, zero Workshop IDs, and missing metadata are errors.

An explicitly decoded zero-mod response is supported. Missing binary metadata is
not assumed to mean a vanilla server. Some server variants may therefore need
future compatibility work supported by captured fixtures.

References used to understand the wire format:

- [Valve server queries](https://developer.valvesoftware.com/wiki/Server_queries)
- [Bohemia server browser protocol](https://community.bistudio.com/wiki/Arma_3:_ServerBrowserProtocol3)
- [Yepoleb's DayZ rules decoder](https://github.com/Yepoleb/dayzquery)
- [Existing Linux launcher behavior](https://github.com/bastimeyer/dayz-linux-cli-launcher)

## Workshop readiness

Local presence and launch readiness are separate. An installed or details entry
in a valid Workshop manifest establishes that Steam knows an item locally, not
that the current account subscribes to it. Only unrecorded items receive default
subscription links; a folder alone does not establish a record. Unreadable
manifests suppress subscription suggestions because absence cannot be established.
These presentation decisions never bypass readiness checks. App-wide update flags
are described as pending Workshop updates rather than individual mod updates.

For each required item, dzli looks for a valid DayZ Workshop manifest and installed
item entry, a nonzero installed manifest ID, no recorded pending app-level updates,
matching expected/installed manifest IDs when details are present, no newer
recorded update timestamp, and a readable mod directory with `meta.cpp` and other
content. Recorded byte download/staging counters are also considered.

App-level pending flags are conservative: updates to unrelated DayZ Workshop
items can keep the connection waiting. Transient incomplete manifest writes are
treated as not ready and retried.

These are **local heuristics**, not a Steamworks completion callback or integrity
check. Two stable observations reduce races but cannot eliminate a later Steam
update. Offline/stale manifests, corrupted files, or a server pinned to an older
mod version can still produce a failed join.

The server's advertised list is the launch loadout. This release does not crawl
Workshop dependency graphs or add arbitrary dependency IDs to that loadout. Users
should accept dependency subscriptions offered by Steam.

## Evolution

Changes should keep workflow tests independent of UI libraries. Add real,
sanitized packet/manifest fixtures when Linux testing reveals protocol variants.
Future work may add stronger Steam download integration, Flatpak, or richer
diagnostics behind the existing boundaries. Do not silently add an external
server-directory dependency to recover missing query data.
