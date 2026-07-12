// This file models Increase API resources and requests for the
// EntityOnboardingSessionService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// EntityOnboardingSession entity Onboarding Sessions let your customers
// onboard themselves by completing
// Increase-hosted forms. Create a session and redirect your customer to the
// returned URL. When they're done, they'll be redirected back to your site.
// This
// API is used for [hosted onboarding](/documentation/hosted-onboarding).
type EntityOnboardingSession struct {
	// The Entity Onboarding Session's identifier.
	ID string `json:"id"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Entity Onboarding Session was created.
	CreatedAt time.Time `json:"created_at"`
	// The identifier of the Entity associated with this session, if one has been
	// created or was provided when creating the session.
	EntityID *string `json:"entity_id"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Entity Onboarding Session will expire.
	ExpiresAt time.Time `json:"expires_at"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// The identifier of the Program the Entity will be onboarded to.
	ProgramID string `json:"program_id"`
	// The URL to redirect to after the onboarding session is complete. Increase
	// will
	// include the query parameters `entity_onboarding_session_id` and `entity_id`
	// when
	// redirecting.
	RedirectURL string `json:"redirect_url"`
	// The URL containing the onboarding form. You should share this link with your
	// customer. Only present when the session is active.
	SessionURL *string `json:"session_url"`
	// The status of the onboarding session.
	Status EntityOnboardingSessionStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `entity_onboarding_session`.
	Type EntityOnboardingSessionType `json:"type"`
}

// EntityOnboardingSessionCreateParams models an Increase API object.
type EntityOnboardingSessionCreateParams struct {
	// The identifier of the Program the Entity will be onboarded to.
	ProgramID string `json:"program_id"`
	// The URL to redirect the customer to after they complete the onboarding form.
	// The
	// redirect will include `entity_onboarding_session_id` and `entity_id` query
	// parameters.
	RedirectURL string `json:"redirect_url"`
	// The identifier of an existing Entity to associate with the onboarding
	// session.
	// If provided, the onboarding form will display any outstanding tasks required
	// to
	// complete the Entity's onboarding.
	EntityID *string `json:"entity_id,omitempty"`
}

// EntityOnboardingSessionListParams models an Increase API object.
type EntityOnboardingSessionListParams struct {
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
	Limit  *int64                                   `json:"limit,omitempty"`
	Status *EntityOnboardingSessionListParamsStatus `json:"status,omitempty"`
}

// EntityOnboardingSessionListParamsStatus models an Increase API object.
type EntityOnboardingSessionListParamsStatus struct {
	// Filter Entity Onboarding Session for those with the specified status or
	// statuses. For GET requests, this should be encoded as a comma-delimited
	// string,
	// such as `?in=one,two,three`.
	In []EntityOnboardingSessionListParamsStatusIn `json:"in,omitempty"`
}

// EntityOnboardingSessionStatus the status of the onboarding session.
type EntityOnboardingSessionStatus string

const (
	EntityOnboardingSessionStatusActive  EntityOnboardingSessionStatus = "active"
	EntityOnboardingSessionStatusExpired EntityOnboardingSessionStatus = "expired"
)

// IsKnown reports whether EntityOnboardingSessionStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityOnboardingSessionStatus) IsKnown() bool {
	switch r {
	case EntityOnboardingSessionStatusActive, EntityOnboardingSessionStatusExpired:
		return true
	}
	return false
}

// EntityOnboardingSessionType A constant representing the object's type. For
// this resource it will always be
// `entity_onboarding_session`.
type EntityOnboardingSessionType string

const (
	EntityOnboardingSessionTypeEntityOnboardingSession EntityOnboardingSessionType = "entity_onboarding_session"
)

// IsKnown reports whether EntityOnboardingSessionType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityOnboardingSessionType) IsKnown() bool {
	return r == EntityOnboardingSessionTypeEntityOnboardingSession
}

// EntityOnboardingSessionListParamsStatusIn models an Increase API object.
type EntityOnboardingSessionListParamsStatusIn string

const (
	EntityOnboardingSessionListParamsStatusInActive  EntityOnboardingSessionListParamsStatusIn = "active"
	EntityOnboardingSessionListParamsStatusInExpired EntityOnboardingSessionListParamsStatusIn = "expired"
)

// IsKnown reports whether EntityOnboardingSessionListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EntityOnboardingSessionListParamsStatusIn) IsKnown() bool {
	switch r {
	case EntityOnboardingSessionListParamsStatusInActive, EntityOnboardingSessionListParamsStatusInExpired:
		return true
	}
	return false
}
