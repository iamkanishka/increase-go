package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// ACHTransferService groups every operation for the achtransfer resource. Access it
// through a Client (client.ACHTransfers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.ACHTransfers).
type ACHTransferService struct {
	tr ports.Transport
}

func newACHTransferService(tr ports.Transport) *ACHTransferService {
	return &ACHTransferService{tr: tr}
}

// Create an ACH Transfer
func (s *ACHTransferService) Create(ctx context.Context, params domain.ACHTransferCreateParams) (*domain.ACHTransfer, error) {
	return execute[domain.ACHTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: "ach_transfers", Body: params})
}

// Get retrieve an ACH Transfer
func (s *ACHTransferService) Get(ctx context.Context, achTransferID string) (*domain.ACHTransfer, error) {
	return execute[domain.ACHTransfer](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("ach_transfers/%s", achTransferID)})
}

// List ACH Transfers
func (s *ACHTransferService) List(ctx context.Context, params domain.ACHTransferListParams) (*pagination.Page[domain.ACHTransfer], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *ACHTransferService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.ACHTransfer], error) {
	resp, err := execute[listEnvelope[domain.ACHTransfer]](ctx, s.tr, ports.Request{Method: "GET", Path: "ach_transfers", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.ACHTransfer], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every domain.ACHTransfer
// across all pages, fetching each subsequent page only when the current one is
// exhausted.
func (s *ACHTransferService) ListAutoPaging(ctx context.Context, params domain.ACHTransferListParams) *pagination.Iterator[domain.ACHTransfer] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Approve approves an ACH Transfer in a pending_approval state.
func (s *ACHTransferService) Approve(ctx context.Context, achTransferID string) (*domain.ACHTransfer, error) {
	return execute[domain.ACHTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("ach_transfers/%s/approve", achTransferID)})
}

// Cancel cancels an ACH Transfer in a pending_approval state.
func (s *ACHTransferService) Cancel(ctx context.Context, achTransferID string) (*domain.ACHTransfer, error) {
	return execute[domain.ACHTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("ach_transfers/%s/cancel", achTransferID)})
}
