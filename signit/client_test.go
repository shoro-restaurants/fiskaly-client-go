package signit

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	genapi "github.com/shoro-restaurants/fiskaly-client-go/signit/genapi"
)

var testTime = time.Date(2026, 6, 19, 12, 0, 0, 0, time.UTC)

// testClock is a manually advanced clock for deterministic refresh tests.
type testClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *testClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *testClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// mockServer is a configurable fiskaly stand-in.
type mockServer struct {
	srv *httptest.Server

	mu          sync.Mutex
	tokenMints  int
	tokenExpiry time.Time
	lastReq     map[string]string // captured headers from the last non-token request
	lastPath    string
	lastMethod  string

	// recordStatus/recordBody override the POST /records response.
	recordStatus int
	recordBody   string
}

func newMockServer() *mockServer {
	m := &mockServer{
		tokenExpiry:  testTime.Add(time.Hour),
		recordStatus: http.StatusOK,
		recordBody:   `{}`,
		lastReq:      map[string]string{},
	}
	m.srv = httptest.NewServer(http.HandlerFunc(m.handle))
	return m
}

func (m *mockServer) close() { m.srv.Close() }

func (m *mockServer) handle(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set(headerTraceIdentifier, "trace-xyz")

	if r.URL.Path == "/tokens" {
		if got := r.Header.Get("Authorization"); got != "" {
			http.Error(w, "token mint must not carry Authorization", http.StatusInternalServerError)
			return
		}
		m.tokenMints++
		bearer := fmt.Sprintf("bearer-%d", m.tokenMints)
		fmt.Fprintf(w, `{"content":{"authentication":{"type":"JWT","bearer":%q,"expires_at":%q,"issued_at":%q}}}`,
			bearer, m.tokenExpiry.Format(time.RFC3339), testTime.Format(time.RFC3339))
		return
	}

	// Capture the request for assertions.
	m.lastPath = r.URL.Path
	m.lastMethod = r.Method
	for _, h := range []string{"Authorization", headerAPIVersion, "X-Idempotency-Key", headerUserAgent, headerScopeIdentifier} {
		m.lastReq[h] = r.Header.Get(h)
	}

	w.WriteHeader(m.recordStatus)
	fmt.Fprint(w, m.recordBody)
}

