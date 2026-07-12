package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationProgramService groups every operation for the simulationprogram resource. Access it
// through a Client (client.Programs), or through the parent Simulations
// service for simulation-only resources (client.Simulations.Programs).
type SimulationProgramService struct {
	tr ports.Transport
}

func newSimulationProgramService(tr ports.Transport) *SimulationProgramService {
	return &SimulationProgramService{tr: tr}
}

// Create simulates a [Program](#programs) being created in your group. By
// default, your
// group has one program called Commercial Banking. Note that when your group
// operates more than one program, `program_id` is a required field when
// creating
// accounts.
func (s *SimulationProgramService) Create(ctx context.Context, params domain.SimulationProgramCreateParams) (*domain.Program, error) {
	return execute[domain.Program](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/programs", Body: params})
}
