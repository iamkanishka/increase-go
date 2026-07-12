package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationInboundMailItemService groups every operation for the simulationinboundmailitem resource. Access it
// through a Client (client.InboundMailItems), or through the parent Simulations
// service for simulation-only resources (client.Simulations.InboundMailItems).
type SimulationInboundMailItemService struct {
	tr ports.Transport
}

func newSimulationInboundMailItemService(tr ports.Transport) *SimulationInboundMailItemService {
	return &SimulationInboundMailItemService{tr: tr}
}

// Create simulates an Inbound Mail Item to one of your Lockbox Addresses or
// Lockbox
// Recipients, as if someone had mailed a physical check. Increase
// automatically
// deposits a check mailed to a Lockbox Recipient into the recipient's Account.
// A
// check mailed to a Lockbox Address must be deposited or ignored with the
// [Action an Inbound Mail Item](#inbound-mail-items) endpoint.
func (s *SimulationInboundMailItemService) Create(ctx context.Context, params domain.SimulationInboundMailItemCreateParams) (*domain.InboundMailItem, error) {
	return execute[domain.InboundMailItem](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/inbound_mail_items", Body: params})
}
