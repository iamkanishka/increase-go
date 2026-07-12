package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationCardFuelConfirmationService groups every operation for the simulationcardfuelconfirmation resource. Access it
// through a Client (client.CardFuelConfirmations), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CardFuelConfirmations).
type SimulationCardFuelConfirmationService struct {
	tr ports.Transport
}

func newSimulationCardFuelConfirmationService(tr ports.Transport) *SimulationCardFuelConfirmationService {
	return &SimulationCardFuelConfirmationService{tr: tr}
}

// Create simulates the fuel confirmation of an authorization by a card
// acquirer. This
// happens asynchronously right after a fuel pump transaction is completed. A
// fuel
// confirmation can only happen once per authorization.
func (s *SimulationCardFuelConfirmationService) Create(ctx context.Context, params domain.SimulationCardFuelConfirmationCreateParams) (*domain.CardPayment, error) {
	return execute[domain.CardPayment](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/card_fuel_confirmations", Body: params})
}
