package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationCardReversalService groups every operation for the simulationcardreversal resource. Access it
// through a Client (client.CardReversals), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CardReversals).
type SimulationCardReversalService struct {
	tr ports.Transport
}

func newSimulationCardReversalService(tr ports.Transport) *SimulationCardReversalService {
	return &SimulationCardReversalService{tr: tr}
}

// Create simulates the reversal of an authorization by a card acquirer. An
// authorization
// can be partially reversed multiple times, up until the total authorized
// amount.
// Marks the pending transaction as complete if the authorization is fully
// reversed.
func (s *SimulationCardReversalService) Create(ctx context.Context, params domain.SimulationCardReversalCreateParams) (*domain.CardPayment, error) {
	return execute[domain.CardPayment](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/card_reversals", Body: params})
}
