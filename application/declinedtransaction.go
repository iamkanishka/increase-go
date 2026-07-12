package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// DeclinedTransactionService groups every operation for the declinedtransaction resource. Access it
// through a Client (client.DeclinedTransactions), or through the parent Simulations
// service for simulation-only resources (client.Simulations.DeclinedTransactions).
type DeclinedTransactionService struct {
	tr ports.Transport
}

func newDeclinedTransactionService(tr ports.Transport) *DeclinedTransactionService {
	return &DeclinedTransactionService{tr: tr}
}

// Get retrieve a Declined Transaction
func (s *DeclinedTransactionService) Get(ctx context.Context, declinedTransactionID string) (*domain.DeclinedTransaction, error) {
	return execute[domain.DeclinedTransaction](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("declined_transactions/%s", declinedTransactionID)})
}

// List Declined Transactions
func (s *DeclinedTransactionService) List(ctx context.Context, params domain.DeclinedTransactionListParams) (*pagination.Page[domain.DeclinedTransaction], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *DeclinedTransactionService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.DeclinedTransaction], error) {
	resp, err := execute[listEnvelope[domain.DeclinedTransaction]](ctx, s.tr, ports.Request{Method: "GET", Path: "declined_transactions", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.DeclinedTransaction], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.DeclinedTransaction across all pages, fetching each subsequent page
// only when the current one is exhausted.
func (s *DeclinedTransactionService) ListAutoPaging(ctx context.Context, params domain.DeclinedTransactionListParams) *pagination.Iterator[domain.DeclinedTransaction] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
