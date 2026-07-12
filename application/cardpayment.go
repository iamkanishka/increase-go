package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// CardPaymentService groups every operation for the cardpayment resource. Access it
// through a Client (client.CardPayments), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CardPayments).
type CardPaymentService struct {
	tr ports.Transport
}

func newCardPaymentService(tr ports.Transport) *CardPaymentService {
	return &CardPaymentService{tr: tr}
}

// Get retrieve a Card Payment
func (s *CardPaymentService) Get(ctx context.Context, cardPaymentID string) (*domain.CardPayment, error) {
	return execute[domain.CardPayment](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("card_payments/%s", cardPaymentID)})
}

// List Card Payments
func (s *CardPaymentService) List(ctx context.Context, params domain.CardPaymentListParams) (*pagination.Page[domain.CardPayment], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *CardPaymentService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.CardPayment], error) {
	resp, err := execute[listEnvelope[domain.CardPayment]](ctx, s.tr, ports.Request{Method: "GET", Path: "card_payments", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.CardPayment], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every domain.CardPayment
// across all pages, fetching each subsequent page only when the current one is
// exhausted.
func (s *CardPaymentService) ListAutoPaging(ctx context.Context, params domain.CardPaymentListParams) *pagination.Iterator[domain.CardPayment] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
