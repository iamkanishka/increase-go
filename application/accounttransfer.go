package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// AccountTransferService groups every operation for the accounttransfer resource. Access it
// through a Client (client.AccountTransfers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.AccountTransfers).
type AccountTransferService struct {
	tr ports.Transport
}

func newAccountTransferService(tr ports.Transport) *AccountTransferService {
	return &AccountTransferService{tr: tr}
}

// Create an Account Transfer
func (s *AccountTransferService) Create(ctx context.Context, params domain.AccountTransferCreateParams) (*domain.AccountTransfer, error) {
	return execute[domain.AccountTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: "account_transfers", Body: params})
}

// Get retrieve an Account Transfer
func (s *AccountTransferService) Get(ctx context.Context, accountTransferID string) (*domain.AccountTransfer, error) {
	return execute[domain.AccountTransfer](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("account_transfers/%s", accountTransferID)})
}

// List Account Transfers
func (s *AccountTransferService) List(ctx context.Context, params domain.AccountTransferListParams) (*pagination.Page[domain.AccountTransfer], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *AccountTransferService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.AccountTransfer], error) {
	resp, err := execute[listEnvelope[domain.AccountTransfer]](ctx, s.tr, ports.Request{Method: "GET", Path: "account_transfers", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.AccountTransfer], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.AccountTransfer across all pages, fetching each subsequent page only
// when the current one is exhausted.
func (s *AccountTransferService) ListAutoPaging(ctx context.Context, params domain.AccountTransferListParams) *pagination.Iterator[domain.AccountTransfer] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Approve approves an Account Transfer in status `pending_approval`.
func (s *AccountTransferService) Approve(ctx context.Context, accountTransferID string) (*domain.AccountTransfer, error) {
	return execute[domain.AccountTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("account_transfers/%s/approve", accountTransferID)})
}

// Cancel cancels an Account Transfer in status `pending_approval`.
func (s *AccountTransferService) Cancel(ctx context.Context, accountTransferID string) (*domain.AccountTransfer, error) {
	return execute[domain.AccountTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("account_transfers/%s/cancel", accountTransferID)})
}
