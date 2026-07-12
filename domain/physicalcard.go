// This file models Increase API resources and requests for the
// PhysicalCardService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// PhysicalCard custom physical Visa cards that are shipped to your customers.
// The artwork is
// configurable by a connected [Card
// Profile](/documentation/api#card-profiles).
// The same Card can be used for multiple Physical Cards. Printing cards incurs
// a
// fee. Please contact [support@increase.com](mailto:support@increase.com) for
// pricing!
type PhysicalCard struct {
	// The physical card identifier.
	ID string `json:"id"`
	// The identifier for the Card this Physical Card represents.
	CardID string `json:"card_id"`
	// Details about the cardholder, as it appears on the printed card.
	Cardholder PhysicalCardCardholder `json:"cardholder"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Physical Card was created.
	CreatedAt time.Time `json:"created_at"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// The Physical Card Profile used for this Physical Card.
	PhysicalCardProfileID *string `json:"physical_card_profile_id"`
	// The details used to ship this physical card.
	Shipment PhysicalCardShipment `json:"shipment"`
	// The status of the Physical Card.
	Status PhysicalCardStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `physical_card`.
	Type PhysicalCardType `json:"type"`
}

// PhysicalCardCardholder details about the cardholder, as it appears on the
// printed card.
type PhysicalCardCardholder struct {
	// The cardholder's first name.
	FirstName string `json:"first_name"`
	// The cardholder's last name.
	LastName string `json:"last_name"`
}

// PhysicalCardShipment the details used to ship this physical card.
type PhysicalCardShipment struct {
	// The location to where the card's packing label is addressed.
	Address PhysicalCardShipmentAddress `json:"address"`
	// The shipping method.
	Method PhysicalCardShipmentMethod `json:"method"`
	// When this physical card should be produced by the card printer. The default
	// timeline is the day after the card printer receives the order, except for
	// `FEDEX_PRIORITY_OVERNIGHT` cards, which default to `SAME_DAY`. To use faster
	// production methods, please reach out to
	// [support@increase.com](mailto:support@increase.com).
	Schedule PhysicalCardShipmentSchedule `json:"schedule"`
	// The status of this shipment.
	Status PhysicalCardShipmentStatus `json:"status"`
	// Tracking details for the shipment.
	Tracking *PhysicalCardShipmentTracking `json:"tracking"`
}

// PhysicalCardShipmentAddress the location to where the card's packing label
// is addressed.
type PhysicalCardShipmentAddress struct {
	// The city of the shipping address.
	City string `json:"city"`
	// The country of the shipping address.
	Country string `json:"country"`
	// The first line of the shipping address.
	Line1 string `json:"line1"`
	// The second line of the shipping address.
	Line2 *string `json:"line2"`
	// The third line of the shipping address.
	Line3 *string `json:"line3"`
	// The name of the recipient.
	Name string `json:"name"`
	// The postal code of the shipping address.
	PostalCode string `json:"postal_code"`
	// The state of the shipping address.
	State string `json:"state"`
}

// PhysicalCardShipmentTracking tracking details for the shipment.
type PhysicalCardShipmentTracking struct {
	// The tracking number. Not available for USPS shipments.
	Number *string `json:"number"`
	// For returned shipments, the tracking number of the return shipment.
	ReturnNumber *string `json:"return_number"`
	// For returned shipments, this describes why the package was returned.
	ReturnReason *string `json:"return_reason"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the fulfillment provider marked the card as ready for pick-up by the
	// shipment
	// carrier.
	ShippedAt time.Time `json:"shipped_at"`
	// Tracking updates relating to the physical card's delivery.
	Updates []PhysicalCardShipmentTrackingUpdate `json:"updates"`
}

// PhysicalCardShipmentTrackingUpdate models an Increase API object.
type PhysicalCardShipmentTrackingUpdate struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time when
	// the
	// carrier expects the card to be delivered.
	CarrierEstimatedDeliveryAt *time.Time `json:"carrier_estimated_delivery_at"`
	// The type of tracking event.
	Category PhysicalCardShipmentTrackingUpdatesCategory `json:"category"`
	// The city where the event took place.
	City *string `json:"city"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the tracking event took place.
	CreatedAt time.Time `json:"created_at"`
	// The postal code where the event took place.
	PostalCode *string `json:"postal_code"`
	// The state where the event took place.
	State *string `json:"state"`
}

