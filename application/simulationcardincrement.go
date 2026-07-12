package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationCardIncrementService groups every operation for the simulationcardincrement resource. Access it
// through a Client (client.CardIncrements), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CardIncrements).
type SimulationCardIncrementService struct {
	tr ports.Transport
}

func newSimulationCardIncrementService(tr ports.Transport) *SimulationCardIncrementService {
	return &SimulationCardIncrementService{tr: tr}
}

// Create simulates the increment of an authorization by a card acquirer. An
// authorization
// can be incremented multiple times.
func (s *SimulationCardIncrementService) Create(ctx context.Context, params domain.SimulationCardIncrementCreateParams) (*domain.CardPayment, error) {
	return execute[domain.CardPayment](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/card_increments", Body: params})
}
