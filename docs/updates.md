# Updates and releases

How VoidDrop updates itself, and how a release is made. Read this before
changing anything below; some of it can't be undone once a version is out.

## In short

- Installed copies update from the **GitHub releases of `xptea/voiddrop`**,
  through MyGo's updater (`mygo.Updater` and its updater plugin).
- Every update is **signed**. Apps accept only archives signed with the
  secret key whose public half is `updates.publicKey` in `mygo.json`.
- Releases are built by `.github/workflows/release.yml`, **only when someone
  starts it by hand** (`workflow_dispatch`). The owner does not want builds
  on push: never add a `push`, `pull_request` or `schedule` trigger to it.
- The update window's release notes come from **`CHANGELOG.md`**, not from
  the GitHub release text.

## The pieces

| Where | What it does |
|---|---|
| `mygo.json` → `updates.publicKey` | The public key built into every app. Changing it strands every installed copy: they would refuse all later updates. Only change it to rotate a leaked key, knowing installed users must reinstall by hand. |
| `mygo.json` → `updates.github` | `xptea/voiddrop`: apps read `https://github.com/xptea/voiddrop/releases/latest/download/update-<platform>.json`. The repository must stay public. |
| `mygo.json` → `version` | The version being built. The release tag must be `v` + this. |
| `mygo.json` → `linux.formats: []` | Linux ships only the `.tar.gz` and `install.sh` (see [Linux](#linux)). |
| `CHANGELOG.md` | One `## x.y.z` section per version. `mygo build` puts that section in the update manifests as the notes; the build fails if `CHANGELOG.md` has no section for the version. |
| `.github/workflows/release.yml` | Builds and uploads a release (see [Releasing](#releasing)). |
| Repository secret `MYGO_UPDATER_PRIVATE_KEY` | The secret key, which signs the builds in the workflow. |
| `~/.config/mygo/update-keys/` on the owner's machine | `mygo-update.key` (secret) and `mygo-update.pub`, made by `go tool mygo keygen`. **Never commit the secret key**, print it, or copy it into the repository. |
| `internal/system/system.go` → `UseUpdates` | Turns on the updater plugin, and looks for an update 2 seconds after launch (the plugin alone waits 10). |
| `internal/system/system.go` → `Desktop.CheckForUpdates` | Opens the plugin's update window now (Settings → System → Check for updates). |
| `internal/app/system.go` → `Sys.NewVersion` | A newer version the background checks found, which Settings → System shows as "0.2.0 is out" with an "Update to 0.2.0" button. |
| `main.go` | Calls `system.UseUpdates(st)`, except in the demo (`VOIDDROP_DEMO`), whose platform does nothing on Check for updates. |

## How an installed copy updates

1. 2 seconds after launch, `UseUpdates` calls `mygo.Updater.Check`. If there
   is a newer version that the user didn't skip (`skippedVersion` reads the
   plugin's `updater.json` in the app's user-data folder), it opens the
   plugin's window with `updater.CheckForUpdates`.
2. The plugin also checks on its own: 10 seconds after launch, then once a
   day.
3. The window shows the notes and offers **Install Update**, **Remind Me
   Later** and **Skip This Version**, with a box to install future updates
   without asking.
4. Installing downloads the archive (or a delta, below), checks its
   signature, replaces the app, and offers to relaunch. The new version
   opens and the old one closes; otherwise the new version runs next time.

Builds that can't update themselves never check in the background, and the
window says why when asked: development builds (`go tool mygo dev`), a Mac
app run from its disk image instead of Applications, and anything a package
manager installed.

Deltas: from the second release on, `mygo build` also writes binary patches
from the last 3 versions, which apps download instead of the whole archive.
It needs the published releases to be downloadable when it builds; nothing
to set up.

## Download links

After the builds, the `download-links` job uploads copies of the three
installers under names without the version: `VoidDrop-macOS.dmg`,
`VoidDrop-Windows-Setup.exe` and `VoidDrop-Linux.tar.gz`. The README's
buttons link to `releases/latest/download/<name>`, so clicking one starts
the download. Keep these names, or change the README with them. The
updater doesn't use these copies, and `SHA256SUMS` doesn't list them.

## Servers

`voiddrop` (`cmd/voiddrop-server`) isn't built by MyGo and doesn't use its
manifests. The `server` job builds it for linux/amd64 and linux/arm64 and
uploads, for each:

- `voiddrop-server-<version>-linux-<arch>.tar.gz`, holding `voiddrop`;
- `server-update-linux-<arch>.json`: version, URL, size and the Ed25519
  signature of the archive's SHA-256, made by `cmd/serverrelease` with the
  same `MYGO_UPDATER_PRIVATE_KEY` the app's updates use;

and `install-server.sh`. `voiddrop update` (and the daily timer the script
installs) reads `releases/latest/download/server-update-linux-<arch>.json`,
checks the signature against `updates.publicKey` (copied into
`update.go`; a test keeps them the same), and replaces itself. There are no
deltas: the archive is about 3 MB.

## Platforms

The workflow builds three, each on its own runner, one after the other
(`max-parallel: 1`): every build merges its lines into the release's one
`SHA256SUMS`, and two uploading at once clash. Don't make them parallel.

| Platform | Runner | People install | It updates |
|---|---|---|---|
| `darwin/arm64` (Apple silicon only, no Intel) | `macos-latest` | the `.dmg`, dragged to Applications | the new bundle replaces the app once it quits |
| `windows/amd64` | `ubuntu-latest`, with NSIS | the `-setup-` installer, per user, in `%LOCALAPPDATA%\Programs` | files replaced in the app's folder |
| `linux/amd64` | `ubuntu-latest` | `install.sh`, into `~/.local/voiddrop.app` | files replaced in that folder |

The update window is drawn by MyGo, so it looks the same on all three.

### Linux

Only the archive and `install.sh` are built (`linux.formats: []`). A `.deb`
or `.rpm` installs to `/opt`, which the app can't write, so it could only be
updated by a package manager, and VoidDrop has no apt or dnf repository.
Don't add them back without one.

### Signing (not set up)

The builds are not code-signed. Macs block the first open (right-click →
Open), and Windows shows SmartScreen's warning. Updates work regardless.
To sign, follow MyGo's `docs/github-actions.md` (Developer ID and notary
secrets for macOS, a `.pfx` for Windows).

## Releasing

1. Set `version` in `mygo.json`, add its `## x.y.z` section to the top of
   `CHANGELOG.md`, commit and push.
2. Tag that commit and push the tag:
   `git tag v0.2.0 && git push origin v0.2.0`.
3. GitHub → **Actions → Release → Run workflow**, with the tag.
4. The workflow checks the tag is `v` + `mygo.json`'s version, creates a
   draft release, and the three builds upload to it.
5. Look over the draft and publish it. Published, it is the latest release,
   which installed copies update to. A draft or a prerelease is never offered.

A failed platform can be re-run alone ("Re-run failed jobs"); it uploads to
the same draft.

## Testing an update locally

`updates.url` must be https, so a local test uses a **throwaway copy** of
the project, never the repository:

1. Copy the project to a scratch folder. In the copy, set `mygo.json`'s
   `updates` to `{"publicKey": <the same>, "url": "https://127.0.0.1:8765"}`.
2. Add a file to the copy's `internal/system` that, when
   `VOIDDROP_UPDATE_DIR` is set, calls `mygo.Updater.SetSource` with a
   source reading `update-linux-amd64.json` and the archive from that
   folder (`Manifest` opens the JSON, `Open` opens `path.Base(url)` in it).
3. Build version A with the secret key
   (`MYGO_UPDATER_PRIVATE_KEY="$(cat ~/.config/mygo/update-keys/mygo-update.key)" go tool mygo build -platform linux/amd64`),
   and extract its `.tar.gz` to an "installed" folder.
4. Bump the version and `CHANGELOG.md`, build again, and copy the new
   `.tar.gz` and `update-linux-amd64.json` to a "feed" folder.
5. Run the installed copy with `VOIDDROP_UPDATE_DIR=<feed>`. Delete
   `~/.config/VoidDrop/updater.json` first to forget skipped versions.

Signatures are checked as in a real release.
