// This file models Increase API resources and requests for the
// WireDrawdownRequestService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// WireDrawdownRequest wire drawdown requests enable you to request that
// someone else send you a wire.
// Because there is nuance to making sure your counterparty's bank processes
// these
// correctly, we ask that you reach out to
// [support@increase.com](mailto:support@increase.com) to enable this feature
// so we
// can help you plan your integration. For more information, see our
// [Wire Drawdown Requests
// documentation](/documentation/wire-drawdown-requests).
type WireDrawdownRequest struct {
	// The Wire drawdown request identifier.
	ID string `json:"id"`
	// The Account Number to which the debtor—the recipient of this request—is
	// being
	// requested to send funds.
	AccountNumberID string `json:"account_number_id"`
	// The amount being requested in cents.
	Amount int64 `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the wire drawdown request was created.
	CreatedAt time.Time `json:"created_at"`
	// The creditor's address.
	CreditorAddress WireDrawdownRequestCreditorAddress `json:"creditor_address"`
	// The creditor's name.
	CreditorName string `json:"creditor_name"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the amount
	// being
	// requested. Will always be "USD".
	Currency string `json:"currency"`
	// The debtor's account number.
	DebtorAccountNumber string `json:"debtor_account_number"`
	// The debtor's address.
	DebtorAddress WireDrawdownRequestDebtorAddress `json:"debtor_address"`
	// The debtor's external account identifier.
	DebtorExternalAccountID *string `json:"debtor_external_account_id"`
	// The debtor's name.
	DebtorName string `json:"debtor_name"`
	// The debtor's routing number.
	DebtorRoutingNumber string `json:"debtor_routing_number"`
	// A free-form reference string set by the sender, to be mirrored back in the
	// subsequent wire transfer.
	EndToEndIdentification *string `json:"end_to_end_identification"`
	// If the recipient fulfills the drawdown request by sending funds, then this
	// will
	// be the identifier of the corresponding Transaction.
	FulfillmentInboundWireTransferID *string `json:"fulfillment_inbound_wire_transfer_id"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// The lifecycle status of the drawdown request.
	Status WireDrawdownRequestStatus `json:"status"`
	// After the drawdown request is submitted to Fedwire, this will contain
	// supplemental details.
	Submission *WireDrawdownRequestSubmission `json:"submission"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `wire_drawdown_request`.
	Type WireDrawdownRequestType `json:"type"`
	// The unique end-to-end transaction reference
	// ([UETR](https://www.swift.com/payments/what-unique-end-end-transaction-reference-uetr))
	// of the drawdown request.
	UniqueEndToEndTransactionReference *string `json:"unique_end_to_end_transaction_reference"`
	// Remittance information the debtor will see as part of the drawdown request.
	UnstructuredRemittanceInformation string `json:"unstructured_remittance_information"`
}

// WireDrawdownRequestCreditorAddress the creditor's address.
type WireDrawdownRequestCreditorAddress struct {
	// The city, district, town, or village of the address.
	City string `json:"city"`
	// The two-letter
	// [ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2) code
	// for
	// the country of the address.
	Country string `json:"country"`
	// The first line of the address.
	Line1 string `json:"line1"`
	// The second line of the address.
	Line2 *string `json:"line2"`
	// The ZIP code of the address.
	PostalCode *string `json:"postal_code"`
	// The address state.
	State *string `json:"state"`
}

// WireDrawdownRequestDebtorAddress the debtor's address.
type WireDrawdownRequestDebtorAddress struct {
	// The city, district, town, or village of the address.
	City string `json:"city"`
	// The two-letter
	// [ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2) code
	// for
	// the country of the address.
	Country string `json:"country"`
	// The first line of the address.
	Line1 string `json:"line1"`
	// The second line of the address.
	Line2 *string `json:"line2"`
	// The ZIP code of the address.
	PostalCode *string `json:"postal_code"`
	// The address state.
	State *string `json:"state"`
}

