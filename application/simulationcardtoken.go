package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationCardTokenService groups every operation for the simulationcardtoken resource. Access it
// through a Client (client.CardTokens), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CardTokens).
type SimulationCardTokenService struct {
	tr ports.Transport
}

func newSimulationCardTokenService(tr ports.Transport) *SimulationCardTokenService {
	return &SimulationCardTokenService{tr: tr}
}

// Create simulates tokenizing a card in the sandbox environment.
func (s *SimulationCardTokenService) Create(ctx context.Context, params domain.SimulationCardTokenCreateParams) (*domain.CardToken, error) {
	return execute[domain.CardToken](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/card_tokens", Body: params})
}
