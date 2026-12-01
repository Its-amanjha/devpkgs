# Project Memory

- Name: `devpkgs`.
- Published command: `devpkgs`.
- Git remote: `github.com/Its-amanjha/devpkgs`.
- Working clone: `devpkgs`.
- Go module: `devpkgs`.
- Keep `LICENSE`: it contains the required MIT attribution for the original source.
- Current scope supports browsing, refreshing, and confirmed upgrade/removal actions for Homebrew, npm, and pip.
- `winget` listing parses the `winget list` table for versions and uses `winget export` JSON as an identifier whitelist; the export carries no versions and omits MSIX/ARP registry entries.
- Run locally with `go run .`; verify with `go build ./...`.
