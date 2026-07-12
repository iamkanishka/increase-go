package application

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// FileService groups every operation for the Files resource. Access it
// through a Client (client.Files).
type FileService struct {
	tr ports.Transport
}

func newFileService(tr ports.Transport) *FileService {
	return &FileService{tr: tr}
}

// Create uploads a new File. Unlike every other Create method in this
// SDK, this one sends a multipart/form-data body (per RFC 7578) instead
// of JSON, since it carries raw file bytes.
func (s *FileService) Create(ctx context.Context, params domain.FileCreateParams) (*domain.File, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	filename := params.Filename
	if filename == "" {
		filename = "file"
	}
	part, err := w.CreateFormFile("file", filename)
	if err != nil {
		return nil, fmt.Errorf("increase: failed to build multipart upload: %w", err)
	}
	if _, err := part.Write(params.File); err != nil {
		return nil, fmt.Errorf("increase: failed to build multipart upload: %w", err)
	}
	if err := w.WriteField("purpose", string(params.Purpose)); err != nil {
		return nil, fmt.Errorf("increase: failed to build multipart upload: %w", err)
	}
	if params.Description != nil {
		if err := w.WriteField("description", *params.Description); err != nil {
			return nil, fmt.Errorf("increase: failed to build multipart upload: %w", err)
		}
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("increase: failed to build multipart upload: %w", err)
	}

	return execute[domain.File](ctx, s.tr, ports.Request{
		Method:      "POST",
		Path:        "files",
		RawBody:     buf.Bytes(),
		ContentType: w.FormDataContentType(),
	})
}

// Get retrieves a File by ID.
func (s *FileService) Get(ctx context.Context, fileID string) (*domain.File, error) {
	return execute[domain.File](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("files/%s", fileID)})
}

// List returns a page of Files.
func (s *FileService) List(ctx context.Context, params domain.FileListParams) (*pagination.Page[domain.File], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *FileService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.File], error) {
	resp, err := execute[listEnvelope[domain.File]](ctx, s.tr, ports.Request{Method: "GET", Path: "files", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.File], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that fetches subsequent pages
// on demand as it's consumed.
func (s *FileService) ListAutoPaging(ctx context.Context, params domain.FileListParams) *pagination.Iterator[domain.File] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
