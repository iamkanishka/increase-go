package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// SwiftTransferService groups every operation for the swifttransfer resource. Access it
// through a Client (client.SwiftTransfers), or through the parent Simulations
// service for simulation-only resources (client.Simulations.SwiftTransfers).
type SwiftTransferService struct {
	tr ports.Transport
}

func newSwiftTransferService(tr ports.Transport) *SwiftTransferService {
	return &SwiftTransferService{tr: tr}
}

// Create a Swift Transfer
func (s *SwiftTransferService) Create(ctx context.Context, params domain.SwiftTransferCreateParams) (*domain.SwiftTransfer, error) {
	return execute[domain.SwiftTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: "swift_transfers", Body: params})
}

// Get retrieve a Swift Transfer
func (s *SwiftTransferService) Get(ctx context.Context, swiftTransferID string) (*domain.SwiftTransfer, error) {
	return execute[domain.SwiftTransfer](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("swift_transfers/%s", swiftTransferID)})
}

// List Swift Transfers
func (s *SwiftTransferService) List(ctx context.Context, params domain.SwiftTransferListParams) (*pagination.Page[domain.SwiftTransfer], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *SwiftTransferService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.SwiftTransfer], error) {
	resp, err := execute[listEnvelope[domain.SwiftTransfer]](ctx, s.tr, ports.Request{Method: "GET", Path: "swift_transfers", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.SwiftTransfer], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every domain.SwiftTransfer
// across all pages, fetching each subsequent page only when the current one is
// exhausted.
func (s *SwiftTransferService) ListAutoPaging(ctx context.Context, params domain.SwiftTransferListParams) *pagination.Iterator[domain.SwiftTransfer] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// Approve a Swift Transfer
func (s *SwiftTransferService) Approve(ctx context.Context, swiftTransferID string) (*domain.SwiftTransfer, error) {
	return execute[domain.SwiftTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("swift_transfers/%s/approve", swiftTransferID)})
}

// Cancel a pending Swift Transfer
func (s *SwiftTransferService) Cancel(ctx context.Context, swiftTransferID string) (*domain.SwiftTransfer, error) {
	return execute[domain.SwiftTransfer](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("swift_transfers/%s/cancel", swiftTransferID)})
}
