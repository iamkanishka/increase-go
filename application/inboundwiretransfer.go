package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// InboundWireTransferService groups every operation for the inboundwiretransfer resource. Access it
// through a Client (client.InboundWireTransfers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.InboundWireTransfers).
type InboundWireTransferService struct {
	tr ports.Transport
}

func newInboundWireTransferService(tr ports.Transport) *InboundWireTransferService {
	return &InboundWireTransferService{tr: tr}
}

// Get retrieve an Inbound Wire Transfer
func (s *InboundWireTransferService) Get(ctx context.Context, inboundWireTransferID string) (*domain.InboundWireTransfer, error) {
	return execute[domain.InboundWireTransfer](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("inbound_wire_transfers/%s", inboundWireTransferID)})
}

// List Inbound Wire Transfers
func (s *InboundWireTransferService) List(ctx context.Context, params domain.InboundWireTransferListParams) (*pagination.Page[domain.InboundWireTransfer], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *InboundWireTransferService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.InboundWireTransfer], error) {
	resp, err := execute[listEnvelope[domain.InboundWireTransfer]](ctx, s.tr, ports.Request{Method: "GET", Path: "inbound_wire_transfers", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.InboundWireTransfer], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.InboundWireTransfer across all pages, fetching each subsequent page
// only when the current one is exhausted.
func (s *InboundWireTransferService) ListAutoPaging(ctx context.Context, params domain.InboundWireTransferListParams) *pagination.Iterator[domain.InboundWireTransfer] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Reverse an Inbound Wire Transfer
func (s *InboundWireTransferService) Reverse(ctx context.Context, inboundWireTransferID string, params domain.InboundWireTransferReverseParams) (*domain.InboundWireTransfer, error) {
	return execute[domain.InboundWireTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("inbound_wire_transfers/%s/reverse", inboundWireTransferID), Body: params})
}
