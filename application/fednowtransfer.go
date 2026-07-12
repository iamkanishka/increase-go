package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// FednowTransferService groups every operation for the fednowtransfer resource. Access it
// through a Client (client.FednowTransfers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.FednowTransfers).
type FednowTransferService struct {
	tr ports.Transport
}

func newFednowTransferService(tr ports.Transport) *FednowTransferService {
	return &FednowTransferService{tr: tr}
}

// Create a FedNow Transfer
func (s *FednowTransferService) Create(ctx context.Context, params domain.FednowTransferCreateParams) (*domain.FednowTransfer, error) {
	return execute[domain.FednowTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: "fednow_transfers", Body: params})
}

// Get retrieve a FedNow Transfer
func (s *FednowTransferService) Get(ctx context.Context, fednowTransferID string) (*domain.FednowTransfer, error) {
	return execute[domain.FednowTransfer](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("fednow_transfers/%s", fednowTransferID)})
}

// List FedNow Transfers
func (s *FednowTransferService) List(ctx context.Context, params domain.FednowTransferListParams) (*pagination.Page[domain.FednowTransfer], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *FednowTransferService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.FednowTransfer], error) {
	resp, err := execute[listEnvelope[domain.FednowTransfer]](ctx, s.tr, ports.Request{Method: "GET", Path: "fednow_transfers", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.FednowTransfer], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.FednowTransfer across all pages, fetching each subsequent page only
// when the current one is exhausted.
func (s *FednowTransferService) ListAutoPaging(ctx context.Context, params domain.FednowTransferListParams) *pagination.Iterator[domain.FednowTransfer] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Approve a FedNow Transfer
func (s *FednowTransferService) Approve(ctx context.Context, fednowTransferID string) (*domain.FednowTransfer, error) {
	return execute[domain.FednowTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("fednow_transfers/%s/approve", fednowTransferID)})
}

// Cancel a pending FedNow Transfer
func (s *FednowTransferService) Cancel(ctx context.Context, fednowTransferID string) (*domain.FednowTransfer, error) {
	return execute[domain.FednowTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("fednow_transfers/%s/cancel", fednowTransferID)})
}
