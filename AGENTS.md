# AGENTS.md

Instructions for AI coding agents working in this repository.

## Overview

Passyog is a macOS password generator written in Go. The interface uses Wails
v3.2 and FluidUI, which draws every widget on the GPU; there is no HTML,
JavaScript, CSS or web view. Passwords are generated and copied by Go, and Wails
packages the application and disk image.

## Setup

Requires macOS with the Xcode Command Line Tools, Go 1.27.3+ and the Wails v3.2
CLI.

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
go mod download
wails3 doctor
```

## Commands

- Dev: `wails3 dev`
- Shot: `wails3 shot --out /tmp/passyog-shot.png` (add `--dark` for dark mode)
- Build: `wails3 build`
- Package: `wails3 package`
- Test: `go test ./...`
- Lint: `go vet ./...`
- Format: `go fmt ./...`
- Typecheck: `go build -o /dev/null ./...`

## Conventions

1. **Passwords are made in Go only.** `password.go` selects and shuffles every
   character with `crypto/rand`; never use `math/rand` and never generate
   passwords in UI code.
2. **Options are a contract.** The JSON tags of `PasswordOptions` in
   `password.go` and `Settings` in `settings.go` must stay in step: `length`,
   `lowercase`, `uppercase`, `digits`, `symbols`, `noLookalikes`,
   `requireEach`. Change both sides together, and add a test for new options.
3. **Stay Go and native.** The interface lives in `ui.go` as FluidUI elements
   and `fluidui.Property` values. Do not add HTML, JavaScript, TypeScript, CSS or
   a web frontend, and do not hand-paint controls that FluidUI provides.
4. **Generated and build output is off-limits.** `bin/`, `.wails/`, root
   `/*.png` screenshots and `trace.jsonl` are gitignored; never commit them.
5. **Keep the native window contract.** `wails.yaml` owns app identity, icon and
   packaging; `main.go` owns window options and the custom light/dark theme;
   `window_state.go` keeps saved window sizes in content coordinates, not frame
   coordinates.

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
wails3 build
```

`wails3 build` must produce `bin/Passyog.app`. For UI changes, also run
`wails3 dev` and check the real window; `wails3 shot` only draws the first
frame. Check `--dark` as well when touching appearance. Run `wails3 package`
when changing packaging or icons.
