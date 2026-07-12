package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// ExportService groups every operation for the export resource. Access it
// through a Client (client.Exports), or through the parent Simulations
// service for simulation-only resources (client.Simulations.Exports).
type ExportService struct {
	tr ports.Transport
}

func newExportService(tr ports.Transport) *ExportService {
	return &ExportService{tr: tr}
}

// Create an Export
func (s *ExportService) Create(ctx context.Context, params domain.ExportCreateParams) (*domain.Export, error) {
	return execute[domain.Export](ctx, s.tr, ports.Request{Method: "POST", Path: "exports", Body: params})
}

// Get retrieve an Export
func (s *ExportService) Get(ctx context.Context, exportID string) (*domain.Export, error) {
	return execute[domain.Export](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("exports/%s", exportID)})
}

// List Exports
func (s *ExportService) List(ctx context.Context, params domain.ExportListParams) (*pagination.Page[domain.Export], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *ExportService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.Export], error) {
	resp, err := execute[listEnvelope[domain.Export]](ctx, s.tr, ports.Request{Method: "GET", Path: "exports", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.Export], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every domain.Export across
// all pages, fetching each subsequent page only when the current one is
// exhausted.
func (s *ExportService) ListAutoPaging(ctx context.Context, params domain.ExportListParams) *pagination.Iterator[domain.Export] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
