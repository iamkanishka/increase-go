package application

import (
	"context"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationCardAuthorizationService groups every operation for the simulationcardauthorization resource. Access it
// through a Client (client.CardAuthorizations), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CardAuthorizations).
type SimulationCardAuthorizationService struct {
	tr ports.Transport
}

func newSimulationCardAuthorizationService(tr ports.Transport) *SimulationCardAuthorizationService {
	return &SimulationCardAuthorizationService{tr: tr}
}

// Create simulates a purchase authorization on a [Card](#cards). Depending on
// the balance
// available to the card and the `amount` submitted, the authorization activity
// will result in a [Pending Transaction](#pending-transactions) of type
// `card_authorization` or a [Declined Transaction](#declined-transactions) of
// type
// `card_decline`. You can pass either a Card id or a
// [Digital Wallet Token](#digital-wallet-tokens) id to simulate the two
// different
// ways purchases can be made. The response will contain either a
// `pending_transaction` or a `declined_transaction`; the other attribute will
// be
// null. If the authorization is declined, the reason is available on the
// Declined
// Transaction at `source.card_decline.reason`.
func (s *SimulationCardAuthorizationService) Create(ctx context.Context, params domain.SimulationCardAuthorizationCreateParams) (*domain.SimulationCardAuthorizationNewResponse, error) {
	return execute[domain.SimulationCardAuthorizationNewResponse](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/card_authorizations", Body: params})
}
