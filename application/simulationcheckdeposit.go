package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationCheckDepositService groups every operation for the simulationcheckdeposit resource. Access it
// through a Client (client.CheckDeposits), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CheckDeposits).
type SimulationCheckDepositService struct {
	tr ports.Transport
}

func newSimulationCheckDepositService(tr ports.Transport) *SimulationCheckDepositService {
	return &SimulationCheckDepositService{tr: tr}
}

// Adjustment simulates the creation of a
// [Check Deposit Adjustment](#check-deposit-adjustments) on a
// [Check Deposit](#check-deposits). This Check Deposit must first have a
// `status`
// of `submitted`.
func (s *SimulationCheckDepositService) Adjustment(ctx context.Context, checkDepositID string, params domain.SimulationCheckDepositAdjustmentParams) (*domain.CheckDeposit, error) {
	return execute[domain.CheckDeposit](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/check_deposits/%s/adjustment", checkDepositID), Body: params})
}

// Reject simulates the rejection of a [Check Deposit](#check-deposits) by
// Increase due to
// factors like poor image quality. This Check Deposit must first have a
// `status`
// of `pending`.
func (s *SimulationCheckDepositService) Reject(ctx context.Context, checkDepositID string) (*domain.CheckDeposit, error) {
	return execute[domain.CheckDeposit](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/check_deposits/%s/reject", checkDepositID)})
}

// Return simulates the return of a [Check Deposit](#check-deposits). This
// Check Deposit
// must first have a `status` of `submitted`.
func (s *SimulationCheckDepositService) Return(ctx context.Context, checkDepositID string) (*domain.CheckDeposit, error) {
	return execute[domain.CheckDeposit](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/check_deposits/%s/return", checkDepositID)})
}

// Submit simulates the submission of a [Check Deposit](#check-deposits) to the
// Federal
// Reserve. This Check Deposit must first have a `status` of `pending`.
func (s *SimulationCheckDepositService) Submit(ctx context.Context, checkDepositID string, params domain.SimulationCheckDepositSubmitParams) (*domain.CheckDeposit, error) {
	return execute[domain.CheckDeposit](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/check_deposits/%s/submit", checkDepositID), Body: params})
}
