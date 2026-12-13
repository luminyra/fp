# Changelog

All notable changes to this project are documented in this file. The format
is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this
project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.3.0] - 2026-12-14

Released as `v0.3.0`.

### Added

- `Option` implements `json/v2`'s `MarshalJSONTo` and `UnmarshalJSONFrom`, so `encoding/json/v2` encodes and decodes the value inside with its own rules and the caller's options, instead of going through `MarshalJSON` and `encoding/json`'s rules. `encoding/json` behaves as before. The methods are built only with the `jsonv2` experiment, which Go 1.27 enables by default.

### Changed

- When `encoding/json` or `encoding/json/v2` decodes an `Option`, an invalid value reports the JSON package's own error, which names the field, without the `fp: decode option:` prefix. Calling `UnmarshalJSON` directly still adds the prefix.

## [0.2.0] - 2026-12-09

### Added

- `Option` implements `sql.Scanner` and `driver.Valuer` using the standard library. An empty option maps to SQL NULL.

## [0.1.0] - 2026-12-01

### Added

- `Option`, `Result` and `Either` with generic `Map`, `AndThen` and `Fold` methods, iterator and JSON support.
- Benchmarks showing that chains cost the same as plain Go (`make bench`).
- A Makefile with the development tasks (`make help`).
- Requires Go 1.27 or later.
