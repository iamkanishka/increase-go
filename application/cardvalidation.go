package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// CardValidationService groups every operation for the cardvalidation resource. Access it
// through a Client (client.CardValidations), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CardValidations).
type CardValidationService struct {
	tr ports.Transport
}

func newCardValidationService(tr ports.Transport) *CardValidationService {
	return &CardValidationService{tr: tr}
}

// Create a Card Validation
func (s *CardValidationService) Create(ctx context.Context, params domain.CardValidationCreateParams) (*domain.CardValidation, error) {
	return execute[domain.CardValidation](ctx, s.tr, ports.Request{Method: "POST", Path: "card_validations", Body: params})
}

// Get retrieve a Card Validation
func (s *CardValidationService) Get(ctx context.Context, cardValidationID string) (*domain.CardValidation, error) {
	return execute[domain.CardValidation](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("card_validations/%s", cardValidationID)})
}

// List Card Validations
func (s *CardValidationService) List(ctx context.Context, params domain.CardValidationListParams) (*pagination.Page[domain.CardValidation], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *CardValidationService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.CardValidation], error) {
	resp, err := execute[listEnvelope[domain.CardValidation]](ctx, s.tr, ports.Request{Method: "GET", Path: "card_validations", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.CardValidation], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.CardValidation across all pages, fetching each subsequent page only
// when the current one is exhausted.
func (s *CardValidationService) ListAutoPaging(ctx context.Context, params domain.CardValidationListParams) *pagination.Iterator[domain.CardValidation] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
