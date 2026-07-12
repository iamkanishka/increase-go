package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// TransactionService groups every operation for the transaction resource. Access it
// through a Client (client.Transactions), or through the parent Simulations
// service for simulation-only resources (client.Simulations.Transactions).
type TransactionService struct {
	tr ports.Transport
}

func newTransactionService(tr ports.Transport) *TransactionService {
	return &TransactionService{tr: tr}
}

// Get retrieve a Transaction
func (s *TransactionService) Get(ctx context.Context, transactionID string) (*domain.Transaction, error) {
	return execute[domain.Transaction](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("transactions/%s", transactionID)})
}

// List Transactions
func (s *TransactionService) List(ctx context.Context, params domain.TransactionListParams) (*pagination.Page[domain.Transaction], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *TransactionService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.Transaction], error) {
	resp, err := execute[listEnvelope[domain.Transaction]](ctx, s.tr, ports.Request{Method: "GET", Path: "transactions", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.Transaction], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every domain.Transaction
// across all pages, fetching each subsequent page only when the current one is
// exhausted.
func (s *TransactionService) ListAutoPaging(ctx context.Context, params domain.TransactionListParams) *pagination.Iterator[domain.Transaction] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
