# Product Requirements: devpkgs

## Purpose

Give developers one fast terminal screen to browse packages installed through Homebrew, npm, and pip.

## Current release

- List globally installed npm and pip packages, Homebrew formulae, and packages recognised by Windows Package Manager.
- Search, inspect package metadata, and switch colour themes.
- Filter packages whose installed and latest versions differ.
- Refresh package lists without restarting.
- Upgrade or remove a selected Homebrew, npm, or pip package after explicit confirmation.
- Show action output live in the UI, including a scrollable log panel and bulk actions.

## Next release

No committed items yet.

## Known limitations

- WinGet listing reads the `winget list` table for versions and validates identifiers against `winget export` JSON; registry-installed MSIX/ARP entries cannot be validated because winget does not export them.
- Release archives are produced by the release workflow when a `v*` tag is pushed; until the first tag exists, building from source with Go is the only install path.
- Package-manager calls are capped at 60 s (listing) and 30 min (actions); a slow source therefore shows an error instead of hanging.

## Non-goals

- Replacing npm, pip, or Homebrew.
- Managing project-local dependencies.
- Sending package data to a private server.

## Success criteria

- A user can find an installed package in under ten seconds.
- No package is changed without an explicit confirmation.
- Missing package managers do not stop the app from opening.
