package signit

import (
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

// defaultHTTPTimeout bounds a single HTTP attempt. fiskaly record signing is
// synchronous but fast; this is a generous ceiling, not a latency target.
const defaultHTTPTimeout = 30 * time.Second

// defaultTokenRefreshSkew refreshes the cached JWT this long before its actual
// expiry, absorbing clock skew and in-flight latency.
const defaultTokenRefreshSkew = 60 * time.Second

// config is the resolved, immutable client configuration. It is unexported;
// callers shape it exclusively through Option closures.
type config struct {
	httpClient       *http.Client
	httpTimeout      time.Duration
	logger           Logger
	userAgent        string
	tracerProvider   trace.TracerProvider
	propagators      propagation.TextMapPropagator
	tokenRefreshSkew time.Duration

	// now is an injectable clock for tests only; unexported, no public setter.
	now func() time.Time
}

func defaultConfig() *config {
	return &config{
		httpTimeout:      defaultHTTPTimeout,
		logger:           NopLogger{},
		userAgent:        userAgent,
		tracerProvider:   otel.GetTracerProvider(),
		propagators:      otel.GetTextMapPropagator(),
		tokenRefreshSkew: defaultTokenRefreshSkew,
		now:              time.Now,
	}
}

// Option configures a Client at construction time.
type Option func(*config)

// WithHTTPClient supplies a custom *http.Client. The SDK wraps its Transport
// for tracing and logging, so pass a client configured for connection pooling,
// proxies, or custom TLS — not for instrumentation. If the client's Timeout is
// zero, WithHTTPTimeout (or its default) is applied.
func WithHTTPClient(c *http.Client) Option {
	return func(cfg *config) {
		if c != nil {
			cfg.httpClient = c
		}
	}
}

// WithHTTPTimeout sets the per-request timeout used when the SDK constructs its
// own *http.Client (i.e. when WithHTTPClient is not supplied, or the supplied
// client has a zero Timeout). Non-positive values are ignored.
func WithHTTPTimeout(d time.Duration) Option {
	return func(cfg *config) {
		if d > 0 {
			cfg.httpTimeout = d
		}
	}
}

// WithLogger sets a structured logger. The default discards all output.
func WithLogger(l Logger) Option {
	return func(cfg *config) {
		if l != nil {
			cfg.logger = l
		}
	}
}

// WithUserAgent overrides the default User-Agent header.
func WithUserAgent(ua string) Option {
	return func(cfg *config) {
		if ua != "" {
			cfg.userAgent = ua
		}
	}
}

// WithTracerProvider sets the OpenTelemetry TracerProvider for outbound HTTP
// spans. Defaults to the global provider (a no-op until one is installed).
func WithTracerProvider(tp trace.TracerProvider) Option {
	return func(cfg *config) {
		if tp != nil {
			cfg.tracerProvider = tp
		}
	}
}

// WithPropagators sets the OpenTelemetry propagators used to inject trace
// context into outbound requests. Defaults to the global propagator.
func WithPropagators(p propagation.TextMapPropagator) Option {
	return func(cfg *config) {
		if p != nil {
			cfg.propagators = p
		}
	}
}

// WithTokenRefreshSkew sets how far before a cached JWT's expiry the SDK mints a
// fresh one. Non-positive values are ignored.
func WithTokenRefreshSkew(d time.Duration) Option {
	return func(cfg *config) {
		if d > 0 {
			cfg.tokenRefreshSkew = d
		}
	}
}

// withNow injects a clock. It is unexported: a test-only knob, never part of the
// public API.
func withNow(now func() time.Time) Option {
	return func(cfg *config) {
		if now != nil {
			cfg.now = now
		}
	}
}
