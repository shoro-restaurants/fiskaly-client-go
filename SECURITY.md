# Security Policy

## Supported versions

This module is bound to a single dated fiskaly SIGN IT spec version (see the
README). Security fixes are applied to the latest release line.

## Reporting a vulnerability

Please report security issues **privately** via GitHub's
[private vulnerability reporting](https://github.com/shoro-restaurants/fiskaly-client-go/security/advisories/new)
rather than opening a public issue.

Include the SDK version, the affected operation, and a minimal reproduction.
**Never include API secrets, bearer tokens, or production fiscal data.** When a
report references a failed API call, the `X-Trace-Identifier` (exposed as
`APIError.TraceID`) is enough for correlation.

We aim to acknowledge reports within a few business days.

## Handling of credentials

This client never logs API keys, secrets, or bearer tokens. The vendored
specification and generated code contain no credentials. If you believe a
credential has been exposed through this library, treat it as compromised and
rotate it in the fiskaly dashboard immediately.
