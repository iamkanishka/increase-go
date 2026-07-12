package application

import (
	"context"
	"fmt"

	"github.com/iamkanishka/increase-go/domain"
	"github.com/iamkanishka/increase-go/pagination"
	"github.com/iamkanishka/increase-go/ports"
)

// EventService groups every operation for the event resource. Access it
// through a Client (client.Events), or through the parent Simulations
// service for simulation-only resources (client.Simulations.Events).
type EventService struct {
	tr ports.Transport
}

func newEventService(tr ports.Transport) *EventService {
	return &EventService{tr: tr}
}

// Get retrieve an Event
func (s *EventService) Get(ctx context.Context, eventID string) (*domain.Event, error) {
	return execute[domain.Event](ctx, s.tr, ports.Request{Method: "GET", Path: fmt.Sprintf("events/%s", eventID)})
}

// List Events
func (s *EventService) List(ctx context.Context, params domain.EventListParams) (*pagination.Page[domain.Event], error) {
	return s.listPage(ctx, structToQuery(params))
}

func (s *EventService) listPage(ctx context.Context, query map[string]any) (*pagination.Page[domain.Event], error) {
	resp, err := execute[listEnvelope[domain.Event]](ctx, s.tr, ports.Request{Method: "GET", Path: "events", Query: query})
	if err != nil {
		return nil, err
	}
	return pagination.New(resp.Data, resp.NextCursor, func(ctx context.Context, cursor string) (*pagination.Page[domain.Event], error) {
		q := map[string]any{}
		for k, v := range query {
			q[k] = v
		}
		q["cursor"] = cursor
		return s.listPage(ctx, q)
	}), nil
}

// ListAutoPaging returns a lazy iterator that walks every domain.Event across
// all pages, fetching each subsequent page only when the current one is
// exhausted.
func (s *EventService) ListAutoPaging(ctx context.Context, params domain.EventListParams) *pagination.Iterator[domain.Event] {
	page, err := s.List(ctx, params)
	return pagination.NewIterator(page, err)
}
