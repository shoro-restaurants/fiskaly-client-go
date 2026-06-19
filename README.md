# fiskaly-client-go

[![CI](https://github.com/shoro-restaurants/fiskaly-client-go/actions/workflows/ci.yml/badge.svg)](https://github.com/shoro-restaurants/fiskaly-client-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/shoro-restaurants/fiskaly-client-go.svg)](https://pkg.go.dev/github.com/shoro-restaurants/fiskaly-client-go)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)

An ergonomic, production-grade Go client for the [fiskaly **SIGN IT**](https://www.fiskaly.com) API.

It pairs a **spec-faithful, code-generated transport** with a thin hand-written
layer that handles everything a real integration needs: token lifecycle, the
required `X-Api-Version` header, idempotency keys, typed error classification,
OpenTelemetry tracing, and a pluggable logger — without hiding the generated
client when you need it.

> **Not an official fiskaly product.** This is an independent,
> community-maintained client. The vendored OpenAPI specification is the
> property of fiskaly GmbH.

---

## Features

- **`NewLiveClient` / `NewTestClient`** — pick the environment explicitly; no
  stringly-typed base URLs to get wrong.
- **Automatic authentication** — the bearer JWT is minted from your API
  key/secret on first use, cached, and refreshed before expiry. You never call
  `/tokens` yourself.
- **Idempotency built in** — every mutating call carries an `X-Idempotency-Key`;
  supply a stable one with `WithIdempotencyKey` for safe retries, or let the SDK
  generate one per call.
- **Typed errors** — non-2xx responses become a single `*APIError` with the
  fiskaly error code, message, and trace id; branch with `IsConflict`,
  `IsRateLimited`, `IsValidation`, `IsRetryable`, …
- **Observability** — outbound requests are traced via
  [otelhttp](https://pkg.go.dev/go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp)
  and logged through a minimal `Logger` interface you can back with slog, zap,
  zerolog, or anything else.
- **Spec-pinned** — the module is bound to a single dated spec version
  (`2026-06-01`); see [Versioning](#versioning--compatibility).
- **No lock-in** — every ergonomic method is a thin wrapper over the generated
  client, always reachable via `client.Gen()`.

## Install

```sh
go get github.com/shoro-restaurants/fiskaly-client-go@latest
```

Requires Go 1.25+.

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/shoro-restaurants/fiskaly-client-go/signit"
	genapi "github.com/shoro-restaurants/fiskaly-client-go/signit/genapi"
)

func main() {
	client, err := signit.NewTestClient(signit.Credentials{
		APIKey:    "your-api-key",
		APISecret: "your-api-secret",
	})
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// The token is minted and attached automatically on the first call.
	record, err := client.Records().Create(ctx, genapi.RecordCreateRequest{
		// ... populate the record request for your country/use case ...
	})
	if err != nil {
		if apiErr, ok := signit.AsAPIError(err); ok {
			log.Fatalf("fiskaly rejected the record: %s (trace %s)", apiErr.Code, apiErr.TraceID)
		}
		log.Fatal(err)
	}

	fmt.Printf("signed record: %+v\n", record)
}
```

## Live vs test

fiskaly exposes two independent environments with **separate credentials and
data**. Choose one explicitly:

```go
live, _ := signit.NewLiveClient(creds)   // https://live.api.fiskaly.com
test, _ := signit.NewTestClient(creds)   // https://test.api.fiskaly.com

// Or point at any base URL (e.g. a local mock in tests):
custom, _ := signit.NewClient("http://127.0.0.1:8080", creds)
```

A key minted for one environment will not authenticate against the other.

## Authentication

You provide an API key/secret pair; the SDK does the rest:

1. On the first non-token request, it `POST /tokens` to mint a JWT.
2. The bearer is cached and attached as `Authorization: Bearer …`.
3. Before the JWT expires (by default 60s of skew, tunable with
   `WithTokenRefreshSkew`), it is transparently re-minted.

Token handling is concurrency-safe; a burst of parallel calls triggers at most
one in-flight mint.

## Idempotency

Mutating requests (`Create`, `Update`) require an `X-Idempotency-Key`. For safe
retries, derive a **stable** key from your business transaction:

```go
key := uuid.NewSHA1(namespace, []byte(orderID)) // deterministic per order
rec, err := client.Records().Create(ctx, body, signit.WithIdempotencyKey(key))
```

Omit the option and the SDK generates a fresh UUIDv4 per call — safe, but it
will not deduplicate a retry you issue as a second call.

## Error handling

```go
_, err := client.Records().Create(ctx, body)
switch {
case err == nil:
	// success
case signit.IsConflict(err):
	// 409 — e.g. idempotency-key conflict
case signit.IsValidation(err):
	// 400/422 — fix the request; retrying unchanged won't help
case signit.IsRetryable(err):
	// 429 or 5xx — retry with backoff, reusing the same idempotency key
default:
	apiErr, _ := signit.AsAPIError(err)
	log.Printf("status=%d code=%s msg=%s trace=%s",
		apiErr.StatusCode, apiErr.Code, apiErr.Message, apiErr.TraceID)
}
```

Available classifiers: `IsUnauthorized`, `IsNotFound`, `IsConflict`,
`IsValidation`, `IsRateLimited`, `IsServerError`, `IsRetryable`.

## Observability

### Tracing

Outbound HTTP is instrumented with OpenTelemetry. With a global TracerProvider
installed, spans appear automatically; otherwise pass one explicitly:

```go
client, _ := signit.NewLiveClient(creds,
	signit.WithTracerProvider(tp),
	signit.WithPropagators(propagation.TraceContext{}),
)
```

### Logging

Plug in any logger via the minimal `signit.Logger` interface. An slog adapter
ships out of the box:

```go
client, _ := signit.NewLiveClient(creds,
	signit.WithLogger(signit.NewSlogLogger(slog.Default())),
)
```

Credentials and bearer tokens are never logged.

## Options

| Option | Purpose |
|---|---|
| `WithHTTPClient(*http.Client)` | Custom transport (pooling, proxy, TLS). Still instrumented. |
| `WithHTTPTimeout(time.Duration)` | Per-request timeout when the SDK builds the client. |
| `WithLogger(Logger)` | Structured logging. Defaults to a no-op. |
| `WithUserAgent(string)` | Override the default `User-Agent`. |
| `WithTracerProvider(trace.TracerProvider)` | OTel tracer. Defaults to the global. |
| `WithPropagators(propagation.TextMapPropagator)` | OTel propagators. Defaults to the global. |
| `WithTokenRefreshSkew(time.Duration)` | How early to refresh the JWT. Default 60s. |

Per-call: `WithIdempotencyKey(uuid.UUID)`, `WithScope(uuid.UUID)`,
`WithRequestEditor(func)`.

## Resources

Accessors are provided for every SIGN IT resource:

`client.Records()` · `client.Subjects()` · `client.Organizations()` ·
`client.Taxpayers()` · `client.Locations()` · `client.Systems()` ·
`client.Files()`

Each exposes `Create` / `Retrieve` / `Update` / `List` as applicable
(`Files` offers `Create` / `List` / `Stream`). Token management is automatic and
therefore not exposed as a resource.

### Escape hatch

Anything the ergonomic layer doesn't surface is reachable on the generated
client, which still gets automatic auth, version, and User-Agent injection:

```go
resp, err := client.Gen().RetrieveRecordWithResponse(ctx, id, &genapi.RetrieveRecordParams{
	FileArtifact: ptr(true),
})
```

## Versioning & compatibility

This module is bound to a single **dated** fiskaly SIGN IT spec version, exported
as `signit.SpecVersion` (`2026-06-01`) and sent as `X-Api-Version` on every
request. The module's **major version tracks the spec version**: a new dated
spec with breaking changes ships as a new module major, bumping the vendored
spec and `SpecVersion` together. Pin the module major matching the spec your
fiskaly account targets.

## Regenerating the client

The generated client lives in `signit/genapi` and is produced from the vendored
spec by [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen):

```sh
make gen
```

Two small, documented Go-codegen hints are applied to the vendored spec — see
[`signit/spec/PATCHES.md`](signit/spec/PATCHES.md). Do not edit
`genapi.gen.go` by hand.

## Development

```sh
make check   # build + vet + test (race + coverage) — the CI gate
make lint    # golangci-lint
make cover   # coverage by function
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[Apache 2.0](LICENSE). The vendored OpenAPI specification is the property of
fiskaly GmbH; see [NOTICE](NOTICE).
