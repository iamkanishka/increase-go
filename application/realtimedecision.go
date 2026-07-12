package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// RealTimeDecisionService groups every operation for the realtimedecision resource. Access it
// through a Client (client.RealTimeDecisions), or through the parent Simulations
// service for simulation-only resources (client.Simulations.RealTimeDecisions).
type RealTimeDecisionService struct {
	tr ports.Transport
}

func newRealTimeDecisionService(tr ports.Transport) *RealTimeDecisionService {
	return &RealTimeDecisionService{tr: tr}
}

// Get retrieve a Real-Time Decision
func (s *RealTimeDecisionService) Get(ctx context.Context, realTimeDecisionID string) (*domain.RealTimeDecision, error) {
	return execute[domain.RealTimeDecision](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("real_time_decisions/%s", realTimeDecisionID)})
}

// Action a Real-Time Decision
func (s *RealTimeDecisionService) Action(ctx context.Context, realTimeDecisionID string, params domain.RealTimeDecisionActionParams) (*domain.RealTimeDecision, error) {
	return execute[domain.RealTimeDecision](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("real_time_decisions/%s/action", realTimeDecisionID), Body: params})
}
