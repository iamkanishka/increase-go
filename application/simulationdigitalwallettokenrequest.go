package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationDigitalWalletTokenRequestService groups every operation for the simulationdigitalwallettokenrequest resource. Access it
// through a Client (client.DigitalWalletTokenRequests), or through the parent Simulations
// service for simulation-only resources (client.Simulations.DigitalWalletTokenRequests).
type SimulationDigitalWalletTokenRequestService struct {
	tr ports.Transport
}

func newSimulationDigitalWalletTokenRequestService(tr ports.Transport) *SimulationDigitalWalletTokenRequestService {
	return &SimulationDigitalWalletTokenRequestService{tr: tr}
}

// Create simulates a user attempting to add a [Card](#cards) to a digital
// wallet such as
// Apple Pay.
func (s *SimulationDigitalWalletTokenRequestService) Create(ctx context.Context, params domain.SimulationDigitalWalletTokenRequestCreateParams) (*domain.SimulationDigitalWalletTokenRequestNewResponse, error) {
	return execute[domain.SimulationDigitalWalletTokenRequestNewResponse](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/digital_wallet_token_requests", Body: params})
}
