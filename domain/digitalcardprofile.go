// This file models Increase API resources and requests for the
// DigitalCardProfileService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// DigitalCardProfile this contains artwork and metadata relating to a Card's
// appearance in digital
// wallet apps like Apple Pay and Google Pay. For more information, see our
// guide
// on [digital card artwork](https://increase.com/documentation/card-art).
type DigitalCardProfile struct {
	// The Card Profile identifier.
	ID string `json:"id"`
	// The identifier of the File containing the card's icon image.
	AppIconFileID string `json:"app_icon_file_id"`
	// The identifier of the File containing the card's front image.
	BackgroundImageFileID string `json:"background_image_file_id"`
	// A user-facing description for the card itself.
	CardDescription string `json:"card_description"`
	// An email address the user can contact to receive support for their card.
	ContactEmail *string `json:"contact_email"`
	// A phone number the user can contact to receive support for their card.
	ContactPhone *string `json:"contact_phone"`
	// A website the user can visit to view and receive support for their card.
	ContactWebsite *string `json:"contact_website"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Digital Card Profile was created.
	CreatedAt time.Time `json:"created_at"`
	// A description you can use to identify the Card Profile.
	Description string `json:"description"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// A user-facing description for whoever is issuing the card.
	IssuerName string `json:"issuer_name"`
	// The status of the Card Profile.
	Status DigitalCardProfileStatus `json:"status"`
	// The Card's text color, specified as an RGB triple.
	TextColor DigitalCardProfileTextColor `json:"text_color"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `digital_card_profile`.
	Type DigitalCardProfileType `json:"type"`
}

// DigitalCardProfileTextColor the Card's text color, specified as an RGB
// triple.
type DigitalCardProfileTextColor struct {
	// The value of the blue channel in the RGB color.
	Blue int64 `json:"blue"`
	// The value of the green channel in the RGB color.
	Green int64 `json:"green"`
	// The value of the red channel in the RGB color.
	Red int64 `json:"red"`
}

// DigitalCardProfileCreateParams models an Increase API object.
type DigitalCardProfileCreateParams struct {
	// The identifier of the File containing the card's icon image.
	AppIconFileID string `json:"app_icon_file_id"`
	// The identifier of the File containing the card's front image.
	BackgroundImageFileID string `json:"background_image_file_id"`
	// A user-facing description for the card itself.
	CardDescription string `json:"card_description"`
	// A description you can use to identify the Card Profile.
	Description string `json:"description"`
	// A user-facing description for whoever is issuing the card.
	IssuerName string `json:"issuer_name"`
	// An email address the user can contact to receive support for their card.
	ContactEmail *string `json:"contact_email,omitempty"`
	// A phone number the user can contact to receive support for their card.
	ContactPhone *string `json:"contact_phone,omitempty"`
	// A website the user can visit to view and receive support for their card.
	ContactWebsite *string `json:"contact_website,omitempty"`
	// The Card's text color, specified as an RGB triple. The default is white.
	TextColor *DigitalCardProfileCreateParamsTextColor `json:"text_color,omitempty"`
}

// DigitalCardProfileCreateParamsTextColor the Card's text color, specified as
// an RGB triple. The default is white.
type DigitalCardProfileCreateParamsTextColor struct {
	// The value of the blue channel in the RGB color.
	Blue int64 `json:"blue"`
	// The value of the green channel in the RGB color.
	Green int64 `json:"green"`
	// The value of the red channel in the RGB color.
	Red int64 `json:"red"`
}

// DigitalCardProfileListParams models an Increase API object.
type DigitalCardProfileListParams struct {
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
	Limit  *int64                              `json:"limit,omitempty"`
	Status *DigitalCardProfileListParamsStatus `json:"status,omitempty"`
}

// DigitalCardProfileListParamsStatus models an Increase API object.
type DigitalCardProfileListParamsStatus struct {
	// Filter Digital Card Profiles for those with the specified digital wallet
	// status
	// or statuses. For GET requests, this should be encoded as a comma-delimited
	// string, such as `?in=one,two,three`.
	In []DigitalCardProfileListParamsStatusIn `json:"in,omitempty"`
}

// DigitalCardProfileCloneParams models an Increase API object.
type DigitalCardProfileCloneParams struct {
	// The identifier of the File containing the card's icon image.
	AppIconFileID *string `json:"app_icon_file_id,omitempty"`
	// The identifier of the File containing the card's front image.
	BackgroundImageFileID *string `json:"background_image_file_id,omitempty"`
	// A user-facing description for the card itself.
	CardDescription *string `json:"card_description,omitempty"`
	// An email address the user can contact to receive support for their card.
	ContactEmail *string `json:"contact_email,omitempty"`
	// A phone number the user can contact to receive support for their card.
	ContactPhone *string `json:"contact_phone,omitempty"`
	// A website the user can visit to view and receive support for their card.
	ContactWebsite *string `json:"contact_website,omitempty"`
	// A description you can use to identify the Card Profile.
	Description *string `json:"description,omitempty"`
	// A user-facing description for whoever is issuing the card.
	IssuerName *string `json:"issuer_name,omitempty"`
	// The Card's text color, specified as an RGB triple. The default is white.
	TextColor *DigitalCardProfileCloneParamsTextColor `json:"text_color,omitempty"`
}

// DigitalCardProfileCloneParamsTextColor the Card's text color, specified as
// an RGB triple. The default is white.
type DigitalCardProfileCloneParamsTextColor struct {
	// The value of the blue channel in the RGB color.
	Blue int64 `json:"blue"`
	// The value of the green channel in the RGB color.
	Green int64 `json:"green"`
	// The value of the red channel in the RGB color.
	Red int64 `json:"red"`
}

// DigitalCardProfileStatus the status of the Card Profile.
type DigitalCardProfileStatus string

const (
	DigitalCardProfileStatusPending  DigitalCardProfileStatus = "pending"
	DigitalCardProfileStatusRejected DigitalCardProfileStatus = "rejected"
	DigitalCardProfileStatusActive   DigitalCardProfileStatus = "active"
	DigitalCardProfileStatusArchived DigitalCardProfileStatus = "archived"
)

// IsKnown reports whether DigitalCardProfileStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DigitalCardProfileStatus) IsKnown() bool {
	switch r {
	case DigitalCardProfileStatusPending, DigitalCardProfileStatusRejected, DigitalCardProfileStatusActive, DigitalCardProfileStatusArchived:
		return true
	}
	return false
}

// DigitalCardProfileType A constant representing the object's type. For this
// resource it will always be
// `digital_card_profile`.
type DigitalCardProfileType string

const (
	DigitalCardProfileTypeDigitalCardProfile DigitalCardProfileType = "digital_card_profile"
)

// IsKnown reports whether DigitalCardProfileType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DigitalCardProfileType) IsKnown() bool {
	return r == DigitalCardProfileTypeDigitalCardProfile
}

// DigitalCardProfileListParamsStatusIn models an Increase API object.
type DigitalCardProfileListParamsStatusIn string

const (
	DigitalCardProfileListParamsStatusInPending  DigitalCardProfileListParamsStatusIn = "pending"
	DigitalCardProfileListParamsStatusInRejected DigitalCardProfileListParamsStatusIn = "rejected"
	DigitalCardProfileListParamsStatusInActive   DigitalCardProfileListParamsStatusIn = "active"
	DigitalCardProfileListParamsStatusInArchived DigitalCardProfileListParamsStatusIn = "archived"
)

// IsKnown reports whether DigitalCardProfileListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DigitalCardProfileListParamsStatusIn) IsKnown() bool {
	switch r {
	case DigitalCardProfileListParamsStatusInPending, DigitalCardProfileListParamsStatusInRejected, DigitalCardProfileListParamsStatusInActive, DigitalCardProfileListParamsStatusInArchived:
		return true
	}
	return false
}
