package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationCardAuthorizationExpirationService groups every operation for the simulationcardauthorizationexpiration resource. Access it
// through a Client (client.CardAuthorizationExpirations), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CardAuthorizationExpirations).
type SimulationCardAuthorizationExpirationService struct {
	tr ports.Transport
}

func newSimulationCardAuthorizationExpirationService(tr ports.Transport) *SimulationCardAuthorizationExpirationService {
	return &SimulationCardAuthorizationExpirationService{tr: tr}
}

// Create simulates expiring a Card Authorization immediately.
func (s *SimulationCardAuthorizationExpirationService) Create(ctx context.Context, params domain.SimulationCardAuthorizationExpirationCreateParams) (*domain.CardPayment, error) {
	return execute[domain.CardPayment](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/card_authorization_expirations", Body: params})
}
