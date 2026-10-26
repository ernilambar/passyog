# Passyog

A small password generator for macOS. The window is vanilla JavaScript in a
WKWebView; the passwords themselves are made by Go with `crypto/rand`, so no
randomness comes from the page.

Built with [MyGo](https://github.com/egoist/mygo), which packages the Go
backend and the web frontend into one `.app`.

## Features

- Length from 4 to 128 characters
- Lowercase, uppercase, digits and symbols, with at least one of each
  selected type when you ask for it
- Optional exclusion of look-alike characters (`I l 1 O 0 o`)
- Entropy estimate and a strength label, recomputed as you change settings
- Copy to the macOS clipboard through Go
- Remembers your settings between launches, and the window where you left it

## Requirements

- Go 1.27.3 or later
- [Bun](https://bun.sh) (the scripts use it; npm works too)

## Develop

```sh
bun install
bun run dev
```

`mygo dev` starts Vite, builds a development app and reloads it when Go or the
frontend changes. Opening the Vite URL in a browser shows the layout, but the
Generate and Copy buttons only work inside the app.

## Build

```sh
bun run build
```

Writes `build/darwin-arm64/Passyog.app` and a disk image beside it.

## Layout

| Path            | What it holds                                         |
| --------------- | ----------------------------------------------------- |
| `main.go`       | The app window and the `Passwords` service            |
| `password.go`   | Password generation, with no framework dependencies   |
| `password_test.go` | Tests for lengths, character sets and options      |
| `index.html`    | The page                                              |
| `src/main.js`   | The page's behaviour, vanilla JavaScript              |
| `src/style.css` | The light and dark appearance                         |
| `mygo.json`     | App name, identifier, window build and packaging      |
| `resources/`    | The app icon                                          |

## How it works

The page calls two methods on the Go service:

```js
const { value, entropy } = await call("Passwords.Generate", options);
await call("Passwords.Copy", value);
```

`Generate` picks every character with `crypto/rand` and returns the password
with its entropy in bits; MyGo's IPC turns a Go `error` into a rejected
promise. The options are `length`, `lowercase`, `uppercase`, `digits`,
`symbols`, `noLookalikes` and `requireEach`.

`bun run generate` writes a typed TypeScript client to `.mygo/bindings.ts` if
you ever add one; this frontend is plain JavaScript and calls the methods by
name.
