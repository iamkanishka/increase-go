package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// InboundCheckDepositService groups every operation for the inboundcheckdeposit resource. Access it
// through a Client (client.InboundCheckDeposits), or through the parent Simulations
// service for simulation-only resources (client.Simulations.InboundCheckDeposits).
type InboundCheckDepositService struct {
	tr ports.Transport
}

func newInboundCheckDepositService(tr ports.Transport) *InboundCheckDepositService {
	return &InboundCheckDepositService{tr: tr}
}

// Get retrieve an Inbound Check Deposit
func (s *InboundCheckDepositService) Get(ctx context.Context, inboundCheckDepositID string) (*domain.InboundCheckDeposit, error) {
	return execute[domain.InboundCheckDeposit](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("inbound_check_deposits/%s", inboundCheckDepositID)})
}

// List Inbound Check Deposits
func (s *InboundCheckDepositService) List(ctx context.Context, params domain.InboundCheckDepositListParams) (*pagination.Page[domain.InboundCheckDeposit], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *InboundCheckDepositService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.InboundCheckDeposit], error) {
	resp, err := execute[listEnvelope[domain.InboundCheckDeposit]](ctx, s.tr, ports.Request{Method: "GET", Path: "inbound_check_deposits", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.InboundCheckDeposit], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.InboundCheckDeposit across all pages, fetching each subsequent page
// only when the current one is exhausted.
func (s *InboundCheckDepositService) ListAutoPaging(ctx context.Context, params domain.InboundCheckDepositListParams) *pagination.Iterator[domain.InboundCheckDeposit] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Decline an Inbound Check Deposit
func (s *InboundCheckDepositService) Decline(ctx context.Context, inboundCheckDepositID string) (*domain.InboundCheckDeposit, error) {
	return execute[domain.InboundCheckDeposit](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("inbound_check_deposits/%s/decline", inboundCheckDepositID)})
}

// Return an Inbound Check Deposit
func (s *InboundCheckDepositService) Return(ctx context.Context, inboundCheckDepositID string, params domain.InboundCheckDepositReturnParams) (*domain.InboundCheckDeposit, error) {
	return execute[domain.InboundCheckDeposit](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("inbound_check_deposits/%s/return", inboundCheckDepositID), Body: params})
}
