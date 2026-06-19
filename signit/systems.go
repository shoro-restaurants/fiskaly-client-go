package signit

import (
	"context"

	"github.com/google/uuid"
	genapi "github.com/shoro-restaurants/fiskaly-client-go/signit/genapi"
)

// SystemsService accesses the Systems resource (the registered point-of-sale /
// cash-register systems that produce records).
type SystemsService struct{ c *Client }

// Systems returns the Systems resource accessor.
func (c *Client) Systems() SystemsService { return SystemsService{c} }

// Create registers a new system.
func (s SystemsService) Create(ctx context.Context, body genapi.SystemCreateRequest, opts ...CallOption) (*genapi.SystemResource, error) {
	cc := newCallConfig(opts...)
	params := &genapi.CreateSystemParams{XApiVersion: SpecVersion, XIdempotencyKey: cc.idempotency()}
	resp, err := s.c.gen.CreateSystemWithResponse(ctx, params, body, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// Retrieve fetches a system by id.
func (s SystemsService) Retrieve(ctx context.Context, id uuid.UUID, opts ...CallOption) (*genapi.SystemResource, error) {
	cc := newCallConfig(opts...)
	resp, err := s.c.gen.RetrieveSystemWithResponse(ctx, id, &genapi.RetrieveSystemParams{XApiVersion: SpecVersion}, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// Update modifies a system.
func (s SystemsService) Update(ctx context.Context, id uuid.UUID, body genapi.SystemUpdateRequest, opts ...CallOption) (*genapi.SystemResource, error) {
	cc := newCallConfig(opts...)
	params := &genapi.UpdateSystemParams{XApiVersion: SpecVersion, XIdempotencyKey: cc.idempotency()}
	resp, err := s.c.gen.UpdateSystemWithResponse(ctx, id, params, body, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// List returns a page of systems. Pass params for pagination/filters; nil
// requests the first default page.
func (s SystemsService) List(ctx context.Context, params *genapi.ListSystemsParams, opts ...CallOption) (*genapi.SystemsResponse, error) {
	if params == nil {
		params = &genapi.ListSystemsParams{}
	}
	params.XApiVersion = SpecVersion
	cc := newCallConfig(opts...)
	resp, err := s.c.gen.ListSystemsWithResponse(ctx, params, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}
