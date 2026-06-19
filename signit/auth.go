package signit

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	genapi "github.com/shoro-restaurants/fiskaly-client-go/signit/genapi"
)

// API token type discriminators, as defined by the spec's oneOf discriminators.
const (
	apiKeyTokenType = "API_KEY"
	jwtAuthType     = "JWT"
)

// tokensPathSuffix is the auth endpoint; requests to it must NOT carry a bearer
// (its security requirement is empty — it is how a bearer is obtained).
const tokensPathSuffix = "/tokens"

// Credentials are a fiskaly API key/secret pair, minted in the fiskaly
// dashboard. The secret is confidential; never log it.
type Credentials struct {
	APIKey    string
	APISecret string
}

func (c Credentials) validate() error {
	if c.APIKey == "" || c.APISecret == "" {
		return errors.New("signit: Credentials require both APIKey and APISecret")
	}
	return nil
}

// tokenSource mints, caches, and refreshes the bearer JWT. It is safe for
// concurrent use; a single in-flight refresh is serialized under mu.
type tokenSource struct {
	gen         genapi.ClientWithResponsesInterface
	creds       Credentials
	refreshSkew time.Duration
	now         func() time.Time
	logger      Logger

	mu        sync.Mutex
	bearer    string
	expiresAt time.Time
}

// token returns a valid bearer, minting a fresh one if the cache is empty or
// within refreshSkew of expiry.
func (ts *tokenSource) token(ctx context.Context) (string, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	if ts.bearer != "" && ts.now().Before(ts.expiresAt.Add(-ts.refreshSkew)) {
		return ts.bearer, nil
	}
	return ts.mint(ctx)
}

// mint requests a new token. The caller must hold mu.
func (ts *tokenSource) mint(ctx context.Context) (string, error) {
	var content genapi.TokenCreateContent
	if err := content.FromApiKeyToken(genapi.ApiKeyToken{
		Type:   apiKeyTokenType,
		Key:    ts.creds.APIKey,
		Secret: ts.creds.APISecret,
	}); err != nil {
		return "", fmt.Errorf("signit: build token request: %w", err)
	}

	// POST /tokens ignores X-Idempotency-Key, but the field is required; send a
	// fresh UUID to satisfy the schema.
	params := &genapi.CreateTokenParams{
		XApiVersion:     SpecVersion,
		XIdempotencyKey: uuid.New(),
	}
	resp, err := ts.gen.CreateTokenWithResponse(ctx, params, genapi.TokenCreateRequest{Content: content})
	if err != nil {
		return "", fmt.Errorf("signit: mint token: %w", err)
	}
	out, err := result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
	if err != nil {
		return "", fmt.Errorf("signit: mint token: %w", err)
	}

	jwt, err := out.Content.Authentication.AsJsonWebTokenAuthentication()
	if err != nil {
		return "", fmt.Errorf("signit: decode token authentication: %w", err)
	}
	if jwt.Type != jwtAuthType || jwt.Bearer == "" {
		return "", errors.New("signit: token response missing JWT bearer")
	}

	ts.bearer = jwt.Bearer
	ts.expiresAt = jwt.ExpiresAt
	ts.logger.Debug(ctx, "fiskaly token minted", "expires_at", jwt.ExpiresAt)
	return ts.bearer, nil
}

// authEditor injects the bearer on every request except the token mint itself.
// It satisfies genapi.RequestEditorFn.
func (ts *tokenSource) authEditor(ctx context.Context, req *http.Request) error {
	if strings.HasSuffix(req.URL.Path, tokensPathSuffix) {
		return nil
	}
	bearer, err := ts.token(ctx)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+bearer)
	return nil
}
