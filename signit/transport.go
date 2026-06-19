package signit

import (
	"net/http"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// buildHTTPClient resolves the *http.Client used for all requests, wrapping its
// transport with OpenTelemetry instrumentation and structured request logging.
// A caller-supplied client (WithHTTPClient) is honored but still instrumented.
func buildHTTPClient(cfg *config) *http.Client {
	httpClient := cfg.httpClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: cfg.httpTimeout}
	} else if httpClient.Timeout == 0 {
		httpClient.Timeout = cfg.httpTimeout
	}

	base := httpClient.Transport
	if base == nil {
		base = http.DefaultTransport
	}

	// Innermost: OTel span around the real round trip.
	otelRT := otelhttp.NewTransport(
		base,
		otelhttp.WithTracerProvider(cfg.tracerProvider),
		otelhttp.WithPropagators(cfg.propagators),
	)

	// Outermost: structured logging of each attempt and its outcome.
	httpClient.Transport = &loggingRoundTripper{next: otelRT, logger: cfg.logger}
	return httpClient
}

// loggingRoundTripper emits a debug log on dispatch and info/error on
// completion. It never reads or buffers the body, so it is safe for streaming
// responses. Authorization and other sensitive headers are never logged.
type loggingRoundTripper struct {
	next   http.RoundTripper
	logger Logger
}

func (l *loggingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()
	l.logger.Debug(ctx, "fiskaly request",
		"method", req.Method,
		"path", req.URL.Path,
	)
	start := time.Now()
	resp, err := l.next.RoundTrip(req)
	dur := time.Since(start)
	if err != nil {
		l.logger.Error(ctx, "fiskaly request failed",
			"method", req.Method,
			"path", req.URL.Path,
			"duration_ms", dur.Milliseconds(),
			"error", err.Error(),
		)
		return resp, err
	}
	l.logger.Info(ctx, "fiskaly response",
		"method", req.Method,
		"path", req.URL.Path,
		"status", resp.StatusCode,
		"duration_ms", dur.Milliseconds(),
		"trace_id", resp.Header.Get(headerTraceIdentifier),
	)
	return resp, nil
}
