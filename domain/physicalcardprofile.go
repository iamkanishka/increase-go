// This file models Increase API resources and requests for the
// PhysicalCardProfileService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// PhysicalCardProfile this contains artwork and metadata relating to a
// Physical Card's appearance. For
// more information, see our guide on
// [physical card
// artwork](https://increase.com/documentation/card-art-physical-cards).
type PhysicalCardProfile struct {
	// The Card Profile identifier.
	ID string `json:"id"`
	// The identifier of the File containing the physical card's back image. This
	// will
	// be missing until the image has been post-processed.
	BackImageFileID *string `json:"back_image_file_id"`
	// The identifier of the File containing the physical card's carrier image.
	// This
	// will be missing until the image has been post-processed.
	CarrierImageFileID *string `json:"carrier_image_file_id"`
	// A phone number the user can contact to receive support for their card.
	ContactPhone *string `json:"contact_phone"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Physical Card Profile was created.
	CreatedAt time.Time `json:"created_at"`
	// The creator of this Physical Card Profile.
	Creator PhysicalCardProfileCreator `json:"creator"`
	// A description you can use to identify the Physical Card Profile.
	Description string `json:"description"`
	// The identifier of the File containing the physical card's front image. This
	// will
	// be missing until the image has been post-processed.
	FrontImageFileID *string `json:"front_image_file_id"`
	// Text printed on the front of the card. Reach out to
	// [support@increase.com](mailto:support@increase.com) for more information.
	FrontText *PhysicalCardProfileFrontText `json:"front_text"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// Whether this Physical Card Profile is the default for all cards in its
	// Increase
	// group.
	IsDefault bool `json:"is_default"`
	// The identifier for the Program this Physical Card Profile belongs to.
	ProgramID string `json:"program_id"`
	// The status of the Physical Card Profile.
	Status PhysicalCardProfileStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `physical_card_profile`.
	Type PhysicalCardProfileType `json:"type"`
}

// PhysicalCardProfileFrontText text printed on the front of the card. Reach
// out to
// [support@increase.com](mailto:support@increase.com) for more information.
type PhysicalCardProfileFrontText struct {
	// The first line of text on the front of the card.
	Line1 string `json:"line1"`
	// The second line of text on the front of the card. Providing a second line
	// moves
	// the first line slightly higher and prints the second line in the spot where
	// the
	// first line would have otherwise been printed.
	Line2 *string `json:"line2"`
}

// PhysicalCardProfileCreateParams models an Increase API object.
type PhysicalCardProfileCreateParams struct {
	// The identifier of the File containing the physical card's carrier image.
	CarrierImageFileID string `json:"carrier_image_file_id"`
	// A phone number the user can contact to receive support for their card.
	ContactPhone string `json:"contact_phone"`
	// A description you can use to identify the Card Profile.
	Description string `json:"description"`
	// The identifier of the File containing the physical card's front image.
	FrontImageFileID string `json:"front_image_file_id"`
	// The identifier for the Program that this Physical Card Profile falls under.
	ProgramID string `json:"program_id"`
	// Text printed on the front of the card. Reach out to
	// [support@increase.com](mailto:support@increase.com) for more information.
	FrontText *PhysicalCardProfileCreateParamsFrontText `json:"front_text,omitempty"`
}

// PhysicalCardProfileCreateParamsFrontText text printed on the front of the
// card. Reach out to
// [support@increase.com](mailto:support@increase.com) for more information.
type PhysicalCardProfileCreateParamsFrontText struct {
	// The first line of text on the front of the card.
	Line1 string `json:"line1"`
	// The second line of text on the front of the card. Providing a second line
	// moves
	// the first line slightly higher and prints the second line in the spot where
	// the
	// first line would have otherwise been printed.
	Line2 *string `json:"line2,omitempty"`
}

// PhysicalCardProfileListParams models an Increase API object.
type PhysicalCardProfileListParams struct {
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
	Limit  *int64                               `json:"limit,omitempty"`
	Status *PhysicalCardProfileListParamsStatus `json:"status,omitempty"`
}

// PhysicalCardProfileListParamsStatus models an Increase API object.
type PhysicalCardProfileListParamsStatus struct {
	// Filter Physical Card Profiles for those with the specified statuses. For GET
	// requests, this should be encoded as a comma-delimited string, such as
	// `?in=one,two,three`.
	In []PhysicalCardProfileListParamsStatusIn `json:"in,omitempty"`
}

