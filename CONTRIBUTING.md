# Contributing

Passyog is a tiny native password generator for macOS, written in Go. The
interface uses Wails v3.2 and FluidUI, which draws every widget on the GPU;
there is no HTML, JavaScript, CSS or web view. Supported platform: macOS 15 or
later on Apple silicon (arm64 only).

## Setup

Requires macOS 15 or later on Apple silicon with the Xcode Command Line Tools,
Go 1.27.3+ and the Wails v3.2 CLI.

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
go mod download
wails3 doctor
```

## Commands

| Command                                 | What it does                                                   |
| --------------------------------------- | -------------------------------------------------------------- |
| `wails3 dev`                            | Build, open the real window and restart on Go changes          |
| `./scripts/dev.sh`                      | Build the arm64 bundle, install to `/Applications` and open it |
| `./scripts/dev.sh --release`            | Same, using the verified bundle from `dist/`                   |
| `./scripts/bundle.sh`                   | Run the quality gate and build `dist/` release assets          |
| `./scripts/release.sh vX.Y.Z`           | Tag and push a release matching `wails.yaml`                   |
| `wails3 shot --out /tmp/passyog.png`    | Render the first frame off screen (`--dark` for dark mode)     |
| `wails3 build --targets darwin/arm64`   | Build `bin/Passyog.app`                                        |
| `wails3 package --targets darwin/arm64` | Build an ad hoc-signed disk image in `bin/`                    |
| `go test ./...`                         | Run tests                                                      |
| `go vet ./...`                          | Lint                                                           |
| `go fmt ./...`                          | Format                                                         |
| `go build -o /dev/null ./...`           | Typecheck                                                      |

Set `WAILS_FLUIDUI_MCP=127.0.0.1:8765` to expose FluidUI's automation tools
during development.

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
```

`wails3 build` must produce `bin/Passyog.app`. For UI changes, also run
`wails3 dev` and check the real window; `wails3 shot` only draws the first
frame. Check `--dark` as well when touching appearance. Run `wails3 package`
when changing packaging or icons. `./scripts/bundle.sh` runs the equivalent Go
checks plus the arm64 bundle and `dist/Passyog-macos-arm64.zip` for a release.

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

## Commits and pull requests

- Commit subjects are plain, imperative and capitalized: `Add settings panel`,
  `Fix login validation`. Do not use conventional prefixes such as `feat:`,
  `fix:` or `chore:`.
- Keep the subject a single line with no body.
- Keep changes focused and include tests for new password options or settings
  behavior.

## Release

1. Bump `project.version` in `wails.yaml`.
2. Ensure the working tree is clean and `./scripts/bundle.sh` passes.
3. Run `./scripts/release.sh vX.Y.Z`. The script checks the tag against
   `wails.yaml`, runs the bundle build, creates an annotated tag and pushes it.
4. The GitHub Actions workflow
   (`.github/workflows/release.yml`) builds on `macos-15`, verifies the tag,
   runs `./scripts/bundle.sh` and attaches `Passyog-macos-arm64.zip` and
   `SHA256SUMS` to the GitHub release for the Homebrew tap.

## Layout

| Path                            | What it holds                                       |
| ------------------------------- | --------------------------------------------------- |
| `main.go`                       | The Wails app, window options and custom theme      |
| `ui.go`                         | FluidUI layout, properties, actions and shortcuts   |
| `password.go`                   | Password generation, with no framework dependencies |
| `password_test.go`              | Tests for lengths, character sets and options       |
| `settings.go`                   | Settings defaults, loading and saving               |
| `settings_test.go`              | Tests for settings persistence                      |
| `window_state.go`               | Window place persistence                            |
| `install.sh`                    | Download, verify and install the latest release     |
| `scripts/dev.sh`                | Build, install to `/Applications` and open the app  |
| `scripts/bundle.sh`             | Run the quality gate and build `dist/` assets       |
| `scripts/release.sh`            | Tag and push a release matching `wails.yaml`        |
| `.github/workflows/release.yml` | Publish the release and bump the tap                |
| `wails.yaml`                    | App identity, build and packaging                   |
| `build/`                        | The app icon and disk image background              |

## How it works

`password.go` picks every character with `crypto/rand` and returns the password
with its entropy in bits. `ui.go` keeps the screen state in `fluidui.Property`
values and binds the controls to them, so the window follows the state without
any JavaScript. The options are `length`, `lowercase`, `uppercase`, `digits`,
`symbols`, `safeSymbols`, `noLookalikes` and `requireEach`.

Settings and window state are saved as JSON in
`~/Library/Application Support/Passyog/` (`settings.json` and `window.json`).
