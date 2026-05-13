# go-env

Type-safe environment variable parsing for Go. Generic getters, struct binding with validation, and slog integration with secret masking.

[![Go Reference](https://pkg.go.dev/badge/github.com/renaldid/go-env.svg)](https://pkg.go.dev/github.com/renaldid/go-env)
[![CI](https://github.com/renaldid/go-env/actions/workflows/ci.yml/badge.svg)](https://github.com/renaldid/go-env/actions/workflows/ci.yml)
[![Coverage](https://codecov.io/gh/renaldid/go-env/badge.svg)](https://codecov.io/gh/renaldid/go-env)
[![Go Version](https://img.shields.io/badge/go-%3E%3D1.21-00ADD8?logo=go)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## The Problem

Reading environment variables in Go requires manual type conversion, repeated boilerplate, and scatter-shot validation across the codebase:

```go
// Without go-env: scattered, error-prone, silent failures
portStr := os.Getenv("PORT")
port, _ := strconv.Atoi(portStr) // error silently ignored
if port == 0 {
    port = 8080
}
if host := os.Getenv("HOST"); host == "" {
    log.Fatal("HOST is required") // exits on first error only
}
```

`go-env` centralizes this with generic getters, struct binding that collects all errors at once, and safe config logging with secret masking.

## Features

- **Generic `Get[T]`**: parse any env var as `string`, `int`, `int64`, `float64`, `bool`, or `time.Duration` in one call
- **`Bind[T]`**: populate a struct from env vars with struct tags, collecting all errors before returning
- **Validation**: `required`, `default`, `min`, `max`, `oneof` via struct tags
- **slog integration**: `LogValue` renders struct fields as slog attributes, masking secrets automatically
- **Zero dependencies**: only the Go standard library (Go 1.21+)
- **100% test coverage**, race-detector clean

## Installation

```bash
go get github.com/renaldid/go-env
```

## Quick Start

```go
package main

import (
    "log/slog"
    "time"

    "github.com/renaldid/go-env"
)

type Config struct {
    Host     string        `env:"HOST,required"`
    Port     int           `env:"PORT,default=8080,min=1,max=65535"`
    Debug    bool          `env:"DEBUG,default=false"`
    Timeout  time.Duration `env:"TIMEOUT,default=30s"`
    APIKey   string        `env:"API_KEY,required,secret"`
}

func main() {
    cfg, err := env.Bind[Config]()
    if err != nil {
        // err lists every missing or invalid field at once
        slog.Error("config error", "err", err)
        return
    }

    // log config safely: API_KEY appears as ***
    slog.Info("starting", "config", env.LogValue(cfg))
}
```

## Usage

### Generic Getters

Use `Get[T]` for one-off reads with a fallback, and `MustGet[T]` when the value is required at startup:

```go
port    := env.Get[int]("PORT", 8080)
host    := env.Get[string]("HOST", "localhost")
debug   := env.Get[bool]("DEBUG", false)
timeout := env.Get[time.Duration]("TIMEOUT", 30*time.Second)

// panics if not set or cannot be parsed
dsn := env.MustGet[string]("DATABASE_URL")
```

### Struct Binding

`Bind[T]` reads all fields at once and returns a `*ValidationError` that lists every problem together. No more "fix one, run again, find another":

```go
type Config struct {
    Host    string        `env:"HOST,required"`
    Port    int           `env:"PORT,default=8080,min=1,max=65535"`
    Env     string        `env:"APP_ENV,default=production,oneof=dev staging production"`
    Timeout time.Duration `env:"TIMEOUT,default=30s"`
    APIKey  string        `env:"API_KEY,secret"`
}

cfg, err := env.Bind[Config]()
if err != nil {
    // prints all problems:
    // env: validation failed:
    //   HOST (Host): required but not set
    //   APP_ENV (Env): must be one of [dev, staging, production], got "test"
    log.Fatal(err)
}
```

### Structured Logging with slog

`LogValue` converts any struct with env tags to a `slog.Value`, masking `secret` fields:

```go
cfg, _ := env.Bind[Config]()

slog.Info("server started", "config", env.LogValue(cfg))
// -> {"HOST":"api.example.com","PORT":8080,"APP_ENV":"production","API_KEY":"***"}
```

### Testing

Override the lookup function with `WithLookup` to test without setting real env vars:

```go
cfg, err := env.Bind[Config](env.WithLookup(func(key string) (string, bool) {
    m := map[string]string{"HOST": "localhost", "PORT": "9090"}
    v, ok := m[key]
    return v, ok
}))
```

## Supported Types

| Go type | Example value |
|---------|---------------|
| `string` | `"localhost"` |
| `int` | `"8080"` |
| `int64` | `"9999999999"` |
| `float64` | `"3.14"` |
| `bool` | `"true"`, `"1"`, `"false"`, `"0"` |
| `time.Duration` | `"30s"`, `"5m"`, `"1h30m"` |

All `int` variants (`int8`, `int16`, `int32`) and `float32` are also supported in struct fields via `Bind`.

## Struct Tag Reference

```
env:"VAR_NAME[,option...]"
```

| Option | Description |
|--------|-------------|
| `required` | field must be set; included in error if missing |
| `default=VALUE` | value to use when the variable is not set |
| `min=N` | minimum value for numeric fields |
| `max=N` | maximum value for numeric fields |
| `oneof=A B C` | value must match one of the space-separated options |
| `secret` | value is masked as `***` in `LogValue` output |
| `-` | field is ignored entirely |

## Contributing

```bash
git clone https://github.com/renaldid/go-env
cd go-env
go test -race ./...
```

## License

MIT. See [LICENSE](LICENSE).
