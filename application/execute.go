package application

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/iamkanishka/increase-go/ports"
)

// execute sends req over the given transport port and decodes the JSON
// response body into a freshly allocated *T. This is the one place the
// generics-powered request/response cycle lives; every resource
// service's methods are thin, strongly-typed wrappers around a call to
// this function.
func execute[T any](ctx context.Context, tr ports.Transport, req ports.Request) (*T, error) {
	resp, err := tr.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	var out T
	if len(resp.Body) == 0 {
		return &out, nil
	}
	if err := json.Unmarshal(resp.Body, &out); err != nil {
		return nil, fmt.Errorf("increase: failed to decode response for %s %s: %w", req.Method, req.Path, err)
	}
	return &out, nil
}

// listEnvelope mirrors the {"data": [...], "next_cursor": "..."} shape
// every List endpoint returns.
type listEnvelope[T any] struct {
	Data       []T    `json:"data"`
	NextCursor string `json:"next_cursor"`
}

// structToQuery converts an optional params struct (passed by value) into
// the map[string]any shape ports.Request.Query expects, by round-tripping
// it through JSON. Fields tagged `json:"-"` or left as their zero value
// with `omitempty` are naturally excluded, matching ordinary
// encoding/json semantics.
func structToQuery(params any) map[string]any {
	if params == nil {
		return nil
	}
	b, err := json.Marshal(params)
	if err != nil {
		return nil
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil
	}
	return m
}
