package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// CardPurchaseSupplementService groups every operation for the cardpurchasesupplement resource. Access it
// through a Client (client.CardPurchaseSupplements), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CardPurchaseSupplements).
type CardPurchaseSupplementService struct {
	tr ports.Transport
}

func newCardPurchaseSupplementService(tr ports.Transport) *CardPurchaseSupplementService {
	return &CardPurchaseSupplementService{tr: tr}
}

// Get retrieve a Card Purchase Supplement
func (s *CardPurchaseSupplementService) Get(ctx context.Context, cardPurchaseSupplementID string) (*domain.CardPurchaseSupplement, error) {
	return execute[domain.CardPurchaseSupplement](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("card_purchase_supplements/%s", cardPurchaseSupplementID)})
}

// List Card Purchase Supplements
func (s *CardPurchaseSupplementService) List(ctx context.Context, params domain.CardPurchaseSupplementListParams) (*pagination.Page[domain.CardPurchaseSupplement], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *CardPurchaseSupplementService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.CardPurchaseSupplement], error) {
	resp, err := execute[listEnvelope[domain.CardPurchaseSupplement]](ctx, s.tr, ports.Request{Method: "GET", Path: "card_purchase_supplements", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.CardPurchaseSupplement], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.CardPurchaseSupplement across all pages, fetching each subsequent
// page only when the current one is exhausted.
func (s *CardPurchaseSupplementService) ListAutoPaging(ctx context.Context, params domain.CardPurchaseSupplementListParams) *pagination.Iterator[domain.CardPurchaseSupplement] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
