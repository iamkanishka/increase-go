package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// PhysicalCardProfileService groups every operation for the physicalcardprofile resource. Access it
// through a Client (client.PhysicalCardProfiles), or through the parent Simulations
// service for simulation-only resources (client.Simulations.PhysicalCardProfiles).
type PhysicalCardProfileService struct {
	tr ports.Transport
}

func newPhysicalCardProfileService(tr ports.Transport) *PhysicalCardProfileService {
	return &PhysicalCardProfileService{tr: tr}
}

// Create a Physical Card Profile
func (s *PhysicalCardProfileService) Create(ctx context.Context, params domain.PhysicalCardProfileCreateParams) (*domain.PhysicalCardProfile, error) {
	return execute[domain.PhysicalCardProfile](ctx, s.tr, ports.Request{Method: "POST", Path: "physical_card_profiles", Body: params})
}

// Get retrieve a Card Profile
func (s *PhysicalCardProfileService) Get(ctx context.Context, physicalCardProfileID string) (*domain.PhysicalCardProfile, error) {
	return execute[domain.PhysicalCardProfile](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("physical_card_profiles/%s", physicalCardProfileID)})
}

// List Physical Card Profiles
func (s *PhysicalCardProfileService) List(ctx context.Context, params domain.PhysicalCardProfileListParams) (*pagination.Page[domain.PhysicalCardProfile], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *PhysicalCardProfileService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.PhysicalCardProfile], error) {
	resp, err := execute[listEnvelope[domain.PhysicalCardProfile]](ctx, s.tr, ports.Request{Method: "GET", Path: "physical_card_profiles", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.PhysicalCardProfile], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.PhysicalCardProfile across all pages, fetching each subsequent page
// only when the current one is exhausted.
func (s *PhysicalCardProfileService) ListAutoPaging(ctx context.Context, params domain.PhysicalCardProfileListParams) *pagination.Iterator[domain.PhysicalCardProfile] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Archive a Physical Card Profile
func (s *PhysicalCardProfileService) Archive(ctx context.Context, physicalCardProfileID string) (*domain.PhysicalCardProfile, error) {
	return execute[domain.PhysicalCardProfile](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("physical_card_profiles/%s/archive", physicalCardProfileID)})
}

// Clone a Physical Card Profile
func (s *PhysicalCardProfileService) Clone(ctx context.Context, physicalCardProfileID string, params domain.PhysicalCardProfileCloneParams) (*domain.PhysicalCardProfile, error) {
	return execute[domain.PhysicalCardProfile](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("physical_card_profiles/%s/clone", physicalCardProfileID), Body: params})
}