func newTestClient(t *testing.T, m *mockServer, clk *testClock, opts ...Option) *Client {
	t.Helper()
	base := []Option{withNow(clk.now)}
	c, err := NewClient(m.srv.URL, Credentials{APIKey: "k", APISecret: "s"}, append(base, opts...)...)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

func TestConstructorsValidate(t *testing.T) {
	if _, err := NewClient("", Credentials{APIKey: "k", APISecret: "s"}); err == nil {
		t.Error("empty baseURL should error")
	}
	if _, err := NewLiveClient(Credentials{APIKey: "", APISecret: "s"}); err == nil {
		t.Error("missing APIKey should error")
	}
	if _, err := NewTestClient(Credentials{APIKey: "k", APISecret: ""}); err == nil {
		t.Error("missing APISecret should error")
	}
	live, err := NewLiveClient(Credentials{APIKey: "k", APISecret: "s"})
	if err != nil || live.BaseURL() != LiveBaseURL {
		t.Errorf("live base = %q, %v", live.BaseURL(), err)
	}
	test, err := NewTestClient(Credentials{APIKey: "k", APISecret: "s"})
	if err != nil || test.BaseURL() != TestBaseURL {
		t.Errorf("test base = %q, %v", test.BaseURL(), err)
	}
}

func TestAuthInjectionAndHeaders(t *testing.T) {
	m := newMockServer()
	defer m.close()
	clk := &testClock{t: testTime}
	c := newTestClient(t, m, clk)

	if _, err := c.Records().Create(context.Background(), genapi.RecordCreateRequest{}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.lastReq["Authorization"] != "Bearer bearer-1" {
		t.Errorf("Authorization = %q", m.lastReq["Authorization"])
	}
	if m.lastReq[headerAPIVersion] != SpecVersion {
		t.Errorf("X-Api-Version = %q want %q", m.lastReq[headerAPIVersion], SpecVersion)
	}
	if m.lastReq[headerUserAgent] != userAgent {
		t.Errorf("User-Agent = %q", m.lastReq[headerUserAgent])
	}
	if _, err := uuid.Parse(m.lastReq["X-Idempotency-Key"]); err != nil {
		t.Errorf("auto idempotency key not a UUID: %q", m.lastReq["X-Idempotency-Key"])
	}
}

func TestTokenCachingAndRefresh(t *testing.T) {
	m := newMockServer()
	defer m.close()
	clk := &testClock{t: testTime}
	c := newTestClient(t, m, clk)
	ctx := context.Background()

	// First call mints; second call (same clock) uses the cache.
	for i := 0; i < 2; i++ {
		if _, err := c.Records().Create(ctx, genapi.RecordCreateRequest{}); err != nil {
			t.Fatalf("Create %d: %v", i, err)
		}
	}
	m.mu.Lock()
	mints := m.tokenMints
	m.mu.Unlock()
	if mints != 1 {
		t.Fatalf("expected 1 mint after cached call, got %d", mints)
	}

	// Advance past (expiry - default skew) → refresh.
	clk.advance(time.Hour) // now == expiry, well past expiry-skew
	if _, err := c.Records().Create(ctx, genapi.RecordCreateRequest{}); err != nil {
		t.Fatalf("Create after expiry: %v", err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.tokenMints != 2 {
		t.Errorf("expected refresh mint, got %d mints", m.tokenMints)
	}
	if m.lastReq["Authorization"] != "Bearer bearer-2" {
		t.Errorf("expected refreshed bearer, got %q", m.lastReq["Authorization"])
	}
}

func TestIdempotencyAndScopeOptions(t *testing.T) {
	m := newMockServer()
	defer m.close()
	clk := &testClock{t: testTime}
	c := newTestClient(t, m, clk)

	key := uuid.New()
	scope := uuid.New()
	if _, err := c.Records().Create(context.Background(), genapi.RecordCreateRequest{},
		WithIdempotencyKey(key), WithScope(scope)); err != nil {
		t.Fatalf("Create: %v", err)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.lastReq["X-Idempotency-Key"] != key.String() {
		t.Errorf("idempotency = %q want %q", m.lastReq["X-Idempotency-Key"], key.String())
	}
	if m.lastReq[headerScopeIdentifier] != scope.String() {
		t.Errorf("scope = %q want %q", m.lastReq[headerScopeIdentifier], scope.String())
	}
}

func TestErrorClassification(t *testing.T) {
	cases := []struct {
		status int
		check  func(error) bool
		name   string
	}{
		{http.StatusNotFound, IsNotFound, "not-found"},
		{http.StatusConflict, IsConflict, "conflict"},
		{http.StatusBadRequest, IsValidation, "validation-400"},
		{http.StatusUnprocessableEntity, IsValidation, "validation-422"},
		{http.StatusTooManyRequests, IsRateLimited, "rate-limited"},
		{http.StatusInternalServerError, IsServerError, "server-error"},
		{http.StatusUnauthorized, IsUnauthorized, "unauthorized"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newMockServer()
			defer m.close()
			m.recordStatus = tc.status
			m.recordBody = fmt.Sprintf(`{"content":{"status":%d,"code":"E_TEST","error":"boom","message":"it broke"}}`, tc.status)
			clk := &testClock{t: testTime}
			c := newTestClient(t, m, clk)

			_, err := c.Records().Create(context.Background(), genapi.RecordCreateRequest{})
			if err == nil {
				t.Fatal("expected error")
			}
			if !tc.check(err) {
				t.Errorf("classifier failed for %d: %v", tc.status, err)
			}
			apiErr, ok := AsAPIError(err)
			if !ok {
				t.Fatalf("not an APIError: %v", err)
			}
			if apiErr.StatusCode != tc.status || apiErr.Code != "E_TEST" || apiErr.Message != "it broke" {
				t.Errorf("apiErr = %+v", apiErr)
			}
			if apiErr.TraceID != "trace-xyz" {
				t.Errorf("traceID = %q", apiErr.TraceID)
			}
			if (tc.status == 429 || tc.status >= 500) != IsRetryable(err) {
				t.Errorf("IsRetryable mismatch for %d", tc.status)
			}
		})
	}
}

func TestErrorHelpersOnNonAPIError(t *testing.T) {
	err := fmt.Errorf("plain network error")
	for name, fn := range map[string]func(error) bool{
		"NotFound": IsNotFound, "Conflict": IsConflict, "Validation": IsValidation,
		"RateLimited": IsRateLimited, "ServerError": IsServerError, "Retryable": IsRetryable,
		"Unauthorized": IsUnauthorized,
	} {
		if fn(err) {
			t.Errorf("%s should be false for a non-API error", name)
		}
	}
	if _, ok := AsAPIError(err); ok {
		t.Error("AsAPIError should be false for a plain error")
	}
}
