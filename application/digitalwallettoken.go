package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// DigitalWalletTokenService groups every operation for the digitalwallettoken resource. Access it
// through a Client (client.DigitalWalletTokens), or through the parent Simulations
// service for simulation-only resources (client.Simulations.DigitalWalletTokens).
type DigitalWalletTokenService struct {
	tr ports.Transport
}

func newDigitalWalletTokenService(tr ports.Transport) *DigitalWalletTokenService {
	return &DigitalWalletTokenService{tr: tr}
}

// Get retrieve a Digital Wallet Token
func (s *DigitalWalletTokenService) Get(ctx context.Context, digitalWalletTokenID string) (*domain.DigitalWalletToken, error) {
	return execute[domain.DigitalWalletToken](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("digital_wallet_tokens/%s", digitalWalletTokenID)})
}

// List Digital Wallet Tokens
func (s *DigitalWalletTokenService) List(ctx context.Context, params domain.DigitalWalletTokenListParams) (*pagination.Page[domain.DigitalWalletToken], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *DigitalWalletTokenService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.DigitalWalletToken], error) {
	resp, err := execute[listEnvelope[domain.DigitalWalletToken]](ctx, s.tr, ports.Request{Method: "GET", Path: "digital_wallet_tokens", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.DigitalWalletToken], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.DigitalWalletToken across all pages, fetching each subsequent page
// only when the current one is exhausted.
func (s *DigitalWalletTokenService) ListAutoPaging(ctx context.Context, params domain.DigitalWalletTokenListParams) *pagination.Iterator[domain.DigitalWalletToken] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
