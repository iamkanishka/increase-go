package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationCardDisputeService groups every operation for the simulationcarddispute resource. Access it
// through a Client (client.CardDisputes), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CardDisputes).
type SimulationCardDisputeService struct {
	tr ports.Transport
}

func newSimulationCardDisputeService(tr ports.Transport) *SimulationCardDisputeService {
	return &SimulationCardDisputeService{tr: tr}
}

// Action after a [Card Dispute](#card-disputes) is created in production, the
// dispute
// will initially be in a `pending_user_submission_reviewing` state. Since no
// review or further action happens in sandbox, this endpoint simulates moving
// a
// Card Dispute through its various states.
func (s *SimulationCardDisputeService) Action(ctx context.Context, cardDisputeID string, params domain.SimulationCardDisputeActionParams) (*domain.CardDispute, error) {
	return execute[domain.CardDispute](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/card_disputes/%s/action", cardDisputeID), Body: params})
}
