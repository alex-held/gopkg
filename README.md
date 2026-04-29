# gopkg

`gopkg` is a small Go package for searching [`pkg.go.dev`](https://pkg.go.dev/) and returning matching import paths.

It is designed to be useful in two ways:

- as a **public Go library** you can import in tools, scripts, or editor integrations
- as a **small CLI** you can run locally from `cmd/gopkg`

## Features

- Search the `pkg.go.dev` index from Go code
- Return clean import paths instead of raw HTML
- Configure a custom HTTP client or base URL for tests
- Format results as newline-delimited output for terminals and scripts
- Includes examples and unit tests

## Installation

Install the library in your module:

```bash
go get github.com/alex-held/gopkg
```

Install the CLI:

```bash
go install github.com/alex-held/gopkg/cmd/gopkg@latest
```

## CLI usage

Usage:

```bash
gopkg [flags] <query>
```

The `<query>` argument is required and is passed to `pkg.go.dev` search.

### CLI arguments

| Flag | Description | Default |
| --- | --- | --- |
| `-l`, `--limit` | Maximum number of packages to print | `-1` (no limit) |
| `-v`, `--verbose` | Enable verbose logging to stderr | `false` |

### CLI examples

Search for packages matching `cobra`:

```bash
gopkg cobra
```

Limit the output to the first 5 matches:

```bash
gopkg --limit 5 cobra
```

Use the short flag form:

```bash
gopkg -l 10 chi
```

Enable verbose output while searching:

```bash
gopkg --verbose bubbletea
```

Run the command from the repository without installing it:

```bash
go run ./cmd/gopkg --limit 5 cobra
```

If [`fzf`](https://github.com/junegunn/fzf) is installed, the CLI will offer interactive selection before printing the final result. If `fzf` is not installed, the command prints the formatted results directly.

## pkg.go.dev notes

This module is set up to be consumed as a public package:

- public module path: `github.com/alex-held/gopkg`
- package-level GoDoc in [`doc.go`](./doc.go)
- documented exported API in [`gopkg.go`](./gopkg.go)
- runnable examples in [`example_test.go`](./example_test.go)

Once pushed to GitHub, documentation should render at:

- <https://pkg.go.dev/github.com/alex-held/gopkg>

## Development

Run the test suite:

```bash
go test ./...
```

Format the code:

```bash
gofmt -w .
```

## License

Add your preferred license before publishing publicly.

