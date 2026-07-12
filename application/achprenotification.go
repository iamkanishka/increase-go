package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// ACHPrenotificationService groups every operation for the achprenotification resource. Access it
// through a Client (client.ACHPrenotifications), or through the parent Simulations
// service for simulation-only resources (client.Simulations.ACHPrenotifications).
type ACHPrenotificationService struct {
	tr ports.Transport
}

func newACHPrenotificationService(tr ports.Transport) *ACHPrenotificationService {
	return &ACHPrenotificationService{tr: tr}
}

// Create an ACH Prenotification
func (s *ACHPrenotificationService) Create(ctx context.Context, params domain.ACHPrenotificationCreateParams) (*domain.ACHPrenotification, error) {
	return execute[domain.ACHPrenotification](ctx, s.tr, ports.Request{Method: "POST", Path: "ach_prenotifications", Body: params})
}

// Get retrieve an ACH Prenotification
func (s *ACHPrenotificationService) Get(ctx context.Context, achPrenotificationID string) (*domain.ACHPrenotification, error) {
	return execute[domain.ACHPrenotification](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("ach_prenotifications/%s", achPrenotificationID)})
}

// List ACH Prenotifications
func (s *ACHPrenotificationService) List(ctx context.Context, params domain.ACHPrenotificationListParams) (*pagination.Page[domain.ACHPrenotification], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *ACHPrenotificationService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.ACHPrenotification], error) {
	resp, err := execute[listEnvelope[domain.ACHPrenotification]](ctx, s.tr, ports.Request{Method: "GET", Path: "ach_prenotifications", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.ACHPrenotification], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.ACHPrenotification across all pages, fetching each subsequent page
// only when the current one is exhausted.
func (s *ACHPrenotificationService) ListAutoPaging(ctx context.Context, params domain.ACHPrenotificationListParams) *pagination.Iterator[domain.ACHPrenotification] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
