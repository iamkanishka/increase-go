package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationInboundWireDrawdownRequestService groups every operation for the simulationinboundwiredrawdownrequest resource. Access it
// through a Client (client.InboundWireDrawdownRequests), or through the parent Simulations
// service for simulation-only resources (client.Simulations.InboundWireDrawdownRequests).
type SimulationInboundWireDrawdownRequestService struct {
	tr ports.Transport
}

func newSimulationInboundWireDrawdownRequestService(tr ports.Transport) *SimulationInboundWireDrawdownRequestService {
	return &SimulationInboundWireDrawdownRequestService{tr: tr}
}

// Create simulates receiving an
// [Inbound Wire Drawdown Request](#inbound-wire-drawdown-requests).
func (s *SimulationInboundWireDrawdownRequestService) Create(ctx context.Context, params domain.SimulationInboundWireDrawdownRequestCreateParams) (*domain.InboundWireDrawdownRequest, error) {
	return execute[domain.InboundWireDrawdownRequest](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/inbound_wire_drawdown_requests", Body: params})
}
