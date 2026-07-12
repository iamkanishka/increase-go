package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/ports"
)

// SimulationCardAuthenticationService groups every operation for the simulationcardauthentication resource. Access it
// through a Client (client.CardAuthentications), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CardAuthentications).
type SimulationCardAuthenticationService struct {
	tr ports.Transport
}

func newSimulationCardAuthenticationService(tr ports.Transport) *SimulationCardAuthenticationService {
	return &SimulationCardAuthenticationService{tr: tr}
}

// Create simulates a Card Authentication attempt on a [Card](#cards). The
// attempt always
// results in a [Card Payment](#card_payments) being created, either with a
// status
// that allows further action or a terminal failed status.
func (s *SimulationCardAuthenticationService) Create(ctx context.Context, params domain.SimulationCardAuthenticationCreateParams) (*domain.CardPayment, error) {
	return execute[domain.CardPayment](ctx, s.tr, ports.Request{Method: "POST", Path: "simulations/card_authentications", Body: params})
}

// ChallengeAttempts simulates an attempt at a Card Authentication Challenge.
// This updates the
// `card_authentications` object under the [Card Payment](#card_payments). You
// can
// also attempt the challenge by navigating to
// https://dashboard.increase.com/card_authentication_simulation/:card_payment_id.
func (s *SimulationCardAuthenticationService) ChallengeAttempts(ctx context.Context, cardPaymentID string, params domain.SimulationCardAuthenticationChallengeAttemptsParams) (*domain.CardPayment, error) {
	return execute[domain.CardPayment](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/card_authentications/%s/challenge_attempts", cardPaymentID), Body: params})
}

// Challenges simulates starting a Card Authentication Challenge for an
// existing Card
// Authentication. This updates the `card_authentications` object under the
// [Card Payment](#card_payments). To attempt the challenge, use the
// `/simulations/card_authentications/:card_payment_id/challenge_attempts` endpoint
// or navigate to
// https://dashboard.increase.com/card_authentication_simulation/:card_payment_id.
func (s *SimulationCardAuthenticationService) Challenges(ctx context.Context, cardPaymentID string) (*domain.CardPayment, error) {
	return execute[domain.CardPayment](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("simulations/card_authentications/%s/challenges", cardPaymentID)})
}
