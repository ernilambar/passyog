# Passyog

A tiny native password generator for macOS.

[![Latest release](https://img.shields.io/github/v/release/ernilambar/passyog?label=release&color=blue)](https://github.com/ernilambar/passyog/releases/latest)
[![CI status](https://img.shields.io/github/actions/workflow/status/ernilambar/passyog/ci.yml?branch=main&label=CI)](https://github.com/ernilambar/passyog/actions/workflows/ci.yml)
[![Supported platforms](https://img.shields.io/badge/platform-macOS%2015%2B-blue?logo=apple)](#install)
[![License](https://img.shields.io/github/license/ernilambar/passyog?label=license&color=blue)](LICENSE)

## Install

Requires macOS 15 or later on Apple silicon. Install the latest release into
`/Applications`:

```sh
curl -fsSL https://raw.githubusercontent.com/ernilambar/passyog/main/install.sh | bash
```

## Features

- Length from 4 to 128 characters with lowercase, uppercase, digits and symbols,
  optionally requiring one of each
- Optional exclusion of look-alike characters (`I l 1 O 0 o`)
- Optional safe symbols (`- _ . + = @`) with no shell metacharacters
- Live entropy estimate and strength label
- Copy to clipboard (`⌘C`); `⌘R` or Space regenerates

## License

[MIT](LICENSE) © [Nilambar Sharma](https://www.nilambar.net)
