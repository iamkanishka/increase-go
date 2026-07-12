package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// ExternalAccountService groups every operation for the externalaccount resource. Access it
// through a Client (client.ExternalAccounts), or through the parent Simulations
// service for simulation-only resources (client.Simulations.ExternalAccounts).
type ExternalAccountService struct {
	tr ports.Transport
}

func newExternalAccountService(tr ports.Transport) *ExternalAccountService {
	return &ExternalAccountService{tr: tr}
}

// Create an External Account
func (s *ExternalAccountService) Create(ctx context.Context, params domain.ExternalAccountCreateParams) (*domain.ExternalAccount, error) {
	return execute[domain.ExternalAccount](ctx, s.tr, ports.Request{Method: "POST", Path: "external_accounts", Body: params})
}

// Get retrieve an External Account
func (s *ExternalAccountService) Get(ctx context.Context, externalAccountID string) (*domain.ExternalAccount, error) {
	return execute[domain.ExternalAccount](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("external_accounts/%s", externalAccountID)})
}

// Update an External Account
func (s *ExternalAccountService) Update(ctx context.Context, externalAccountID string, params domain.ExternalAccountUpdateParams) (*domain.ExternalAccount, error) {
	return execute[domain.ExternalAccount](ctx, s.tr, ports.Request{Method: "PATCH", Path: fmt.Sprintf("external_accounts/%s", externalAccountID), Body: params})
}

// List External Accounts
func (s *ExternalAccountService) List(ctx context.Context, params domain.ExternalAccountListParams) (*pagination.Page[domain.ExternalAccount], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *ExternalAccountService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.ExternalAccount], error) {
	resp, err := execute[listEnvelope[domain.ExternalAccount]](ctx, s.tr, ports.Request{Method: "GET", Path: "external_accounts", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.ExternalAccount], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.ExternalAccount across all pages, fetching each subsequent page only
// when the current one is exhausted.
func (s *ExternalAccountService) ListAutoPaging(ctx context.Context, params domain.ExternalAccountListParams) *pagination.Iterator[domain.ExternalAccount] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
