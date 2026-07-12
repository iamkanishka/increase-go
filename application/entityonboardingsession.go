package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// EntityOnboardingSessionService groups every operation for the entityonboardingsession resource. Access it
// through a Client (client.EntityOnboardingSessions), or through the parent Simulations
// service for simulation-only resources (client.Simulations.EntityOnboardingSessions).
type EntityOnboardingSessionService struct {
	tr ports.Transport
}

func newEntityOnboardingSessionService(tr ports.Transport) *EntityOnboardingSessionService {
	return &EntityOnboardingSessionService{tr: tr}
}

// Create an Entity Onboarding Session
func (s *EntityOnboardingSessionService) Create(ctx context.Context, params domain.EntityOnboardingSessionCreateParams) (*domain.EntityOnboardingSession, error) {
	return execute[domain.EntityOnboardingSession](ctx, s.tr, ports.Request{Method: "POST", Path: "entity_onboarding_sessions", Body: params})
}

// Get retrieve an Entity Onboarding Session
func (s *EntityOnboardingSessionService) Get(ctx context.Context, entityOnboardingSessionID string) (*domain.EntityOnboardingSession, error) {
	return execute[domain.EntityOnboardingSession](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("entity_onboarding_sessions/%s", entityOnboardingSessionID)})
}

// List Entity Onboarding Session
func (s *EntityOnboardingSessionService) List(ctx context.Context, params domain.EntityOnboardingSessionListParams) (*pagination.Page[domain.EntityOnboardingSession], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *EntityOnboardingSessionService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.EntityOnboardingSession], error) {
	resp, err := execute[listEnvelope[domain.EntityOnboardingSession]](ctx, s.tr, ports.Request{Method: "GET", Path: "entity_onboarding_sessions", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.EntityOnboardingSession], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.EntityOnboardingSession across all pages, fetching each subsequent
// page only when the current one is exhausted.
func (s *EntityOnboardingSessionService) ListAutoPaging(ctx context.Context, params domain.EntityOnboardingSessionListParams) *pagination.Iterator[domain.EntityOnboardingSession] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Expire an Entity Onboarding Session
func (s *EntityOnboardingSessionService) Expire(ctx context.Context, entityOnboardingSessionID string) (*domain.EntityOnboardingSession, error) {
	return execute[domain.EntityOnboardingSession](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("entity_onboarding_sessions/%s/expire", entityOnboardingSessionID)})
}
