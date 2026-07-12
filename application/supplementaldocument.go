package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// SupplementalDocumentService groups every operation for the supplementaldocument resource. Access it
// through a Client (client.SupplementalDocuments), or through the parent Simulations
// service for simulation-only resources (client.Simulations.SupplementalDocuments).
type SupplementalDocumentService struct {
	tr ports.Transport
}

func newSupplementalDocumentService(tr ports.Transport) *SupplementalDocumentService {
	return &SupplementalDocumentService{tr: tr}
}

// Create a supplemental document for an Entity
func (s *SupplementalDocumentService) Create(ctx context.Context, params domain.SupplementalDocumentCreateParams) (*domain.EntitySupplementalDocument, error) {
	return execute[domain.EntitySupplementalDocument](ctx, s.tr, ports.Request{Method: "POST", Path: "entity_supplemental_documents", Body: params})
}

// List Entity Supplemental Document Submissions
func (s *SupplementalDocumentService) List(ctx context.Context, params domain.SupplementalDocumentListParams) (*pagination.Page[domain.EntitySupplementalDocument], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *SupplementalDocumentService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.EntitySupplementalDocument], error) {
	resp, err := execute[listEnvelope[domain.EntitySupplementalDocument]](ctx, s.tr, ports.Request{Method: "GET", Path: "entity_supplemental_documents", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.EntitySupplementalDocument], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.EntitySupplementalDocument across all pages, fetching each subsequent
// page only when the current one is exhausted.
func (s *SupplementalDocumentService) ListAutoPaging(ctx context.Context, params domain.SupplementalDocumentListParams) *pagination.Iterator[domain.EntitySupplementalDocument] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
