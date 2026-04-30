# gopkg 🔎

`gopkg` is a command-line tool for searching [pkg.go.dev](https://pkg.go.dev) and printing matching Go import paths.

It is designed for day-to-day terminal workflows, scripting, and fast package discovery.

## ✨ Features

- Search `pkg.go.dev` from your terminal
- Print clean import paths (newline-delimited)
- Limit output for focused results
- Enable verbose logs for troubleshooting
- Auto-detect and use `fzf` for interactive selection

## 📦 Installation

### Install with Go

```bash
go install github.com/alex-held/gopkg/cmd/gopkg@latest
```

Verify installation:

```bash
gopkg --help
```

### Run without installing

```bash
go run github.com/alex-held/gopkg/cmd/gopkg@latest cobra
```

## 🚀 Quick Start

```bash
gopkg cobra
```

Example output:

```text
github.com/spf13/cobra
github.com/foobar/cobractl
```

## 🧰 Usage

```bash
gopkg [flags] <query>
```

`<query>` is required.

### Flags

| Flag | Description | Default |
| --- | --- | --- |
| `-l`, `--limit` | Maximum number of packages to print | `-1` (no limit) |
| `-v`, `--verbose` | Enable verbose logging to `stderr` | `false` |

## 🧠 Runtime Behavior

- If [`fzf`](https://github.com/junegunn/fzf) is installed and available in `PATH`, `gopkg` opens interactive selection automatically.
- If `fzf` is not available (or fails), `gopkg` falls back to standard line-by-line output.
- If no packages match, `gopkg` exits successfully and prints nothing.

## 🔢 Exit Codes

| Code | Meaning |
| --- | --- |
| `0` | Success (including no results) |
| `1` | Search/runtime error |
| `2` | Invalid CLI usage (for example, missing query) |

## 🧪 Examples

### Basic search

```bash
gopkg chi
```

### Limit results

```bash
gopkg --limit 5 grpc
```

### Verbose output

```bash
gopkg --verbose bubbletea
```

### Use in scripts

```bash
gopkg --limit 20 logging | while read -r pkg; do
  echo "found: $pkg"
done
```

### Run from local source checkout

```bash
go run ./cmd/gopkg --limit 10 cobra
```

## 🛠️ Development

Run tests:

```bash
go test ./...
```

Run locally:

```bash
go run ./cmd/gopkg --help
```

## 📄 License

This project is licensed under the terms in [LICENSE](./LICENSE).
