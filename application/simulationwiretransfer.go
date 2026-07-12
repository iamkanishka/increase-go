package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationWireTransferService groups every operation for the simulationwiretransfer resource. Access it
// through a Client (client.WireTransfers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.WireTransfers).
type SimulationWireTransferService struct {
	tr ports.Transport
}

func newSimulationWireTransferService(tr ports.Transport) *SimulationWireTransferService {
	return &SimulationWireTransferService{tr: tr}
}

// Reverse simulates the reversal of a [Wire Transfer](#wire-transfers) by the
// Federal
// Reserve due to error conditions. This will also create a
// [Transaction](#transaction) to account for the returned funds. This Wire
// Transfer must first have a `status` of `complete`.
func (s *SimulationWireTransferService) Reverse(ctx context.Context, wireTransferID string) (*domain.WireTransfer, error) {
	return execute[domain.WireTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/wire_transfers/%s/reverse", wireTransferID)})
}

// Submit simulates the submission of a [Wire Transfer](#wire-transfers) to the
// Federal
// Reserve. This transfer must first have a `status` of `pending_approval` or
// `pending_creating`.
func (s *SimulationWireTransferService) Submit(ctx context.Context, wireTransferID string) (*domain.WireTransfer, error) {
	return execute[domain.WireTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/wire_transfers/%s/submit", wireTransferID)})
}
