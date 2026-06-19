package signit_test

import (
	"context"
	"log"
	"log/slog"

	"github.com/google/uuid"
	"github.com/shoro-restaurants/fiskaly-client-go/signit"
	genapi "github.com/shoro-restaurants/fiskaly-client-go/signit/genapi"
)

// Construct a client against the test environment. The bearer token is minted
// and refreshed automatically on first use.
func ExampleNewTestClient() {
	client, err := signit.NewTestClient(signit.Credentials{
		APIKey:    "your-api-key",
		APISecret: "your-api-secret",
	})
	if err != nil {
		log.Fatal(err)
	}
	_ = client
}

// Create a record with a stable idempotency key so retries are safe.
func ExampleRecordsService_Create() {
	client, _ := signit.NewTestClient(signit.Credentials{APIKey: "k", APISecret: "s"})

	idempotencyKey := uuid.NewSHA1(uuid.NameSpaceURL, []byte("order:12345"))
	record, err := client.Records().Create(context.Background(),
		genapi.RecordCreateRequest{ /* country-specific fields */ },
		signit.WithIdempotencyKey(idempotencyKey),
	)
	if err != nil {
		if signit.IsRetryable(err) {
			// Transient (429/5xx): retry with backoff, reusing idempotencyKey.
			log.Print("retryable error; back off and retry")
		}
		log.Fatal(err)
	}
	_ = record
}

// Branch on the typed error category.
func ExampleAsAPIError() {
	client, _ := signit.NewTestClient(signit.Credentials{APIKey: "k", APISecret: "s"})

	_, err := client.Records().Create(context.Background(), genapi.RecordCreateRequest{})
	if apiErr, ok := signit.AsAPIError(err); ok {
		log.Printf("status=%d code=%s trace=%s", apiErr.StatusCode, apiErr.Code, apiErr.TraceID)
	}
}

// Plug in structured logging via the slog adapter.
func ExampleWithLogger() {
	client, _ := signit.NewLiveClient(
		signit.Credentials{APIKey: "k", APISecret: "s"},
		signit.WithLogger(signit.NewSlogLogger(slog.Default())),
	)
	_ = client
}
