# Contributing

Thanks for your interest in improving `fiskaly-client-go`.

## Ground rules

- **Do not hand-edit `signit/genapi/genapi.gen.go`.** It is generated. Change the
  vendored spec or the oapi-codegen config and run `make gen`.
- Keep the generated client and the vendored spec in sync. CI fails if
  `make gen` would produce a diff.
- New behavior needs tests. Changed packages should stay at **≥80%** coverage.
- Conventional-commit subjects (`feat:`, `fix:`, `docs:`, `chore:` …).

## Development loop

```sh
make check   # build + vet + test (race + coverage)
make lint    # golangci-lint
make fmt     # format non-generated files
```

## Updating to a new spec version

This client is pinned to one dated spec version. To adopt a newer one:

1. Download the new spec to `signit/spec/fiskaly.sign-it.<date>.yaml`.
2. Re-apply the documented patches in [`signit/spec/PATCHES.md`](signit/spec/PATCHES.md)
   (verify each is still necessary against the new spec).
3. Point `signit/genapi/oapi-codegen.yaml` and `scripts/generate.sh` at the new
   file and run `make gen`.
4. Update `SpecVersion` in `signit/version.go` and the wrapper where the API
   surface changed.
5. If the change is breaking, bump the **module major** and note it in the
   CHANGELOG.

## Reporting issues

Include the SDK version, the `SpecVersion`, the operation, and — for API errors —
the `X-Trace-Identifier` (exposed as `APIError.TraceID`). Never paste API
secrets or bearer tokens.
