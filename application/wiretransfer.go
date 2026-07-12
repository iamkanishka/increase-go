package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// WireTransferService groups every operation for the wiretransfer resource. Access it
// through a Client (client.WireTransfers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.WireTransfers).
type WireTransferService struct {
	tr ports.Transport
}

func newWireTransferService(tr ports.Transport) *WireTransferService {
	return &WireTransferService{tr: tr}
}

// Create a Wire Transfer
func (s *WireTransferService) Create(ctx context.Context, params domain.WireTransferCreateParams) (*domain.WireTransfer, error) {
	return execute[domain.WireTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: "wire_transfers", Body: params})
}

// Get retrieve a Wire Transfer
func (s *WireTransferService) Get(ctx context.Context, wireTransferID string) (*domain.WireTransfer, error) {
	return execute[domain.WireTransfer](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("wire_transfers/%s", wireTransferID)})
}

// List Wire Transfers
func (s *WireTransferService) List(ctx context.Context, params domain.WireTransferListParams) (*pagination.Page[domain.WireTransfer], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *WireTransferService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.WireTransfer], error) {
	resp, err := execute[listEnvelope[domain.WireTransfer]](ctx, s.tr, ports.Request{Method: "GET", Path: "wire_transfers", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.WireTransfer], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every domain.WireTransfer
// across all pages, fetching each subsequent page only when the current one is
// exhausted.
func (s *WireTransferService) ListAutoPaging(ctx context.Context, params domain.WireTransferListParams) *pagination.Iterator[domain.WireTransfer] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Approve a Wire Transfer
func (s *WireTransferService) Approve(ctx context.Context, wireTransferID string) (*domain.WireTransfer, error) {
	return execute[domain.WireTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("wire_transfers/%s/approve", wireTransferID)})
}

// Cancel a pending Wire Transfer
func (s *WireTransferService) Cancel(ctx context.Context, wireTransferID string) (*domain.WireTransfer, error) {
	return execute[domain.WireTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("wire_transfers/%s/cancel", wireTransferID)})
}
