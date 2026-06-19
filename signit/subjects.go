package signit

import (
	"context"

	"github.com/google/uuid"
	genapi "github.com/shoro-restaurants/fiskaly-client-go/signit/genapi"
)

// SubjectsService accesses the Subjects resource (the legal entities a system
// signs on behalf of).
type SubjectsService struct{ c *Client }

// Subjects returns the Subjects resource accessor.
func (c *Client) Subjects() SubjectsService { return SubjectsService{c} }

// Create registers a new subject.
func (s SubjectsService) Create(ctx context.Context, body genapi.SubjectCreateRequest, opts ...CallOption) (*genapi.SubjectResource, error) {
	cc := newCallConfig(opts...)
	params := &genapi.CreateSubjectParams{XApiVersion: SpecVersion, XIdempotencyKey: cc.idempotency()}
	resp, err := s.c.gen.CreateSubjectWithResponse(ctx, params, body, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// Retrieve fetches a subject by id.
func (s SubjectsService) Retrieve(ctx context.Context, id uuid.UUID, opts ...CallOption) (*genapi.SubjectResource, error) {
	cc := newCallConfig(opts...)
	resp, err := s.c.gen.RetrieveSubjectWithResponse(ctx, id, &genapi.RetrieveSubjectParams{XApiVersion: SpecVersion}, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// Update modifies a subject.
func (s SubjectsService) Update(ctx context.Context, id uuid.UUID, body genapi.SubjectUpdateRequest, opts ...CallOption) (*genapi.SubjectResource, error) {
	cc := newCallConfig(opts...)
	params := &genapi.UpdateSubjectParams{XApiVersion: SpecVersion, XIdempotencyKey: cc.idempotency()}
	resp, err := s.c.gen.UpdateSubjectWithResponse(ctx, id, params, body, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// List returns a page of subjects. Pass params for pagination/filters; nil
// requests the first default page.
func (s SubjectsService) List(ctx context.Context, params *genapi.ListSubjectsParams, opts ...CallOption) (*genapi.SubjectsResponse, error) {
	if params == nil {
		params = &genapi.ListSubjectsParams{}
	}
	params.XApiVersion = SpecVersion
	cc := newCallConfig(opts...)
	resp, err := s.c.gen.ListSubjectsWithResponse(ctx, params, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}
