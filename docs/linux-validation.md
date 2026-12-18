# First Linux validation

This is the manual acceptance procedure for the first native Steam release.
No successful Steam/Proton integration run has yet been recorded. Initial target:
openSUSE Tumbleweed, native Steam, Linux x86-64.

## Transfer and prerequisites

On the development machine:

```sh
make check
make linux
```

Copy `dist/dzli-linux-amd64` to Linux as `dzli`, then:

```sh
chmod +x dzli
./dzli --version
./dzli setup
./dzli doctor
```

Keep Steam online. Verify DayZ launches through Steam with Proton/BattlEye before
testing dzli. Choose one vanilla server and one modded server with known game and
query ports. Prefer a modded server with a small missing mod for the first run.

## Acceptance scenarios

1. **Discovery:** aliases resolve to one Steam installation. A secondary library
   is found. Manual entry works. Setup reruns with saved values.
2. **First-run connect:** with a separate empty `--config-dir`, `connect` starts
   setup and resumes the original command afterward.
3. **Vanilla server:** a valid zero-mod payload leads to a launch without `-mod=`.
   If metadata is absent, capture the error; don't bypass discovery.
4. **Missing mod:** dzli lists the expected Workshop ID and opens the correct page
   inside Steam. Clicking Subscribe starts a download.
5. **Wait:** dzli does not launch while the download is paused or incomplete.
   It proceeds after Steam completes and records the installation.
6. **Staging/launch:** links target the right library; the game starts with the
   chosen profile and mods and successfully joins the intended server.
7. **Repeat connection:** installed items need no subscription guidance, matching
   symlinks are reused, and the same server can be joined again.
8. **Favorites:** `--favorite` asks for a name before connection work. Failed
   connection leaves it saved. Enter connects using both stored ports. Deletion
   requires confirmation and cancelled deletion preserves the entry.
9. **Failures:** wrong query port, cancelled subscription, timed-out download,
   missing external drive, and conflicting staging file produce useful errors.
   None should launch a misleading vanilla loadout.
10. **Cancellation:** Ctrl+C during network query or download wait exits promptly,
    leaves Steam running, and permits a later retry.
11. **Paths:** repeat with a Steam library path containing spaces.
12. **Updates:** test an already-installed mod with a pending Steam update and
    confirm dzli waits rather than launching the old recorded version.

Record distribution, Steam build/channel, Proton version, dzli version, which
scenarios passed, and failures. Sanitized real packet/manifest fixtures should be
added as regressions when behavior differs from the synthetic tests.

Review integration results and document known limitations before pushing a
version tag. Release automation publishes automatically after checks pass.
