package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// RoutingNumberService groups every operation for the routingnumber resource. Access it
// through a Client (client.RoutingNumbers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.RoutingNumbers).
type RoutingNumberService struct {
	tr ports.Transport
}

func newRoutingNumberService(tr ports.Transport) *RoutingNumberService {
	return &RoutingNumberService{tr: tr}
}

// List you can use this API to confirm if a routing number is valid, such as
// when a
// user is providing you with bank account details. Since routing numbers
// uniquely
// identify a bank, this will always return 0 or 1 entry. In Sandbox, only a
// few
// [routing numbers are
// valid](/documentation/sandbox-test-values#routing-numbers).
// `110000000` is an example of a Sandbox routing number.
func (s *RoutingNumberService) List(ctx context.Context, params domain.RoutingNumberListParams) (*pagination.Page[domain.RoutingNumberListResponse], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *RoutingNumberService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.RoutingNumberListResponse], error) {
	resp, err := execute[listEnvelope[domain.RoutingNumberListResponse]](ctx, s.tr, ports.Request{Method: "GET", Path: "routing_numbers", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.RoutingNumberListResponse], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.RoutingNumberListResponse across all pages, fetching each subsequent
// page only when the current one is exhausted.
func (s *RoutingNumberService) ListAutoPaging(ctx context.Context, params domain.RoutingNumberListParams) *pagination.Iterator[domain.RoutingNumberListResponse] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