// WireDrawdownRequestSubmission after the drawdown request is submitted to
// Fedwire, this will contain
// supplemental details.
type WireDrawdownRequestSubmission struct {
	// The input message accountability data (IMAD) uniquely identifying the
	// submission
	// with Fedwire.
	InputMessageAccountabilityData string `json:"input_message_accountability_data"`
}

// WireDrawdownRequestCreateParams models an Increase API object.
type WireDrawdownRequestCreateParams struct {
	// The Account Number to which the debtor should send funds.
	AccountNumberID string `json:"account_number_id"`
	// The amount requested from the debtor, in USD cents.
	Amount int64 `json:"amount"`
	// The creditor's address.
	CreditorAddress WireDrawdownRequestCreateParamsCreditorAddress `json:"creditor_address"`
	// The creditor's name.
	CreditorName string `json:"creditor_name"`
	// The debtor's address.
	DebtorAddress WireDrawdownRequestCreateParamsDebtorAddress `json:"debtor_address"`
	// The debtor's name.
	DebtorName string `json:"debtor_name"`
	// Remittance information the debtor will see as part of the request.
	UnstructuredRemittanceInformation string `json:"unstructured_remittance_information"`
	// Determines who bears the cost of the drawdown request. Defaults to `shared`
	// if
	// not specified.
	ChargeBearer *WireDrawdownRequestCreateParamsChargeBearer `json:"charge_bearer,omitempty"`
	// The debtor's account number.
	DebtorAccountNumber *string `json:"debtor_account_number,omitempty"`
	// The ID of an External Account to initiate a transfer to. If this parameter
	// is
	// provided, `debtor_account_number` and `debtor_routing_number` must be
	// absent.
	DebtorExternalAccountID *string `json:"debtor_external_account_id,omitempty"`
	// The debtor's routing number.
	DebtorRoutingNumber *string `json:"debtor_routing_number,omitempty"`
	// A free-form reference string set by the sender mirrored back in the
	// subsequent
	// wire transfer.
	EndToEndIdentification *string `json:"end_to_end_identification,omitempty"`
}

// WireDrawdownRequestCreateParamsCreditorAddress the creditor's address.
type WireDrawdownRequestCreateParamsCreditorAddress struct {
	// The city, district, town, or village of the address.
	City string `json:"city"`
	// The two-letter
	// [ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2) code
	// for
	// the country of the address.
	Country string `json:"country"`
	// The first line of the address. This is usually the street number and street.
	Line1 string `json:"line1"`
	// The second line of the address. This might be the floor or room number.
	Line2 *string `json:"line2,omitempty"`
	// The ZIP code of the address.
	PostalCode *string `json:"postal_code,omitempty"`
	// The address state.
	State *string `json:"state,omitempty"`
}

// WireDrawdownRequestCreateParamsDebtorAddress the debtor's address.
type WireDrawdownRequestCreateParamsDebtorAddress struct {
	// The city, district, town, or village of the address.
	City string `json:"city"`
	// The two-letter
	// [ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2) code
	// for
	// the country of the address.
	Country string `json:"country"`
	// The first line of the address. This is usually the street number and street.
	Line1 string `json:"line1"`
	// The second line of the address. This might be the floor or room number.
	Line2 *string `json:"line2,omitempty"`
	// The ZIP code of the address.
	PostalCode *string `json:"postal_code,omitempty"`
	// The address state.
	State *string `json:"state,omitempty"`
}

// WireDrawdownRequestListParams models an Increase API object.
type WireDrawdownRequestListParams struct {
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
	Status *WireDrawdownRequestListParamsStatus `json:"status,omitempty"`
}

// WireDrawdownRequestListParamsStatus models an Increase API object.
type WireDrawdownRequestListParamsStatus struct {
	// Filter Wire Drawdown Requests for those with the specified status. For GET
	// requests, this should be encoded as a comma-delimited string, such as
	// `?in=one,two,three`.
	In []WireDrawdownRequestListParamsStatusIn `json:"in,omitempty"`
}

