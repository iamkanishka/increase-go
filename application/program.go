package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// ProgramService groups every operation for the program resource. Access it
// through a Client (client.Programs), or through the parent Simulations
// service for simulation-only resources (client.Simulations.Programs).
type ProgramService struct {
	tr ports.Transport
}

func newProgramService(tr ports.Transport) *ProgramService {
	return &ProgramService{tr: tr}
}

// Get retrieve a Program
func (s *ProgramService) Get(ctx context.Context, programID string) (*domain.Program, error) {
	return execute[domain.Program](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("programs/%s", programID)})
}

// List Programs
func (s *ProgramService) List(ctx context.Context, params domain.ProgramListParams) (*pagination.Page[domain.Program], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *ProgramService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.Program], error) {
	resp, err := execute[listEnvelope[domain.Program]](ctx, s.tr, ports.Request{Method: "GET", Path: "programs", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.Program], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every domain.Program
// across all pages, fetching each subsequent page only when the current one is
// exhausted.
func (s *ProgramService) ListAutoPaging(ctx context.Context, params domain.ProgramListParams) *pagination.Iterator[domain.Program] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
