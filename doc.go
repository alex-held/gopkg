// Package gopkg provides a small client for searching Go packages indexed by pkg.go.dev.
//
// The package is intentionally minimal: you can use [Search] for quick lookups or
// configure a [Client] when you need a custom HTTP client or a pkg.go.dev-compatible
// base URL for testing.
//
// Results are returned as import paths, which makes the package useful for tooling,
// scripts, CLIs, and editor integrations.
package gopkg
