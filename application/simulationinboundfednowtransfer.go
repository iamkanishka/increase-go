package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationInboundFednowTransferService groups every operation for the simulationinboundfednowtransfer resource. Access it
// through a Client (client.InboundFednowTransfers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.InboundFednowTransfers).
type SimulationInboundFednowTransferService struct {
	tr ports.Transport
}

func newSimulationInboundFednowTransferService(tr ports.Transport) *SimulationInboundFednowTransferService {
	return &SimulationInboundFednowTransferService{tr: tr}
}

// Create simulates an [Inbound FedNow Transfer](#inbound-fednow-transfers) to
// your
// account.
func (s *SimulationInboundFednowTransferService) Create(ctx context.Context, params domain.SimulationInboundFednowTransferCreateParams) (*domain.InboundFednowTransfer, error) {
	return execute[domain.InboundFednowTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/inbound_fednow_transfers", Body: params})
}
