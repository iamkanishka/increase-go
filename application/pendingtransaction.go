package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// PendingTransactionService groups every operation for the pendingtransaction resource. Access it
// through a Client (client.PendingTransactions), or through the parent Simulations
// service for simulation-only resources (client.Simulations.PendingTransactions).
type PendingTransactionService struct {
	tr ports.Transport
}

func newPendingTransactionService(tr ports.Transport) *PendingTransactionService {
	return &PendingTransactionService{tr: tr}
}

// Create creates a pending transaction on an account. This can be useful to
// hold funds
// for an external payment or known future transaction outside of Increase
// (only
// negative amounts are supported). The resulting Pending Transaction will have
// a
// `category` of `user_initiated_hold` and can be released via the API to
// unlock
// the held funds.
func (s *PendingTransactionService) Create(ctx context.Context, params domain.PendingTransactionCreateParams) (*domain.PendingTransaction, error) {
	return execute[domain.PendingTransaction](ctx, s.tr, ports.Request{Method: "POST", Path: "pending_transactions", Body: params})
}

// Get retrieve a Pending Transaction
func (s *PendingTransactionService) Get(ctx context.Context, pendingTransactionID string) (*domain.PendingTransaction, error) {
	return execute[domain.PendingTransaction](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("pending_transactions/%s", pendingTransactionID)})
}

// List Pending Transactions
func (s *PendingTransactionService) List(ctx context.Context, params domain.PendingTransactionListParams) (*pagination.Page[domain.PendingTransaction], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *PendingTransactionService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.PendingTransaction], error) {
	resp, err := execute[listEnvelope[domain.PendingTransaction]](ctx, s.tr, ports.Request{Method: "GET", Path: "pending_transactions", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.PendingTransaction], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.PendingTransaction across all pages, fetching each subsequent page
// only when the current one is exhausted.
func (s *PendingTransactionService) ListAutoPaging(ctx context.Context, params domain.PendingTransactionListParams) *pagination.Iterator[domain.PendingTransaction] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Release a Pending Transaction you had previously created. The Pending
// Transaction must have a `category` of `user_initiated_hold` and a `status`
// of
// `pending`. This will unlock the held funds and mark the Pending Transaction
// as
// complete.
func (s *PendingTransactionService) Release(ctx context.Context, pendingTransactionID string) (*domain.PendingTransaction, error) {
	return execute[domain.PendingTransaction](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("pending_transactions/%s/release", pendingTransactionID)})
}
