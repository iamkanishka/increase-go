package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// InboundWireDrawdownRequestService groups every operation for the inboundwiredrawdownrequest resource. Access it
// through a Client (client.InboundWireDrawdownRequests), or through the parent Simulations
// service for simulation-only resources (client.Simulations.InboundWireDrawdownRequests).
type InboundWireDrawdownRequestService struct {
	tr ports.Transport
}

func newInboundWireDrawdownRequestService(tr ports.Transport) *InboundWireDrawdownRequestService {
	return &InboundWireDrawdownRequestService{tr: tr}
}

// Get retrieve an Inbound Wire Drawdown Request
func (s *InboundWireDrawdownRequestService) Get(ctx context.Context, inboundWireDrawdownRequestID string) (*domain.InboundWireDrawdownRequest, error) {
	return execute[domain.InboundWireDrawdownRequest](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("inbound_wire_drawdown_requests/%s", inboundWireDrawdownRequestID)})
}

// List Inbound Wire Drawdown Requests
func (s *InboundWireDrawdownRequestService) List(ctx context.Context, params domain.InboundWireDrawdownRequestListParams) (*pagination.Page[domain.InboundWireDrawdownRequest], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *InboundWireDrawdownRequestService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.InboundWireDrawdownRequest], error) {
	resp, err := execute[listEnvelope[domain.InboundWireDrawdownRequest]](ctx, s.tr, ports.Request{Method: "GET", Path: "inbound_wire_drawdown_requests", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.InboundWireDrawdownRequest], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.InboundWireDrawdownRequest across all pages, fetching each subsequent
// page only when the current one is exhausted.
func (s *InboundWireDrawdownRequestService) ListAutoPaging(ctx context.Context, params domain.InboundWireDrawdownRequestListParams) *pagination.Iterator[domain.InboundWireDrawdownRequest] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
