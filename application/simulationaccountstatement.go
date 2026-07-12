package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationAccountStatementService groups every operation for the simulationaccountstatement resource. Access it
// through a Client (client.AccountStatements), or through the parent Simulations
// service for simulation-only resources (client.Simulations.AccountStatements).
type SimulationAccountStatementService struct {
	tr ports.Transport
}

func newSimulationAccountStatementService(tr ports.Transport) *SimulationAccountStatementService {
	return &SimulationAccountStatementService{tr: tr}
}

// Create simulates an [Account Statement](#account-statements) being created
// for an
// account. In production, Account Statements are generated once per month.
func (s *SimulationAccountStatementService) Create(ctx context.Context, params domain.SimulationAccountStatementCreateParams) (*domain.AccountStatement, error) {
	return execute[domain.AccountStatement](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/account_statements", Body: params})
}
