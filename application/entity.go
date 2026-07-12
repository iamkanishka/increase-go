package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// EntityService groups every operation for the entity resource. Access it
// through a Client (client.Entities), or through the parent Simulations
// service for simulation-only resources (client.Simulations.Entities).
type EntityService struct {
	tr ports.Transport
}

func newEntityService(tr ports.Transport) *EntityService {
	return &EntityService{tr: tr}
}

// Create an Entity
func (s *EntityService) Create(ctx context.Context, params domain.EntityCreateParams) (*domain.Entity, error) {
	return execute[domain.Entity](ctx, s.tr, ports.Request{Method: "POST", Path: "entities", Body: params})
}

// Get retrieve an Entity
func (s *EntityService) Get(ctx context.Context, entityID string) (*domain.Entity, error) {
	return execute[domain.Entity](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("entities/%s", entityID)})
}

// Update an Entity
func (s *EntityService) Update(ctx context.Context, entityID string, params domain.EntityUpdateParams) (*domain.Entity, error) {
	return execute[domain.Entity](ctx, s.tr, ports.Request{Method: "PATCH", Path: fmt.Sprintf("entities/%s", entityID), Body: params})
}

// List Entities
func (s *EntityService) List(ctx context.Context, params domain.EntityListParams) (*pagination.Page[domain.Entity], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *EntityService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.Entity], error) {
	resp, err := execute[listEnvelope[domain.Entity]](ctx, s.tr, ports.Request{Method: "GET", Path: "entities", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.Entity], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every domain.Entity across
// all pages, fetching each subsequent page only when the current one is
// exhausted.
func (s *EntityService) ListAutoPaging(ctx context.Context, params domain.EntityListParams) *pagination.Iterator[domain.Entity] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Archive an Entity
func (s *EntityService) Archive(ctx context.Context, entityID string) (*domain.Entity, error) {
	return execute[domain.Entity](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("entities/%s/archive", entityID)})
}
