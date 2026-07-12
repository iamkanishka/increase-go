package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// CardDisputeService groups every operation for the carddispute resource. Access it
// through a Client (client.CardDisputes), or through the parent Simulations
// service for simulation-only resources (client.Simulations.CardDisputes).
type CardDisputeService struct {
	tr ports.Transport
}

func newCardDisputeService(tr ports.Transport) *CardDisputeService {
	return &CardDisputeService{tr: tr}
}

// Create a Card Dispute
func (s *CardDisputeService) Create(ctx context.Context, params domain.CardDisputeCreateParams) (*domain.CardDispute, error) {
	return execute[domain.CardDispute](ctx, s.tr, ports.Request{Method: "POST", Path: "card_disputes", Body: params})
}

// Get retrieve a Card Dispute
func (s *CardDisputeService) Get(ctx context.Context, cardDisputeID string) (*domain.CardDispute, error) {
	return execute[domain.CardDispute](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("card_disputes/%s", cardDisputeID)})
}

// List Card Disputes
func (s *CardDisputeService) List(ctx context.Context, params domain.CardDisputeListParams) (*pagination.Page[domain.CardDispute], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *CardDisputeService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.CardDispute], error) {
	resp, err := execute[listEnvelope[domain.CardDispute]](ctx, s.tr, ports.Request{Method: "GET", Path: "card_disputes", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.CardDispute], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every domain.CardDispute
// across all pages, fetching each subsequent page only when the current one is
// exhausted.
func (s *CardDisputeService) ListAutoPaging(ctx context.Context, params domain.CardDisputeListParams) *pagination.Iterator[domain.CardDispute] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}

// SubmitUserSubmission submit a User Submission for a Card Dispute
func (s *CardDisputeService) SubmitUserSubmission(ctx context.Context, cardDisputeID string, params domain.CardDisputeSubmitUserSubmissionParams) (*domain.CardDispute, error) {
	return execute[domain.CardDispute](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("card_disputes/%s/submit_user_submission", cardDisputeID), Body: params})
}

// Withdraw a Card Dispute
func (s *CardDisputeService) Withdraw(ctx context.Context, cardDisputeID string, params domain.CardDisputeWithdrawParams) (*domain.CardDispute, error) {
	return execute[domain.CardDispute](ctx, s.tr, ports.Request{Method: "POST", Path: fmt.Sprintf("card_disputes/%s/withdraw", cardDisputeID), Body: params})
}
