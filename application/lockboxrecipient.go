package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// LockboxRecipientService groups every operation for the lockboxrecipient resource. Access it
// through a Client (client.LockboxRecipients), or through the parent Simulations
// service for simulation-only resources (client.Simulations.LockboxRecipients).
type LockboxRecipientService struct {
	tr ports.Transport
}

func newLockboxRecipientService(tr ports.Transport) *LockboxRecipientService {
	return &LockboxRecipientService{tr: tr}
}

// Create a Lockbox Recipient
func (s *LockboxRecipientService) Create(ctx context.Context, params domain.LockboxRecipientCreateParams) (*domain.LockboxRecipient, error) {
	return execute[domain.LockboxRecipient](ctx, s.tr, ports.Request{Method: "POST", Path: "lockbox_recipients", Body: params})
}

// Get retrieve a Lockbox Recipient
func (s *LockboxRecipientService) Get(ctx context.Context, lockboxRecipientID string) (*domain.LockboxRecipient, error) {
	return execute[domain.LockboxRecipient](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("lockbox_recipients/%s", lockboxRecipientID)})
}

// Update a Lockbox Recipient
func (s *LockboxRecipientService) Update(ctx context.Context, lockboxRecipientID string, params domain.LockboxRecipientUpdateParams) (*domain.LockboxRecipient, error) {
	return execute[domain.LockboxRecipient](ctx, s.tr, ports.Request{Method: "PATCH", Path: fmt.Sprintf("lockbox_recipients/%s", lockboxRecipientID), Body: params})
}

// List Lockbox Recipients
func (s *LockboxRecipientService) List(ctx context.Context, params domain.LockboxRecipientListParams) (*pagination.Page[domain.LockboxRecipient], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *LockboxRecipientService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.LockboxRecipient], error) {
	resp, err := execute[listEnvelope[domain.LockboxRecipient]](ctx, s.tr, ports.Request{Method: "GET", Path: "lockbox_recipients", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.LockboxRecipient], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.LockboxRecipient across all pages, fetching each subsequent page only
// when the current one is exhausted.
func (s *LockboxRecipientService) ListAutoPaging(ctx context.Context, params domain.LockboxRecipientListParams) *pagination.Iterator[domain.LockboxRecipient] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