// PhysicalCardCreateParams models an Increase API object.
type PhysicalCardCreateParams struct {
	// The underlying card representing this physical card.
	CardID string `json:"card_id"`
	// Details about the cardholder, as it will appear on the physical card.
	Cardholder PhysicalCardCreateParamsCardholder `json:"cardholder"`
	// The details used to ship this physical card.
	Shipment PhysicalCardCreateParamsShipment `json:"shipment"`
	// The physical card profile to use for this physical card. The latest default
	// physical card profile will be used if not provided.
	PhysicalCardProfileID *string `json:"physical_card_profile_id,omitempty"`
}

// PhysicalCardCreateParamsCardholder details about the cardholder, as it will
// appear on the physical card.
type PhysicalCardCreateParamsCardholder struct {
	// The cardholder's first name.
	FirstName string `json:"first_name"`
	// The cardholder's last name.
	LastName string `json:"last_name"`
}

// PhysicalCardCreateParamsShipment the details used to ship this physical
// card.
type PhysicalCardCreateParamsShipment struct {
	// The address to where the card should be shipped.
	Address PhysicalCardCreateParamsShipmentAddress `json:"address"`
	// The shipping method to use.
	Method PhysicalCardCreateParamsShipmentMethod `json:"method"`
	// When this physical card should be produced by the card printer. The default
	// timeline is the day after the card printer receives the order, except for
	// `FEDEX_PRIORITY_OVERNIGHT` cards, which default to `SAME_DAY`. To use faster
	// production methods, please reach out to
	// [support@increase.com](mailto:support@increase.com).
	Schedule *PhysicalCardCreateParamsShipmentSchedule `json:"schedule,omitempty"`
}

// PhysicalCardCreateParamsShipmentAddress the address to where the card should
// be shipped.
type PhysicalCardCreateParamsShipmentAddress struct {
	// The city of the shipping address.
	City string `json:"city"`
	// The first line of the shipping address.
	Line1 string `json:"line1"`
	// The name of the recipient.
	Name string `json:"name"`
	// The postal code of the shipping address.
	PostalCode string `json:"postal_code"`
	// The state of the shipping address.
	State string `json:"state"`
	// The two-character ISO 3166-1 code of the country where the card should be
	// shipped (e.g., `US`). Please reach out to
	// [support@increase.com](mailto:support@increase.com) to ship cards
	// internationally.
	Country *string `json:"country,omitempty"`
	// The second line of the shipping address.
	Line2 *string `json:"line2,omitempty"`
	// The third line of the shipping address.
	Line3 *string `json:"line3,omitempty"`
	// The phone number of the recipient.
	PhoneNumber *string `json:"phone_number,omitempty"`
}

// PhysicalCardUpdateParams models an Increase API object.
type PhysicalCardUpdateParams struct {
	// The status to update the Physical Card to.
	Status PhysicalCardUpdateParamsStatus `json:"status"`
}

// PhysicalCardListParams models an Increase API object.
type PhysicalCardListParams struct {
	// Filter Physical Cards to ones belonging to the specified Card.
	CardID    *string                          `json:"card_id,omitempty"`
	CreatedAt *PhysicalCardListParamsCreatedAt `json:"created_at,omitempty"`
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

// PhysicalCardListParamsCreatedAt models an Increase API object.
type PhysicalCardListParamsCreatedAt struct {
	// Return results after this [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601)
	// timestamp.
	After *time.Time `json:"after,omitempty"`
	// Return results before this [ISO
	// 8601](https://en.wikipedia.org/wiki/ISO_8601)
	// timestamp.
	Before *time.Time `json:"before,omitempty"`
	// Return results on or after this
	// [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) timestamp.
	OnOrAfter *time.Time `json:"on_or_after,omitempty"`
	// Return results on or before this
	// [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) timestamp.
	OnOrBefore *time.Time `json:"on_or_before,omitempty"`
}

// PhysicalCardShipmentMethod the shipping method.
type PhysicalCardShipmentMethod string

const (
	PhysicalCardShipmentMethodUsps                   PhysicalCardShipmentMethod = "usps"
	PhysicalCardShipmentMethodFedexPriorityOvernight PhysicalCardShipmentMethod = "fedex_priority_overnight"
	PhysicalCardShipmentMethodFedex2Day              PhysicalCardShipmentMethod = "fedex_2_day"
	PhysicalCardShipmentMethodDhlWorldwideExpress    PhysicalCardShipmentMethod = "dhl_worldwide_express"
)

// IsKnown reports whether PhysicalCardShipmentMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PhysicalCardShipmentMethod) IsKnown() bool {
	switch r {
	case PhysicalCardShipmentMethodUsps, PhysicalCardShipmentMethodFedexPriorityOvernight, PhysicalCardShipmentMethodFedex2Day, PhysicalCardShipmentMethodDhlWorldwideExpress:
		return true
	}
	return false
}

