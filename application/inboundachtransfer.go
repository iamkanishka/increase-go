package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// InboundACHTransferService groups every operation for the inboundachtransfer resource. Access it
// through a Client (client.InboundACHTransfers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.InboundACHTransfers).
type InboundACHTransferService struct {
	tr ports.Transport
}

func newInboundACHTransferService(tr ports.Transport) *InboundACHTransferService {
	return &InboundACHTransferService{tr: tr}
}

// Get retrieve an Inbound ACH Transfer
func (s *InboundACHTransferService) Get(ctx context.Context, inboundACHTransferID string) (*domain.InboundACHTransfer, error) {
	return execute[domain.InboundACHTransfer](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("inbound_ach_transfers/%s", inboundACHTransferID)})
}

// List Inbound ACH Transfers
func (s *InboundACHTransferService) List(ctx context.Context, params domain.InboundACHTransferListParams) (*pagination.Page[domain.InboundACHTransfer], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *InboundACHTransferService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.InboundACHTransfer], error) {
	resp, err := execute[listEnvelope[domain.InboundACHTransfer]](ctx, s.tr, ports.Request{Method: "GET", Path: "inbound_ach_transfers", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.InboundACHTransfer], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.InboundACHTransfer across all pages, fetching each subsequent page
// only when the current one is exhausted.
func (s *InboundACHTransferService) ListAutoPaging(ctx context.Context, params domain.InboundACHTransferListParams) *pagination.Iterator[domain.InboundACHTransfer] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// NewNotificationOfChange create a notification of change for an Inbound ACH
// Transfer
func (s *InboundACHTransferService) NewNotificationOfChange(ctx context.Context, inboundACHTransferID string, params domain.InboundACHTransferNewNotificationOfChangeParams) (*domain.InboundACHTransfer, error) {
	return execute[domain.InboundACHTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("inbound_ach_transfers/%s/create_notification_of_change", inboundACHTransferID), Body: params})
}

// Decline an Inbound ACH Transfer
func (s *InboundACHTransferService) Decline(ctx context.Context, inboundACHTransferID string, params domain.InboundACHTransferDeclineParams) (*domain.InboundACHTransfer, error) {
	return execute[domain.InboundACHTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("inbound_ach_transfers/%s/decline", inboundACHTransferID), Body: params})
}

// TransferReturn return an Inbound ACH Transfer
func (s *InboundACHTransferService) TransferReturn(ctx context.Context, inboundACHTransferID string, params domain.InboundACHTransferTransferReturnParams) (*domain.InboundACHTransfer, error) {
	return execute[domain.InboundACHTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("inbound_ach_transfers/%s/transfer_return", inboundACHTransferID), Body: params})
}
