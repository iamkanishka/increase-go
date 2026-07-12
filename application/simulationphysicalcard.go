package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationPhysicalCardService groups every operation for the simulationphysicalcard resource. Access it
// through a Client (client.PhysicalCards), or through the parent Simulations
// service for simulation-only resources (client.Simulations.PhysicalCards).
type SimulationPhysicalCardService struct {
	tr ports.Transport
}

func newSimulationPhysicalCardService(tr ports.Transport) *SimulationPhysicalCardService {
	return &SimulationPhysicalCardService{tr: tr}
}

// Create this endpoint allows you to simulate receiving a tracking update for
// a Physical
// Card, to simulate the progress of a shipment.
func (s *SimulationPhysicalCardService) Create(ctx context.Context, physicalCardID string, params domain.SimulationPhysicalCardCreateParams) (*domain.PhysicalCard, error) {
	return execute[domain.PhysicalCard](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/physical_cards/%s/tracking_updates", physicalCardID), Body: params})
}

// AdvanceShipment this endpoint allows you to simulate advancing the shipment
// status of a Physical
// Card, to simulate e.g., that a physical card was attempted shipped but then
// failed delivery.
func (s *SimulationPhysicalCardService) AdvanceShipment(ctx context.Context, physicalCardID string, params domain.SimulationPhysicalCardAdvanceShipmentParams) (*domain.PhysicalCard, error) {
	return execute[domain.PhysicalCard](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/physical_cards/%s/advance_shipment", physicalCardID), Body: params})
}