// WireDrawdownRequestStatus the lifecycle status of the drawdown request.
type WireDrawdownRequestStatus string

const (
	WireDrawdownRequestStatusPendingSubmission WireDrawdownRequestStatus = "pending_submission"
	WireDrawdownRequestStatusFulfilled         WireDrawdownRequestStatus = "fulfilled"
	WireDrawdownRequestStatusPendingResponse   WireDrawdownRequestStatus = "pending_response"
	WireDrawdownRequestStatusRefused           WireDrawdownRequestStatus = "refused"
)

// IsKnown reports whether WireDrawdownRequestStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r WireDrawdownRequestStatus) IsKnown() bool {
	switch r {
	case WireDrawdownRequestStatusPendingSubmission, WireDrawdownRequestStatusFulfilled, WireDrawdownRequestStatusPendingResponse, WireDrawdownRequestStatusRefused:
		return true
	}
	return false
}

// WireDrawdownRequestType A constant representing the object's type. For this
// resource it will always be
// `wire_drawdown_request`.
type WireDrawdownRequestType string

const (
	WireDrawdownRequestTypeWireDrawdownRequest WireDrawdownRequestType = "wire_drawdown_request"
)

// IsKnown reports whether WireDrawdownRequestType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r WireDrawdownRequestType) IsKnown() bool {
	return r == WireDrawdownRequestTypeWireDrawdownRequest
}

// WireDrawdownRequestCreateParamsChargeBearer determines who bears the cost of
// the drawdown request. Defaults to `shared` if
// not specified.
type WireDrawdownRequestCreateParamsChargeBearer string

const (
	WireDrawdownRequestCreateParamsChargeBearerShared       WireDrawdownRequestCreateParamsChargeBearer = "shared"
	WireDrawdownRequestCreateParamsChargeBearerDebtor       WireDrawdownRequestCreateParamsChargeBearer = "debtor"
	WireDrawdownRequestCreateParamsChargeBearerCreditor     WireDrawdownRequestCreateParamsChargeBearer = "creditor"
	WireDrawdownRequestCreateParamsChargeBearerServiceLevel WireDrawdownRequestCreateParamsChargeBearer = "service_level"
)

// IsKnown reports whether WireDrawdownRequestCreateParamsChargeBearer is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r WireDrawdownRequestCreateParamsChargeBearer) IsKnown() bool {
	switch r {
	case WireDrawdownRequestCreateParamsChargeBearerShared, WireDrawdownRequestCreateParamsChargeBearerDebtor, WireDrawdownRequestCreateParamsChargeBearerCreditor, WireDrawdownRequestCreateParamsChargeBearerServiceLevel:
		return true
	}
	return false
}

// WireDrawdownRequestListParamsStatusIn models an Increase API object.
type WireDrawdownRequestListParamsStatusIn string

const (
	WireDrawdownRequestListParamsStatusInPendingSubmission WireDrawdownRequestListParamsStatusIn = "pending_submission"
	WireDrawdownRequestListParamsStatusInFulfilled         WireDrawdownRequestListParamsStatusIn = "fulfilled"
	WireDrawdownRequestListParamsStatusInPendingResponse   WireDrawdownRequestListParamsStatusIn = "pending_response"
	WireDrawdownRequestListParamsStatusInRefused           WireDrawdownRequestListParamsStatusIn = "refused"
)

// IsKnown reports whether WireDrawdownRequestListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r WireDrawdownRequestListParamsStatusIn) IsKnown() bool {
	switch r {
	case WireDrawdownRequestListParamsStatusInPendingSubmission, WireDrawdownRequestListParamsStatusInFulfilled, WireDrawdownRequestListParamsStatusInPendingResponse, WireDrawdownRequestListParamsStatusInRefused:
		return true
	}
	return false
}
