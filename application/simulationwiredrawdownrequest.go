package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationWireDrawdownRequestService groups every operation for the simulationwiredrawdownrequest resource. Access it
// through a Client (client.WireDrawdownRequests), or through the parent Simulations
// service for simulation-only resources (client.Simulations.WireDrawdownRequests).
type SimulationWireDrawdownRequestService struct {
	tr ports.Transport
}

func newSimulationWireDrawdownRequestService(tr ports.Transport) *SimulationWireDrawdownRequestService {
	return &SimulationWireDrawdownRequestService{tr: tr}
}

// Refuse simulates a Wire Drawdown Request being refused by the debtor.
func (s *SimulationWireDrawdownRequestService) Refuse(ctx context.Context, wireDrawdownRequestID string) (*domain.WireDrawdownRequest, error) {
	return execute[domain.WireDrawdownRequest](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/wire_drawdown_requests/%s/refuse", wireDrawdownRequestID)})
}

// Submit simulates a Wire Drawdown Request being submitted to Fedwire.
func (s *SimulationWireDrawdownRequestService) Submit(ctx context.Context, wireDrawdownRequestID string) (*domain.WireDrawdownRequest, error) {
	return execute[domain.WireDrawdownRequest](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/wire_drawdown_requests/%s/submit", wireDrawdownRequestID)})
}
