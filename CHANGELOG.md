# Changelog

All notable changes to this project are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html) with the
major version tracking the bound fiskaly SIGN IT spec version (see the README).

## [Unreleased]

### Added
- Initial release: ergonomic Go client for fiskaly SIGN IT, bound to spec
  version `2026-06-01`.
- `NewLiveClient` / `NewTestClient` / `NewClient` constructors.
- Automatic JWT token lifecycle (mint, cache, refresh) and `X-Api-Version`
  injection.
- Resource accessors: Records, Subjects, Organizations, Taxpayers, Locations,
  Systems, Files.
- Per-call options: `WithIdempotencyKey`, `WithScope`, `WithRequestEditor`.
- Typed error handling: `APIError` plus `IsUnauthorized` / `IsNotFound` /
  `IsConflict` / `IsValidation` / `IsRateLimited` / `IsServerError` /
  `IsRetryable`.
- OpenTelemetry tracing via `otelhttp` and a pluggable `Logger` interface with
  an slog adapter.
- Generated transport (`signit/genapi`) and `make gen` regeneration flow.
