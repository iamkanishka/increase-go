package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationInboundRealTimePaymentsTransferService groups every operation for the simulationinboundrealtimepaymentstransfer resource. Access it
// through a Client (client.InboundRealTimePaymentsTransfers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.InboundRealTimePaymentsTransfers).
type SimulationInboundRealTimePaymentsTransferService struct {
	tr ports.Transport
}

func newSimulationInboundRealTimePaymentsTransferService(tr ports.Transport) *SimulationInboundRealTimePaymentsTransferService {
	return &SimulationInboundRealTimePaymentsTransferService{tr: tr}
}

// Create simulates an
// [Inbound Real-Time Payments Transfer](#inbound-real-time-payments-transfers)
// to
// your account. Real-Time Payments are a beta feature.
func (s *SimulationInboundRealTimePaymentsTransferService) Create(ctx context.Context, params domain.SimulationInboundRealTimePaymentsTransferCreateParams) (*domain.InboundRealTimePaymentsTransfer, error) {
	return execute[domain.InboundRealTimePaymentsTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/inbound_real_time_payments_transfers", Body: params})
}
