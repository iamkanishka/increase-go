package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationAccountRevenuePaymentService groups every operation for the simulationaccountrevenuepayment resource. Access it
// through a Client (client.AccountRevenuePayments), or through the parent Simulations
// service for simulation-only resources (client.Simulations.AccountRevenuePayments).
type SimulationAccountRevenuePaymentService struct {
	tr ports.Transport
}

func newSimulationAccountRevenuePaymentService(tr ports.Transport) *SimulationAccountRevenuePaymentService {
	return &SimulationAccountRevenuePaymentService{tr: tr}
}

// Create simulates an account revenue payment to your account. In production,
// this
// happens automatically on the first of each month.
func (s *SimulationAccountRevenuePaymentService) Create(ctx context.Context, params domain.SimulationAccountRevenuePaymentCreateParams) (*domain.Transaction, error) {
	return execute[domain.Transaction](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/account_revenue_payments", Body: params})
}
