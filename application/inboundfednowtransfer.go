package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// InboundFednowTransferService groups every operation for the inboundfednowtransfer resource. Access it
// through a Client (client.InboundFednowTransfers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.InboundFednowTransfers).
type InboundFednowTransferService struct {
	tr ports.Transport
}

func newInboundFednowTransferService(tr ports.Transport) *InboundFednowTransferService {
	return &InboundFednowTransferService{tr: tr}
}

// Get retrieve an Inbound FedNow Transfer
func (s *InboundFednowTransferService) Get(ctx context.Context, inboundFednowTransferID string) (*domain.InboundFednowTransfer, error) {
	return execute[domain.InboundFednowTransfer](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("inbound_fednow_transfers/%s", inboundFednowTransferID)})
}

// List Inbound FedNow Transfers
func (s *InboundFednowTransferService) List(ctx context.Context, params domain.InboundFednowTransferListParams) (*pagination.Page[domain.InboundFednowTransfer], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *InboundFednowTransferService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.InboundFednowTransfer], error) {
	resp, err := execute[listEnvelope[domain.InboundFednowTransfer]](ctx, s.tr, ports.Request{Method: "GET", Path: "inbound_fednow_transfers", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.InboundFednowTransfer], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.InboundFednowTransfer across all pages, fetching each subsequent page
// only when the current one is exhausted.
func (s *InboundFednowTransferService) ListAutoPaging(ctx context.Context, params domain.InboundFednowTransferListParams) *pagination.Iterator[domain.InboundFednowTransfer] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
