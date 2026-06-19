package signit

import (
	"context"

	"github.com/google/uuid"
	genapi "github.com/shoro-restaurants/fiskaly-client-go/signit/genapi"
)

// TaxpayersService accesses the Taxpayers resource (the fiscally registered
// entities, with country-specific fiscalization data).
type TaxpayersService struct{ c *Client }

// Taxpayers returns the Taxpayers resource accessor.
func (c *Client) Taxpayers() TaxpayersService { return TaxpayersService{c} }

// Create registers a new taxpayer.
func (s TaxpayersService) Create(ctx context.Context, body genapi.TaxpayerCreateRequest, opts ...CallOption) (*genapi.TaxpayerResource, error) {
	cc := newCallConfig(opts...)
	params := &genapi.CreateTaxpayerParams{XApiVersion: SpecVersion, XIdempotencyKey: cc.idempotency()}
	resp, err := s.c.gen.CreateTaxpayerWithResponse(ctx, params, body, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// Retrieve fetches a taxpayer by id.
func (s TaxpayersService) Retrieve(ctx context.Context, id uuid.UUID, opts ...CallOption) (*genapi.TaxpayerResource, error) {
	cc := newCallConfig(opts...)
	resp, err := s.c.gen.RetrieveTaxpayerWithResponse(ctx, id, &genapi.RetrieveTaxpayerParams{XApiVersion: SpecVersion}, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// Update modifies a taxpayer.
func (s TaxpayersService) Update(ctx context.Context, id uuid.UUID, body genapi.TaxpayerUpdateRequest, opts ...CallOption) (*genapi.TaxpayerResource, error) {
	cc := newCallConfig(opts...)
	params := &genapi.UpdateTaxpayerParams{XApiVersion: SpecVersion, XIdempotencyKey: cc.idempotency()}
	resp, err := s.c.gen.UpdateTaxpayerWithResponse(ctx, id, params, body, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// List returns a page of taxpayers. Pass params for pagination/filters; nil
// requests the first default page.
func (s TaxpayersService) List(ctx context.Context, params *genapi.ListTaxpayersParams, opts ...CallOption) (*genapi.TaxpayersResponse, error) {
	if params == nil {
		params = &genapi.ListTaxpayersParams{}
	}
	params.XApiVersion = SpecVersion
	cc := newCallConfig(opts...)
	resp, err := s.c.gen.ListTaxpayersWithResponse(ctx, params, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}
