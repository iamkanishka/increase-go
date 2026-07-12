// This file models Increase API resources and requests for the
// IntrafiExclusionService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// IntrafiExclusion certain institutions may be excluded per Entity when
// sweeping funds into the
// IntraFi network. This is useful when an Entity already has deposits at a
// particular bank, and does not want to sweep additional funds to it. It may
// take
// 5 business days for an exclusion to be processed.
type IntrafiExclusion struct {
	// The identifier of this exclusion request.
	ID string `json:"id"`
	// The name of the excluded institution.
	BankName *string `json:"bank_name"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the exclusion was created.
	CreatedAt time.Time `json:"created_at"`
	// The entity for which this institution is excluded.
	EntityID string `json:"entity_id"`
	// When this was exclusion was confirmed by IntraFi.
	ExcludedAt *time.Time `json:"excluded_at"`
	// The Federal Deposit Insurance Corporation's certificate number for the
	// institution.
	FdicCertificateNumber *string `json:"fdic_certificate_number"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// The status of the exclusion request.
	Status IntrafiExclusionStatus `json:"status"`
	// When this was exclusion was submitted to IntraFi by Increase.
	SubmittedAt *time.Time `json:"submitted_at"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `intrafi_exclusion`.
	Type IntrafiExclusionType `json:"type"`
}

// IntrafiExclusionCreateParams models an Increase API object.
type IntrafiExclusionCreateParams struct {
	// The identifier of the Entity whose deposits will be excluded.
	EntityID string `json:"entity_id"`
	// The FDIC certificate number of the financial institution to be excluded. An
	// FDIC
	// certificate number uniquely identifies a financial institution, and is
	// different
	// than a routing number. To find one, we recommend searching by Bank Name
	// using
	// the [FDIC's bankfind
	// tool](https://banks.data.fdic.gov/bankfind-suite/bankfind).
	FdicCertificateNumber string `json:"fdic_certificate_number"`
}

// IntrafiExclusionListParams models an Increase API object.
type IntrafiExclusionListParams struct {
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Filter IntraFi Exclusions for those belonging to the specified Entity.
	EntityID *string `json:"entity_id,omitempty"`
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

// IntrafiExclusionStatus the status of the exclusion request.
type IntrafiExclusionStatus string

const (
	IntrafiExclusionStatusPending    IntrafiExclusionStatus = "pending"
	IntrafiExclusionStatusCompleted  IntrafiExclusionStatus = "completed"
	IntrafiExclusionStatusArchived   IntrafiExclusionStatus = "archived"
	IntrafiExclusionStatusIneligible IntrafiExclusionStatus = "ineligible"
)

// IsKnown reports whether IntrafiExclusionStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r IntrafiExclusionStatus) IsKnown() bool {
	switch r {
	case IntrafiExclusionStatusPending, IntrafiExclusionStatusCompleted, IntrafiExclusionStatusArchived, IntrafiExclusionStatusIneligible:
		return true
	}
	return false
}

// IntrafiExclusionType A constant representing the object's type. For this
// resource it will always be
// `intrafi_exclusion`.
type IntrafiExclusionType string

const (
	IntrafiExclusionTypeIntrafiExclusion IntrafiExclusionType = "intrafi_exclusion"
)

// IsKnown reports whether IntrafiExclusionType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r IntrafiExclusionType) IsKnown() bool {
	return r == IntrafiExclusionTypeIntrafiExclusion
}
