package signit

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	genapi "github.com/shoro-restaurants/fiskaly-client-go/signit/genapi"
)

// TestAllResourceMethods drives every ergonomic method against the mock so the
// shared wrapper plumbing (params, idempotency, decode) is exercised per
// resource. The mock returns an empty JSON object, which decodes into every
// resource and list type without error.
func TestAllResourceMethods(t *testing.T) {
	m := newMockServer()
	defer m.close()
	c := newTestClient(t, m, &testClock{t: testTime})
	ctx := context.Background()
	id := uuid.New()

	checks := []struct {
		name string
		call func() error
	}{
		{"records.create", func() error { _, e := c.Records().Create(ctx, genapi.RecordCreateRequest{}); return e }},
		{"records.retrieve", func() error { _, e := c.Records().Retrieve(ctx, id, nil); return e }},
		{"records.update", func() error { _, e := c.Records().Update(ctx, id, genapi.RecordUpdateRequest{}); return e }},
		{"records.list", func() error { _, e := c.Records().List(ctx, nil); return e }},

		{"subjects.create", func() error { _, e := c.Subjects().Create(ctx, genapi.SubjectCreateRequest{}); return e }},
		{"subjects.retrieve", func() error { _, e := c.Subjects().Retrieve(ctx, id); return e }},
		{"subjects.update", func() error { _, e := c.Subjects().Update(ctx, id, genapi.SubjectUpdateRequest{}); return e }},
		{"subjects.list", func() error { _, e := c.Subjects().List(ctx, nil); return e }},

		{"organizations.create", func() error { _, e := c.Organizations().Create(ctx, genapi.OrganizationCreateRequest{}); return e }},
		{"organizations.retrieve", func() error { _, e := c.Organizations().Retrieve(ctx, id); return e }},
		{"organizations.update", func() error { _, e := c.Organizations().Update(ctx, id, genapi.OrganizationUpdateRequest{}); return e }},
		{"organizations.list", func() error { _, e := c.Organizations().List(ctx, nil); return e }},

		{"taxpayers.create", func() error { _, e := c.Taxpayers().Create(ctx, genapi.TaxpayerCreateRequest{}); return e }},
		{"taxpayers.retrieve", func() error { _, e := c.Taxpayers().Retrieve(ctx, id); return e }},
		{"taxpayers.update", func() error { _, e := c.Taxpayers().Update(ctx, id, genapi.TaxpayerUpdateRequest{}); return e }},
		{"taxpayers.list", func() error { _, e := c.Taxpayers().List(ctx, nil); return e }},

		{"locations.create", func() error { _, e := c.Locations().Create(ctx, genapi.LocationCreateRequest{}); return e }},
		{"locations.retrieve", func() error { _, e := c.Locations().Retrieve(ctx, id); return e }},
		{"locations.update", func() error { _, e := c.Locations().Update(ctx, id, genapi.LocationUpdateRequest{}); return e }},
		{"locations.list", func() error { _, e := c.Locations().List(ctx, nil); return e }},

		{"systems.create", func() error { _, e := c.Systems().Create(ctx, genapi.SystemCreateRequest{}); return e }},
		{"systems.retrieve", func() error { _, e := c.Systems().Retrieve(ctx, id); return e }},
		{"systems.update", func() error { _, e := c.Systems().Update(ctx, id, genapi.SystemUpdateRequest{}); return e }},
		{"systems.list", func() error { _, e := c.Systems().List(ctx, nil); return e }},

		{"files.create", func() error { _, e := c.Files().Create(ctx, genapi.FileCreateRequest{}); return e }},
		{"files.list", func() error { _, e := c.Files().List(ctx, nil); return e }},
	}
	for _, ch := range checks {
		if err := ch.call(); err != nil {
			t.Errorf("%s: %v", ch.name, err)
		}
	}
}

func TestFilesStream(t *testing.T) {
	m := newMockServer()
	defer m.close()
	m.recordBody = "RAWZIPBYTES"
	c := newTestClient(t, m, &testClock{t: testTime})

	got, err := c.Files().Stream(context.Background(), "0189f7ea.zip")
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}
	if !bytes.Equal(got, []byte("RAWZIPBYTES")) {
		t.Errorf("stream body = %q", got)
	}

	// Error path.
	m.mu.Lock()
	m.recordStatus = http.StatusNotFound
	m.recordBody = `{"content":{"status":404,"code":"E_NOT_FOUND","error":"x","message":"missing"}}`
	m.mu.Unlock()
	if _, err := c.Files().Stream(context.Background(), "missing.zip"); !IsNotFound(err) {
		t.Errorf("expected not-found, got %v", err)
	}
}