// PhysicalCardShipmentSchedule when this physical card should be produced by
// the card printer. The default
// timeline is the day after the card printer receives the order, except for
// `FEDEX_PRIORITY_OVERNIGHT` cards, which default to `SAME_DAY`. To use faster
// production methods, please reach out to
// [support@increase.com](mailto:support@increase.com).
type PhysicalCardShipmentSchedule string

const (
	PhysicalCardShipmentScheduleNextDay PhysicalCardShipmentSchedule = "next_day"
	PhysicalCardShipmentScheduleSameDay PhysicalCardShipmentSchedule = "same_day"
)

// IsKnown reports whether PhysicalCardShipmentSchedule is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PhysicalCardShipmentSchedule) IsKnown() bool {
	switch r {
	case PhysicalCardShipmentScheduleNextDay, PhysicalCardShipmentScheduleSameDay:
		return true
	}
	return false
}

// PhysicalCardShipmentStatus the status of this shipment.
type PhysicalCardShipmentStatus string

const (
	PhysicalCardShipmentStatusPending           PhysicalCardShipmentStatus = "pending"
	PhysicalCardShipmentStatusCanceled          PhysicalCardShipmentStatus = "canceled"
	PhysicalCardShipmentStatusSubmitted         PhysicalCardShipmentStatus = "submitted"
	PhysicalCardShipmentStatusAcknowledged      PhysicalCardShipmentStatus = "acknowledged"
	PhysicalCardShipmentStatusRejected          PhysicalCardShipmentStatus = "rejected"
	PhysicalCardShipmentStatusShipped           PhysicalCardShipmentStatus = "shipped"
	PhysicalCardShipmentStatusReturned          PhysicalCardShipmentStatus = "returned"
	PhysicalCardShipmentStatusRequiresAttention PhysicalCardShipmentStatus = "requires_attention"
)

// IsKnown reports whether PhysicalCardShipmentStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PhysicalCardShipmentStatus) IsKnown() bool {
	switch r {
	case PhysicalCardShipmentStatusPending, PhysicalCardShipmentStatusCanceled, PhysicalCardShipmentStatusSubmitted, PhysicalCardShipmentStatusAcknowledged, PhysicalCardShipmentStatusRejected, PhysicalCardShipmentStatusShipped, PhysicalCardShipmentStatusReturned, PhysicalCardShipmentStatusRequiresAttention:
		return true
	}
	return false
}

// PhysicalCardShipmentTrackingUpdatesCategory the type of tracking event.
type PhysicalCardShipmentTrackingUpdatesCategory string

const (
	PhysicalCardShipmentTrackingUpdatesCategoryInTransit            PhysicalCardShipmentTrackingUpdatesCategory = "in_transit"
	PhysicalCardShipmentTrackingUpdatesCategoryProcessedForDelivery PhysicalCardShipmentTrackingUpdatesCategory = "processed_for_delivery"
	PhysicalCardShipmentTrackingUpdatesCategoryDelivered            PhysicalCardShipmentTrackingUpdatesCategory = "delivered"
	PhysicalCardShipmentTrackingUpdatesCategoryDeliveryIssue        PhysicalCardShipmentTrackingUpdatesCategory = "delivery_issue"
	PhysicalCardShipmentTrackingUpdatesCategoryReturningToSender    PhysicalCardShipmentTrackingUpdatesCategory = "returning_to_sender"
	PhysicalCardShipmentTrackingUpdatesCategoryReturnedToSender     PhysicalCardShipmentTrackingUpdatesCategory = "returned_to_sender"
)

// IsKnown reports whether PhysicalCardShipmentTrackingUpdatesCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PhysicalCardShipmentTrackingUpdatesCategory) IsKnown() bool {
	switch r {
	case PhysicalCardShipmentTrackingUpdatesCategoryInTransit, PhysicalCardShipmentTrackingUpdatesCategoryProcessedForDelivery, PhysicalCardShipmentTrackingUpdatesCategoryDelivered, PhysicalCardShipmentTrackingUpdatesCategoryDeliveryIssue, PhysicalCardShipmentTrackingUpdatesCategoryReturningToSender, PhysicalCardShipmentTrackingUpdatesCategoryReturnedToSender:
		return true
	}
	return false
}

