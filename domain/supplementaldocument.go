// This file models Increase API resources and requests for the
// SupplementalDocumentService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// EntitySupplementalDocument supplemental Documents are uploaded files
// connected to an Entity during
// onboarding. Not all programs require supplemental documents.
type EntitySupplementalDocument struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// Supplemental Document was created.
	CreatedAt time.Time `json:"created_at"`
	// The Entity the supplemental document is attached to.
	EntityID string `json:"entity_id"`
	// The File containing the document.
	FileID string `json:"file_id"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `entity_supplemental_document`.
	Type EntitySupplementalDocumentType `json:"type"`
}

// SupplementalDocumentCreateParams models an Increase API object.
type SupplementalDocumentCreateParams struct {
	// The identifier of the Entity to associate with the supplemental document.
	EntityID string `json:"entity_id"`
	// The identifier of the File containing the document.
	FileID string `json:"file_id"`
}

// SupplementalDocumentListParams models an Increase API object.
type SupplementalDocumentListParams struct {
	// The identifier of the Entity to list supplemental documents for.
	EntityID string `json:"entity_id"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Filter records to the one with the specified `idempotency_key` you chose for
	// that object. This value is unique across Increase and is used to ensure that
	// a
	// request is only processed once. Learn more about
	// [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
}

// EntitySupplementalDocumentType A constant representing the object's type.
// For this resource it will always be
// `entity_supplemental_document`.
type EntitySupplementalDocumentType string

const (
	EntitySupplementalDocumentTypeEntitySupplementalDocument EntitySupplementalDocumentType = "entity_supplemental_document"
)

// IsKnown reports whether EntitySupplementalDocumentType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntitySupplementalDocumentType) IsKnown() bool {
	return r == EntitySupplementalDocumentTypeEntitySupplementalDocument
}
