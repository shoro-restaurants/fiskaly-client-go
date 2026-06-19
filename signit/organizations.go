package signit

import (
	"context"

	"github.com/google/uuid"
	genapi "github.com/shoro-restaurants/fiskaly-client-go/signit/genapi"
)

// OrganizationsService accesses the Organizations resource (the hierarchy that
// scopes subjects and assets).
type OrganizationsService struct{ c *Client }

// Organizations returns the Organizations resource accessor.
func (c *Client) Organizations() OrganizationsService { return OrganizationsService{c} }

// Create registers a new organization.
func (s OrganizationsService) Create(ctx context.Context, body genapi.OrganizationCreateRequest, opts ...CallOption) (*genapi.OrganizationResource, error) {
	cc := newCallConfig(opts...)
	params := &genapi.CreateOrganizationParams{XApiVersion: SpecVersion, XIdempotencyKey: cc.idempotency()}
	resp, err := s.c.gen.CreateOrganizationWithResponse(ctx, params, body, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// Retrieve fetches an organization by id.
func (s OrganizationsService) Retrieve(ctx context.Context, id uuid.UUID, opts ...CallOption) (*genapi.OrganizationResource, error) {
	cc := newCallConfig(opts...)
	resp, err := s.c.gen.RetrieveOrganizationWithResponse(ctx, id, &genapi.RetrieveOrganizationParams{XApiVersion: SpecVersion}, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// Update modifies an organization.
func (s OrganizationsService) Update(ctx context.Context, id uuid.UUID, body genapi.OrganizationUpdateRequest, opts ...CallOption) (*genapi.OrganizationResource, error) {
	cc := newCallConfig(opts...)
	params := &genapi.UpdateOrganizationParams{XApiVersion: SpecVersion, XIdempotencyKey: cc.idempotency()}
	resp, err := s.c.gen.UpdateOrganizationWithResponse(ctx, id, params, body, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// List returns a page of organizations. Pass params for pagination/filters; nil
// requests the first default page.
func (s OrganizationsService) List(ctx context.Context, params *genapi.ListOrganizationsParams, opts ...CallOption) (*genapi.OrganizationsResponse, error) {
	if params == nil {
		params = &genapi.ListOrganizationsParams{}
	}
	params.XApiVersion = SpecVersion
	cc := newCallConfig(opts...)
	resp, err := s.c.gen.ListOrganizationsWithResponse(ctx, params, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}
