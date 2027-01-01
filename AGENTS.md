# AGENTS.md

Instructions for AI coding agents working in this repository.

## Overview

Passyog is a macOS password generator written in Go. The interface uses Wails
v3.2 and FluidUI, which draws every widget on the GPU; there is no HTML,
JavaScript, CSS or web view. Passwords are generated and copied by Go, and Wails
packages the application and disk image. Supported platform: macOS 15 or later
on Apple silicon (arm64 only).

## Setup

Requires macOS 15 or later on Apple silicon with the Xcode Command Line Tools,
Go 1.27.3+ and the Wails v3.2 CLI.

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
go mod download
wails3 doctor
```

## Commands

- Dev: `wails3 dev`
- Dev script: `./scripts/dev.sh` (builds, installs to `/Applications` and opens;
  add `--release` to use `scripts/bundle.sh`)
- Bundle: `./scripts/bundle.sh` (quality gate + `dist/Passyog-macos-arm64.zip`)
- Release: `./scripts/release.sh vX.Y.Z` (tags, pushes; workflow publishes the
  release)
- Shot: `wails3 shot --out /tmp/passyog-shot.png` (add `--dark` for dark mode)
- Build: `wails3 build --targets darwin/arm64`
- Package: `wails3 package --targets darwin/arm64`
- Test: `go test ./...`
- Lint: `go vet ./...`
- Format: `go fmt ./...`
- Markdown format: `npx prettier@3 --write "**/*.md"` after editing any Markdown file
- Typecheck: `go build -o /dev/null ./...`

## Conventions

1. **Passwords are made in Go only.** `password.go` selects and shuffles every
   character with `crypto/rand`; never use `math/rand` and never generate
   passwords in UI code.
2. **Options are a contract.** The JSON tags of `PasswordOptions` in
   `password.go` and `Settings` in `settings.go` must stay in step: `length`,
   `lowercase`, `uppercase`, `digits`, `symbols`, `safeSymbols`, `noLookalikes`,
   `requireEach`. Change both sides together, and add a test for new options.
3. **Stay Go and native.** The interface lives in `ui.go` as FluidUI elements
   and `fluidui.Property` values. Do not add HTML, JavaScript, TypeScript, CSS or
   a web frontend, and do not hand-paint controls that FluidUI provides.
4. **Generated and build output is off-limits.** `bin/`, `dist/`, `.wails/`,
   root `/*.png` screenshots and `trace.jsonl` are gitignored; never commit
   them.
5. **Keep the native window contract.** `wails.yaml` owns app identity, icon and
   packaging; `main.go` owns window options and the custom light/dark theme;
   `window_state.go` keeps saved window sizes in content coordinates, not frame
   coordinates.
6. **macOS 15+ on Apple silicon only.** Keep `darwin.minimum_version` at `15.0`,
   build `darwin/arm64` only, and do not add Intel, universal or non-macOS build
   paths.

## Quality gate

Run these in order and confirm exit code 0 for each before declaring a task
complete. Do not skip a command because a change looks small.

```sh
go fmt ./...
test -z "$(gofmt -l *.go)"
go vet ./...
go test ./...
go build -o /dev/null ./...
wails3 shot --out /tmp/passyog-shot.png
wails3 build --targets darwin/arm64
npx prettier@3 --check "**/*.md"
```

`wails3 build` must produce `bin/Passyog.app`. For UI changes, also run
`wails3 dev` and check the real window; `wails3 shot` only draws the first
frame. Check `--dark` as well when touching appearance. Run `wails3 package`
when changing packaging or icons. `./scripts/bundle.sh` runs the equivalent Go
checks plus the arm64 bundle and `dist/Passyog-macos-arm64.zip` for a release.
