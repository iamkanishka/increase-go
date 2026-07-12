package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// DigitalCardProfileService groups every operation for the digitalcardprofile resource. Access it
// through a Client (client.DigitalCardProfiles), or through the parent Simulations
// service for simulation-only resources (client.Simulations.DigitalCardProfiles).
type DigitalCardProfileService struct {
	tr ports.Transport
}

func newDigitalCardProfileService(tr ports.Transport) *DigitalCardProfileService {
	return &DigitalCardProfileService{tr: tr}
}

// Create a Digital Card Profile
func (s *DigitalCardProfileService) Create(ctx context.Context, params domain.DigitalCardProfileCreateParams) (*domain.DigitalCardProfile, error) {
	return execute[domain.DigitalCardProfile](ctx, s.tr, ports.Request{Method: "POST", Path: "digital_card_profiles", Body: params})
}

// Get retrieve a Digital Card Profile
func (s *DigitalCardProfileService) Get(ctx context.Context, digitalCardProfileID string) (*domain.DigitalCardProfile, error) {
	return execute[domain.DigitalCardProfile](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("digital_card_profiles/%s", digitalCardProfileID)})
}

// List Card Profiles
func (s *DigitalCardProfileService) List(ctx context.Context, params domain.DigitalCardProfileListParams) (*pagination.Page[domain.DigitalCardProfile], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *DigitalCardProfileService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.DigitalCardProfile], error) {
	resp, err := execute[listEnvelope[domain.DigitalCardProfile]](ctx, s.tr, ports.Request{Method: "GET", Path: "digital_card_profiles", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.DigitalCardProfile], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.DigitalCardProfile across all pages, fetching each subsequent page
// only when the current one is exhausted.
func (s *DigitalCardProfileService) ListAutoPaging(ctx context.Context, params domain.DigitalCardProfileListParams) *pagination.Iterator[domain.DigitalCardProfile] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Archive a Digital Card Profile
func (s *DigitalCardProfileService) Archive(ctx context.Context, digitalCardProfileID string) (*domain.DigitalCardProfile, error) {
	return execute[domain.DigitalCardProfile](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("digital_card_profiles/%s/archive", digitalCardProfileID)})
}

// Clone clones a Digital Card Profile
func (s *DigitalCardProfileService) Clone(ctx context.Context, digitalCardProfileID string, params domain.DigitalCardProfileCloneParams) (*domain.DigitalCardProfile, error) {
	return execute[domain.DigitalCardProfile](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("digital_card_profiles/%s/clone", digitalCardProfileID), Body: params})
}
