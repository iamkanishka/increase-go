// This file models Increase API resources and requests for the
// FileLinkService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// FileLink file Links let you generate a URL that can be used to download a
// File.
type FileLink struct {
	// The File Link identifier.
	ID string `json:"id"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// File
	// Link was created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// File
	// Link will expire.
	ExpiresAt time.Time `json:"expires_at"`
	// The identifier of the File the File Link points to.
	FileID string `json:"file_id"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `file_link`.
	Type FileLinkType `json:"type"`
	// A URL where the File can be downloaded. The URL will expire after the
	// `expires_at` time. This URL is unauthenticated and can be used to download
	// the
	// File without an Increase API key.
	UnauthenticatedURL string `json:"unauthenticated_url"`
}

// FileLinkCreateParams models an Increase API object.
type FileLinkCreateParams struct {
	// The File to create a File Link for.
	FileID string `json:"file_id"`
	// The time at which the File Link will expire. The default is 1 hour from the
	// time
	// of the request. The maximum is 1 day from the time of the request.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// FileLinkType A constant representing the object's type. For this resource it
// will always be
// `file_link`.
type FileLinkType string

const (
	FileLinkTypeFileLink FileLinkType = "file_link"
)

// IsKnown reports whether FileLinkType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r FileLinkType) IsKnown() bool {
	return r == FileLinkTypeFileLink
}
