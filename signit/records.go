package signit

import (
	"context"

	"github.com/google/uuid"
	genapi "github.com/shoro-restaurants/fiskaly-client-go/signit/genapi"
)

// RecordsService accesses the Records resource — the signed fiscal documents
// (receipts, corrections, cancellations) at the heart of SIGN IT.
type RecordsService struct{ c *Client }

// Records returns the Records resource accessor.
func (c *Client) Records() RecordsService { return RecordsService{c} }

// Create signs a new record. Supply a stable idempotency key (WithIdempotencyKey)
// derived from your business transaction so retries never double-sign.
func (s RecordsService) Create(ctx context.Context, body genapi.RecordCreateRequest, opts ...CallOption) (*genapi.RecordResource, error) {
	cc := newCallConfig(opts...)
	params := &genapi.CreateRecordParams{XApiVersion: SpecVersion, XIdempotencyKey: cc.idempotency()}
	resp, err := s.c.gen.CreateRecordWithResponse(ctx, params, body, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// Retrieve fetches a record by id. Pass params to request the raw payload, the
// signed file artifact, or the file integrity object; nil requests the record
// only.
func (s RecordsService) Retrieve(ctx context.Context, id uuid.UUID, params *genapi.RetrieveRecordParams, opts ...CallOption) (*genapi.RecordResource, error) {
	if params == nil {
		params = &genapi.RetrieveRecordParams{}
	}
	params.XApiVersion = SpecVersion
	cc := newCallConfig(opts...)
	resp, err := s.c.gen.RetrieveRecordWithResponse(ctx, id, params, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// Update applies a metadata update to a record.
func (s RecordsService) Update(ctx context.Context, id uuid.UUID, body genapi.RecordUpdateRequest, opts ...CallOption) (*genapi.RecordResource, error) {
	cc := newCallConfig(opts...)
	params := &genapi.UpdateRecordParams{XApiVersion: SpecVersion, XIdempotencyKey: cc.idempotency()}
	resp, err := s.c.gen.UpdateRecordWithResponse(ctx, id, params, body, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// List returns a page of records. Pass params for pagination and filters; nil
// requests the first default page.
func (s RecordsService) List(ctx context.Context, params *genapi.ListRecordsParams, opts ...CallOption) (*genapi.RecordsResponse, error) {
	if params == nil {
		params = &genapi.ListRecordsParams{}
	}
	params.XApiVersion = SpecVersion
	cc := newCallConfig(opts...)
	resp, err := s.c.gen.ListRecordsWithResponse(ctx, params, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}
