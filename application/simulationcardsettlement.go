package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationCardSettlementService groups every operation for the simulationcardsettlement resource. Access it
// through a Client (client.CardSettlements), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CardSettlements).
type SimulationCardSettlementService struct {
	tr ports.Transport
}

func newSimulationCardSettlementService(tr ports.Transport) *SimulationCardSettlementService {
	return &SimulationCardSettlementService{tr: tr}
}

// Create simulates the settlement of an authorization by a card acquirer.
// After a card
// authorization is created, the merchant will eventually send a settlement.
// This
// simulates that event, which may occur many days after the purchase in
// production. The amount settled can be different from the amount originally
// authorized, for example, when adding a tip to a restaurant bill.
func (s *SimulationCardSettlementService) Create(ctx context.Context, params domain.SimulationCardSettlementCreateParams) (*domain.Transaction, error) {
	return execute[domain.Transaction](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/card_settlements", Body: params})
}
