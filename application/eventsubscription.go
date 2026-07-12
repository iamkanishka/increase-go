package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// EventSubscriptionService groups every operation for the eventsubscription resource. Access it
// through a Client (client.EventSubscriptions), or through the parent Simulations
// service for simulation-only resources (client.Simulations.EventSubscriptions).
type EventSubscriptionService struct {
	tr ports.Transport
}

func newEventSubscriptionService(tr ports.Transport) *EventSubscriptionService {
	return &EventSubscriptionService{tr: tr}
}

// Create an Event Subscription
func (s *EventSubscriptionService) Create(ctx context.Context, params domain.EventSubscriptionCreateParams) (*domain.EventSubscription, error) {
	return execute[domain.EventSubscription](ctx, s.tr, ports.Request{Method: "POST", Path: "event_subscriptions", Body: params})
}

// Get retrieve an Event Subscription
func (s *EventSubscriptionService) Get(ctx context.Context, eventSubscriptionID string) (*domain.EventSubscription, error) {
	return execute[domain.EventSubscription](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("event_subscriptions/%s", eventSubscriptionID)})
}

// Update an Event Subscription
func (s *EventSubscriptionService) Update(ctx context.Context, eventSubscriptionID string, params domain.EventSubscriptionUpdateParams) (*domain.EventSubscription, error) {
	return execute[domain.EventSubscription](ctx, s.tr, ports.Request{Method: "PATCH", Path: fmt.Sprintf("event_subscriptions/%s", eventSubscriptionID), Body: params})
}

// List Event Subscriptions
func (s *EventSubscriptionService) List(ctx context.Context, params domain.EventSubscriptionListParams) (*pagination.Page[domain.EventSubscription], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *EventSubscriptionService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.EventSubscription], error) {
	resp, err := execute[listEnvelope[domain.EventSubscription]](ctx, s.tr, ports.Request{Method: "GET", Path: "event_subscriptions", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.EventSubscription], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every
// domain.EventSubscription across all pages, fetching each subsequent page
// only when the current one is exhausted.
func (s *EventSubscriptionService) ListAutoPaging(ctx context.Context, params domain.EventSubscriptionListParams) *pagination.Iterator[domain.EventSubscription] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
