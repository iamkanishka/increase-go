package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationCardBalanceInquiryService groups every operation for the simulationcardbalanceinquiry resource. Access it
// through a Client (client.CardBalanceInquiries), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CardBalanceInquiries).
type SimulationCardBalanceInquiryService struct {
	tr ports.Transport
}

func newSimulationCardBalanceInquiryService(tr ports.Transport) *SimulationCardBalanceInquiryService {
	return &SimulationCardBalanceInquiryService{tr: tr}
}

// Create simulates a balance inquiry on a [Card](#cards).
func (s *SimulationCardBalanceInquiryService) Create(ctx context.Context, params domain.SimulationCardBalanceInquiryCreateParams) (*domain.CardPayment, error) {
	return execute[domain.CardPayment](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/card_balance_inquiries", Body: params})
}
