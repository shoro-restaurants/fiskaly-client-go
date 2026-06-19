// Command records is a runnable example: it constructs a test-environment client
// from FISKALY_API_KEY / FISKALY_API_SECRET and lists the most recent records.
//
//	export FISKALY_API_KEY=...
//	export FISKALY_API_SECRET=...
//	go run ./examples/records
package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	"github.com/shoro-restaurants/fiskaly-client-go/signit"
	genapi "github.com/shoro-restaurants/fiskaly-client-go/signit/genapi"
)

func main() {
	key, secret := os.Getenv("FISKALY_API_KEY"), os.Getenv("FISKALY_API_SECRET")
	if key == "" || secret == "" {
		log.Fatal("set FISKALY_API_KEY and FISKALY_API_SECRET")
	}

	client, err := signit.NewTestClient(
		signit.Credentials{APIKey: key, APISecret: secret},
		signit.WithLogger(signit.NewSlogLogger(slog.Default())),
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	limit := genapi.PaginationLimitQuery(10)
	page, err := client.Records().List(ctx, &genapi.ListRecordsParams{Limit: &limit})
	if err != nil {
		if apiErr, ok := signit.AsAPIError(err); ok {
			log.Fatalf("fiskaly error: status=%d code=%s trace=%s", apiErr.StatusCode, apiErr.Code, apiErr.TraceID)
		}
		log.Fatal(err)
	}

	fmt.Printf("listed records: %+v\n", page)
}
