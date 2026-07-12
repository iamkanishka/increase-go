package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationInboundCheckDepositService groups every operation for the simulationinboundcheckdeposit resource. Access it
// through a Client (client.InboundCheckDeposits), or through the parent Simulations
// service for simulation-only resources (client.Simulations.InboundCheckDeposits).
type SimulationInboundCheckDepositService struct {
	tr ports.Transport
}

func newSimulationInboundCheckDepositService(tr ports.Transport) *SimulationInboundCheckDepositService {
	return &SimulationInboundCheckDepositService{tr: tr}
}

// Create simulates an Inbound Check Deposit against your account. This
// imitates someone
// depositing a check at their bank that was issued from your account. It may
// or
// may not be associated with a Check Transfer. Increase will evaluate the
// Inbound
// Check Deposit as we would in production and either create a Transaction or a
// Declined Transaction as a result. You can inspect the resulting Inbound
// Check
// Deposit object to see the result.
func (s *SimulationInboundCheckDepositService) Create(ctx context.Context, params domain.SimulationInboundCheckDepositCreateParams) (*domain.InboundCheckDeposit, error) {
	return execute[domain.InboundCheckDeposit](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/inbound_check_deposits", Body: params})
}

// Adjustment simulates an adjustment on an Inbound Check Deposit. The Inbound
// Check Deposit
// must have a `status` of `accepted`.
func (s *SimulationInboundCheckDepositService) Adjustment(ctx context.Context, inboundCheckDepositID string, params domain.SimulationInboundCheckDepositAdjustmentParams) (*domain.InboundCheckDeposit, error) {
	return execute[domain.InboundCheckDeposit](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/inbound_check_deposits/%s/adjustment", inboundCheckDepositID), Body: params})
}
