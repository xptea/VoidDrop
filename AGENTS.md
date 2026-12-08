# VoidDrop: notes for agents

VoidDrop is a Go desktop app built with MyGo native UI (`github.com/egoist/mygo`,
pinned in `go.mod`). It sends files, images and text between a user's own
computers over Tailscale. The README's "How it's put together" table maps
the packages.

- **Run:** `go tool mygo dev`. Demo with sample data: `VOIDDROP_DEMO=1 go run .`
- **Check:** `gofmt -l .`, `go vet ./...`, `go test ./...`. View tests write
  screenshots when `VOIDDROP_SHOTS=<dir>` is set.
- **MyGo rules:** `.agents/skills/mygo-maintenance/SKILL.md`.
- **Updates and releases:** [docs/updates.md](docs/updates.md). Read it
  before touching `mygo.json`'s `updates`, `CHANGELOG.md`,
  `.github/workflows/release.yml` or `system.UseUpdates`.
  - Releases build only when started by hand. Never add a push, pull
    request or schedule trigger to a workflow.
  - Never commit or print the update signing key.
- **License:** GPL-3.0-or-later.
