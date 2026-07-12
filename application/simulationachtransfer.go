package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationACHTransferService groups every operation for the simulationachtransfer resource. Access it
// through a Client (client.ACHTransfers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.ACHTransfers).
type SimulationACHTransferService struct {
	tr ports.Transport
}

func newSimulationACHTransferService(tr ports.Transport) *SimulationACHTransferService {
	return &SimulationACHTransferService{tr: tr}
}

// Acknowledge simulates the acknowledgement of an [ACH
// Transfer](#ach-transfers) by the
// Federal Reserve. This transfer must first have a `status` of `submitted`. In
// production, the Federal Reserve generally acknowledges submitted ACH files
// within 30 minutes. Since sandbox ACH Transfers are not submitted to the
// Federal
// Reserve, this endpoint allows you to skip that delay and add the
// acknowledgement
// subresource to the ACH Transfer.
func (s *SimulationACHTransferService) Acknowledge(ctx context.Context, achTransferID string) (*domain.ACHTransfer, error) {
	return execute[domain.ACHTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/ach_transfers/%s/acknowledge", achTransferID)})
}

// NewNotificationOfChange simulates receiving a Notification of Change for an
// [ACH Transfer](#ach-transfers).
func (s *SimulationACHTransferService) NewNotificationOfChange(ctx context.Context, achTransferID string, params domain.SimulationACHTransferNewNotificationOfChangeParams) (*domain.ACHTransfer, error) {
	return execute[domain.ACHTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/ach_transfers/%s/create_notification_of_change", achTransferID), Body: params})
}

// Return simulates the return of an [ACH Transfer](#ach-transfers) by the
// Federal Reserve
// due to an error condition. This will also create a Transaction to account
// for
// the returned funds. This transfer must first have a `status` of `submitted`.
func (s *SimulationACHTransferService) Return(ctx context.Context, achTransferID string, params domain.SimulationACHTransferReturnParams) (*domain.ACHTransfer, error) {
	return execute[domain.ACHTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/ach_transfers/%s/return", achTransferID), Body: params})
}

// Settle simulates the settlement of an [ACH Transfer](#ach-transfers) by the
// Federal
// Reserve. This transfer must first have a `status` of `pending_submission` or
// `submitted`. For convenience, if the transfer is in `status`:
// `pending_submission`, the simulation will also submit the transfer. Without
// this
// simulation the transfer will eventually settle on its own following the same
// Federal Reserve timeline as in production. Additionally, you can specify the
// behavior of the inbound funds hold that is created when the ACH Transfer is
// settled. If no behavior is specified, the inbound funds hold will be
// released
// immediately in order for the funds to be available for use.
func (s *SimulationACHTransferService) Settle(ctx context.Context, achTransferID string, params domain.SimulationACHTransferSettleParams) (*domain.ACHTransfer, error) {
	return execute[domain.ACHTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/ach_transfers/%s/settle", achTransferID), Body: params})
}

// Submit simulates the submission of an [ACH Transfer](#ach-transfers) to the
// Federal
// Reserve. This transfer must first have a `status` of `pending_approval` or
// `pending_submission`. In production, Increase submits ACH Transfers to the
// Federal Reserve three times per day on weekdays. Since sandbox ACH Transfers
// are
// not submitted to the Federal Reserve, this endpoint allows you to skip that
// delay and transition the ACH Transfer to a status of `submitted`.
func (s *SimulationACHTransferService) Submit(ctx context.Context, achTransferID string) (*domain.ACHTransfer, error) {
	return execute[domain.ACHTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/ach_transfers/%s/submit", achTransferID)})
}
