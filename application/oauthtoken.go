package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// OAuthTokenService groups every operation for the oauthtoken resource. Access it
// through a Client (client.OAuthTokens), or through the parent Simulations
// service for simulation-only resources (client.Simulations.OAuthTokens).
type OAuthTokenService struct {
	tr ports.Transport
}

func newOAuthTokenService(tr ports.Transport) *OAuthTokenService {
	return &OAuthTokenService{tr: tr}
}

// Create an OAuth Token
func (s *OAuthTokenService) Create(ctx context.Context, params domain.OAuthTokenCreateParams) (*domain.OAuthToken, error) {
	return execute[domain.OAuthToken](ctx, s.tr, ports.Request{Method: "POST", Path: "oauth/tokens", Body: params})
}
