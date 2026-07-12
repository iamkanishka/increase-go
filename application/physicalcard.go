package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// PhysicalCardService groups every operation for the physicalcard resource. Access it
// through a Client (client.PhysicalCards), or through the parent Simulations
// service for simulation-only resources (client.Simulations.PhysicalCards).
type PhysicalCardService struct {
	tr ports.Transport
}

func newPhysicalCardService(tr ports.Transport) *PhysicalCardService {
	return &PhysicalCardService{tr: tr}
}

// Create a Physical Card
func (s *PhysicalCardService) Create(ctx context.Context, params domain.PhysicalCardCreateParams) (*domain.PhysicalCard, error) {
	return execute[domain.PhysicalCard](ctx, s.tr, ports.Request{Method: "POST", Path: "physical_cards", Body: params})
}

// Get retrieve a Physical Card
func (s *PhysicalCardService) Get(ctx context.Context, physicalCardID string) (*domain.PhysicalCard, error) {
	return execute[domain.PhysicalCard](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("physical_cards/%s", physicalCardID)})
}

// Update a Physical Card
func (s *PhysicalCardService) Update(ctx context.Context, physicalCardID string, params domain.PhysicalCardUpdateParams) (*domain.PhysicalCard, error) {
	return execute[domain.PhysicalCard](ctx, s.tr, ports.Request{Method: "PATCH", Path: fmt.Sprintf("physical_cards/%s", physicalCardID), Body: params})
}

// List Physical Cards
func (s *PhysicalCardService) List(ctx context.Context, params domain.PhysicalCardListParams) (*pagination.Page[domain.PhysicalCard], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *PhysicalCardService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.PhysicalCard], error) {
	resp, err := execute[listEnvelope[domain.PhysicalCard]](ctx, s.tr, ports.Request{Method: "GET", Path: "physical_cards", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.PhysicalCard], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every domain.PhysicalCard
// across all pages, fetching each subsequent page only when the current one is
// exhausted.
func (s *PhysicalCardService) ListAutoPaging(ctx context.Context, params domain.PhysicalCardListParams) *pagination.Iterator[domain.PhysicalCard] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
