package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// CheckTransferService groups every operation for the checktransfer resource. Access it
// through a Client (client.CheckTransfers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CheckTransfers).
type CheckTransferService struct {
	tr ports.Transport
}

func newCheckTransferService(tr ports.Transport) *CheckTransferService {
	return &CheckTransferService{tr: tr}
}

// Create a Check Transfer
func (s *CheckTransferService) Create(ctx context.Context, params domain.CheckTransferCreateParams) (*domain.CheckTransfer, error) {
	return execute[domain.CheckTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: "check_transfers", Body: params})
}

// Get retrieve a Check Transfer
func (s *CheckTransferService) Get(ctx context.Context, checkTransferID string) (*domain.CheckTransfer, error) {
	return execute[domain.CheckTransfer](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("check_transfers/%s", checkTransferID)})
}

// List Check Transfers
func (s *CheckTransferService) List(ctx context.Context, params domain.CheckTransferListParams) (*pagination.Page[domain.CheckTransfer], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *CheckTransferService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.CheckTransfer], error) {
	resp, err := execute[listEnvelope[domain.CheckTransfer]](ctx, s.tr, ports.Request{Method: "GET", Path: "check_transfers", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.CheckTransfer], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every domain.CheckTransfer
// across all pages, fetching each subsequent page only when the current one is
// exhausted.
func (s *CheckTransferService) ListAutoPaging(ctx context.Context, params domain.CheckTransferListParams) *pagination.Iterator[domain.CheckTransfer] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Approve a Check Transfer
func (s *CheckTransferService) Approve(ctx context.Context, checkTransferID string) (*domain.CheckTransfer, error) {
	return execute[domain.CheckTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("check_transfers/%s/approve", checkTransferID)})
}

// Cancel a Check Transfer with the `pending_approval` status. See
// [Transfer Approvals](/documentation/transfer-approvals) for more
// information.
func (s *CheckTransferService) Cancel(ctx context.Context, checkTransferID string) (*domain.CheckTransfer, error) {
	return execute[domain.CheckTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("check_transfers/%s/cancel", checkTransferID)})
}

// StopPayment stop payment on a Check Transfer
func (s *CheckTransferService) StopPayment(ctx context.Context, checkTransferID string, params domain.CheckTransferStopPaymentParams) (*domain.CheckTransfer, error) {
	return execute[domain.CheckTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("check_transfers/%s/stop_payment", checkTransferID), Body: params})
}
