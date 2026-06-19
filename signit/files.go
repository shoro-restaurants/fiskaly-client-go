package signit

import (
	"context"

	genapi "github.com/shoro-restaurants/fiskaly-client-go/signit/genapi"
)

// FilesService accesses the Files resource (audit/export artifacts generated for
// a taxpayer, and their binary download).
type FilesService struct{ c *Client }

// Files returns the Files resource accessor.
func (c *Client) Files() FilesService { return FilesService{c} }

// Create requests generation of a new file (e.g. an audit export).
func (s FilesService) Create(ctx context.Context, body genapi.FileCreateRequest, opts ...CallOption) (*genapi.FileResource, error) {
	cc := newCallConfig(opts...)
	resp, err := s.c.gen.CreateFileWithResponse(ctx, &genapi.CreateFileParams{XApiVersion: SpecVersion}, body, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// List returns a page of files. Pass params for pagination/filters; nil requests
// the first default page.
func (s FilesService) List(ctx context.Context, params *genapi.ListFilesParams, opts ...CallOption) (*genapi.FilesResponse, error) {
	if params == nil {
		params = &genapi.ListFilesParams{}
	}
	params.XApiVersion = SpecVersion
	cc := newCallConfig(opts...)
	resp, err := s.c.gen.ListFilesWithResponse(ctx, params, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	return result(resp.JSON200, resp.StatusCode(), resp.Body, resp.HTTPResponse)
}

// Stream downloads the raw bytes of a file by its path (the value returned in a
// file artifact's `path`). The whole body is buffered into memory.
func (s FilesService) Stream(ctx context.Context, path string, opts ...CallOption) ([]byte, error) {
	cc := newCallConfig(opts...)
	resp, err := s.c.gen.StreamFileWithResponse(ctx, path, &genapi.StreamFileParams{XApiVersion: SpecVersion}, cc.reqEditors()...)
	if err != nil {
		return nil, err
	}
	if code := resp.StatusCode(); code < 200 || code > 299 {
		return nil, parseAPIError(code, resp.Body, resp.HTTPResponse)
	}
	return resp.Body, nil
}
