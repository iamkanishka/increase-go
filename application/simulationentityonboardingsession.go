package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationEntityOnboardingSessionService groups every operation for the simulationentityonboardingsession resource. Access it
// through a Client (client.EntityOnboardingSessions), or through the parent Simulations
// service for simulation-only resources (client.Simulations.EntityOnboardingSessions).
type SimulationEntityOnboardingSessionService struct {
	tr ports.Transport
}

func newSimulationEntityOnboardingSessionService(tr ports.Transport) *SimulationEntityOnboardingSessionService {
	return &SimulationEntityOnboardingSessionService{tr: tr}
}

// Submit simulates the submission of an
// [Entity Onboarding Session](#entity-onboarding-sessions). This session must
// have
// a `status` of `active`. After submission, the session will transition to
// `expired` and a new Entity will be created.
func (s *SimulationEntityOnboardingSessionService) Submit(ctx context.Context, entityOnboardingSessionID string) (*domain.EntityOnboardingSession, error) {
	return execute[domain.EntityOnboardingSession](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/entity_onboarding_sessions/%s/submit", entityOnboardingSessionID)})
}
