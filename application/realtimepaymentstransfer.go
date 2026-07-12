package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// RealTimePaymentsTransferService groups every operation for the realtimepaymentstransfer resource. Access it
// through a Client (client.RealTimePaymentsTransfers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.RealTimePaymentsTransfers).
type RealTimePaymentsTransferService struct {
	tr ports.Transport
}

func newRealTimePaymentsTransferService(tr ports.Transport) *RealTimePaymentsTransferService {
	return &RealTimePaymentsTransferService{tr: tr}
}

// Create a Real-Time Payments Transfer
func (s *RealTimePaymentsTransferService) Create(ctx context.Context, params domain.RealTimePaymentsTransferCreateParams) (*domain.RealTimePaymentsTransfer, error) {
	return execute[domain.RealTimePaymentsTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: "real_time_payments_transfers", Body: params})
}

// Get retrieve a Real-Time Payments Transfer
func (s *RealTimePaymentsTransferService) Get(ctx context.Context, realTimePaymentsTransferID string) (*domain.RealTimePaymentsTransfer, error) {
	return execute[domain.RealTimePaymentsTransfer](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("real_time_payments_transfers/%s", realTimePaymentsTransferID)})
}

// List Real-Time Payments Transfers
func (s *RealTimePaymentsTransferService) List(ctx context.Context, params domain.RealTimePaymentsTransferListParams) (*pagination.Page[domain.RealTimePaymentsTransfer], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *RealTimePaymentsTransferService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.RealTimePaymentsTransfer], error) {
	resp, err := execute[listEnvelope[domain.RealTimePaymentsTransfer]](ctx, s.tr, ports.Request{Method: "GET", Path: "real_time_payments_transfers", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.RealTimePaymentsTransfer], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.RealTimePaymentsTransfer across all pages, fetching each subsequent
// page only when the current one is exhausted.
func (s *RealTimePaymentsTransferService) ListAutoPaging(ctx context.Context, params domain.RealTimePaymentsTransferListParams) *pagination.Iterator[domain.RealTimePaymentsTransfer] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Approve approves a Real-Time Payments Transfer in a pending_approval state.
func (s *RealTimePaymentsTransferService) Approve(ctx context.Context, realTimePaymentsTransferID string) (*domain.RealTimePaymentsTransfer, error) {
	return execute[domain.RealTimePaymentsTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("real_time_payments_transfers/%s/approve", realTimePaymentsTransferID)})
}

// Cancel cancels a Real-Time Payments Transfer in a pending_approval state.
func (s *RealTimePaymentsTransferService) Cancel(ctx context.Context, realTimePaymentsTransferID string) (*domain.RealTimePaymentsTransfer, error) {
	return execute[domain.RealTimePaymentsTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("real_time_payments_transfers/%s/cancel", realTimePaymentsTransferID)})
}
