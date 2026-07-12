package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// CardPushTransferService groups every operation for the cardpushtransfer resource. Access it
// through a Client (client.CardPushTransfers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CardPushTransfers).
type CardPushTransferService struct {
	tr ports.Transport
}

func newCardPushTransferService(tr ports.Transport) *CardPushTransferService {
	return &CardPushTransferService{tr: tr}
}

// Create a Card Push Transfer
func (s *CardPushTransferService) Create(ctx context.Context, params domain.CardPushTransferCreateParams) (*domain.CardPushTransfer, error) {
	return execute[domain.CardPushTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: "card_push_transfers", Body: params})
}

// Get retrieve a Card Push Transfer
func (s *CardPushTransferService) Get(ctx context.Context, cardPushTransferID string) (*domain.CardPushTransfer, error) {
	return execute[domain.CardPushTransfer](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("card_push_transfers/%s", cardPushTransferID)})
}

// List Card Push Transfers
func (s *CardPushTransferService) List(ctx context.Context, params domain.CardPushTransferListParams) (*pagination.Page[domain.CardPushTransfer], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *CardPushTransferService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.CardPushTransfer], error) {
	resp, err := execute[listEnvelope[domain.CardPushTransfer]](ctx, s.tr, ports.Request{Method: "GET", Path: "card_push_transfers", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.CardPushTransfer], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.CardPushTransfer across all pages, fetching each subsequent page only
// when the current one is exhausted.
func (s *CardPushTransferService) ListAutoPaging(ctx context.Context, params domain.CardPushTransferListParams) *pagination.Iterator[domain.CardPushTransfer] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Approve approves a Card Push Transfer in a pending_approval state.
func (s *CardPushTransferService) Approve(ctx context.Context, cardPushTransferID string) (*domain.CardPushTransfer, error) {
	return execute[domain.CardPushTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("card_push_transfers/%s/approve", cardPushTransferID)})
}

// Cancel cancels a Card Push Transfer in a pending_approval state.
func (s *CardPushTransferService) Cancel(ctx context.Context, cardPushTransferID string) (*domain.CardPushTransfer, error) {
	return execute[domain.CardPushTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("card_push_transfers/%s/cancel", cardPushTransferID)})
}
