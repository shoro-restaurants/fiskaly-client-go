package signit

import (
	"context"

	"github.com/google/uuid"
	genapi "github.com/shoro-restaurants/fiskaly-client-go/signit/genapi"
)

// LocationsService accesses the Locations resource (the physical places a
// taxpayer operates).
type LocationsService struct{ c *Client }

// Locations returns the Locations resource accessor.
func (c *Client) Locations() LocationsService { return LocationsService{c} }

// Create registers a new location.
func (s LocationsService) Create(ctx context.Context, body genapi.LocationCreateRequest, opts ...CallOption) (*genapi.LocationResource, error) {
	cc := newCallConfig(opts...)
	params := &genapi.CreateLocationParams{XApiVersion: SpecVersion, XIdempotencyKey: cc.idempotency()}
	resp, err := s.c.gen.CreateLocationWithResponse(ctx, params, body, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// Retrieve fetches a location by id.
func (s LocationsService) Retrieve(ctx context.Context, id uuid.UUID, opts ...CallOption) (*genapi.LocationResource, error) {
	cc := newCallConfig(opts...)
	resp, err := s.c.gen.RetrieveLocationWithResponse(ctx, id, &genapi.RetrieveLocationParams{XApiVersion: SpecVersion}, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// Update modifies a location.
func (s LocationsService) Update(ctx context.Context, id uuid.UUID, body genapi.LocationUpdateRequest, opts ...CallOption) (*genapi.LocationResource, error) {
	cc := newCallConfig(opts...)
	params := &genapi.UpdateLocationParams{XApiVersion: SpecVersion, XIdempotencyKey: cc.idempotency()}
	resp, err := s.c.gen.UpdateLocationWithResponse(ctx, id, params, body, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// List returns a page of locations. Pass params for pagination/filters; nil
// requests the first default page.
func (s LocationsService) List(ctx context.Context, params *genapi.ListLocationsParams, opts ...CallOption) (*genapi.LocationsResponse, error) {
	if params == nil {
		params = &genapi.ListLocationsParams{}
	}
	params.XApiVersion = SpecVersion
	cc := newCallConfig(opts...)
	resp, err := s.c.gen.ListLocationsWithResponse(ctx, params, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}
