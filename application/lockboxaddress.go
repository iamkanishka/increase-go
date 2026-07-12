package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// LockboxAddressService groups every operation for the lockboxaddress resource. Access it
// through a Client (client.LockboxAddresses), or through the parent Simulations
// service for simulation-only resources (client.Simulations.LockboxAddresses).
type LockboxAddressService struct {
	tr ports.Transport
}

func newLockboxAddressService(tr ports.Transport) *LockboxAddressService {
	return &LockboxAddressService{tr: tr}
}

// Create the Lockbox Address starts with a `pending` status and a null
// `address`. Shortly
// after creation, Increase generates the mailing address and the status
// becomes
// `active`. You can only create Lockbox Recipients for an `active` Lockbox
// Address.
func (s *LockboxAddressService) Create(ctx context.Context, params domain.LockboxAddressCreateParams) (*domain.LockboxAddress, error) {
	return execute[domain.LockboxAddress](ctx, s.tr, ports.Request{Method: "POST", Path: "lockbox_addresses", Body: params})
}

// Get retrieve a Lockbox Address
func (s *LockboxAddressService) Get(ctx context.Context, lockboxAddressID string) (*domain.LockboxAddress, error) {
	return execute[domain.LockboxAddress](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("lockbox_addresses/%s", lockboxAddressID)})
}

// Update a Lockbox Address
func (s *LockboxAddressService) Update(ctx context.Context, lockboxAddressID string, params domain.LockboxAddressUpdateParams) (*domain.LockboxAddress, error) {
	return execute[domain.LockboxAddress](ctx, s.tr, ports.Request{Method: "PATCH", Path: fmt.Sprintf("lockbox_addresses/%s", lockboxAddressID), Body: params})
}

// List Lockbox Addresses
func (s *LockboxAddressService) List(ctx context.Context, params domain.LockboxAddressListParams) (*pagination.Page[domain.LockboxAddress], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *LockboxAddressService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.LockboxAddress], error) {
	resp, err := execute[listEnvelope[domain.LockboxAddress]](ctx, s.tr, ports.Request{Method: "GET", Path: "lockbox_addresses", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.LockboxAddress], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.LockboxAddress across all pages, fetching each subsequent page only
// when the current one is exhausted.
func (s *LockboxAddressService) ListAutoPaging(ctx context.Context, params domain.LockboxAddressListParams) *pagination.Iterator[domain.LockboxAddress] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
