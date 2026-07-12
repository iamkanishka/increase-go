package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationPendingTransactionService groups every operation for the simulationpendingtransaction resource. Access it
// through a Client (client.PendingTransactions), or through the parent Simulations
// service for simulation-only resources (client.Simulations.PendingTransactions).
type SimulationPendingTransactionService struct {
	tr ports.Transport
}

func newSimulationPendingTransactionService(tr ports.Transport) *SimulationPendingTransactionService {
	return &SimulationPendingTransactionService{tr: tr}
}

// ReleaseInboundFundsHold this endpoint simulates immediately releasing an
// Inbound Funds Hold, which might
// be created as a result of, for example, an ACH debit.
func (s *SimulationPendingTransactionService) ReleaseInboundFundsHold(ctx context.Context, pendingTransactionID string) (*domain.PendingTransaction, error) {
	return execute[domain.PendingTransaction](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/pending_transactions/%s/release_inbound_funds_hold", pendingTransactionID)})
}
