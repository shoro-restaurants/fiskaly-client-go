package signit

// SpecVersion is the dated fiskaly SIGN IT API specification this client is
// generated from and pinned to. It is sent as the required X-Api-Version header
// on every request.
//
// Compatibility policy: the module's major version tracks this spec version. A
// new dated spec version that introduces breaking changes is released as a new
// major version of this module; the vendored spec and this constant are bumped
// together in the same change. Pin the module major to the spec version your
// fiskaly account targets.
const SpecVersion = "2026-06-01"

// moduleVersion is the human-facing client version reported in the default
// User-Agent. It is the SDK's own version, independent of (but released
// alongside) SpecVersion. Keep in sync with the git tag / CHANGELOG.
const moduleVersion = "0.1.0"

// userAgent is the default User-Agent sent unless overridden with
// WithUserAgent. It identifies the SDK and the spec version it speaks.
const userAgent = "fiskaly-client-go/" + moduleVersion + " (signit " + SpecVersion + ")"
