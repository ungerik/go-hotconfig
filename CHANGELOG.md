# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Go module versioning](https://go.dev/doc/modules/version-numbers)
(`vMAJOR.MINOR.PATCH`).

## [Unreleased]

## [v1.1.1] - 2026-12-11

### Changed

- Reorganized the README for readability with a complete Table of Contents,
  Go 1.26+ and `loadenv` installation instructions, an error-handling behavior
  matrix, a full API reference (including `SplitLines`, `LineFormat`, and all
  `Save*` functions), and concise atomic write-back documentation.
- Updated Go doc comments across the `hotconfig` and `loadenv` packages for
  clarity and consistency, including `SplitLines` empty-line behavior,
  `Loader.Loaded` after `Set`/`Mutate`, `Loader.File` absolute path resolution,
  and mutex-holding behavior for `onLoad` and `onError`.

### Fixed

- Corrected invalid `caarlos0/env/v7` struct tag examples in the README and
  `loadenv` documentation (`envExpand:"true"` instead of `,expand`, removed
  unsupported `env:"HOST,HOSTNAME"` and fixed-size array claims), and noted
  caveats for `,unset` and `,file` with hot-reloaded loaders.
- Fixed the custom loader example in the README to pass `context.Background()`
  to `file.ReadAll`, replaced `log.Fatalf` in `onLoad` with validation inside a
  custom `load` function so invalid hot reloads do not crash a running process,
  and cloned the map before mutating in the `Mutate(false, ...)` example.
- Corrected the `Loader.Load` doc comment so it no longer contradicts itself on
  returning non-nil errors when `onError` is set, and updated `NewLoader`,
  `LoadAndWatch`, `MustLoadAndWatch`, and `flock_other.go` comments to cover
  both `Set` and `Mutate`.
- Fixed the `emailBlackist` typo, `%v` map formatting verb, and misleading
  `onError`/`save` comments in `example/main.go`.
- Added missing version comparison links in `CHANGELOG.md`.

## [v1.1.0] - 2026-12-07

The first release under the new name and import path, and the first stable
release after v1.0.0. It contains the changes of v1.1.0-beta.1, v1.1.0-rc.1 and
v1.1.0-rc.2 below; the changes listed here are new since v1.1.0-rc.2.

### Changed

- Renamed to go-hotconfig: the module path is `unger.software/go-hotconfig`
  (and `unger.software/go-hotconfig/loadenv`), the package `hotconfig`, in
  the new GitHub repository github.com/ungerik/go-hotconfig, which
  unger.software answers the go command's import path lookup with. Versions
  up to v1.1.0-rc.2 remain `github.com/ungerik/go-dynconfig` in the
  repository of that name, which gets no further releases, so `go get -u` of
  the old path keeps resolving to v1.1.0-rc.2.
- Requires `unger.software/go-fs` v1.0.0, the first stable release of go-fs
  under its new path, instead of `github.com/ungerik/go-fs` v1.0.0-rc.1.
- The errors for an invalid `LineFormat.CommentMarkers` entry start with
  `hotconfig:` instead of `dynconfig:`.
- The `go.mod` files retract v1.0.0 through v1.1.0-rc.2 under the new paths.
  Those versions belong to `github.com/ungerik/go-dynconfig`; module proxies
  that listed them under `unger.software/go-hotconfig` while the repositories
  were shared no longer offer them to `go list -m -versions` or version
  pickers.
- Documented with warnings in the README, the loadenv load functions and
  `Loader.Set`/`Mutate`: a `Loader` that loads with `loadenv.LoadEnvJSON` or
  `LoadEnvXML` and has a save function writes every environment variable
  override into the config file on `Set` and `Mutate`. The file's own value is
  lost, the override stays after the variable is unset, and secrets from the
  environment are stored in plain text. Pass `nil` as the save function with
  the loadenv loaders. Behavior is unchanged; it was not documented before.

### Upgrading from v1.0.0

- Replace `github.com/ungerik/go-dynconfig` with `unger.software/go-hotconfig`
  in every import and `go.mod`, and the package name `dynconfig.` with
  `hotconfig.`, then `go get unger.software/go-hotconfig@v1.1.0` (and
  `unger.software/go-hotconfig/loadenv@v1.1.0` if you use it).
  v1.1.0-rc.2 is the last version of `github.com/ungerik/go-dynconfig`.
- Go 1.26 or newer is required.
- `SaveJSON[T]` and `SaveXML[T]` are save functions themselves, not factories:
  pass them to `NewLoader` without calling them. They write compact output; use
  `SaveJSONIndent[T](indent)` or `SaveXMLIndent[T](indent)` for indented
  output. An empty indent puts every element on its own line without
  indentation.
