package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// InboundRealTimePaymentsTransferService groups every operation for the inboundrealtimepaymentstransfer resource. Access it
// through a Client (client.InboundRealTimePaymentsTransfers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.InboundRealTimePaymentsTransfers).
type InboundRealTimePaymentsTransferService struct {
	tr ports.Transport
}

func newInboundRealTimePaymentsTransferService(tr ports.Transport) *InboundRealTimePaymentsTransferService {
	return &InboundRealTimePaymentsTransferService{tr: tr}
}

// Get retrieve an Inbound Real-Time Payments Transfer
func (s *InboundRealTimePaymentsTransferService) Get(ctx context.Context, inboundRealTimePaymentsTransferID string) (*domain.InboundRealTimePaymentsTransfer, error) {
	return execute[domain.InboundRealTimePaymentsTransfer](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("inbound_real_time_payments_transfers/%s", inboundRealTimePaymentsTransferID)})
}

// List Inbound Real-Time Payments Transfers
func (s *InboundRealTimePaymentsTransferService) List(ctx context.Context, params domain.InboundRealTimePaymentsTransferListParams) (*pagination.Page[domain.InboundRealTimePaymentsTransfer], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *InboundRealTimePaymentsTransferService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.InboundRealTimePaymentsTransfer], error) {
	resp, err := execute[listEnvelope[domain.InboundRealTimePaymentsTransfer]](ctx, s.tr, ports.Request{Method: "GET", Path: "inbound_real_time_payments_transfers", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.InboundRealTimePaymentsTransfer], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.InboundRealTimePaymentsTransfer across all pages, fetching each
// subsequent page only when the current one is exhausted.
func (s *InboundRealTimePaymentsTransferService) ListAutoPaging(ctx context.Context, params domain.InboundRealTimePaymentsTransferListParams) *pagination.Iterator[domain.InboundRealTimePaymentsTransfer] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
