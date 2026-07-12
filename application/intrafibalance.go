package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// IntrafiBalanceService groups every operation for the intrafibalance resource. Access it
// through a Client (client.IntrafiBalances), or through the parent Simulations
// service for simulation-only resources (client.Simulations.IntrafiBalances).
type IntrafiBalanceService struct {
	tr ports.Transport
}

func newIntrafiBalanceService(tr ports.Transport) *IntrafiBalanceService {
	return &IntrafiBalanceService{tr: tr}
}

// IntrafiBalance returns the IntraFi balance for the given account. IntraFi
// may sweep funds to
// multiple banks. This endpoint will include both the total balance and the
// amount
// swept to each institution.
func (s *IntrafiBalanceService) IntrafiBalance(ctx context.Context, accountID string) (*domain.IntrafiBalance, error) {
	return execute[domain.IntrafiBalance](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("accounts/%s/intrafi_balance", accountID)})
}
