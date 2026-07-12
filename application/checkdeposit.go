package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// CheckDepositService groups every operation for the checkdeposit resource. Access it
// through a Client (client.CheckDeposits), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CheckDeposits).
type CheckDepositService struct {
	tr ports.Transport
}

func newCheckDepositService(tr ports.Transport) *CheckDepositService {
	return &CheckDepositService{tr: tr}
}

// Create a Check Deposit
func (s *CheckDepositService) Create(ctx context.Context, params domain.CheckDepositCreateParams) (*domain.CheckDeposit, error) {
	return execute[domain.CheckDeposit](ctx, s.tr, ports.Request{Method: "POST", Path: "check_deposits", Body: params})
}

// Get retrieve a Check Deposit
func (s *CheckDepositService) Get(ctx context.Context, checkDepositID string) (*domain.CheckDeposit, error) {
	return execute[domain.CheckDeposit](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("check_deposits/%s", checkDepositID)})
}

// List Check Deposits
func (s *CheckDepositService) List(ctx context.Context, params domain.CheckDepositListParams) (*pagination.Page[domain.CheckDeposit], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *CheckDepositService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.CheckDeposit], error) {
	resp, err := execute[listEnvelope[domain.CheckDeposit]](ctx, s.tr, ports.Request{Method: "GET", Path: "check_deposits", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.CheckDeposit], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every domain.CheckDeposit
// across all pages, fetching each subsequent page only when the current one is
// exhausted.
func (s *CheckDepositService) ListAutoPaging(ctx context.Context, params domain.CheckDepositListParams) *pagination.Iterator[domain.CheckDeposit] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
