package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// AccountService groups every operation for the account resource. Access it
// through a Client (client.Accounts), or through the parent Simulations
// service for simulation-only resources (client.Simulations.Accounts).
type AccountService struct {
	tr ports.Transport
}

func newAccountService(tr ports.Transport) *AccountService {
	return &AccountService{tr: tr}
}

// Create an Account
func (s *AccountService) Create(ctx context.Context, params domain.AccountCreateParams) (*domain.Account, error) {
	return execute[domain.Account](ctx, s.tr, ports.Request{Method: "POST", Path: "accounts", Body: params})
}

// Get retrieve an Account
func (s *AccountService) Get(ctx context.Context, accountID string) (*domain.Account, error) {
	return execute[domain.Account](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("accounts/%s", accountID)})
}

// Update an Account
func (s *AccountService) Update(ctx context.Context, accountID string, params domain.AccountUpdateParams) (*domain.Account, error) {
	return execute[domain.Account](ctx, s.tr, ports.Request{Method: "PATCH", Path: fmt.Sprintf("accounts/%s", accountID), Body: params})
}

// List Accounts
func (s *AccountService) List(ctx context.Context, params domain.AccountListParams) (*pagination.Page[domain.Account], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *AccountService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.Account], error) {
	resp, err := execute[listEnvelope[domain.Account]](ctx, s.tr, ports.Request{Method: "GET", Path: "accounts", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.Account], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every domain.Account
// across all pages, fetching each subsequent page only when the current one is
// exhausted.
func (s *AccountService) ListAutoPaging(ctx context.Context, params domain.AccountListParams) *pagination.Iterator[domain.Account] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Balance retrieve the current and available balances for an account in minor
// units of the
// account's currency. Learn more about [account
// balances](/documentation/balance).
func (s *AccountService) Balance(ctx context.Context, accountID string, params domain.AccountBalanceParams) (*domain.BalanceLookup, error) {
	return execute[domain.BalanceLookup](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("accounts/%s/balance", accountID), Query: structToQuery(params)})
}

// Close an Account
func (s *AccountService) Close(ctx context.Context, accountID string) (*domain.Account, error) {
	return execute[domain.Account](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("accounts/%s/close", accountID)})
}