// PhysicalCardProfileCloneParams models an Increase API object.
type PhysicalCardProfileCloneParams struct {
	// The identifier of the File containing the physical card's carrier image.
	CarrierImageFileID *string `json:"carrier_image_file_id,omitempty"`
	// A phone number the user can contact to receive support for their card.
	ContactPhone *string `json:"contact_phone,omitempty"`
	// A description you can use to identify the Card Profile.
	Description *string `json:"description,omitempty"`
	// The identifier of the File containing the physical card's front image.
	FrontImageFileID *string `json:"front_image_file_id,omitempty"`
	// Text printed on the front of the card. Reach out to
	// [support@increase.com](mailto:support@increase.com) for more information.
	FrontText *PhysicalCardProfileCloneParamsFrontText `json:"front_text,omitempty"`
	// The identifier of the Program to use for the cloned Physical Card Profile.
	ProgramID *string `json:"program_id,omitempty"`
}

// PhysicalCardProfileCloneParamsFrontText text printed on the front of the
// card. Reach out to
// [support@increase.com](mailto:support@increase.com) for more information.
type PhysicalCardProfileCloneParamsFrontText struct {
	// The first line of text on the front of the card.
	Line1 string `json:"line1"`
	// The second line of text on the front of the card. Providing a second line
	// moves
	// the first line slightly higher and prints the second line in the spot where
	// the
	// first line would have otherwise been printed.
	Line2 *string `json:"line2,omitempty"`
}

// PhysicalCardProfileCreator the creator of this Physical Card Profile.
type PhysicalCardProfileCreator string

const (
	PhysicalCardProfileCreatorIncrease PhysicalCardProfileCreator = "increase"
	PhysicalCardProfileCreatorUser     PhysicalCardProfileCreator = "user"
)

// IsKnown reports whether PhysicalCardProfileCreator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PhysicalCardProfileCreator) IsKnown() bool {
	switch r {
	case PhysicalCardProfileCreatorIncrease, PhysicalCardProfileCreatorUser:
		return true
	}
	return false
}

// PhysicalCardProfileStatus the status of the Physical Card Profile.
type PhysicalCardProfileStatus string

const (
	PhysicalCardProfileStatusPendingCreating   PhysicalCardProfileStatus = "pending_creating"
	PhysicalCardProfileStatusPendingReviewing  PhysicalCardProfileStatus = "pending_reviewing"
	PhysicalCardProfileStatusRejected          PhysicalCardProfileStatus = "rejected"
	PhysicalCardProfileStatusPendingSubmitting PhysicalCardProfileStatus = "pending_submitting"
	PhysicalCardProfileStatusActive            PhysicalCardProfileStatus = "active"
	PhysicalCardProfileStatusArchived          PhysicalCardProfileStatus = "archived"
)

// IsKnown reports whether PhysicalCardProfileStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PhysicalCardProfileStatus) IsKnown() bool {
	switch r {
	case PhysicalCardProfileStatusPendingCreating, PhysicalCardProfileStatusPendingReviewing, PhysicalCardProfileStatusRejected, PhysicalCardProfileStatusPendingSubmitting, PhysicalCardProfileStatusActive, PhysicalCardProfileStatusArchived:
		return true
	}
	return false
}

// PhysicalCardProfileType A constant representing the object's type. For this
// resource it will always be
// `physical_card_profile`.
type PhysicalCardProfileType string

const (
	PhysicalCardProfileTypePhysicalCardProfile PhysicalCardProfileType = "physical_card_profile"
)

// IsKnown reports whether PhysicalCardProfileType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PhysicalCardProfileType) IsKnown() bool {
	return r == PhysicalCardProfileTypePhysicalCardProfile
}

// PhysicalCardProfileListParamsStatusIn models an Increase API object.
type PhysicalCardProfileListParamsStatusIn string

const (
	PhysicalCardProfileListParamsStatusInPendingCreating   PhysicalCardProfileListParamsStatusIn = "pending_creating"
	PhysicalCardProfileListParamsStatusInPendingReviewing  PhysicalCardProfileListParamsStatusIn = "pending_reviewing"
	PhysicalCardProfileListParamsStatusInRejected          PhysicalCardProfileListParamsStatusIn = "rejected"
	PhysicalCardProfileListParamsStatusInPendingSubmitting PhysicalCardProfileListParamsStatusIn = "pending_submitting"
	PhysicalCardProfileListParamsStatusInActive            PhysicalCardProfileListParamsStatusIn = "active"
	PhysicalCardProfileListParamsStatusInArchived          PhysicalCardProfileListParamsStatusIn = "archived"
)

// IsKnown reports whether PhysicalCardProfileListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PhysicalCardProfileListParamsStatusIn) IsKnown() bool {
	switch r {
	case PhysicalCardProfileListParamsStatusInPendingCreating, PhysicalCardProfileListParamsStatusInPendingReviewing, PhysicalCardProfileListParamsStatusInRejected, PhysicalCardProfileListParamsStatusInPendingSubmitting, PhysicalCardProfileListParamsStatusInActive, PhysicalCardProfileListParamsStatusInArchived:
		return true
	}
	return false
}
