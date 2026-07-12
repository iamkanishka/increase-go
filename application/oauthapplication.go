package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// OAuthApplicationService groups every operation for the oauthapplication resource. Access it
// through a Client (client.OAuthApplications), or through the parent Simulations
// service for simulation-only resources (client.Simulations.OAuthApplications).
type OAuthApplicationService struct {
	tr ports.Transport
}

func newOAuthApplicationService(tr ports.Transport) *OAuthApplicationService {
	return &OAuthApplicationService{tr: tr}
}

// Get retrieve an OAuth Application
func (s *OAuthApplicationService) Get(ctx context.Context, oauthApplicationID string) (*domain.OAuthApplication, error) {
	return execute[domain.OAuthApplication](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("oauth_applications/%s", oauthApplicationID)})
}

// List OAuth Applications
func (s *OAuthApplicationService) List(ctx context.Context, params domain.OAuthApplicationListParams) (*pagination.Page[domain.OAuthApplication], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *OAuthApplicationService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.OAuthApplication], error) {
	resp, err := execute[listEnvelope[domain.OAuthApplication]](ctx, s.tr, ports.Request{Method: "GET", Path: "oauth_applications", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.OAuthApplication], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.OAuthApplication across all pages, fetching each subsequent page only
// when the current one is exhausted.
func (s *OAuthApplicationService) ListAutoPaging(ctx context.Context, params domain.OAuthApplicationListParams) *pagination.Iterator[domain.OAuthApplication] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