// PhysicalCardStatus the status of the Physical Card.
type PhysicalCardStatus string

const (
	PhysicalCardStatusActive   PhysicalCardStatus = "active"
	PhysicalCardStatusDisabled PhysicalCardStatus = "disabled"
	PhysicalCardStatusCanceled PhysicalCardStatus = "canceled"
)

// IsKnown reports whether PhysicalCardStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PhysicalCardStatus) IsKnown() bool {
	switch r {
	case PhysicalCardStatusActive, PhysicalCardStatusDisabled, PhysicalCardStatusCanceled:
		return true
	}
	return false
}

// PhysicalCardType A constant representing the object's type. For this
// resource it will always be
// `physical_card`.
type PhysicalCardType string

const (
	PhysicalCardTypePhysicalCard PhysicalCardType = "physical_card"
)

// IsKnown reports whether PhysicalCardType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PhysicalCardType) IsKnown() bool {
	return r == PhysicalCardTypePhysicalCard
}

// PhysicalCardCreateParamsShipmentMethod the shipping method to use.
type PhysicalCardCreateParamsShipmentMethod string

const (
	PhysicalCardCreateParamsShipmentMethodUsps                   PhysicalCardCreateParamsShipmentMethod = "usps"
	PhysicalCardCreateParamsShipmentMethodFedexPriorityOvernight PhysicalCardCreateParamsShipmentMethod = "fedex_priority_overnight"
	PhysicalCardCreateParamsShipmentMethodFedex2Day              PhysicalCardCreateParamsShipmentMethod = "fedex_2_day"
	PhysicalCardCreateParamsShipmentMethodDhlWorldwideExpress    PhysicalCardCreateParamsShipmentMethod = "dhl_worldwide_express"
)

// IsKnown reports whether PhysicalCardCreateParamsShipmentMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PhysicalCardCreateParamsShipmentMethod) IsKnown() bool {
	switch r {
	case PhysicalCardCreateParamsShipmentMethodUsps, PhysicalCardCreateParamsShipmentMethodFedexPriorityOvernight, PhysicalCardCreateParamsShipmentMethodFedex2Day, PhysicalCardCreateParamsShipmentMethodDhlWorldwideExpress:
		return true
	}
	return false
}

// PhysicalCardCreateParamsShipmentSchedule when this physical card should be
// produced by the card printer. The default
// timeline is the day after the card printer receives the order, except for
// `FEDEX_PRIORITY_OVERNIGHT` cards, which default to `SAME_DAY`. To use faster
// production methods, please reach out to
// [support@increase.com](mailto:support@increase.com).
type PhysicalCardCreateParamsShipmentSchedule string

const (
	PhysicalCardCreateParamsShipmentScheduleNextDay PhysicalCardCreateParamsShipmentSchedule = "next_day"
	PhysicalCardCreateParamsShipmentScheduleSameDay PhysicalCardCreateParamsShipmentSchedule = "same_day"
)

// IsKnown reports whether PhysicalCardCreateParamsShipmentSchedule is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PhysicalCardCreateParamsShipmentSchedule) IsKnown() bool {
	switch r {
	case PhysicalCardCreateParamsShipmentScheduleNextDay, PhysicalCardCreateParamsShipmentScheduleSameDay:
		return true
	}
	return false
}

// PhysicalCardUpdateParamsStatus the status to update the Physical Card to.
type PhysicalCardUpdateParamsStatus string

const (
	PhysicalCardUpdateParamsStatusActive   PhysicalCardUpdateParamsStatus = "active"
	PhysicalCardUpdateParamsStatusDisabled PhysicalCardUpdateParamsStatus = "disabled"
	PhysicalCardUpdateParamsStatusCanceled PhysicalCardUpdateParamsStatus = "canceled"
)

// IsKnown reports whether PhysicalCardUpdateParamsStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PhysicalCardUpdateParamsStatus) IsKnown() bool {
	switch r {
	case PhysicalCardUpdateParamsStatusActive, PhysicalCardUpdateParamsStatusDisabled, PhysicalCardUpdateParamsStatusCanceled:
		return true
	}
	return false
}
