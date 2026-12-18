# Configuration and stored files

## Location

Settings and favorites live together. On Windows the default directory is
`%APPDATA%\dzli`. Linux and macOS use:

```text
${XDG_CONFIG_HOME:-$HOME/.config}/dzli/
  config.toml
  favorites.json
  .lock
```

`XDG_CONFIG_HOME` must be absolute. `--config-dir /some/path` overrides the
directory. The default intentionally follows Linux XDG conventions, including
when running development commands on macOS.

Writes use a temporary file in the same directory and replace the destination
after flushing. Unix files use mode `0600` and new directories use `0700`.
Windows uses inherited permissions. A process lock prevents concurrent dzli sessions from overwriting
favorites or staging competing connections. Opening a library client or browsing
favorites does not take this lock. Favorites edits reload the list under lock,
and connections hold it until completion or cancellation. Competing mutations
fail immediately with `dzli.ErrBusy`. Its file can remain after a session:
the OS releases the actual lock when the process exits.

This version has no persistent cache or log files. Diagnostic messages go to the
terminal.

## `config.toml`

```toml
version = 1
steam_root = '/home/alex/.local/share/Steam'
steam_executable = '/usr/bin/steam'
dayz_library = '/mnt/games/SteamLibrary'
profile_name = 'Alex'
```

- `steam_root`: the native client directory containing `steamapps`.
- `steam_executable`: an executable file, **not** a shell command or argument list.
- `dayz_library`: the library root containing `steamapps/appmanifest_221100.acf`.
- `profile_name`: the DayZ player/profile name, passed as one launch argument.

Setup resolves `~` and symlinks. Hand-edited paths must be absolute.
Rerunning `setup` preloads current values and offers discovered paths or manual
entry. No API keys are requested.

On Windows, setup checks the current user's Valve Steam registry entries,
the machine-wide installation paths and the Program Files directories. Example:

```toml
version = 1
steam_root = 'C:\Program Files (x86)\Steam'
steam_executable = 'C:\Program Files (x86)\Steam\steam.exe'
dayz_library = 'D:\SteamLibrary'
profile_name = 'Alex'
```

On Linux, discovery checks `~/.steam/root`, `~/.steam/steam`, and
`${XDG_DATA_HOME:-~/.local/share}/Steam`. Both platforms deduplicate aliases and read
`steamapps/libraryfolders.vdf` for secondary drives. Unmounted libraries cannot
be selected. A manually selected DayZ library is also searched for Workshop items.

## `favorites.json`

```json
{
  "version": 1,
  "servers": [
    {
      "name": "Weekend server",
      "address": "dayz.example.org:2302",
      "query_port": 27016
    }
  ]
}
```

The game address is the identity of a favorite. Adding the same address updates
its name and query port without creating a duplicate. Hostnames are normalized
to lowercase; DNS aliases and numeric IPs are not merged.

Adding a favorite performs no network query. The server may be unreachable.
Names must be nonempty, at most 160 UTF-8 bytes, and contain no control characters.
IPv6 addresses require brackets, e.g. `[2001:db8::1]:2302`; actual DayZ IPv6
connectivity has not been validated.

Unknown schema versions are rejected rather than silently rewritten. Invalid
existing configuration is not automatically discarded; setup asks before replacing
it. Malformed favorites must be repaired or backed up and removed.

## Other filesystem effects

dzli creates links named `@dzli-<Workshop ID>` directly in the DayZ installation
directory. Linux uses symbolic links. Windows uses directory junctions on NTFS
with local drive targets, including other local drives. Each points to the existing Steam-owned mod directory. Relative mod
names keep launch arguments independent of library paths with spaces.

Existing matching links are reused. Files or conflicting links are not overwritten.
Moving a library may require removing old `@dzli-*` links after inspecting them.
No Steam manifest or Workshop content is rewritten by dzli.

## Reset

Back up or remove the configuration directory to reset settings and favorites.
This does **not** unsubscribe from mods, delete downloaded content, remove staged
links, or change Steam's Proton/launch preferences.

To completely remove dzli-created links, inspect `@dzli-*` entries in the DayZ
directory and remove the symlinks or junctions only. Manage subscriptions/content through Steam.
