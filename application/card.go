package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// CardService groups every operation for the card resource. Access it
// through a Client (client.Cards), or through the parent Simulations
// service for simulation-only resources (client.Simulations.Cards).
type CardService struct {
	tr ports.Transport
}

func newCardService(tr ports.Transport) *CardService {
	return &CardService{tr: tr}
}

// Create a Card
func (s *CardService) Create(ctx context.Context, params domain.CardCreateParams) (*domain.Card, error) {
	return execute[domain.Card](ctx, s.tr, ports.Request{Method: "POST", Path: "cards", Body: params})
}

// Get retrieve a Card
func (s *CardService) Get(ctx context.Context, cardID string) (*domain.Card, error) {
	return execute[domain.Card](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("cards/%s", cardID)})
}

// Update a Card
func (s *CardService) Update(ctx context.Context, cardID string, params domain.CardUpdateParams) (*domain.Card, error) {
	return execute[domain.Card](ctx, s.tr, ports.Request{Method: "PATCH", Path: fmt.Sprintf("cards/%s", cardID), Body: params})
}

// List Cards
func (s *CardService) List(ctx context.Context, params domain.CardListParams) (*pagination.Page[domain.Card], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *CardService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.Card], error) {
	resp, err := execute[listEnvelope[domain.Card]](ctx, s.tr, ports.Request{Method: "GET", Path: "cards", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.Card], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every domain.Card across
// all pages, fetching each subsequent page only when the current one is
// exhausted.
func (s *CardService) ListAutoPaging(ctx context.Context, params domain.CardListParams) *pagination.Iterator[domain.Card] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// NewDetailsIframe create an iframe URL for a Card to display the card
// details. More details about
// styling and usage can be found in the
// [documentation](/documentation/embedded-card-component).
func (s *CardService) NewDetailsIframe(ctx context.Context, cardID string, params domain.CardNewDetailsIframeParams) (*domain.CardIframeURL, error) {
	return execute[domain.CardIframeURL](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("cards/%s/create_details_iframe", cardID), Body: params})
}

// Details sensitive details for a Card include the primary account number,
// expiry, card
// verification code, and PIN.
func (s *CardService) Details(ctx context.Context, cardID string) (*domain.CardDetails, error) {
	return execute[domain.CardDetails](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("cards/%s/details", cardID)})
}

// UpdatePin update a Card's PIN
func (s *CardService) UpdatePin(ctx context.Context, cardID string, params domain.CardUpdatePinParams) (*domain.CardDetails, error) {
	return execute[domain.CardDetails](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("cards/%s/update_pin", cardID), Body: params})
}
