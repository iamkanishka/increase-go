package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// OAuthConnectionService groups every operation for the oauthconnection resource. Access it
// through a Client (client.OAuthConnections), or through the parent Simulations
// service for simulation-only resources (client.Simulations.OAuthConnections).
type OAuthConnectionService struct {
	tr ports.Transport
}

func newOAuthConnectionService(tr ports.Transport) *OAuthConnectionService {
	return &OAuthConnectionService{tr: tr}
}

// Get retrieve an OAuth Connection
func (s *OAuthConnectionService) Get(ctx context.Context, oauthConnectionID string) (*domain.OAuthConnection, error) {
	return execute[domain.OAuthConnection](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("oauth_connections/%s", oauthConnectionID)})
}

// List OAuth Connections
func (s *OAuthConnectionService) List(ctx context.Context, params domain.OAuthConnectionListParams) (*pagination.Page[domain.OAuthConnection], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *OAuthConnectionService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.OAuthConnection], error) {
	resp, err := execute[listEnvelope[domain.OAuthConnection]](ctx, s.tr, ports.Request{Method: "GET", Path: "oauth_connections", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.OAuthConnection], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.OAuthConnection across all pages, fetching each subsequent page only
// when the current one is exhausted.
func (s *OAuthConnectionService) ListAutoPaging(ctx context.Context, params domain.OAuthConnectionListParams) *pagination.Iterator[domain.OAuthConnection] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
