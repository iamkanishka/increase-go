// This file models Increase API resources and requests for the
// IntrafiAccountEnrollmentService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// IntrafiAccountEnrollment intraFi is a
// [network of financial institutions](https://www.intrafi.com/network-banks)
// that
// allows Increase users to sweep funds to multiple banks. This enables
// accounts to
// become eligible for additional Federal Deposit Insurance Corporation (FDIC)
// insurance. An IntraFi Account Enrollment object represents the status of an
// account in the network. Sweeping an account to IntraFi doesn't affect funds
// availability.
type IntrafiAccountEnrollment struct {
	// The identifier of this enrollment at IntraFi.
	ID string `json:"id"`
	// The identifier of the Increase Account being swept into the network.
	AccountID string `json:"account_id"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the enrollment was created.
	CreatedAt time.Time `json:"created_at"`
	// The contact email for the account owner, to be shared with IntraFi.
	EmailAddress *string `json:"email_address"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// The identifier of the account in IntraFi's system. This identifier will be
	// printed on any IntraFi statements or documents.
	IntrafiID string `json:"intrafi_id"`
	// The status of the account in the network. An account takes about one
	// business
	// day to go from `pending_enrolling` to `enrolled`.
	Status IntrafiAccountEnrollmentStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `intrafi_account_enrollment`.
	Type IntrafiAccountEnrollmentType `json:"type"`
}

// IntrafiAccountEnrollmentCreateParams models an Increase API object.
type IntrafiAccountEnrollmentCreateParams struct {
	// The identifier for the account to be added to IntraFi.
	AccountID string `json:"account_id"`
	// The contact email for the account owner, to be shared with IntraFi.
	EmailAddress string `json:"email_address"`
}

// IntrafiAccountEnrollmentListParams models an Increase API object.
type IntrafiAccountEnrollmentListParams struct {
	// Filter IntraFi Account Enrollments to the one belonging to an account.
	AccountID *string `json:"account_id,omitempty"`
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
	Limit  *int64                                    `json:"limit,omitempty"`
	Status *IntrafiAccountEnrollmentListParamsStatus `json:"status,omitempty"`
}

// IntrafiAccountEnrollmentListParamsStatus models an Increase API object.
type IntrafiAccountEnrollmentListParamsStatus struct {
	// Filter IntraFi Account Enrollments for those with the specified status or
	// statuses. For GET requests, this should be encoded as a comma-delimited
	// string,
	// such as `?in=one,two,three`.
	In []IntrafiAccountEnrollmentListParamsStatusIn `json:"in,omitempty"`
}

// IntrafiAccountEnrollmentStatus the status of the account in the network. An
// account takes about one business
// day to go from `pending_enrolling` to `enrolled`.
type IntrafiAccountEnrollmentStatus string

const (
	IntrafiAccountEnrollmentStatusPendingEnrolling   IntrafiAccountEnrollmentStatus = "pending_enrolling"
	IntrafiAccountEnrollmentStatusEnrolled           IntrafiAccountEnrollmentStatus = "enrolled"
	IntrafiAccountEnrollmentStatusPendingUnenrolling IntrafiAccountEnrollmentStatus = "pending_unenrolling"
	IntrafiAccountEnrollmentStatusUnenrolled         IntrafiAccountEnrollmentStatus = "unenrolled"
	IntrafiAccountEnrollmentStatusRequiresAttention  IntrafiAccountEnrollmentStatus = "requires_attention"
)

// IsKnown reports whether IntrafiAccountEnrollmentStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r IntrafiAccountEnrollmentStatus) IsKnown() bool {
	switch r {
	case IntrafiAccountEnrollmentStatusPendingEnrolling, IntrafiAccountEnrollmentStatusEnrolled, IntrafiAccountEnrollmentStatusPendingUnenrolling, IntrafiAccountEnrollmentStatusUnenrolled, IntrafiAccountEnrollmentStatusRequiresAttention:
		return true
	}
	return false
}

// IntrafiAccountEnrollmentType A constant representing the object's type. For
// this resource it will always be
// `intrafi_account_enrollment`.
type IntrafiAccountEnrollmentType string

const (
	IntrafiAccountEnrollmentTypeIntrafiAccountEnrollment IntrafiAccountEnrollmentType = "intrafi_account_enrollment"
)

// IsKnown reports whether IntrafiAccountEnrollmentType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r IntrafiAccountEnrollmentType) IsKnown() bool {
	return r == IntrafiAccountEnrollmentTypeIntrafiAccountEnrollment
}

// IntrafiAccountEnrollmentListParamsStatusIn models an Increase API object.
type IntrafiAccountEnrollmentListParamsStatusIn string

const (
	IntrafiAccountEnrollmentListParamsStatusInPendingEnrolling   IntrafiAccountEnrollmentListParamsStatusIn = "pending_enrolling"
	IntrafiAccountEnrollmentListParamsStatusInEnrolled           IntrafiAccountEnrollmentListParamsStatusIn = "enrolled"
	IntrafiAccountEnrollmentListParamsStatusInPendingUnenrolling IntrafiAccountEnrollmentListParamsStatusIn = "pending_unenrolling"
	IntrafiAccountEnrollmentListParamsStatusInUnenrolled         IntrafiAccountEnrollmentListParamsStatusIn = "unenrolled"
	IntrafiAccountEnrollmentListParamsStatusInRequiresAttention  IntrafiAccountEnrollmentListParamsStatusIn = "requires_attention"
)

// IsKnown reports whether IntrafiAccountEnrollmentListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r IntrafiAccountEnrollmentListParamsStatusIn) IsKnown() bool {
	switch r {
	case IntrafiAccountEnrollmentListParamsStatusInPendingEnrolling, IntrafiAccountEnrollmentListParamsStatusInEnrolled, IntrafiAccountEnrollmentListParamsStatusInPendingUnenrolling, IntrafiAccountEnrollmentListParamsStatusInUnenrolled, IntrafiAccountEnrollmentListParamsStatusInRequiresAttention:
		return true
	}
	return false
}
