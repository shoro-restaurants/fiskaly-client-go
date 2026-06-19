package signit

import (
	"context"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	genapi "github.com/shoro-restaurants/fiskaly-client-go/signit/genapi"
)

// Base URLs for the two fiskaly environments. They have independent credentials
// and data; a key minted for one will not authenticate against the other.
const (
	LiveBaseURL = "https://live.api.fiskaly.com"
	TestBaseURL = "https://test.api.fiskaly.com"
)

// Header names the SDK injects on the caller's behalf.
const (
	headerAPIVersion      = "X-Api-Version"
	headerScopeIdentifier = "X-Scope-Identifier"
	headerUserAgent       = "User-Agent"
)

// Client is the ergonomic fiskaly SIGN IT client. It manages token lifecycle,
// header injection, tracing, logging, and error classification, and exposes one
// accessor per API resource. It is safe for concurrent use.
type Client struct {
	gen     genapi.ClientWithResponsesInterface
	tokens  *tokenSource
	cfg     *config
	baseURL string
}

// NewLiveClient builds a Client against the production environment
// (https://live.api.fiskaly.com).
func NewLiveClient(creds Credentials, opts ...Option) (*Client, error) {
	return NewClient(LiveBaseURL, creds, opts...)
}

// NewTestClient builds a Client against the sandbox/test environment
// (https://test.api.fiskaly.com).
func NewTestClient(creds Credentials, opts ...Option) (*Client, error) {
	return NewClient(TestBaseURL, creds, opts...)
}

// NewClient builds a Client against an explicit base URL. Prefer
// [NewLiveClient] or [NewTestClient]; use this for a custom endpoint or to point
// the client at a local test server.
func NewClient(baseURL string, creds Credentials, opts ...Option) (*Client, error) {
	if baseURL == "" {
		return nil, fmt.Errorf("signit: baseURL is required")
	}
	if err := creds.validate(); err != nil {
		return nil, err
	}

	cfg := defaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}

	httpClient := buildHTTPClient(cfg)

	ts := &tokenSource{
		creds:       creds,
		refreshSkew: cfg.tokenRefreshSkew,
		now:         cfg.now,
		logger:      cfg.logger,
	}

	genClient, err := genapi.NewClientWithResponses(baseURL,
		genapi.WithHTTPClient(httpClient),
		genapi.WithRequestEditorFn(versionEditor),
		genapi.WithRequestEditorFn(userAgentEditor(cfg.userAgent)),
		genapi.WithRequestEditorFn(ts.authEditor),
	)
	if err != nil {
		return nil, fmt.Errorf("signit: build client: %w", err)
	}
	// The token source mints through the same client; authEditor short-circuits
	// on the /tokens path, so this is not recursive.
	ts.gen = genClient

	return &Client{gen: genClient, tokens: ts, cfg: cfg, baseURL: baseURL}, nil
}

// Gen returns the underlying generated, spec-faithful client for operations or
// response fields the ergonomic layer does not surface. Requests made through it
// still receive automatic auth, version, and User-Agent injection.
func (c *Client) Gen() genapi.ClientWithResponsesInterface { return c.gen }

// BaseURL returns the configured environment base URL.
func (c *Client) BaseURL() string { return c.baseURL }

// versionEditor pins the required X-Api-Version header to the SDK's spec version
// unless the caller already set one (e.g. a deliberate raw Gen() request).
func versionEditor(_ context.Context, req *http.Request) error {
	if req.Header.Get(headerAPIVersion) == "" {
		req.Header.Set(headerAPIVersion, SpecVersion)
	}
	return nil
}

func userAgentEditor(ua string) genapi.RequestEditorFn {
	return func(_ context.Context, req *http.Request) error {
		req.Header.Set(headerUserAgent, ua)
		return nil
	}
}

// CallOption tunes a single request: idempotency key, organization scope, or an
// arbitrary request editor.
type CallOption func(*callConfig)

type callConfig struct {
	idempotencyKey uuid.UUID
	hasIdempotency bool
	scope          *uuid.UUID
	editors        []genapi.RequestEditorFn
}

// WithIdempotencyKey sets the X-Idempotency-Key for a mutating request. Reusing
// the same key for the same payload makes a retry safe: fiskaly returns the
// original result instead of acting twice. When omitted, the SDK generates a
// fresh UUIDv4 per call (safe, but not retry-deduplicating across calls).
func WithIdempotencyKey(key uuid.UUID) CallOption {
	return func(cc *callConfig) {
		cc.idempotencyKey = key
		cc.hasIdempotency = true
	}
}

// WithScope sets the X-Scope-Identifier header, selecting the organization scope
// in which the request executes within an organization hierarchy.
func WithScope(organizationID uuid.UUID) CallOption {
	return func(cc *callConfig) {
		id := organizationID
		cc.scope = &id
	}
}

// WithRequestEditor attaches a raw request editor to a single call — an escape
// hatch for custom headers or instrumentation.
func WithRequestEditor(fn genapi.RequestEditorFn) CallOption {
	return func(cc *callConfig) {
		if fn != nil {
			cc.editors = append(cc.editors, fn)
		}
	}
}

func newCallConfig(opts ...CallOption) *callConfig {
	cc := &callConfig{}
	for _, opt := range opts {
		opt(cc)
	}
	return cc
}

// idempotency returns the caller's key or a fresh one.
func (cc *callConfig) idempotency() uuid.UUID {
	if cc.hasIdempotency {
		return cc.idempotencyKey
	}
	return uuid.New()
}

// reqEditors materializes the per-call editors (scope header + any custom ones).
func (cc *callConfig) reqEditors() []genapi.RequestEditorFn {
	editors := cc.editors
	if cc.scope != nil {
		scope := cc.scope.String()
		editors = append([]genapi.RequestEditorFn{
			func(_ context.Context, req *http.Request) error {
				req.Header.Set(headerScopeIdentifier, scope)
				return nil
			},
		}, editors...)
	}
	return editors
}
