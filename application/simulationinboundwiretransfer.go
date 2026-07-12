package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationInboundWireTransferService groups every operation for the simulationinboundwiretransfer resource. Access it
// through a Client (client.InboundWireTransfers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.InboundWireTransfers).
type SimulationInboundWireTransferService struct {
	tr ports.Transport
}

func newSimulationInboundWireTransferService(tr ports.Transport) *SimulationInboundWireTransferService {
	return &SimulationInboundWireTransferService{tr: tr}
}

// Create simulates an [Inbound Wire Transfer](#inbound-wire-transfers) to your
// account.
func (s *SimulationInboundWireTransferService) Create(ctx context.Context, params domain.SimulationInboundWireTransferCreateParams) (*domain.InboundWireTransfer, error) {
	return execute[domain.InboundWireTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/inbound_wire_transfers", Body: params})
}