func TestGenAccessorAndRawVersionHeader(t *testing.T) {
	m := newMockServer()
	defer m.close()
	c := newTestClient(t, m, &testClock{t: testTime})

	if c.Gen() == nil {
		t.Fatal("Gen() returned nil")
	}
	// A raw Gen call that pre-sets X-Api-Version must keep the caller's value
	// (versionEditor only fills when empty).
	_, err := c.Gen().ListRecordsWithResponse(context.Background(), &genapi.ListRecordsParams{XApiVersion: "9999-99-99"})
	if err != nil {
		t.Fatalf("raw Gen call: %v", err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.lastReq[headerAPIVersion] != "9999-99-99" {
		t.Errorf("versionEditor overrode an explicit version: %q", m.lastReq[headerAPIVersion])
	}
}

func TestWithRequestEditor(t *testing.T) {
	m := newMockServer()
	defer m.close()
	c := newTestClient(t, m, &testClock{t: testTime})

	_, err := c.Records().Create(context.Background(), genapi.RecordCreateRequest{},
		WithRequestEditor(func(_ context.Context, req *http.Request) error {
			req.Header.Set("X-Custom", "yes")
			return nil
		}))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
}

// capLogger captures log messages for assertions.
type capLogger struct {
	mu   sync.Mutex
	msgs []string
}

func (l *capLogger) record(msg string) {
	l.mu.Lock()
	l.msgs = append(l.msgs, msg)
	l.mu.Unlock()
}
func (l *capLogger) has(msg string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, m := range l.msgs {
		if m == msg {
			return true
		}
	}
	return false
}
func (l *capLogger) Debug(_ context.Context, msg string, _ ...any) { l.record(msg) }
func (l *capLogger) Info(_ context.Context, msg string, _ ...any)  { l.record(msg) }
func (l *capLogger) Warn(_ context.Context, msg string, _ ...any)  { l.record(msg) }
func (l *capLogger) Error(_ context.Context, msg string, _ ...any) { l.record(msg) }

func TestLoggingAndAllOptions(t *testing.T) {
	m := newMockServer()
	defer m.close()
	log := &capLogger{}
	c := newTestClient(t, m, &testClock{t: testTime},
		WithHTTPClient(&http.Client{}),
		WithHTTPTimeout(10*time.Second),
		WithLogger(log),
		WithUserAgent("custom-ua/1.0"),
		WithTracerProvider(nil), // ignored
		WithPropagators(nil),    // ignored
		WithTokenRefreshSkew(30*time.Second),
	)
	if _, err := c.Records().Create(context.Background(), genapi.RecordCreateRequest{}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if !log.has("fiskaly request") || !log.has("fiskaly response") {
		t.Errorf("expected request+response logs, got %v", log.msgs)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.lastReq[headerUserAgent] != "custom-ua/1.0" {
		t.Errorf("custom UA not applied: %q", m.lastReq[headerUserAgent])
	}
}

func TestTransportErrorPath(t *testing.T) {
	log := &capLogger{}
	// Unroutable address forces a transport error during token mint.
	c, err := NewClient("http://127.0.0.1:1", Credentials{APIKey: "k", APISecret: "s"},
		withNow((&testClock{t: testTime}).now), WithLogger(log),
		WithHTTPTimeout(500*time.Millisecond))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, err := c.Records().Create(context.Background(), genapi.RecordCreateRequest{}); err == nil {
		t.Fatal("expected a transport error")
	}
	if !log.has("fiskaly request failed") {
		t.Errorf("expected an error log, got %v", log.msgs)
	}
}

func TestLoggerAdapters(t *testing.T) {
	ctx := context.Background()
	// NopLogger must not panic.
	var nop Logger = NopLogger{}
	nop.Debug(ctx, "d")
	nop.Info(ctx, "i")
	nop.Warn(ctx, "w")
	nop.Error(ctx, "e")

	// slog adapter, including the nil-default branch.
	sl := NewSlogLogger(slog.New(slog.NewTextHandler(io.Discard, nil)))
	sl.Debug(ctx, "d", "k", 1)
	sl.Info(ctx, "i", "k", 1)
	sl.Warn(ctx, "w", "k", 1)
	sl.Error(ctx, "e", "k", 1)
	if NewSlogLogger(nil) == nil {
		t.Error("NewSlogLogger(nil) should fall back to slog.Default")
	}
}

func TestAPIErrorString(t *testing.T) {
	e := &APIError{StatusCode: 409, Code: "E_CONFLICT", Message: "already exists", TraceID: "abc"}
	s := e.Error()
	for _, want := range []string{"409", "E_CONFLICT", "already exists", "abc"} {
		if !bytes.Contains([]byte(s), []byte(want)) {
			t.Errorf("Error() = %q, missing %q", s, want)
		}
	}
	// Title fallback when Message is empty.
	e2 := &APIError{StatusCode: 400, Title: "bad request"}
	if !bytes.Contains([]byte(e2.Error()), []byte("bad request")) {
		t.Errorf("Error() title fallback = %q", e2.Error())
	}
}
