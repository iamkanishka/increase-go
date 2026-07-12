package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationInterestPaymentService groups every operation for the simulationinterestpayment resource. Access it
// through a Client (client.InterestPayments), or through the parent Simulations
// service for simulation-only resources (client.Simulations.InterestPayments).
type SimulationInterestPaymentService struct {
	tr ports.Transport
}

func newSimulationInterestPaymentService(tr ports.Transport) *SimulationInterestPaymentService {
	return &SimulationInterestPaymentService{tr: tr}
}

// Create simulates an interest payment to your account. In production, this
// happens
// automatically on the first of each month.
func (s *SimulationInterestPaymentService) Create(ctx context.Context, params domain.SimulationInterestPaymentCreateParams) (*domain.Transaction, error) {
	return execute[domain.Transaction](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/interest_payments", Body: params})
}
