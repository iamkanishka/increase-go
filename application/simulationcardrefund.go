package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationCardRefundService groups every operation for the simulationcardrefund resource. Access it
// through a Client (client.CardRefunds), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CardRefunds).
type SimulationCardRefundService struct {
	tr ports.Transport
}

func newSimulationCardRefundService(tr ports.Transport) *SimulationCardRefundService {
	return &SimulationCardRefundService{tr: tr}
}

// Create simulates refunding a card transaction. The full value of the
// original sandbox
// transaction is refunded.
func (s *SimulationCardRefundService) Create(ctx context.Context, params domain.SimulationCardRefundCreateParams) (*domain.Transaction, error) {
	return execute[domain.Transaction](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/card_refunds", Body: params})
}
