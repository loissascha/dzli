# Troubleshooting

Start with `.\dzli.exe --version` and `.\dzli.exe doctor` in PowerShell, or on Linux:

```sh
./dzli --version
./dzli doctor
```

`doctor` checks configuration, native Steam paths, the DayZ manifest/directory, and
library metadata. It lists Workshop manifest locations. It does not assert Proton
compatibility, server reachability, online Steam state, or successful game launch.

## Steam or DayZ is not detected

Run `setup` again and choose **Enter a different path**.

- Steam root contains `steamapps`, often `~/.local/share/Steam` or
  `C:\Program Files (x86)\Steam`. On Windows select `steam.exe` inside that root.
- A secondary library also contains `steamapps`; select the library root, not
  `steamapps/common/DayZ`.
- Mount external game drives before running setup.
- Native Steam is required; Flatpak is not yet supported.
- Steam executable must be a filesystem path, not `flatpak run …` or a shell alias.

## Query fails

The game port and query port are different. Supplying the game port to
`--query-port` often causes a timeout.

Confirm the query port with the server operator. Verify UDP connectivity and try
again. Some hosting/network configurations can make server queries inaccessible
even while the game endpoint is reachable. dzli deliberately does not scan ports
or consult a third-party server API.

If metadata is missing or the server reports unsupported flags or a protocol
version dzli doesn't recognize, dzli stops rather than launching without mods.
Include the exact error and any hexadecimal flags in a bug report.

## Workshop page opens but nothing downloads

Opening a page is not subscribing. Click **Subscribe** in Steam, accept dependency
prompts, and inspect Steam's Downloads page. Resume paused downloads and resolve
disk-space/network errors. Already subscribed items may need an update.

The subscription menu can reopen any pending item's page. Choose the wait option
after finishing subscriptions. You can cancel with Ctrl+C and rerun the same
command without losing downloads.

## Waiting never finishes

Check the reason printed by dzli and Steam's Downloads page:

- Folder without a manifest: Steam has not recorded an installation.
- Manifest version mismatch/newer recorded version: update is pending.
- Missing `meta.cpp`: files are incomplete or not a supported Workshop mod.
- Pending Workshop updates: Steam still reports work, possibly for an unrelated
  DayZ item.
- Cannot read manifest: the library may be unavailable, or a write may be in
  progress. Brief failures are retried.

For large mods, extend the timeout:

```sh
./dzli connect dayz.example.org:2302 --query-port 27016 --wait-timeout 2h
```

If Steam shows everything complete but dzli continues waiting, preserve the
diagnostic message and a sanitized copy of `appworkshop_221100.acf` for debugging.
Do not manually change Steam's completion flags to make dzli proceed.

## Game launches without mods, opens the launcher, or fails to join

- Confirm DayZ can start normally through Steam.
- Choose the DayZ client rather than the Windows launcher in Steam's launch-option
  selector.
- Finish first-run Steam setup. On Linux enable Proton and install Proton BattlEye Runtime.
- Inspect conflicting custom Steam launch options, especially an existing
  `-mod=` argument.
- Verify the `@dzli-*` links inside DayZ point to the installed Workshop folders.
- Check server and client game versions, mod versions, DLC requirements, and
  server passwords.

The tool does not verify game startup, BattlEye initialization, or server
admission. Remote version matching and automated password handling are outside
the initial scope.

## Staging path points elsewhere

dzli will not overwrite a file or conflicting link. Inspect the reported path.
If it is an old dzli symlink or junction after moving a library, remove that link and retry.
Do not remove the Workshop content it points to.

On Windows, inspect links from the DayZ directory with
`Get-ChildItem -Filter '@dzli-*' | Select-Object Name,LinkType,Target`.
Junction creation requires write access there and local drive paths. Use NTFS
for the game directory. Developer Mode is unnecessary for junctions.

## Another dzli session is active

Finish or cancel the other session. A lingering `.lock` file is normal; it is the
OS lock, not the file's existence, that controls access. Avoid deleting it while
another session is running.

## Reporting a problem

Include dzli version, OS version, native Steam installation location,
whether the library is on another disk, exact command (redact private addresses
if needed), exact error, and `doctor` output.

Paths and server addresses can be personal information: review before sharing.
No Steam credentials or API keys should be needed to reproduce a dzli issue.
