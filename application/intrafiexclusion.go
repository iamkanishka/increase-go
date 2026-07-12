package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// IntrafiExclusionService groups every operation for the intrafiexclusion resource. Access it
// through a Client (client.IntrafiExclusions), or through the parent Simulations
// service for simulation-only resources (client.Simulations.IntrafiExclusions).
type IntrafiExclusionService struct {
	tr ports.Transport
}

func newIntrafiExclusionService(tr ports.Transport) *IntrafiExclusionService {
	return &IntrafiExclusionService{tr: tr}
}

// Create an IntraFi Exclusion
func (s *IntrafiExclusionService) Create(ctx context.Context, params domain.IntrafiExclusionCreateParams) (*domain.IntrafiExclusion, error) {
	return execute[domain.IntrafiExclusion](ctx, s.tr, ports.Request{Method: "POST", Path: "intrafi_exclusions", Body: params})
}

// Get an IntraFi Exclusion
func (s *IntrafiExclusionService) Get(ctx context.Context, intrafiExclusionID string) (*domain.IntrafiExclusion, error) {
	return execute[domain.IntrafiExclusion](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("intrafi_exclusions/%s", intrafiExclusionID)})
}

// List IntraFi Exclusions
func (s *IntrafiExclusionService) List(ctx context.Context, params domain.IntrafiExclusionListParams) (*pagination.Page[domain.IntrafiExclusion], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *IntrafiExclusionService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.IntrafiExclusion], error) {
	resp, err := execute[listEnvelope[domain.IntrafiExclusion]](ctx, s.tr, ports.Request{Method: "GET", Path: "intrafi_exclusions", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.IntrafiExclusion], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.IntrafiExclusion across all pages, fetching each subsequent page only
// when the current one is exhausted.
func (s *IntrafiExclusionService) ListAutoPaging(ctx context.Context, params domain.IntrafiExclusionListParams) *pagination.Iterator[domain.IntrafiExclusion] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Archive an IntraFi Exclusion
func (s *IntrafiExclusionService) Archive(ctx context.Context, intrafiExclusionID string) (*domain.IntrafiExclusion, error) {
	return execute[domain.IntrafiExclusion](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("intrafi_exclusions/%s/archive", intrafiExclusionID)})
}
