# Passyog

A tiny native password generator for macOS.

It is written in Go with [Wails v3](https://v3.wails.io) and FluidUI, which
draws the window on the GPU. There is no HTML, JavaScript or web view, and
passwords are generated in Go with `crypto/rand`. Only macOS 15 or later on
Apple silicon is supported.

## Features

- Length from 4 to 128 characters
- Lowercase, uppercase, digits and symbols, optionally requiring at least one
  of each selected type
- Optional exclusion of look-alike characters (`I l 1 O 0 o`)
- Live entropy estimate and strength label
- Copy to the macOS clipboard
- Remembers settings and window position between launches
- Follows the system light and dark appearance
- Shortcuts: `⌘R` or Space regenerates, `⌘C` copies

## Requirements

- macOS 15 (Sequoia) or later on Apple silicon (arm64 only), with the Xcode
  Command Line Tools
- Go 1.27.3 or later
- Wails v3.2 CLI:
  `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0`

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for setup, the quality gate, project
conventions and a map of the repository.
