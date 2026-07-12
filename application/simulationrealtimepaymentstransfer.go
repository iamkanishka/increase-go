package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationRealTimePaymentsTransferService groups every operation for the simulationrealtimepaymentstransfer resource. Access it
// through a Client (client.RealTimePaymentsTransfers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.RealTimePaymentsTransfers).
type SimulationRealTimePaymentsTransferService struct {
	tr ports.Transport
}

func newSimulationRealTimePaymentsTransferService(tr ports.Transport) *SimulationRealTimePaymentsTransferService {
	return &SimulationRealTimePaymentsTransferService{tr: tr}
}

// Complete simulates submission of a
// [Real-Time Payments Transfer](#real-time-payments-transfers) and handling
// the
// response from the destination financial institution. This transfer must
// first
// have a `status` of `pending_submission`.
func (s *SimulationRealTimePaymentsTransferService) Complete(ctx context.Context, realTimePaymentsTransferID string, params domain.SimulationRealTimePaymentsTransferCompleteParams) (*domain.RealTimePaymentsTransfer, error) {
	return execute[domain.RealTimePaymentsTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/real_time_payments_transfers/%s/complete", realTimePaymentsTransferID), Body: params})
}
