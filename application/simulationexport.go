package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationExportService groups every operation for the simulationexport resource. Access it
// through a Client (client.Exports), or through the parent Simulations
// service for simulation-only resources (client.Simulations.Exports).
type SimulationExportService struct {
	tr ports.Transport
}

func newSimulationExportService(tr ports.Transport) *SimulationExportService {
	return &SimulationExportService{tr: tr}
}

// Create many exports are created by you via POST /exports or in the
// Dashboard. Some
// exports are created automatically by Increase. For example, tax documents
// are
// published once a year. In sandbox, you can trigger the arrival of an export
// that
// would normally only be created automatically via this simulation.
func (s *SimulationExportService) Create(ctx context.Context, params domain.SimulationExportCreateParams) (*domain.Export, error) {
	return execute[domain.Export](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/exports", Body: params})
}
