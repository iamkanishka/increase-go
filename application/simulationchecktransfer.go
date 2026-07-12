package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationCheckTransferService groups every operation for the simulationchecktransfer resource. Access it
// through a Client (client.CheckTransfers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CheckTransfers).
type SimulationCheckTransferService struct {
	tr ports.Transport
}

func newSimulationCheckTransferService(tr ports.Transport) *SimulationCheckTransferService {
	return &SimulationCheckTransferService{tr: tr}
}

// Mail simulates the mailing of a [Check Transfer](#check-transfers), which
// happens
// periodically throughout the day in production but can be sped up in sandbox.
// This transfer must first have a `status` of `pending_approval` or
// `pending_submission`.
func (s *SimulationCheckTransferService) Mail(ctx context.Context, checkTransferID string) (*domain.CheckTransfer, error) {
	return execute[domain.CheckTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/check_transfers/%s/mail", checkTransferID)})
}
