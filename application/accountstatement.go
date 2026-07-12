package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// AccountStatementService groups every operation for the accountstatement resource. Access it
// through a Client (client.AccountStatements), or through the parent Simulations
// service for simulation-only resources (client.Simulations.AccountStatements).
type AccountStatementService struct {
	tr ports.Transport
}

func newAccountStatementService(tr ports.Transport) *AccountStatementService {
	return &AccountStatementService{tr: tr}
}

// Get retrieve an Account Statement
func (s *AccountStatementService) Get(ctx context.Context, accountStatementID string) (*domain.AccountStatement, error) {
	return execute[domain.AccountStatement](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("account_statements/%s", accountStatementID)})
}

// List Account Statements
func (s *AccountStatementService) List(ctx context.Context, params domain.AccountStatementListParams) (*pagination.Page[domain.AccountStatement], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *AccountStatementService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.AccountStatement], error) {
	resp, err := execute[listEnvelope[domain.AccountStatement]](ctx, s.tr, ports.Request{Method: "GET", Path: "account_statements", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.AccountStatement], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.AccountStatement across all pages, fetching each subsequent page only
// when the current one is exhausted.
func (s *AccountStatementService) ListAutoPaging(ctx context.Context, params domain.AccountStatementListParams) *pagination.Iterator[domain.AccountStatement] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
