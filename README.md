# devpkgs

A terminal dashboard for every package you have installed locally — Homebrew, npm,
pip and WinGet in one list, with details, filters and safe upgrade/remove actions.

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and
[Lipgloss](https://github.com/charmbracelet/lipgloss).

---

## What it does

- **One list for everything.** Installed packages from all four managers in a single
  view, each tagged with its origin, or split across one tab per manager.
- **Reads locally, asks the registries only for metadata.** Listing uses each
  manager's own CLI. Descriptions, homepages and latest versions come from the
  public npm, PyPI, Homebrew and WinGet APIs.
- **Tells you what is outdated.** Compares installed and latest versions and can
  filter down to just the packages that differ.
- **Acts only after you confirm.** Upgrade and remove run one package at a time,
  behind a confirmation dialogue, with the command's output streamed into a
  scrollable log panel.
- **Installs from the registries.** Search npm, PyPI, Homebrew and WinGet online and
  install the result without leaving the app.
- **Fails soft.** A missing package manager just leaves its tab empty; the rest of
  the dashboard still loads.

## Platform support

| Manager | Where it works | Notes |
| :--- | :--- | :--- |
| `brew` | macOS, Linux | Lists formulae only |
| `npm` | Anywhere npm is installed | Global packages (`npm ls -g`) |
| `pip` | Anywhere pip is installed | Detects `pip`, `pip3`, `python3 -m pip`, `python -m pip` |
| `winget` | Windows 10 / 11 | Versions from `winget list`, identifiers validated against `winget export` |

Every manager is optional. devpkgs probes for each one at startup and shows what it
finds.

---

## Installation

### Prebuilt binaries

Download the archive for your platform from the
[Releases page](https://github.com/Its-amanjha/devpkgs/releases):

```
devpkgs_<version>_windows_amd64.zip
devpkgs_<version>_windows_arm64.zip
devpkgs_<version>_darwin_amd64.tar.gz      # Intel Mac
devpkgs_<version>_darwin_arm64.tar.gz      # Apple Silicon
devpkgs_<version>_linux_amd64.tar.gz
devpkgs_<version>_linux_arm64.tar.gz
```

Unpack it and put `devpkgs` on your `PATH`. Every release ships a `checksums.txt`
if you want to verify the download.

### From source

Requires Go 1.25.5 or newer.

```bash
git clone https://github.com/Its-amanjha/devpkgs.git
cd devpkgs
```

Windows (PowerShell):

```powershell
./install.ps1
```

macOS / Linux:

```bash
./install.sh
```

Both scripts build the binary and place it in `$GOBIN`, `$GOPATH/bin` or `$HOME/go/bin`.

---

## Keyboard shortcuts

| Key | Action |
| :--- | :--- |
| `←` / `→` | Move between tabs: **ALL → Brew → npm → pip → WinGet → Search** |
| `↑` / `↓` | Move through the package or result list |
| `/` | Focus the filter input (clears the current query) |
| `Esc` / `Enter` | Leave the filter input |
| `Space` | Select a package for a bulk action (individual manager tabs) |
| `u` | Upgrade the selected packages, or the highlighted package |
| `x` | Remove the selected packages, or the highlighted package |
| `o` | Show only packages whose installed and latest versions differ |
| `r` | Refresh the installed-package lists |
| `l` | Open the action log panel |
| `t` | Open the theme picker |
| `i` | Install the highlighted registry search result |
| `q` / `Ctrl+C` | Quit |

Inside a confirmation dialogue: `Enter` runs the action, `y` runs it with the log
panel open, `Esc` or `n` cancels.

---

## Themes

Five built-in colour schemes, switchable at runtime with `t`:

| Theme | Character |
| :--- | :--- |
| `solace` | Calm violet pastel (default) |
| `gruvbox` | Warm earthy retro |
| `nord` | Cold arctic blue |
| `vesper` | Bright amber |
| `wave` | Cyan and teal |

---

## How it treats your machine

- Upgrade and remove never run without an explicit confirmation, one package at a
  time, using the package manager's own CLI.
- Read-only listing and metadata calls are capped at 60 seconds; actions at 30
  minutes. A stalled source produces an error instead of a frozen tab.
- Package-manager output and registry metadata are stripped of terminal control
  sequences before rendering, so a package name or description cannot rewrite your
  clipboard or the screen from a web terminal.
- No telemetry and no private server: the only network calls are the public
  registry APIs used for metadata and search.

## Known limitations

- Homebrew casks and pip virtualenvs are out of scope: devpkgs shows formulae and
  globally installed packages.
- The WinGet tab depends on `winget export`, which omits registry-installed MSIX and
  ARP packages; those entries are listed from `winget list` and cannot be validated
  against a source.
- Bulk actions run sequentially; there is no parallel install.

---

## Development

```bash
go build ./...     # compile
go vet ./...       # static checks
go test ./...      # tests
go run .           # start the dashboard
```

Releases are produced by `.github/workflows/release.yml`: pushing a `v*` tag runs
the test suite and then goreleaser, which attaches the archives and `checksums.txt`
to the GitHub release.

## License

MIT. Created by Aman Kumar Jha.