- Code that calls go-fs directly imports `unger.software/go-fs` and follows
  the go-fs v1.0.0 API (for example `File.URI` instead of `File.URL`); see the
  go-fs CHANGELOG. File URIs follow RFC 8089, so a relative URI like
  `file://conf/app.json` names the host `conf`; use a plain path instead.
- `NewLoader` resolves a relative local path to an absolute path when the
  `Loader` is created, so `Loader.File` returns the absolute path.

## [v1.1.0-rc.2] - 2026-11-23

### Added

- `LineFormat` with the load function factories `LoadStringLinesFormat` and
  `LoadStringLineSetFormat`, each with a `T` variant for custom string types.
  `LineFormat.TrimSpace` trims every line, and `LineFormat.CommentMarkers`
  (for example `"#"` or `"//"`) makes the loaders ignore line comments: the
  comment and the whitespace in front of it are removed, and lines that are
  empty afterwards, such as indented comment lines, are skipped. An empty
  marker, or one containing a line break, is returned as an error by the load
  function. Comments are only understood when reading: `Set` and `Mutate`
  write the value without the comments of the file.

### Fixed

- All text loaders (`LoadString`, `LoadStringTrimSpace`, the line and line set
  loaders, their `T` variants and the new `LineFormat` loaders) remove a UTF-8
  byte order mark at the start of the file. Before, a file saved with a BOM
  (e.g., by Windows Notepad) returned the invisible U+FEFF as part of the
  value or of the first line, even with `TrimSpace` because `strings.TrimSpace`
  does not count it as whitespace, so a comparison or set lookup missed. The
  save functions do not write a BOM back. Only UTF-8 is supported: files in
  other encodings, such as UTF-16 or UTF-32 marked by their BOM, are not
  detected or decoded and are read as raw bytes.

## [v1.1.0-rc.1] - 2026-10-26

### Changed

- **Breaking:** Requires `ungerik/go-fs` v1.0.0-rc.1, so modules that use this
  package build with it too. Code that calls go-fs directly has to follow its
  renames: `File.URL` is `File.URI`, `fs.FileURLs` is `fs.FileURIs`,
  `fs.ReadHeader` and `fs.ReadHeaderString` take a `ctx` first, and
  `fsimpl.ReadonlyFileBuffer` is `ReadOnlyFileBuffer`. File URIs follow
  RFC 8089: `file://localhost/dir/config.json` is the absolute path
  `/dir/config.json`, and a relative URI like `file://conf/app.json` names the
  host `conf`, which is the UNC path `\\conf\app.json` on Windows and fails to
  load, watch and save elsewhere. See the go-fs CHANGELOG for all changes.
- **Breaking:** With go-fs v1.0.0-rc.1, an empty indent passed to
  `SaveJSONIndent[T]` or `SaveXMLIndent[T]` puts every element on its own line
  without indentation instead of writing compact output. Use `SaveJSON[T]` or
  `SaveXML[T]` for compact output. With any indent, `LoadXML` reads the added
  whitespace back as character data into `,chardata` and `,innerxml` fields,
  so the text of a `,chardata` field grows with every save and load cycle.
- `NewLoader`, and so `LoadAndWatch` and `MustLoadAndWatch`, resolve a relative
  local path to an absolute path when the `Loader` is created. `Loader.File`
  returns it and the load and save functions are called with it. The `Loader`
  keeps watching, loading and saving the same file after `os.Chdir` or after
  its working directory was removed; before, a reload after `os.Chdir` read a
  file with the same name in the new working directory.

### Fixed

- `Set` and `Mutate` create the temporary file of the atomic write in the
  directory of a relative config path like `config.json` instead of
  `os.TempDir()`. The rename failed when the temporary directory was on another
  file system, and the config was copied into the shared temporary directory.
- `Watch`, and so `LoadAndWatch`, reloads a config whose path the file system
  watcher reports in another form: a relative path like `config.json` never
  reloaded on Linux, `./config.json` never reloaded on macOS, and a `file://`
  URI never reloaded on either.

## [v1.1.0-beta.1] - 2026-10-24

### Added

- `SaveJSONIndent[T](indent string)` and `SaveXMLIndent[T](indent string)` return
  save functions with configurable indentation. An empty string writes compact
  output.

### Changed

- **Breaking:** `SaveJSON[T]` and `SaveXML[T]` now write compact output directly
  and can be passed to `NewLoader` without calling a factory. Call the new
  `SaveJSONIndent[T]` or `SaveXMLIndent[T]` factory for indented output.
