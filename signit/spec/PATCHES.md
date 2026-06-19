# Vendored spec patches

The OpenAPI document in this directory is vendored **verbatim** from the upstream
fiskaly SIGN IT specification:

    https://workspace.fiskaly.com/specs/fiskaly.sign-it.2026-06-01.yaml

with two minimal, documented overrides required for Go code generation. Both are
codegen hints in the **same `x-go-*` family the spec author already uses** (see
below) — they do not alter the wire contract and are ignored by non-Go tooling.
When you re-pull the upstream spec, re-apply these before running `make gen`.

## Why oapi-codegen (and why these overrides are not a tooling smell)

The upstream spec is **authored for [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen)**:
the UUID leaf schemas (`UniversallyUniqueIdentifierV3` / `V4` / `V7`) already
carry oapi-codegen-specific extensions —

    x-go-type: uuid.UUID
    x-go-type-import: { name: uuid, path: github.com/google/uuid }

`x-go-type` / `x-go-type-import` are oapi-codegen extensions (ogen and other Go
generators use different mechanisms). So oapi-codegen is the intended,
spec-faithful tool; switching generators would *discard* fiskaly's own Go type
hints and produce a less accurate client. The two overrides below simply
**complete** that same annotation pattern where the upstream author left a gap.

Verified against oapi-codegen **v2.7.1** (latest at time of writing).

## 1. `components.parameters.FilePath` → `x-go-name: FilePathParam`

The upstream spec defines **both** a parameter and a schema named `FilePath`
(`components.parameters.FilePath` and `components.schemas.FilePath`). oapi-codegen
generates a Go type for each and cannot auto-rename the collision; generation
fails (on both v2.6.0 and v2.7.1) with the tool's own remedy in the message:

    duplicate typename 'FilePath' detected, can't auto-rename,
    please use x-go-name to specify your own name for one of them

We follow that instruction and add `x-go-name: FilePathParam` to the **parameter**
(the less semantically meaningful of the two — the schema `FilePath` is a URI
value type returned in file artifacts). The on-the-wire path/header names are
unchanged.

## 2. `components.schemas.IdempotencyKey` → `x-go-type: uuid.UUID`

`IdempotencyKey` is `oneOf(UniversallyUniqueIdentifierV4, UniversallyUniqueIdentifierV3)`
and is used **only** as the `X-Idempotency-Key` request header. Both branches are
already annotated `x-go-type: uuid.UUID` upstream, so the honest Go type of the
key **is** `uuid.UUID` — the spec author annotated the leaves but not this `oneOf`
wrapper.

Without an override, oapi-codegen renders the `oneOf` as a struct with an
unexported `union json.RawMessage` field. Serializing that struct into a header
**panics** inside `runtime.StyleParamWithOptions` (it cannot reflect the union),
which makes every `POST`/`PATCH` operation unusable at runtime. We annotate the
wrapper with the same `x-go-type: uuid.UUID` the leaves already use; the header
then serializes via `uuid.UUID`'s `TextMarshaler` — type-safe (callers pass a
real UUID, not an arbitrary string) and panic-free. The on-the-wire header value
is unchanged.
