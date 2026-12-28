# Passyog

A small password generator for macOS. The window is written in Go with
[Wails v3](https://v3.wails.io) and FluidUI, which draws it on the GPU; there is
no HTML, JavaScript or web view. Passwords themselves are made by Go with
`crypto/rand`.

## Features

- Length from 4 to 128 characters
- Lowercase, uppercase, digits and symbols, with at least one of each
  selected type when you ask for it
- Optional exclusion of look-alike characters (`I l 1 O 0 o`)
- Entropy estimate and a strength label, recomputed as you change settings
- Copy to the macOS clipboard through FluidUI
- Remembers your settings and where you left the window between launches
- Follows the system's light and dark appearance, in Passyog's blue theme
- Keyboard shortcuts: `⌘R` or Space regenerates, `⌘C` copies

## Requirements

- macOS 13 or later with the Xcode Command Line Tools
- Go 1.27.3 or later
- Wails v3.2 CLI:
  `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0`

## Develop

```sh
wails3 dev
```

`wails3 dev` builds, opens the real window, and restarts when a Go file changes.
Set `WAILS_FLUIDUI_MCP=127.0.0.1:8765` to expose FluidUI's automation tools.

## Shot and build

```sh
wails3 shot --out /tmp/passyog.png
wails3 build
wails3 package
```

`wails3 shot` draws the first window off screen to a PNG; add `--dark` to see the
dark theme. `wails3 build` writes `bin/Passyog.app`. `wails3 package` writes an
ad hoc-signed disk image in `bin/`.

## Layout

| Path             | What it holds                                        |
| ---------------- | ---------------------------------------------------- |
| `main.go`        | The Wails app, window options and custom theme       |
| `ui.go`          | FluidUI layout, properties, actions and shortcuts    |
| `password.go`    | Password generation, with no framework dependencies  |
| `password_test.go` | Tests for lengths, character sets and options      |
| `settings.go`    | Settings defaults, loading and saving                |
| `window_state.go` | Window place persistence                             |
| `wails.yaml`     | App identity, build and packaging                    |
| `build/`         | The app icon and disk image background               |

## How it works

`password.go` picks every character with `crypto/rand` and returns the password
with its entropy in bits. `ui.go` keeps the screen state in `fluidui.Property`
values and binds the controls to them, so the window follows the state without
any JavaScript. The options are `length`, `lowercase`, `uppercase`, `digits`,
`symbols`, `noLookalikes` and `requireEach`.

Settings and window state are saved as JSON in
`~/Library/Application Support/Passyog/` (`settings.json` and `window.json`).
