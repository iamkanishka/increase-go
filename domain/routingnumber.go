// This file models Increase API resources and requests for the
// RoutingNumberService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

// RoutingNumberListResponse routing numbers are used to identify your bank in
// a financial transaction.
type RoutingNumberListResponse struct {
	// This routing number's support for ACH Transfers.
	ACHTransfers RoutingNumberListResponseACHTransfers `json:"ach_transfers"`
	// This routing number's support for FedNow Transfers.
	FednowTransfers RoutingNumberListResponseFednowTransfers `json:"fednow_transfers"`
	// The name of the financial institution belonging to a routing number.
	Name string `json:"name"`
	// This routing number's support for Real-Time Payments Transfers.
	RealTimePaymentsTransfers RoutingNumberListResponseRealTimePaymentsTransfers `json:"real_time_payments_transfers"`
	// The nine digit routing number identifier.
	RoutingNumber string `json:"routing_number"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `routing_number`.
	Type RoutingNumberListResponseType `json:"type"`
	// This routing number's support for Wire Transfers.
	WireTransfers RoutingNumberListResponseWireTransfers `json:"wire_transfers"`
}

// RoutingNumberListParams models an Increase API object.
type RoutingNumberListParams struct {
	// Filter financial institutions by routing number.
	RoutingNumber string `json:"routing_number"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
}

// RoutingNumberListResponseACHTransfers this routing number's support for ACH
// Transfers.
type RoutingNumberListResponseACHTransfers string

const (
	RoutingNumberListResponseACHTransfersSupported    RoutingNumberListResponseACHTransfers = "supported"
	RoutingNumberListResponseACHTransfersNotSupported RoutingNumberListResponseACHTransfers = "not_supported"
)

// IsKnown reports whether RoutingNumberListResponseACHTransfers is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RoutingNumberListResponseACHTransfers) IsKnown() bool {
	switch r {
	case RoutingNumberListResponseACHTransfersSupported, RoutingNumberListResponseACHTransfersNotSupported:
		return true
	}
	return false
}

// RoutingNumberListResponseFednowTransfers this routing number's support for
// FedNow Transfers.
type RoutingNumberListResponseFednowTransfers string

const (
	RoutingNumberListResponseFednowTransfersSupported    RoutingNumberListResponseFednowTransfers = "supported"
	RoutingNumberListResponseFednowTransfersNotSupported RoutingNumberListResponseFednowTransfers = "not_supported"
)

// IsKnown reports whether RoutingNumberListResponseFednowTransfers is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RoutingNumberListResponseFednowTransfers) IsKnown() bool {
	switch r {
	case RoutingNumberListResponseFednowTransfersSupported, RoutingNumberListResponseFednowTransfersNotSupported:
		return true
	}
	return false
}

// RoutingNumberListResponseRealTimePaymentsTransfers this routing number's
// support for Real-Time Payments Transfers.
type RoutingNumberListResponseRealTimePaymentsTransfers string

const (
	RoutingNumberListResponseRealTimePaymentsTransfersSupported    RoutingNumberListResponseRealTimePaymentsTransfers = "supported"
	RoutingNumberListResponseRealTimePaymentsTransfersNotSupported RoutingNumberListResponseRealTimePaymentsTransfers = "not_supported"
)

// IsKnown reports whether RoutingNumberListResponseRealTimePaymentsTransfers is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RoutingNumberListResponseRealTimePaymentsTransfers) IsKnown() bool {
	switch r {
	case RoutingNumberListResponseRealTimePaymentsTransfersSupported, RoutingNumberListResponseRealTimePaymentsTransfersNotSupported:
		return true
	}
	return false
}

// RoutingNumberListResponseType A constant representing the object's type. For
// this resource it will always be
// `routing_number`.
type RoutingNumberListResponseType string

const (
	RoutingNumberListResponseTypeRoutingNumber RoutingNumberListResponseType = "routing_number"
)

// IsKnown reports whether RoutingNumberListResponseType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RoutingNumberListResponseType) IsKnown() bool {
	return r == RoutingNumberListResponseTypeRoutingNumber
}

// RoutingNumberListResponseWireTransfers this routing number's support for
// Wire Transfers.
type RoutingNumberListResponseWireTransfers string

const (
	RoutingNumberListResponseWireTransfersSupported    RoutingNumberListResponseWireTransfers = "supported"
	RoutingNumberListResponseWireTransfersNotSupported RoutingNumberListResponseWireTransfers = "not_supported"
)

// IsKnown reports whether RoutingNumberListResponseWireTransfers is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RoutingNumberListResponseWireTransfers) IsKnown() bool {
	switch r {
	case RoutingNumberListResponseWireTransfersSupported, RoutingNumberListResponseWireTransfersNotSupported:
		return true
	}
	return false
}
