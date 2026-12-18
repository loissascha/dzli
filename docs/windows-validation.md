# Windows validation

Target: Windows 10/11 x86-64 with native Steam, DayZ and BattlEye. Use a
standard user account, preferably with Developer Mode off. Use a writable
NTFS game library and local drives for Workshop downloads.

## Automated coverage

Run `go vet ./...` and `go test ./...` in PowerShell from the repository.
The tests use temporary Steam layouts, synthetic registry values, a loopback
UDP server and a stand-in executable. They do not require a Steam account.

During the port, the Windows x86-64 suite passed under Wine on Linux, including
junction creation and conflicts, Workshop URL handling and a simulated modded
handoff. A separate Windows Go application read a favorite saved by the Windows
CLI in the same Wine prefix. These checks did not exercise native Steam or DayZ.

## Native acceptance checks

Build `go build -o dzli.exe ./cmd/dzli` or rename `dzli-windows-amd64.exe` to `dzli.exe`.
Confirm DayZ starts normally from Steam. Keep Steam running and online.

```powershell
.\dzli.exe --version
.\dzli.exe setup
.\dzli.exe doctor
```

1. Verify registry discovery, `steam.exe`, secondary drives, paths containing
   spaces and manual entry. Use a profile with spaces. Rerun setup and verify
   `%APPDATA%\dzli` is shared with the [Go client](library.md).
2. In Windows Terminal, test the favorites menu, refresh, confirmation prompts,
   resizing and Ctrl+C. Check that CLI edits appear in the Go client and vice versa.
3. Use `.\dzli.exe connect HOST:GAME_PORT --query-port QUERY_PORT` with known
   endpoints. Verify a vanilla join and a modded join, including BattlEye,
   launcher selection, profile and actual server admission. Repeat from `Client.Connect`.
4. For a missing item, verify Steam opens the correct Workshop page. Subscribe
   manually, pause the download, verify dzli waits, then resume. Cancel a wait
   and confirm Steam stays running and the directory lock is released.
5. From the game directory, inspect `Get-ChildItem -Filter '@dzli-*' |
   Select-Object Name,LinkType,Target`. Verify local cross-drive targets and
   repeat joins. Check a large loadout. Never delete Workshop content.
6. With a disposable fixture, exercise conflicting paths and unavailable drives.
   Errors must preserve existing paths and prevent launch with missing mods.

Record Windows, Steam and dzli versions, filesystem, terminal, completed checks
and failures before publishing. Native Steam/DayZ validation is pending.
