# go-hotconfig

> [!IMPORTANT]
> **New name and import path: `unger.software/go-hotconfig`** since v1.1.0,
> with the package `hotconfig`. Versions up to v1.1.0-rc.2 are `github.com/ungerik/go-dynconfig`,
> package `dynconfig`, and stay in the [github.com/ungerik/go-dynconfig](https://github.com/ungerik/go-dynconfig)
> repository, which gets no further releases. To upgrade, replace the old path in your imports and `go.mod`,
> and replace `dynconfig.` with `hotconfig.`.

Dynamic configuration loading for Go with automatic file watching, hot reloading, and atomic write-back — update configuration without restarting your application.

[![Go Reference](https://pkg.go.dev/badge/unger.software/go-hotconfig.svg)](https://pkg.go.dev/unger.software/go-hotconfig)
[![Go Report Card](https://goreportcard.com/badge/unger.software/go-hotconfig)](https://goreportcard.com/report/unger.software/go-hotconfig)

## Features

- **Automatic Hot Reloading**: Watches config files and reloads lazily on the next read after changes
- **Type-Safe Generic API**: `Loader[T]` guarantees compile-time type safety for structs, slices, sets, and custom string types
- **Built-In Formats**: Load and save JSON, XML, and UTF-8 text files (full string, line slices, line sets, and commented line lists)
- **Atomic Write-Back**: Cross-process-safe `Mutate` and `Set` via parent-directory `flock` and atomic temp-file rename on local Unix file systems
- **Environment Variable Overrides**: Optional `unger.software/go-hotconfig/loadenv` submodule merges environment variables on top of JSON/XML files
- **Flexible Error Recovery**: Configurable `onLoad`, `onError`, and `onInvalidate` callbacks with last-known-config fallback
- **Thread-Safe & Nil-Safe**: All `Loader` methods are safe for concurrent use and never panic on a `nil` receiver
- **Minimal Dependencies**: Core module only requires `unger.software/go-fs` and `golang.org/x/sys`; `caarlos0/env/v7` is isolated in the `loadenv` submodule

## Table of Contents

- [Installation](#installation)
- [Quick Start](#quick-start)
- [Core Concepts](#core-concepts)
- [Configuration Formats](#configuration-formats)
  - [JSON](#json)
  - [XML](#xml)
  - [Text Files](#text-files)
- [Environment Variables (`loadenv`)](#environment-variables-loadenv)
- [Callbacks](#callbacks)
- [Error Handling](#error-handling)
- [Writing Configuration (`Mutate` and `Set`)](#writing-configuration-mutate-and-set)
- [Advanced Usage](#advanced-usage)
- [Best Practices](#best-practices)
- [API Reference](#api-reference)
- [Examples](#examples)
- [Contributing](#contributing)
- [License](#license)
- [Related Projects](#related-projects)

## Installation

Requires **Go 1.26** or newer.

```bash
go get unger.software/go-hotconfig
```

If you also want environment-variable overrides, install the separate `loadenv` submodule:

```bash
go get unger.software/go-hotconfig/loadenv
```

## Quick Start

### JSON Configuration

```go
package main

import (
    "log"

    "unger.software/go-hotconfig"
)

type Config struct {
    Host  string `json:"host"`
    Port  int    `json:"port"`
    Debug bool   `json:"debug"`
}

func main() {
    // Load and watch config.json
    config := hotconfig.MustLoadAndWatch(
        "config.json",
        hotconfig.LoadJSON[*Config],
        nil, // save (write-back function used by Set and Mutate)
        nil, // onLoad callback
        nil, // onError (nil = panic on initial load error)
        nil, // onInvalidate callback
    )
    defer config.Unwatch()

    // Get always returns the latest configuration
    cfg := config.Get()
    log.Printf("Running on %s:%d (debug=%v)", cfg.Host, cfg.Port, cfg.Debug)

    // Config automatically reloads on the next Get() after the file changes.
}
```

### Text File (Line-Based Set)

```go
// Load an email blacklist from a line-separated text file
var emailBlacklist = hotconfig.MustLoadAndWatch(
    "email-blacklist.txt",
    hotconfig.LoadStringLineSetTrimSpace,
    nil, // save (write-back function used by Set and Mutate)
    // onLoad: log successful loads
    func(loaded map[string]struct{}) map[string]struct{} {
        log.Printf("Loaded %d blacklisted emails", len(loaded))
        return loaded
    },
    // onError: log and return a fallback
    func(err error) map[string]struct{} {
        log.Printf("Error loading blacklist: %v", err)
        return map[string]struct{}{"spam@example.com": {}}
    },
    nil, // onInvalidate
)

func Blacklisted(email string) bool {
    _, exists := emailBlacklist.Get()[email]
    return exists
}
```

## Core Concepts

### `Loader[T]`

`Loader[T]` is the core type managing cached configuration, file watching, reloading, and optional write-back:

- **Generic**: Type parameter `T` enforces compile-time type safety (value or pointer types).
- **Thread-Safe**: All methods synchronize internally and can be called concurrently from multiple goroutines.
- **Nil-Safe**: Calling any method on a `nil` `*Loader[T]` never panics (`Get` returns the zero value of `T`, `Loaded` returns `false`, `File` returns `fs.InvalidFile`, `Invalidate` is a no-op, and `Load`, `Watch`, `Unwatch`, `Mutate`, and `Set` return an error).
- **Stable Paths**: Relative local paths passed to `NewLoader` (and therefore `LoadAndWatch` and `MustLoadAndWatch`) are resolved to absolute paths at creation time, so watching, reloading, and saving continue to target the same file even if the process calls `os.Chdir` or its working directory is removed.

### Lifecycle

1. **Create & Watch**: `LoadAndWatch` resolves the path, starts watching the file's parent directory for create and write events, and performs the initial load.
2. **Cache**: Successful loads are cached in memory; subsequent `Get()` and `Load()` calls return the cached value without reading disk.
3. **Invalidate**: When the watched file is created or modified (including via atomic rename), the loader marks its cache invalid and calls `onInvalidate` (if set). Deleting the file does **not** invalidate the cache, keeping the last known configuration available; recreating the file triggers invalidation.
4. **Lazy Reload**: The next `Get()` or `Load()` reads and parses the updated file, invokes `onLoad` (if set), and refreshes the cache.

```text
[Create] -> [Watch] -> [Load & Cache] -> [File Create/Write] -> [Invalidate]
                             ^                                       |
                             └──────────── [Next Get/Load] ──────────┘
```

## Configuration Formats

### JSON

Use `LoadJSON[T]` to read JSON files and `SaveJSON[T]` (compact) or `SaveJSONIndent[T](indent)` (indented) to write them back.

```go
type AppConfig struct {
    ServerURL string   `json:"server_url"`
    Timeout   int      `json:"timeout"`
    Features  []string `json:"features"`
}

config := hotconfig.MustLoadAndWatch(
    "config.json",
    hotconfig.LoadJSON[*AppConfig],
    hotconfig.SaveJSONIndent[*AppConfig]("  "), // or hotconfig.SaveJSON[*AppConfig] for compact, or nil for read-only
    nil, nil, nil,
)
```

Example `config.json`:

```json
{
  "server_url": "https://api.example.com",
  "timeout": 30,
  "features": ["auth", "logging", "metrics"]
}
```

> [!NOTE]
> `SaveJSON[T]` is a save function itself (pass it without calling it) and writes compact JSON. `SaveJSONIndent[T](indent)` is a factory; passing an empty `""` indent still puts each element on its own line without indentation.

### XML

Use `LoadXML[T]` to read XML files and `SaveXML[T]` (compact) or `SaveXMLIndent[T](indent)` (indented) to write them back.

```go
type ServerConfig struct {
    XMLName xml.Name `xml:"server"`
    Host    string   `xml:"host"`
    Port    int      `xml:"port"`
}

config := hotconfig.MustLoadAndWatch(
    "config.xml",
    hotconfig.LoadXML[*ServerConfig],
    hotconfig.SaveXML[*ServerConfig], // or nil for read-only
    nil, nil, nil,
)
```

Example `config.xml`:

```xml
<?xml version="1.0"?>
<server>
    <host>localhost</host>
    <port>8080</port>
</server>
```

> [!NOTE]
> With `SaveXMLIndent`, `LoadXML` reads the added indentation whitespace back as character data into `,chardata` and `,innerxml` fields, causing `,chardata` text to grow on every save/load cycle. Use compact `SaveXML[T]` for structs with `,chardata` or `,innerxml` fields.

### Text Files

All text loaders read files as UTF-8 and strip a leading UTF-8 byte order mark (BOM, `U+FEFF`) so it never ends up in a value or hides a first-line comment. Save functions do not write a BOM. Other encodings (such as UTF-16 or UTF-32) are not detected or decoded and are read as raw bytes.

#### Single String

```go
version := hotconfig.MustLoadAndWatch(
    "VERSION",
    hotconfig.LoadStringTrimSpace,
    nil, nil, nil, nil,
)

fmt.Println("Version:", version.Get()) // Version: 1.2.3
```

#### Line Slice (`[]string`)

```go
allowedIPs := hotconfig.MustLoadAndWatch(
    "allowed-ips.txt",
    hotconfig.LoadStringLinesTrimSpace,
    nil, nil, nil, nil,
)

for _, ip := range allowedIPs.Get() {
    fmt.Println("Allowed:", ip)
}
```

Example `allowed-ips.txt`:

```text
192.168.1.1
10.0.0.1
172.16.0.1
```

#### Line Set (`map[string]struct{}`)

```go
bannedWords := hotconfig.MustLoadAndWatch(
    "banned-words.txt",
    hotconfig.LoadStringLineSetTrimSpace,
    nil, nil, nil, nil,
)

func Banned(word string) bool {
    _, exists := bannedWords.Get()[word]
    return exists
}
```

#### Custom String Types (`~string`)

Every text loader and saver has a `T` variant constrained to `~string` for stronger type safety:

```go
type Email string

emailBlacklist := hotconfig.MustLoadAndWatch(
    "blacklist.txt",
    hotconfig.LoadStringLineSetTrimSpaceT[Email],
    nil, nil, nil, nil,
)

if _, blocked := emailBlacklist.Get()[Email("test@example.com")]; blocked {
    log.Println("Email is blacklisted")
}
```

#### Line Comments (`LineFormat`)

`LoadStringLinesFormat` and `LoadStringLineSetFormat` (and their `T` variants) accept a `LineFormat` and return a load function configured with whitespace trimming (`TrimSpace`) and comment markers (`CommentMarkers`).

Everything from the first occurrence of any marker to the end of the line is stripped along with the whitespace directly before the marker. Lines that are empty afterward are skipped, so indented comment lines yield no value even when `TrimSpace` is `false`.

```go
allowedHosts := hotconfig.MustLoadAndWatch(
    "allowed-hosts.txt",
    hotconfig.LoadStringLineSetFormat(hotconfig.LineFormat{
        TrimSpace:      true,
        CommentMarkers: []string{"#", "//"},
    }),
    nil, nil, nil, nil,
)
```

Example `allowed-hosts.txt`:

```text
# production
api.example.com   # public API
db.example.com    // primary database
```

Result: `map[string]struct{}{"api.example.com": {}, "db.example.com": {}}`.

**Limitations:**

- There is no escape syntax, so values cannot contain a configured marker (for example, `"//"` cuts `https://example.com` after `https:`).
- An empty marker (`""`) or a marker containing `\n` or `\r` causes the returned load function to return an error.
- Comments are read-only: writing back via `Set` or `Mutate` with a `Save*` function drops all comments from the file.

#### Custom Line Splitting (`SplitLines`)

All line-based loaders split file content with the package-level `hotconfig.SplitLines` function. By default, it uses `strings.FieldsFunc` on `\n` and `\r`, which handles Unix (`\n`), Windows (`\r\n`), and classic Mac (`\r`) line endings while dropping empty lines and leading/trailing line breaks. Replace `hotconfig.SplitLines` at startup if you need different splitting behavior.

## Environment Variables (`loadenv`)

Environment-variable merging lives in the separate `unger.software/go-hotconfig/loadenv` submodule (backed by `github.com/caarlos0/env/v7`) so applications that don't need it avoid the extra dependency.

> [!WARNING]
> **Saving writes environment overrides into the config file.**
> `loadenv.LoadEnvJSON` and `loadenv.LoadEnvXML` return the file's values with environment variables already merged on top. If you also pass a save function (such as `hotconfig.SaveJSON`), `Set` and `Mutate` write that merged value back to disk:
>
> - the file's own value for any overridden field is overwritten and lost,
> - the override persists even after the environment variable is unset or changed, and
> - secrets injected via environment variables (passwords, API keys) are written to the config file in plain text.
>
> Keep the `save` argument `nil` when using `loadenv`, or save through a separate `Loader` whose load function reads only the file (`hotconfig.LoadJSON` / `hotconfig.LoadXML`).

### Merging JSON or XML with Environment Variables

```go
import (
    "unger.software/go-hotconfig"
    "unger.software/go-hotconfig/loadenv"
)

type Config struct {
    DatabaseURL string `json:"database_url" env:"DATABASE_URL"`
    LogLevel    string `json:"log_level"    env:"LOG_LEVEL"`
    Port        int    `json:"port"         env:"PORT"`
}

// Loads config.json first, then overrides fields tagged with `env`
config := hotconfig.MustLoadAndWatch(
    "config.json",
    loadenv.LoadEnvJSON[*Config], // or loadenv.LoadEnvXML[*Config] for XML
    nil, // keep save nil with loadenv
    nil, nil, nil,
)
```

With `config.json`:

```json
{
  "database_url": "localhost:5432",
  "log_level": "debug",
  "port": 8080
}
```

And environment:

```bash
export LOG_LEVEL="info"
export PORT=9000
```

`DatabaseURL` stays `"localhost:5432"`, while `LogLevel` becomes `"info"` and `Port` becomes `9000`.

### Supported `env` Struct Tags

The default parser (`github.com/caarlos0/env/v7`) supports:

```go
type Config struct {
    // Required environment variable (fails load if unset)
    APIKey string `env:"API_KEY,required"`

    // Must be set and non-empty
    Secret string `env:"SECRET,notEmpty"`

    // Default value when env var is unset or empty
    // Note: overrides the file's value when the env var is unset
    LogLevel string `env:"LOG_LEVEL" envDefault:"info"`

    // Expand ${VAR} / $VAR references in the value
    LogPath string `env:"LOG_PATH" envDefault:"${HOME}/logs" envExpand:"true"`

    // Parse into time.Duration
    Timeout time.Duration `env:"TIMEOUT" envDefault:"30s"`

    // Slice with custom separator (default is ",")
    AllowedOrigins []string `env:"ALLOWED_ORIGINS" envSeparator:","`
}
```

Other supported `env` tag options in `caarlos0/env/v7` include `,file` (reads the value from the file path named by the variable — note that `hotconfig` does not watch those referenced files) and `,unset` (unsets the variable after reading — avoid `,unset` with hot-reloaded loaders because subsequent reloads will no longer see the variable, and combining it with `,required` or `,notEmpty` causes every reload to fail).

### Custom Environment Parser

Replace `loadenv.ParseEnv` at startup to use a custom parser:

```go
import "unger.software/go-hotconfig/loadenv"

func init() {
    loadenv.ParseEnv = func(dest any) error {
        // Note: dest may be **T when loading pointer types like *Config
        return myCustomParser(dest)
    }
}
```

## Callbacks

Constructors accept three optional lifecycle callbacks (pass `nil` to omit any of them):

- **`onLoad func(T) T`**: Called after every successful `Load()` (not called by `Set` or `Mutate`). Use it to log loads or normalize values. The returned value is cached. Runs while the loader mutex is held — keep it fast and do not call methods on the same `Loader`.
- **`onError func(error) T`**: Called whenever `Load()` fails. Its return value is returned to the caller instead of the last known config. Failed loads are **not** cached, so the next `Get()` or `Load()` retries reading the file. Also runs while the loader mutex is held — do not call back into the same `Loader`.
- **`onInvalidate func()`**: Called after the cache is invalidated (either by a file change event or a manual `Invalidate()` call). Runs after the loader mutex is released.

```go
defaultConfig := &Config{Host: "localhost", Port: 8080}

config := hotconfig.MustLoadAndWatch(
    "config.json",
    hotconfig.LoadJSON[*Config],
    nil, // save
    // onLoad: normalize and log
    func(loaded *Config) *Config {
        loaded.Host = strings.ToLower(loaded.Host)
        log.Printf("Loaded config: %+v", loaded)
        return loaded
    },
    // onError: log and return fallback
    func(err error) *Config {
        log.Printf("Config error: %v (using default)", err)
        return defaultConfig
    },
    // onInvalidate: react to file changes
    func() {
        log.Println("Config file changed, will reload on next access")
    },
)
```

## Error Handling

| Scenario | `onError == nil` | `onError != nil` |
| --- | --- | --- |
| Invalid args (`load == nil`, `file == ""`) or `Watch()` fails | `LoadAndWatch` returns error (`MustLoadAndWatch` panics) | `LoadAndWatch` returns error (`MustLoadAndWatch` panics) |
| Initial load fails in `LoadAndWatch` | Unwatches and returns error (`MustLoadAndWatch` panics) | Calls `onError`, keeps watching, returns `(loader, nil)` |
| Later `Load()` fails | Returns `(lastKnownConfig, err)` | Calls `onError`, returns `(onError(err), err)` |
| Later `Get()` fails | Returns `lastKnownConfig` | Calls `onError`, returns `onError(err)` |

Because `Load()` does not cache fallback values on error, calling `Get()` or `Load()` again after a failed load retries reading the file until a load succeeds.

```go
// Fail fast on startup if initial load fails:
loader, err := hotconfig.LoadAndWatch(
    "config.json",
    hotconfig.LoadJSON[*Config],
    nil, nil, nil, nil,
)
if err != nil {
    log.Fatal(err)
}

// Or panic on startup error:
loader = hotconfig.MustLoadAndWatch(
    "config.json",
    hotconfig.LoadJSON[*Config],
    nil, nil, nil, nil,
)

// Or start with a fallback even if config.json does not exist yet
// (the parent directory must still exist for Watch to succeed):
loader, err = hotconfig.LoadAndWatch(
    "config.json",
    hotconfig.LoadJSON[*Config],
    nil,
    nil,
    func(err error) *Config {
        return &Config{Host: "localhost", Port: 8080}
    },
    nil,
)
```

## Writing Configuration (`Mutate` and `Set`)

Pass a `save` function as the third argument to `NewLoader`, `LoadAndWatch`, or `MustLoadAndWatch` to enable write-back:

- **`Mutate(reload bool, fn func(T) (T, error)) error`** performs an atomic read-modify-write. Use it when the new value depends on the current contents (e.g., incrementing a counter or updating a set).
  - With `reload == false`, `Mutate` reuses the cached config when valid and reads disk only if the cache is empty or invalidated.
  - With `reload == true`, `Mutate` always reads fresh content from disk under the lock before invoking `fn`.
- **`Set(config T) error`** writes a complete value directly, replacing the entire file without reading or calling back.

### Counter Example (`JSON`)

```go
type Counter struct {
    Value int `json:"value"`
}

loader := hotconfig.MustLoadAndWatch(
    "counter.json",
    hotconfig.LoadJSON[Counter],
    hotconfig.SaveJSON[Counter],
    nil, nil, nil,
)
defer loader.Unwatch()

// Read-modify-write: increment the counter (reload=true reads fresh from disk under the lock)
if err := loader.Mutate(true, func(c Counter) (Counter, error) {
    c.Value++
    return c, nil
}); err != nil {
    log.Fatal(err)
}

// Direct write: replace the entire value
if err := loader.Set(Counter{Value: 0}); err != nil {
    log.Fatal(err)
}
```

### Allowlist Example (Line Set)

`LoadStringLineSet` and `SaveStringLineSet()` map a text file to `map[string]struct{}` (saved sorted, one entry per line):

```go
loader := hotconfig.NewLoader(
    "allowlist.txt",
    hotconfig.LoadStringLineSet,
    hotconfig.SaveStringLineSet(),
    nil, nil, nil,
)

err := loader.Mutate(false, func(set map[string]struct{}) (map[string]struct{}, error) {
    // Clone before mutating when reload=false so concurrent Get() readers
    // never race on the cached map and a failed save leaves the cache intact.
    next := maps.Clone(set)
    if next == nil {
        next = make(map[string]struct{})
    }
    next["new.example.com"] = struct{}{} // add member
    delete(next, "old.example.com")      // remove member
    return next, nil
})
```

You can also pass any custom `func(fs.File, T) error` as the `save` function.

### How Atomic Writes Work

When multiple processes update the same config file, naive writes risk **lost updates**, **torn reads**, and **crash corruption**. On local Unix file systems, `Mutate` and `Set` prevent all three:

1. **Exclusive directory lock (`flock`)**: Acquired on the file's **parent directory** for the full write cycle. Locking the directory rather than the file itself is critical because atomic rename replaces the file's inode; a lock on the old inode would no longer exclude processes opening the new one.
2. **Temp file + atomic rename**: Content is written via `save` to a temporary file in the same directory, its permissions are matched to the existing file (if any), and it is atomically renamed over the target. If `fn` or `save` returns an error (or the process crashes), the temp file is discarded and the original file remains intact.
3. **Cache update**: On success, the loader updates its in-memory cache immediately. If the file is watched, the rename also triggers the normal invalidation event.

Within the same process, the loader's mutex additionally serializes `Mutate` and `Set` against `Load`, `Get`, and `Invalidate`.

| Guarantee | Local + Unix | Remote/Virtual FS or Non-Unix (Fallback) |
| --- | --- | --- |
| Serialized writes | Yes (cross-process via advisory `flock`) | In-process only (mutex) |
| No torn reads | Yes (atomic rename) | No (in-place overwrite) |
| Crash-safe write | Yes | No |

### Important Caveats

- **Existing file**: `Mutate` reads before writing, so it fails if the file does not exist (unless a valid value is already cached and `reload` is `false`). `Set` does not read and can create a new file (the parent directory must exist).
- **Callback return value & reference types**: `Mutate`'s callback receives the config by value and must return the new value; returning a non-nil error aborts without writing. When `reload` is `false` and `T` is a reference type (`map`, slice, or pointer), clone before mutating in place so you don't race with concurrent `Get()` readers or mutate the cached value if the save fails.
- **Keep `Mutate` callbacks fast**: The callback runs while holding both the loader mutex and the directory `flock`. Avoid network calls, disk I/O, or blocking inside it.
- **`reload` and stale caches**: `Mutate(false, ...)` reuses a valid cache. To guarantee you see writes from other processes, pass `reload = true`, run a watcher, or call `Invalidate()` first.
- **`onLoad` is skipped**: Neither `Mutate` nor `Set` runs `onLoad`; values are written and cached as-is.
- **Directory-level serialization & permissions**: Because the lock and temp file live in the parent directory, `Mutate`/`Set` on two different files in the same directory serialize against each other, and write permission on the parent directory is required.
- **Symbolic links**: On the atomic path, `os.Rename` replaces a symlink itself with a regular file (preserving the target's permission bits) instead of writing through it. The fallback path overwrites in place and follows the link.
- **Advisory locking**: `flock` only coordinates processes that also write through `Mutate`/`Set` (or lock the same directory); manual edits or other writers are not blocked.

## Advanced Usage

### Custom Load Function

Any function matching `func(fs.File) (T, error)` can be used as a loader:

```go
func loadCustomFormat(file fs.File) (*Config, error) {
    data, err := file.ReadAll(context.Background())
    if err != nil {
        return nil, err
    }

    config := &Config{}
    // ... parse data into config ...

    return config, nil
}

config := hotconfig.MustLoadAndWatch(
    "config.custom",
    loadCustomFormat,
    nil, nil, nil, nil,
)
```

### Configuration Validation

Wrap the load function to validate parsed configs and return an error when invalid. That way startup fails cleanly if the initial file is invalid, and a bad edit during a hot reload is rejected (falling back to the last known config or `onError`) instead of crashing a running service:

```go
type Config struct {
    Port  int      `json:"port"`
    Hosts []string `json:"hosts"`
}

func (c *Config) Validate() error {
    if c.Port < 1 || c.Port > 65535 {
        return fmt.Errorf("invalid port: %d", c.Port)
    }
    if len(c.Hosts) == 0 {
        return fmt.Errorf("at least one host required")
    }
    return nil
}

func loadAndValidateConfig(file fs.File) (*Config, error) {
    cfg, err := hotconfig.LoadJSON[*Config](file)
    if err != nil {
        return nil, err
    }
    if err := cfg.Validate(); err != nil {
        return nil, fmt.Errorf("invalid config: %w", err)
    }
    return cfg, nil
}

config := hotconfig.MustLoadAndWatch(
    "config.json",
    loadAndValidateConfig,
    nil, nil, nil, nil,
)
```

### Manual Lifecycle Control

Create a loader with `NewLoader` to control watching, loading, and invalidation yourself:

```go
loader := hotconfig.NewLoader(
    "config.json",
    hotconfig.LoadJSON[*Config],
    nil, nil, nil, nil,
)

if err := loader.Watch(); err != nil {
    log.Fatal(err)
}
defer loader.Unwatch()

config, err := loader.Load()
if err != nil {
    log.Fatal(err)
}

if loader.Loaded() {
    fmt.Println("Config is cached")
}

// Force a reload on next access
loader.Invalidate()
config = loader.Get()
```

### Configuration Composition

A custom load function can combine a primary file with sibling files (note that only the primary file is watched automatically):

```go
type DatabaseConfig struct {
    Host string `json:"host"`
    Port int    `json:"port"`
}

type CacheConfig struct {
    TTL     int `json:"ttl"`
    MaxSize int `json:"max_size"`
}

type AppConfig struct {
    Database DatabaseConfig `json:"database"`
    Cache    CacheConfig    `json:"cache"`
}

func loadComposedConfig(file fs.File) (*AppConfig, error) {
    mainConfig, err := hotconfig.LoadJSON[*AppConfig](file)
    if err != nil {
        return nil, err
    }

    dbFile := file.Dir().Join("database.json")
    if dbFile.Exists() {
        dbConfig, err := hotconfig.LoadJSON[*DatabaseConfig](dbFile)
        if err != nil {
            return nil, err
        }
        mainConfig.Database = *dbConfig
    }

    return mainConfig, nil
}

config := hotconfig.MustLoadAndWatch(
    "app.json",
    loadComposedConfig,
    nil, nil, nil, nil,
)
```

### Hot Reload Notifications

Notify application components whenever a new configuration is loaded:

```go
type ConfigObserver interface {
    OnConfigChange(*Config)
}

var observers []ConfigObserver

config := hotconfig.MustLoadAndWatch(
    "config.json",
    hotconfig.LoadJSON[*Config],
    nil,
    // Notify observers after each successful load.
    // Note: onLoad runs under the loader mutex, so keep notifications fast
    // (or fan them out asynchronously) and never call back into this loader.
    func(loaded *Config) *Config {
        for _, observer := range observers {
            observer.OnConfigChange(loaded)
        }
        return loaded
    },
    nil,
    // Log invalidations
    func() {
        log.Println("Config invalidated; reload pending")
    },
)
```

## Best Practices

1. **Validate inside your load function**: Return validation errors from `load` rather than calling `log.Fatal` in `onLoad`, so a bad edit during runtime keeps your last known good config instead of crashing the process.
2. **Log lifecycle events with callbacks**: Use `onLoad`, `onError`, and `onInvalidate` to make reloads and parse failures visible in production logs.
3. **Provide sensible fallbacks where appropriate**: Pass an `onError` callback when your service should stay available with defaults if a config file is temporarily missing or malformed.
4. **Keep secrets in environment variables — and `save` set to `nil`**: Use `loadenv.LoadEnvJSON` / `loadenv.LoadEnvXML` with `save = nil` so secrets read from the environment are never written back to disk in plain text.
5. **Unwatch loaders with finite lifetimes**: Call `defer loader.Unwatch()` when a loader does not live for the full lifetime of the process to release the file system watcher.

## API Reference

### Core Package (`unger.software/go-hotconfig`)

#### Constructors & Type

- `type Loader[T any]` — Thread-safe, nil-safe configuration loader and watcher.
- `NewLoader[T](file, load, save, onLoad, onError, onInvalidate) *Loader[T]` — Creates a loader without loading or watching; resolves relative local paths to absolute paths.
- `LoadAndWatch[T](file, load, save, onLoad, onError, onInvalidate) (*Loader[T], error)` — Creates a loader, starts watching, and performs the initial load.
- `MustLoadAndWatch[T](file, load, save, onLoad, onError, onInvalidate) *Loader[T]` — Calls `LoadAndWatch` and panics on error.

#### `Loader[T]` Methods

- `File() fs.File` — Returns the watched file path (absolute for relative local paths; `fs.InvalidFile` on `nil` loader).
- `Loaded() bool` — Reports whether a valid configuration is currently cached.
- `Load() (T, error)` — Returns the cached config or loads it from disk (invoking `onLoad` on success, or `onError` on error while still returning `err`).
- `Get() T` — Calls `Load()` and returns the configuration value, discarding any error.
- `Invalidate()` — Marks the cached configuration stale and calls `onInvalidate`.
- `Watch() error` — Starts watching the file's parent directory for create and write events.
- `Unwatch() error` — Stops watching the file's directory.
- `Mutate(reload bool, mutate func(T) (T, error)) error` — Atomic read-modify-write using the constructor's `save` function.
- `Set(config T) error` — Atomic direct write replacing the file using the constructor's `save` function.

#### JSON

- `LoadJSON[T](file fs.File) (T, error)` — Unmarshals JSON into `T`.
- `SaveJSON[T](file fs.File, config T) error` — Marshals compact JSON.
- `SaveJSONIndent[T](indent string) func(fs.File, T) error` — Factory returning an indented JSON save function (empty `""` still puts elements on separate lines).

#### XML

- `LoadXML[T](file fs.File) (T, error)` — Unmarshals XML into `T`.
- `SaveXML[T](file fs.File, config T) error` — Marshals compact XML.
- `SaveXMLIndent[T](indent string) func(fs.File, T) error` — Factory returning an indented XML save function.

#### Text

All text loaders read UTF-8 and strip a leading UTF-8 BOM (`U+FEFF`). Every loader and saver has a generic `T` variant constrained to `~string` (e.g., `LoadStringT[T]`, `SaveStringLinesT[T]`).

- `var SplitLines func(string) []string` — Line splitter used by all line loaders (default splits on `\n` and `\r`, dropping empty lines).
- `type LineFormat struct { TrimSpace bool; CommentMarkers []string }` — Configuration for formatted line loaders.
- `LoadString(file)` / `LoadStringT[T](file)` — Reads entire file as a string.
- `SaveString(file, s)` / `SaveStringT[T](file, s)` — Writes entire string.
- `LoadStringTrimSpace(file)` / `LoadStringTrimSpaceT[T](file)` — Reads and trims whitespace.
- `SaveStringTrimSpace(file, s)` / `SaveStringTrimSpaceT[T](file, s)` — Trims whitespace and writes.
- `LoadStringLines(file)` / `LoadStringLinesT[T](file)` — Reads lines as a slice.
- `SaveStringLines(sep ...string)` / `SaveStringLinesT[T](sep ...string)` — Factory writing a slice of lines (default separator `"\n"`).
- `LoadStringLinesTrimSpace(file)` / `LoadStringLinesTrimSpaceT[T](file)` — Reads trimmed non-empty lines as a slice.
- `SaveStringLinesTrimSpace(sep ...string)` / `SaveStringLinesTrimSpaceT[T](sep ...string)` — Factory writing trimmed non-empty lines.
- `LoadStringLineSet(file)` / `LoadStringLineSetT[T](file)` — Reads unique lines as `map[string]struct{}` / `map[T]struct{}`.
- `SaveStringLineSet(sep ...string)` / `SaveStringLineSetT[T](sep ...string)` — Factory writing a set of lines sorted deterministically.
- `LoadStringLineSetTrimSpace(file)` / `LoadStringLineSetTrimSpaceT[T](file)` — Reads trimmed non-empty unique lines as a set.
- `SaveStringLineSetTrimSpace(sep ...string)` / `SaveStringLineSetTrimSpaceT[T](sep ...string)` — Factory writing trimmed non-empty unique lines sorted deterministically.
- `LoadStringLinesFormat(format)` / `LoadStringLinesFormatT[T](format)` — Factory reading lines with `LineFormat` trimming and comments.
- `LoadStringLineSetFormat(format)` / `LoadStringLineSetFormatT[T](format)` — Factory reading unique lines as a set with `LineFormat` trimming and comments.

### Environment Variables Submodule (`unger.software/go-hotconfig/loadenv`)

- `LoadEnvJSON[T](file fs.File) (T, error)` — Loads JSON from `file`, then overlays environment variables via `ParseEnv`.
- `LoadEnvXML[T](file fs.File) (T, error)` — Loads XML from `file`, then overlays environment variables via `ParseEnv`.
- `var ParseEnv func(dest any) error` — Parses environment variables into a struct pointer (or pointer-to-pointer); defaults to `github.com/caarlos0/env/v7`.

## Examples

See the [example](example/) directory for a complete working example.

## Contributing

Contributions are welcome! Please feel free to submit a pull request.

## License

See [LICENSE](LICENSE) for details.

## Related Projects

- [go-fs](https://github.com/ungerik/go-fs) (`unger.software/go-fs`) — File system abstraction used internally
