package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationEntityService groups every operation for the simulationentity resource. Access it
// through a Client (client.Entities), or through the parent Simulations
// service for simulation-only resources (client.Simulations.Entities).
type SimulationEntityService struct {
	tr ports.Transport
}

func newSimulationEntityService(tr ports.Transport) *SimulationEntityService {
	return &SimulationEntityService{tr: tr}
}

// UpdateValidation simulate updates to an
// [Entity's validation](/documentation/api/entities#entity-object.validation).
// In
// production, Know Your Customer validations
// [run automatically](/documentation/entity-validation#entity-validation) for
// eligible programs. While developing, use this API to simulate issues with
// information submissions.
func (s *SimulationEntityService) UpdateValidation(ctx context.Context, entityID string, params domain.SimulationEntityUpdateValidationParams) (*domain.Entity, error) {
	return execute[domain.Entity](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/entities/%s/update_validation", entityID), Body: params})
}