- Raised the minimum Go version to 1.26 for `ungerik/go-fs` v1.0.0-beta.2 and
  updated `golang.org/x/sys` to v0.49.0. The dependency update also removes
  `testify` from the indirect dependencies.

## [v1.0.0] - 2026-06-29

First tagged release. Changes below are relative to the last untagged commit on `main`.

### Added

- New `loadenv` submodule (`github.com/ungerik/go-dynconfig/loadenv`) holding the
  environment-variable loaders `LoadEnvJSON`, `LoadEnvXML`, and the customizable
  `ParseEnv`. Isolating them in their own module keeps `caarlos0/env/v7` out of
  the root module's dependency tree.
- Writable configuration via two new `Loader[T]` methods:
  - `Set(config T) error` — atomically replace the entire file contents with a
    complete value you already hold.
  - `Mutate(reload bool, mutate func(config T) (T, error)) error` — atomic
    read-modify-write. With `reload` false it may reuse a valid cached value as
    the read; with `reload` true it always reads the current on-disk value first,
    making it lost-update-free even when the cache is stale.
- Atomic, cross-process-safe writes for files on the local file system: an
  exclusive OS-level advisory lock (`flock`) on the parent directory is held for
  the whole read-modify-write cycle, and the new value is written to a temporary
  file and atomically renamed over the target, so readers never observe a
  partial write and a crash leaves the original file intact. Non-local file
  systems and platforms without `flock` fall back to an in-place overwrite
  guarded by the in-process mutex (`flock_unix.go`, `flock_other.go`).
- `Save*` write-back functions, mirroring the existing `Load*` loaders, for use
  as the new `save` argument and standalone:
  - `SaveJSON`, `SaveXML` (both accept an optional indent).
  - `SaveString`, `SaveStringT`, `SaveStringTrimSpace`, `SaveStringTrimSpaceT`.
  - `SaveStringLines`, `SaveStringLinesT`, `SaveStringLinesTrimSpace`,
    `SaveStringLinesTrimSpaceT` (all accept an optional line separator).
  - `SaveStringLineSet`, `SaveStringLineSetT`, `SaveStringLineSetTrimSpace`,
    `SaveStringLineSetTrimSpaceT` (all accept an optional line separator).
- Test suite covering loaders, savers, the read-modify-write methods, and an
  in-memory file system (`loader_test.go`, `json_test.go`, `xml_test.go`,
  `txt_test.go`, `memfs_test.go`).

### Changed

- **Breaking:** the repository is now a multi-module Go workspace (`go.work`)
  with three modules: the root, `loadenv`, and `example`. Environment-variable
  support moved out of the root package — import `LoadEnvJSON`, `LoadEnvXML`, and
  `ParseEnv` from `github.com/ungerik/go-dynconfig/loadenv` instead of the root
  `dynconfig` package.
- **Breaking:** the root module no longer depends on `caarlos0/env/v7`; that
  dependency now lives only in the `loadenv` submodule. The root module's only
  direct dependencies are `ungerik/go-fs` and `golang.org/x/sys`.
- The `example/` directory became its own module
  (`github.com/ungerik/go-dynconfig/example`), wired to the local root and
  `loadenv` through `replace` directives.
- **Breaking:** `NewLoader`, `LoadAndWatch`, and `MustLoadAndWatch` now take a
  `save func(fs.File, T) error` argument (between `load` and `onLoad`). Pass
  `nil` to keep a read-only loader; the new write methods require a non-nil
  `save`.
- `golang.org/x/sys` is now a direct dependency (used for `flock(2)` on Unix).
- Bumped the Go directive to 1.25; updated `go-fs` and `fsnotify`; added
  `pkg/xattr` (indirect).
- Expanded README with atomic-mutation, write-back, and `Save*` documentation.

[Unreleased]: https://github.com/ungerik/go-hotconfig/compare/v1.1.1...HEAD
[v1.1.1]: https://github.com/ungerik/go-hotconfig/compare/v1.1.0...v1.1.1
[v1.1.0]: https://github.com/ungerik/go-hotconfig/compare/v1.1.0-rc.2...v1.1.0
[v1.1.0-rc.2]: https://github.com/ungerik/go-dynconfig/compare/v1.1.0-rc.1...v1.1.0-rc.2
[v1.1.0-rc.1]: https://github.com/ungerik/go-dynconfig/compare/v1.1.0-beta.1...v1.1.0-rc.1
[v1.1.0-beta.1]: https://github.com/ungerik/go-dynconfig/compare/v1.0.0...v1.1.0-beta.1
[v1.0.0]: https://github.com/ungerik/go-dynconfig/releases/tag/v1.0.0
