package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// CardTokenService groups every operation for the cardtoken resource. Access it
// through a Client (client.CardTokens), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CardTokens).
type CardTokenService struct {
	tr ports.Transport
}

func newCardTokenService(tr ports.Transport) *CardTokenService {
	return &CardTokenService{tr: tr}
}

// Get retrieve a Card Token
func (s *CardTokenService) Get(ctx context.Context, cardTokenID string) (*domain.CardToken, error) {
	return execute[domain.CardToken](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("card_tokens/%s", cardTokenID)})
}

// List Card Tokens
func (s *CardTokenService) List(ctx context.Context, params domain.CardTokenListParams) (*pagination.Page[domain.CardToken], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *CardTokenService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.CardToken], error) {
	resp, err := execute[listEnvelope[domain.CardToken]](ctx, s.tr, ports.Request{Method: "GET", Path: "card_tokens", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.CardToken], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every domain.CardToken
// across all pages, fetching each subsequent page only when the current one is
// exhausted.
func (s *CardTokenService) ListAutoPaging(ctx context.Context, params domain.CardTokenListParams) *pagination.Iterator[domain.CardToken] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Capabilities the capabilities of a Card Token describe whether the card can
// be used for
// specific operations, such as Card Push Transfers. The capabilities can
// change
// over time based on the issuing bank's configuration of the card range.
func (s *CardTokenService) Capabilities(ctx context.Context, cardTokenID string) (*domain.CardTokenCapabilities, error) {
	return execute[domain.CardTokenCapabilities](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("card_tokens/%s/capabilities", cardTokenID)})
}
