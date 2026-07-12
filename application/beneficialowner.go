package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// BeneficialOwnerService groups every operation for the beneficialowner resource. Access it
// through a Client (client.BeneficialOwners), or through the parent Simulations
// service for simulation-only resources (client.Simulations.BeneficialOwners).
type BeneficialOwnerService struct {
	tr ports.Transport
}

func newBeneficialOwnerService(tr ports.Transport) *BeneficialOwnerService {
	return &BeneficialOwnerService{tr: tr}
}

// Create a Beneficial Owner
func (s *BeneficialOwnerService) Create(ctx context.Context, params domain.BeneficialOwnerCreateParams) (*domain.EntityBeneficialOwner, error) {
	return execute[domain.EntityBeneficialOwner](ctx, s.tr, ports.Request{Method: "POST", Path: "entity_beneficial_owners", Body: params})
}

// Get retrieve a Beneficial Owner
func (s *BeneficialOwnerService) Get(ctx context.Context, entityBeneficialOwnerID string) (*domain.EntityBeneficialOwner, error) {
	return execute[domain.EntityBeneficialOwner](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("entity_beneficial_owners/%s", entityBeneficialOwnerID)})
}

// Update a Beneficial Owner
func (s *BeneficialOwnerService) Update(ctx context.Context, entityBeneficialOwnerID string, params domain.BeneficialOwnerUpdateParams) (*domain.EntityBeneficialOwner, error) {
	return execute[domain.EntityBeneficialOwner](ctx, s.tr, ports.Request{Method: "PATCH", Path: fmt.Sprintf("entity_beneficial_owners/%s", entityBeneficialOwnerID), Body: params})
}

// List Beneficial Owners
func (s *BeneficialOwnerService) List(ctx context.Context, params domain.BeneficialOwnerListParams) (*pagination.Page[domain.EntityBeneficialOwner], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *BeneficialOwnerService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.EntityBeneficialOwner], error) {
	resp, err := execute[listEnvelope[domain.EntityBeneficialOwner]](ctx, s.tr, ports.Request{Method: "GET", Path: "entity_beneficial_owners", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.EntityBeneficialOwner], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.EntityBeneficialOwner across all pages, fetching each subsequent page
// only when the current one is exhausted.
func (s *BeneficialOwnerService) ListAutoPaging(ctx context.Context, params domain.BeneficialOwnerListParams) *pagination.Iterator[domain.EntityBeneficialOwner] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Archive a Beneficial Owner
func (s *BeneficialOwnerService) Archive(ctx context.Context, entityBeneficialOwnerID string) (*domain.EntityBeneficialOwner, error) {
	return execute[domain.EntityBeneficialOwner](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("entity_beneficial_owners/%s/archive", entityBeneficialOwnerID)})
}
