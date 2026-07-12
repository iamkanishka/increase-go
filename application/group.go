package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// GroupService groups every operation for the group resource. Access it
// through a Client (client.Groups), or through the parent Simulations
// service for simulation-only resources (client.Simulations.Groups).
type GroupService struct {
	tr ports.Transport
}

func newGroupService(tr ports.Transport) *GroupService {
	return &GroupService{tr: tr}
}

// Get returns details for the currently authenticated Group.
func (s *GroupService) Get(ctx context.Context) (*domain.Group, error) {
	return execute[domain.Group](ctx, s.tr, ports.Request{Method: "GET", Path: "groups/current"})
}
