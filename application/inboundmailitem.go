package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// InboundMailItemService groups every operation for the inboundmailitem resource. Access it
// through a Client (client.InboundMailItems), or through the parent Simulations
// service for simulation-only resources (client.Simulations.InboundMailItems).
type InboundMailItemService struct {
	tr ports.Transport
}

func newInboundMailItemService(tr ports.Transport) *InboundMailItemService {
	return &InboundMailItemService{tr: tr}
}

// Get retrieve an Inbound Mail Item
func (s *InboundMailItemService) Get(ctx context.Context, inboundMailItemID string) (*domain.InboundMailItem, error) {
	return execute[domain.InboundMailItem](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("inbound_mail_items/%s", inboundMailItemID)})
}

// List Inbound Mail Items
func (s *InboundMailItemService) List(ctx context.Context, params domain.InboundMailItemListParams) (*pagination.Page[domain.InboundMailItem], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *InboundMailItemService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.InboundMailItem], error) {
	resp, err := execute[listEnvelope[domain.InboundMailItem]](ctx, s.tr, ports.Request{Method: "GET", Path: "inbound_mail_items", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.InboundMailItem], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.InboundMailItem across all pages, fetching each subsequent page only
// when the current one is exhausted.
func (s *InboundMailItemService) ListAutoPaging(ctx context.Context, params domain.InboundMailItemListParams) *pagination.Iterator[domain.InboundMailItem] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Action deposits or ignores each check contained in a pending Inbound Mail
// Item.
// Depositing a check creates a [Check Deposit](#check-deposits) into the
// Account
// you specify.
func (s *InboundMailItemService) Action(ctx context.Context, inboundMailItemID string, params domain.InboundMailItemActionParams) (*domain.InboundMailItem, error) {
	return execute[domain.InboundMailItem](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("inbound_mail_items/%s/action", inboundMailItemID), Body: params})
}
