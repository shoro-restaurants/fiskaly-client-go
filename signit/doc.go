// Package signit is an ergonomic, production-grade Go client for the fiskaly
// SIGN IT API.
//
// It wraps a code-generated, spec-faithful transport (see the genapi
// subpackage) with the concerns every real integration needs: token lifecycle
// (mint, cache, refresh), automatic injection of the required X-Api-Version
// header, idempotency-key handling for mutating requests, typed error
// classification, OpenTelemetry tracing, and a pluggable logger.
//
// # Live vs test
//
// fiskaly exposes two independent environments with separate base URLs and
// credentials. Construct the matching client explicitly:
//
//	live, _ := signit.NewLiveClient(signit.Credentials{APIKey: k, APISecret: s})
//	test, _ := signit.NewTestClient(signit.Credentials{APIKey: k, APISecret: s})
//
// # Spec version
//
// This module is bound to a single dated spec version (see [SpecVersion]). The
// major version of the module tracks that spec version; see the package README
// for the compatibility policy.
//
// # Escape hatch
//
// Every ergonomic method is a thin wrapper over the generated client, which is
// always reachable via [Client.Gen] for operations or response fields the
// wrapper does not surface.
package signit
