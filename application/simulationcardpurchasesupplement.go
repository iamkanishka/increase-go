package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationCardPurchaseSupplementService groups every operation for the simulationcardpurchasesupplement resource. Access it
// through a Client (client.CardPurchaseSupplements), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CardPurchaseSupplements).
type SimulationCardPurchaseSupplementService struct {
	tr ports.Transport
}

func newSimulationCardPurchaseSupplementService(tr ports.Transport) *SimulationCardPurchaseSupplementService {
	return &SimulationCardPurchaseSupplementService{tr: tr}
}

// Create simulates the creation of a Card Purchase Supplement (Level 3 data)
// for a card
// settlement. This happens asynchronously in production when Visa sends
// enhanced
// transaction data about a purchase.
func (s *SimulationCardPurchaseSupplementService) Create(ctx context.Context, params domain.SimulationCardPurchaseSupplementCreateParams) (*domain.CardPurchaseSupplement, error) {
	return execute[domain.CardPurchaseSupplement](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/card_purchase_supplements", Body: params})
}
