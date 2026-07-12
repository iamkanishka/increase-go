// This file models Increase API resources and requests for the
// SimulationPhysicalCardService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// SimulationPhysicalCardCreateParams models an Increase API object.
type SimulationPhysicalCardCreateParams struct {
	// The type of tracking event.
	Category SimulationPhysicalCardCreateParamsCategory `json:"category"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time when
	// the
	// carrier expects the card to be delivered.
	CarrierEstimatedDeliveryAt *time.Time `json:"carrier_estimated_delivery_at,omitempty"`
	// The city where the event took place.
	City *string `json:"city,omitempty"`
	// The postal code where the event took place.
	PostalCode *string `json:"postal_code,omitempty"`
	// The state where the event took place.
	State *string `json:"state,omitempty"`
}

// SimulationPhysicalCardAdvanceShipmentParams models an Increase API object.
type SimulationPhysicalCardAdvanceShipmentParams struct {
	// The shipment status to move the Physical Card to.
	ShipmentStatus SimulationPhysicalCardAdvanceShipmentParamsShipmentStatus `json:"shipment_status"`
}

// SimulationPhysicalCardCreateParamsCategory the type of tracking event.
type SimulationPhysicalCardCreateParamsCategory string

const (
	SimulationPhysicalCardCreateParamsCategoryInTransit            SimulationPhysicalCardCreateParamsCategory = "in_transit"
	SimulationPhysicalCardCreateParamsCategoryProcessedForDelivery SimulationPhysicalCardCreateParamsCategory = "processed_for_delivery"
	SimulationPhysicalCardCreateParamsCategoryDelivered            SimulationPhysicalCardCreateParamsCategory = "delivered"
	SimulationPhysicalCardCreateParamsCategoryDeliveryIssue        SimulationPhysicalCardCreateParamsCategory = "delivery_issue"
	SimulationPhysicalCardCreateParamsCategoryReturningToSender    SimulationPhysicalCardCreateParamsCategory = "returning_to_sender"
	SimulationPhysicalCardCreateParamsCategoryReturnedToSender     SimulationPhysicalCardCreateParamsCategory = "returned_to_sender"
)

// IsKnown reports whether SimulationPhysicalCardCreateParamsCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationPhysicalCardCreateParamsCategory) IsKnown() bool {
	switch r {
	case SimulationPhysicalCardCreateParamsCategoryInTransit, SimulationPhysicalCardCreateParamsCategoryProcessedForDelivery, SimulationPhysicalCardCreateParamsCategoryDelivered, SimulationPhysicalCardCreateParamsCategoryDeliveryIssue, SimulationPhysicalCardCreateParamsCategoryReturningToSender, SimulationPhysicalCardCreateParamsCategoryReturnedToSender:
		return true
	}
	return false
}

// SimulationPhysicalCardAdvanceShipmentParamsShipmentStatus the shipment
// status to move the Physical Card to.
type SimulationPhysicalCardAdvanceShipmentParamsShipmentStatus string

const (
	SimulationPhysicalCardAdvanceShipmentParamsShipmentStatusPending           SimulationPhysicalCardAdvanceShipmentParamsShipmentStatus = "pending"
	SimulationPhysicalCardAdvanceShipmentParamsShipmentStatusCanceled          SimulationPhysicalCardAdvanceShipmentParamsShipmentStatus = "canceled"
	SimulationPhysicalCardAdvanceShipmentParamsShipmentStatusSubmitted         SimulationPhysicalCardAdvanceShipmentParamsShipmentStatus = "submitted"
	SimulationPhysicalCardAdvanceShipmentParamsShipmentStatusAcknowledged      SimulationPhysicalCardAdvanceShipmentParamsShipmentStatus = "acknowledged"
	SimulationPhysicalCardAdvanceShipmentParamsShipmentStatusRejected          SimulationPhysicalCardAdvanceShipmentParamsShipmentStatus = "rejected"
	SimulationPhysicalCardAdvanceShipmentParamsShipmentStatusShipped           SimulationPhysicalCardAdvanceShipmentParamsShipmentStatus = "shipped"
	SimulationPhysicalCardAdvanceShipmentParamsShipmentStatusReturned          SimulationPhysicalCardAdvanceShipmentParamsShipmentStatus = "returned"
	SimulationPhysicalCardAdvanceShipmentParamsShipmentStatusRequiresAttention SimulationPhysicalCardAdvanceShipmentParamsShipmentStatus = "requires_attention"
)

// IsKnown reports whether SimulationPhysicalCardAdvanceShipmentParamsShipmentStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationPhysicalCardAdvanceShipmentParamsShipmentStatus) IsKnown() bool {
	switch r {
	case SimulationPhysicalCardAdvanceShipmentParamsShipmentStatusPending, SimulationPhysicalCardAdvanceShipmentParamsShipmentStatusCanceled, SimulationPhysicalCardAdvanceShipmentParamsShipmentStatusSubmitted, SimulationPhysicalCardAdvanceShipmentParamsShipmentStatusAcknowledged, SimulationPhysicalCardAdvanceShipmentParamsShipmentStatusRejected, SimulationPhysicalCardAdvanceShipmentParamsShipmentStatusShipped, SimulationPhysicalCardAdvanceShipmentParamsShipmentStatusReturned, SimulationPhysicalCardAdvanceShipmentParamsShipmentStatusRequiresAttention:
		return true
	}
	return false
}
