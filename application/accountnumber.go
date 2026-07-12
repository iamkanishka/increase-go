package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// AccountNumberService groups every operation for the accountnumber resource. Access it
// through a Client (client.AccountNumbers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.AccountNumbers).
type AccountNumberService struct {
	tr ports.Transport
}

func newAccountNumberService(tr ports.Transport) *AccountNumberService {
	return &AccountNumberService{tr: tr}
}

// Create an Account Number
func (s *AccountNumberService) Create(ctx context.Context, params domain.AccountNumberCreateParams) (*domain.AccountNumber, error) {
	return execute[domain.AccountNumber](ctx, s.tr, ports.Request{Method: "POST", Path: "account_numbers", Body: params})
}

// Get retrieve an Account Number
func (s *AccountNumberService) Get(ctx context.Context, accountNumberID string) (*domain.AccountNumber, error) {
	return execute[domain.AccountNumber](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("account_numbers/%s", accountNumberID)})
}

// Update an Account Number
func (s *AccountNumberService) Update(ctx context.Context, accountNumberID string, params domain.AccountNumberUpdateParams) (*domain.AccountNumber, error) {
	return execute[domain.AccountNumber](ctx, s.tr, ports.Request{Method: "PATCH", Path: fmt.Sprintf("account_numbers/%s", accountNumberID), Body: params})
}

// List Account Numbers
func (s *AccountNumberService) List(ctx context.Context, params domain.AccountNumberListParams) (*pagination.Page[domain.AccountNumber], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *AccountNumberService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.AccountNumber], error) {
	resp, err := execute[listEnvelope[domain.AccountNumber]](ctx, s.tr, ports.Request{Method: "GET", Path: "account_numbers", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.AccountNumber], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every domain.AccountNumber
// across all pages, fetching each subsequent page only when the current one is
// exhausted.
func (s *AccountNumberService) ListAutoPaging(ctx context.Context, params domain.AccountNumberListParams) *pagination.Iterator[domain.AccountNumber] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
