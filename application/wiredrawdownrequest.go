package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// WireDrawdownRequestService groups every operation for the wiredrawdownrequest resource. Access it
// through a Client (client.WireDrawdownRequests), or through the parent Simulations
// service for simulation-only resources (client.Simulations.WireDrawdownRequests).
type WireDrawdownRequestService struct {
	tr ports.Transport
}

func newWireDrawdownRequestService(tr ports.Transport) *WireDrawdownRequestService {
	return &WireDrawdownRequestService{tr: tr}
}

// Create a Wire Drawdown Request
func (s *WireDrawdownRequestService) Create(ctx context.Context, params domain.WireDrawdownRequestCreateParams) (*domain.WireDrawdownRequest, error) {
	return execute[domain.WireDrawdownRequest](ctx, s.tr, ports.Request{Method: "POST", Path: "wire_drawdown_requests", Body: params})
}

// Get retrieve a Wire Drawdown Request
func (s *WireDrawdownRequestService) Get(ctx context.Context, wireDrawdownRequestID string) (*domain.WireDrawdownRequest, error) {
	return execute[domain.WireDrawdownRequest](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("wire_drawdown_requests/%s", wireDrawdownRequestID)})
}

// List Wire Drawdown Requests
func (s *WireDrawdownRequestService) List(ctx context.Context, params domain.WireDrawdownRequestListParams) (*pagination.Page[domain.WireDrawdownRequest], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *WireDrawdownRequestService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.WireDrawdownRequest], error) {
	resp, err := execute[listEnvelope[domain.WireDrawdownRequest]](ctx, s.tr, ports.Request{Method: "GET", Path: "wire_drawdown_requests", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.WireDrawdownRequest], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.WireDrawdownRequest across all pages, fetching each subsequent page
// only when the current one is exhausted.
func (s *WireDrawdownRequestService) ListAutoPaging(ctx context.Context, params domain.WireDrawdownRequestListParams) *pagination.Iterator[domain.WireDrawdownRequest] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
