// This file models Increase API resources and requests for the
// GroupService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// Group groups represent organizations using Increase. You can retrieve
// information
// about your own organization via the API. More commonly, OAuth platforms can
// retrieve information about the organizations that have granted them access.
// Learn more about OAuth [here](https://increase.com/documentation/oauth).
type Group struct {
	// The Group identifier.
	ID string `json:"id"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// Group
	// was created.
	CreatedAt time.Time `json:"created_at"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `group`.
	Type GroupType `json:"type"`
}

// GroupType A constant representing the object's type. For this resource it
// will always be
// `group`.
type GroupType string

const (
	GroupTypeGroup GroupType = "group"
)

// IsKnown reports whether GroupType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r GroupType) IsKnown() bool {
	return r == GroupTypeGroup
}
