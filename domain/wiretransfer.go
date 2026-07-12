// This file models Increase API resources and requests for the
// WireTransferService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// WireTransfer wire transfers move funds between your Increase account and any
// other account
// accessible by Fedwire.
type WireTransfer struct {
	// The wire transfer's identifier.
	ID string `json:"id"`
	// The Account to which the transfer belongs.
	AccountID string `json:"account_id"`
	// The destination account number.
	AccountNumber string `json:"account_number"`
	// The transfer amount in USD cents.
	Amount int64 `json:"amount"`
	// If your account requires approvals for transfers and the transfer was
	// approved,
	// this will contain details of the approval.
	Approval *WireTransferApproval `json:"approval"`
	// If your account requires approvals for transfers and the transfer was not
	// approved, this will contain details of the cancellation.
	Cancellation *WireTransferCancellation `json:"cancellation"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was created.
	CreatedAt time.Time `json:"created_at"`
	// What object created the transfer, either via the API or the dashboard.
	CreatedBy *WireTransferCreatedBy `json:"created_by"`
	// The person or business that is receiving the funds from the transfer.
	Creditor *WireTransferCreditor `json:"creditor"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transfer's
	// currency. For wire transfers this is always equal to `usd`.
	Currency WireTransferCurrency `json:"currency"`
	// The person or business whose funds are being transferred.
	Debtor *WireTransferDebtor `json:"debtor"`
	// The identifier of the External Account the transfer was made to, if any.
	ExternalAccountID *string `json:"external_account_id"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// The ID of an Inbound Wire Drawdown Request in response to which this
	// transfer
	// was sent.
	InboundWireDrawdownRequestID *string `json:"inbound_wire_drawdown_request_id"`
	// The transfer's network.
	Network WireTransferNetwork `json:"network"`
	// The ID for the pending transaction representing the transfer. A pending
	// transaction is created when the transfer
	// [requires approval](https://increase.com/documentation/transfer-approvals#transfer-approvals)
	// by someone else in your organization.
	PendingTransactionID *string `json:"pending_transaction_id"`
	// Remittance information sent with the wire transfer.
	Remittance *WireTransferRemittance `json:"remittance"`
	// If your transfer is reversed, this will contain details of the reversal.
	Reversal *WireTransferReversal `json:"reversal"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN).
	RoutingNumber string `json:"routing_number"`
	// The Account Number that was passed to the wire's recipient.
	SourceAccountNumberID *string `json:"source_account_number_id"`
	// The lifecycle status of the transfer.
	Status WireTransferStatus `json:"status"`
	// After the transfer is submitted to Fedwire, this will contain supplemental
	// details.
	Submission *WireTransferSubmission `json:"submission"`
	// The ID for the transaction funding the transfer.
	TransactionID *string `json:"transaction_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `wire_transfer`.
	Type WireTransferType `json:"type"`
	// The unique end-to-end transaction reference
	// ([UETR](https://www.swift.com/payments/what-unique-end-end-transaction-reference-uetr))
	// of the transfer.
	UniqueEndToEndTransactionReference *string `json:"unique_end_to_end_transaction_reference"`
}

// WireTransferApproval if your account requires approvals for transfers and
// the transfer was approved,
// this will contain details of the approval.
type WireTransferApproval struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was approved.
	ApprovedAt time.Time `json:"approved_at"`
	// If the Transfer was approved by a user in the dashboard, the email address
	// of
	// that user.
	ApprovedBy *string `json:"approved_by"`
}

// WireTransferCancellation if your account requires approvals for transfers
// and the transfer was not
// approved, this will contain details of the cancellation.
type WireTransferCancellation struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Transfer was canceled.
	CanceledAt time.Time `json:"canceled_at"`
	// If the Transfer was canceled by a user in the dashboard, the email address
	// of
	// that user.
	CanceledBy *string `json:"canceled_by"`
}

// WireTransferCreatedBy what object created the transfer, either via the API
// or the dashboard.
type WireTransferCreatedBy struct {
	// The type of object that created this transfer.
	Category WireTransferCreatedByCategory `json:"category"`
	// If present, details about the API key that created the transfer.
	APIKey *WireTransferCreatedByAPIKey `json:"api_key"`
	// If present, details about the OAuth Application that created the transfer.
	OAuthApplication *WireTransferCreatedByOAuthApplication `json:"oauth_application"`
	// If present, details about the User that created the transfer.
	User *WireTransferCreatedByUser `json:"user"`
}

// WireTransferCreatedByAPIKey if present, details about the API key that
// created the transfer.
type WireTransferCreatedByAPIKey struct {
	// The description set for the API key when it was created.
	Description *string `json:"description"`
}

// WireTransferCreatedByOAuthApplication if present, details about the OAuth
// Application that created the transfer.
type WireTransferCreatedByOAuthApplication struct {
	// The name of the OAuth Application.
	Name string `json:"name"`
}

// WireTransferCreatedByUser if present, details about the User that created
// the transfer.
type WireTransferCreatedByUser struct {
	// The email address of the User.
	Email string `json:"email"`
}

// WireTransferCreditor the person or business that is receiving the funds from
// the transfer.
type WireTransferCreditor struct {
	// The person or business's address.
	Address *WireTransferCreditorAddress `json:"address"`
	// The person or business's name.
	Name *string `json:"name"`
}

// WireTransferCreditorAddress the person or business's address.
type WireTransferCreditorAddress struct {
	// Unstructured address lines.
	Unstructured *WireTransferCreditorAddressUnstructured `json:"unstructured"`
}

// WireTransferCreditorAddressUnstructured unstructured address lines.
type WireTransferCreditorAddressUnstructured struct {
	// The first line.
	Line1 *string `json:"line1"`
	// The second line.
	Line2 *string `json:"line2"`
	// The third line.
	Line3 *string `json:"line3"`
}

// WireTransferDebtor the person or business whose funds are being transferred.
type WireTransferDebtor struct {
	// The person or business's address.
	Address *WireTransferDebtorAddress `json:"address"`
	// The person or business's name.
	Name *string `json:"name"`
}

// WireTransferDebtorAddress the person or business's address.
type WireTransferDebtorAddress struct {
	// Unstructured address lines.
	Unstructured *WireTransferDebtorAddressUnstructured `json:"unstructured"`
}

// WireTransferDebtorAddressUnstructured unstructured address lines.
type WireTransferDebtorAddressUnstructured struct {
	// The first line.
	Line1 *string `json:"line1"`
	// The second line.
	Line2 *string `json:"line2"`
	// The third line.
	Line3 *string `json:"line3"`
}

// WireTransferRemittance remittance information sent with the wire transfer.
type WireTransferRemittance struct {
	// The type of remittance information being passed.
	Category WireTransferRemittanceCategory `json:"category"`
	// Internal Revenue Service (IRS) tax repayment information. Required if
	// `category`
	// is equal to `tax`.
	Tax *WireTransferRemittanceTax `json:"tax"`
	// Unstructured remittance information. Required if `category` is equal to
	// `unstructured`.
	Unstructured *WireTransferRemittanceUnstructured `json:"unstructured"`
}

// WireTransferRemittanceTax internal Revenue Service (IRS) tax repayment
// information. Required if `category`
// is equal to `tax`.
type WireTransferRemittanceTax struct {
	// The month and year the tax payment is for, in YYYY-MM-DD format. The day is
	// ignored.
	Date time.Time `json:"date"`
	// The 9-digit Tax Identification Number (TIN) or Employer Identification
	// Number
	// (EIN).
	IdentificationNumber string `json:"identification_number"`
	// The 5-character tax type code.
	TypeCode string `json:"type_code"`
}

// WireTransferRemittanceUnstructured unstructured remittance information.
// Required if `category` is equal to
// `unstructured`.
type WireTransferRemittanceUnstructured struct {
	// The message to the beneficiary.
	Message string `json:"message"`
}

// WireTransferReversal if your transfer is reversed, this will contain details
// of the reversal.
type WireTransferReversal struct {
	// The amount that was reversed in USD cents.
	Amount int64 `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the reversal was created.
	CreatedAt time.Time `json:"created_at"`
	// The debtor's routing number.
	DebtorRoutingNumber *string `json:"debtor_routing_number"`
	// The description on the reversal message from Fedwire, set by the reversing
	// bank.
	Description string `json:"description"`
	// The Fedwire cycle date for the wire reversal. The "Fedwire day" begins at
	// 9:00
	// PM Eastern Time on the evening before the `cycle date`.
	InputCycleDate time.Time `json:"input_cycle_date"`
	// The Fedwire transaction identifier.
	InputMessageAccountabilityData string `json:"input_message_accountability_data"`
	// The Fedwire sequence number.
	InputSequenceNumber string `json:"input_sequence_number"`
	// The Fedwire input source identifier.
	InputSource string `json:"input_source"`
	// The sending bank's identifier for the reversal.
	InstructionIdentification *string `json:"instruction_identification"`
	// Additional information about the reason for the reversal.
	ReturnReasonAdditionalInformation *string `json:"return_reason_additional_information"`
	// A code provided by the sending bank giving a reason for the reversal. The
	// common
	// return reason codes are
	// [documented here](/documentation/wire-reversals#reversal-reason-codes).
	ReturnReasonCode *string `json:"return_reason_code"`
	// An Increase-generated description of the `return_reason_code`.
	ReturnReasonCodeDescription *string `json:"return_reason_code_description"`
	// The ID for the Transaction associated with the transfer reversal.
	TransactionID string `json:"transaction_id"`
	// The ID for the Wire Transfer that is being reversed.
	WireTransferID string `json:"wire_transfer_id"`
}

// WireTransferSubmission after the transfer is submitted to Fedwire, this will
// contain supplemental
// details.
type WireTransferSubmission struct {
	// The accountability data for the submission.
	InputMessageAccountabilityData string `json:"input_message_accountability_data"`
	// When this wire transfer was submitted to Fedwire.
	SubmittedAt time.Time `json:"submitted_at"`
}

// WireTransferCreateParams models an Increase API object.
type WireTransferCreateParams struct {
	// The identifier for the account that will send the transfer.
	AccountID string `json:"account_id"`
	// The transfer amount in USD cents.
	Amount int64 `json:"amount"`
	// The person or business that is receiving the funds from the transfer.
	Creditor WireTransferCreateParamsCreditor `json:"creditor"`
	// Additional remittance information related to the wire transfer.
	Remittance WireTransferCreateParamsRemittance `json:"remittance"`
	// The account number for the destination account.
	AccountNumber *string `json:"account_number,omitempty"`
	// The person or business whose funds are being transferred. This is only
	// necessary
	// if you're transferring from a commingled account. Otherwise, we'll use the
	// associated entity's details.
	Debtor *WireTransferCreateParamsDebtor `json:"debtor,omitempty"`
	// The ID of an External Account to initiate a transfer to. If this parameter
	// is
	// provided, `account_number` and `routing_number` must be absent.
	ExternalAccountID *string `json:"external_account_id,omitempty"`
	// The ID of an Inbound Wire Drawdown Request in response to which this
	// transfer is
	// being sent.
	InboundWireDrawdownRequestID *string `json:"inbound_wire_drawdown_request_id,omitempty"`
	// Whether the transfer requires explicit approval via the dashboard or API.
	RequireApproval *bool `json:"require_approval,omitempty"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN) for the
	// destination account.
	RoutingNumber *string `json:"routing_number,omitempty"`
	// The ID of an Account Number that will be passed to the wire's recipient
	SourceAccountNumberID *string `json:"source_account_number_id,omitempty"`
}

// WireTransferCreateParamsCreditor the person or business that is receiving
// the funds from the transfer.
type WireTransferCreateParamsCreditor struct {
	// The person or business's name.
	Name string `json:"name"`
	// The person or business's address.
	Address *WireTransferCreateParamsCreditorAddress `json:"address,omitempty"`
}

// WireTransferCreateParamsCreditorAddress the person or business's address.
type WireTransferCreateParamsCreditorAddress struct {
	// Unstructured address lines.
	Unstructured WireTransferCreateParamsCreditorAddressUnstructured `json:"unstructured"`
}

// WireTransferCreateParamsCreditorAddressUnstructured unstructured address
// lines.
type WireTransferCreateParamsCreditorAddressUnstructured struct {
	// The address line 1.
	Line1 string `json:"line1"`
	// The address line 2.
	Line2 *string `json:"line2,omitempty"`
	// The address line 3.
	Line3 *string `json:"line3,omitempty"`
}

// WireTransferCreateParamsRemittance additional remittance information related
// to the wire transfer.
type WireTransferCreateParamsRemittance struct {
	// The type of remittance information being passed.
	Category WireTransferCreateParamsRemittanceCategory `json:"category"`
	// Internal Revenue Service (IRS) tax repayment information. Required if
	// `category`
	// is equal to `tax`.
	Tax *WireTransferCreateParamsRemittanceTax `json:"tax,omitempty"`
	// Unstructured remittance information. Required if `category` is equal to
	// `unstructured`.
	Unstructured *WireTransferCreateParamsRemittanceUnstructured `json:"unstructured,omitempty"`
}

// WireTransferCreateParamsRemittanceTax internal Revenue Service (IRS) tax
// repayment information. Required if `category`
// is equal to `tax`.
type WireTransferCreateParamsRemittanceTax struct {
	// The month and year the tax payment is for, in YYYY-MM-DD format. The day is
	// ignored.
	Date time.Time `json:"date"`
	// The 9-digit Tax Identification Number (TIN) or Employer Identification
	// Number
	// (EIN).
	IdentificationNumber string `json:"identification_number"`
	// The 5-character tax type code.
	TypeCode string `json:"type_code"`
}

// WireTransferCreateParamsRemittanceUnstructured unstructured remittance
// information. Required if `category` is equal to
// `unstructured`.
type WireTransferCreateParamsRemittanceUnstructured struct {
	// The information.
	Message string `json:"message"`
}

// WireTransferCreateParamsDebtor the person or business whose funds are being
// transferred. This is only necessary
// if you're transferring from a commingled account. Otherwise, we'll use the
// associated entity's details.
type WireTransferCreateParamsDebtor struct {
	// The person or business's name.
	Name string `json:"name"`
	// The person or business's address.
	Address *WireTransferCreateParamsDebtorAddress `json:"address,omitempty"`
}

// WireTransferCreateParamsDebtorAddress the person or business's address.
type WireTransferCreateParamsDebtorAddress struct {
	// Unstructured address lines.
	Unstructured WireTransferCreateParamsDebtorAddressUnstructured `json:"unstructured"`
}

// WireTransferCreateParamsDebtorAddressUnstructured unstructured address
// lines.
type WireTransferCreateParamsDebtorAddressUnstructured struct {
	// The address line 1.
	Line1 string `json:"line1"`
	// The address line 2.
	Line2 *string `json:"line2,omitempty"`
	// The address line 3.
	Line3 *string `json:"line3,omitempty"`
}

// WireTransferListParams models an Increase API object.
type WireTransferListParams struct {
	// Filter Wire Transfers to those belonging to the specified Account.
	AccountID *string                          `json:"account_id,omitempty"`
	CreatedAt *WireTransferListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Filter Wire Transfers to those made to the specified External Account.
	ExternalAccountID *string `json:"external_account_id,omitempty"`
	// Filter records to the one with the specified `idempotency_key` you chose for
	// that object. This value is unique across Increase and is used to ensure that
	// a
	// request is only processed once. Learn more about
	// [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit  *int64                        `json:"limit,omitempty"`
	Status *WireTransferListParamsStatus `json:"status,omitempty"`
}

// WireTransferListParamsCreatedAt models an Increase API object.
type WireTransferListParamsCreatedAt struct {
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

// WireTransferListParamsStatus models an Increase API object.
type WireTransferListParamsStatus struct {
	// Return results whose value is in the provided list. For GET requests, this
	// should be encoded as a comma-delimited string, such as `?in=one,two,three`.
	In []WireTransferListParamsStatusIn `json:"in,omitempty"`
}

// WireTransferCreatedByCategory the type of object that created this transfer.
type WireTransferCreatedByCategory string

const (
	WireTransferCreatedByCategoryAPIKey           WireTransferCreatedByCategory = "api_key"
	WireTransferCreatedByCategoryOAuthApplication WireTransferCreatedByCategory = "oauth_application"
	WireTransferCreatedByCategoryUser             WireTransferCreatedByCategory = "user"
)

// IsKnown reports whether WireTransferCreatedByCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r WireTransferCreatedByCategory) IsKnown() bool {
	switch r {
	case WireTransferCreatedByCategoryAPIKey, WireTransferCreatedByCategoryOAuthApplication, WireTransferCreatedByCategoryUser:
		return true
	}
	return false
}

// WireTransferCurrency the [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217)
// code for the transfer's
// currency. For wire transfers this is always equal to `usd`.
type WireTransferCurrency string

const (
	WireTransferCurrencyUsd WireTransferCurrency = "USD"
)

// IsKnown reports whether WireTransferCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r WireTransferCurrency) IsKnown() bool {
	return r == WireTransferCurrencyUsd
}

// WireTransferNetwork the transfer's network.
type WireTransferNetwork string

const (
	WireTransferNetworkWire WireTransferNetwork = "wire"
)

// IsKnown reports whether WireTransferNetwork is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r WireTransferNetwork) IsKnown() bool {
	return r == WireTransferNetworkWire
}

// WireTransferRemittanceCategory the type of remittance information being
// passed.
type WireTransferRemittanceCategory string

const (
	WireTransferRemittanceCategoryUnstructured WireTransferRemittanceCategory = "unstructured"
	WireTransferRemittanceCategoryTax          WireTransferRemittanceCategory = "tax"
)

// IsKnown reports whether WireTransferRemittanceCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r WireTransferRemittanceCategory) IsKnown() bool {
	switch r {
	case WireTransferRemittanceCategoryUnstructured, WireTransferRemittanceCategoryTax:
		return true
	}
	return false
}

// WireTransferStatus the lifecycle status of the transfer.
type WireTransferStatus string

const (
	WireTransferStatusPendingApproval   WireTransferStatus = "pending_approval"
	WireTransferStatusCanceled          WireTransferStatus = "canceled"
	WireTransferStatusPendingCreating   WireTransferStatus = "pending_creating"
	WireTransferStatusPendingReviewing  WireTransferStatus = "pending_reviewing"
	WireTransferStatusRejected          WireTransferStatus = "rejected"
	WireTransferStatusRequiresAttention WireTransferStatus = "requires_attention"
	WireTransferStatusReversed          WireTransferStatus = "reversed"
	WireTransferStatusSubmitted         WireTransferStatus = "submitted"
	WireTransferStatusComplete          WireTransferStatus = "complete"
)

// IsKnown reports whether WireTransferStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r WireTransferStatus) IsKnown() bool {
	switch r {
	case WireTransferStatusPendingApproval, WireTransferStatusCanceled, WireTransferStatusPendingCreating, WireTransferStatusPendingReviewing, WireTransferStatusRejected, WireTransferStatusRequiresAttention, WireTransferStatusReversed, WireTransferStatusSubmitted, WireTransferStatusComplete:
		return true
	}
	return false
}

// WireTransferType A constant representing the object's type. For this
// resource it will always be
// `wire_transfer`.
type WireTransferType string

const (
	WireTransferTypeWireTransfer WireTransferType = "wire_transfer"
)

// IsKnown reports whether WireTransferType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r WireTransferType) IsKnown() bool {
	return r == WireTransferTypeWireTransfer
}

// WireTransferCreateParamsRemittanceCategory the type of remittance
// information being passed.
type WireTransferCreateParamsRemittanceCategory string

const (
	WireTransferCreateParamsRemittanceCategoryUnstructured WireTransferCreateParamsRemittanceCategory = "unstructured"
	WireTransferCreateParamsRemittanceCategoryTax          WireTransferCreateParamsRemittanceCategory = "tax"
)

// IsKnown reports whether WireTransferCreateParamsRemittanceCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r WireTransferCreateParamsRemittanceCategory) IsKnown() bool {
	switch r {
	case WireTransferCreateParamsRemittanceCategoryUnstructured, WireTransferCreateParamsRemittanceCategoryTax:
		return true
	}
	return false
}

// WireTransferListParamsStatusIn models an Increase API object.
type WireTransferListParamsStatusIn string

const (
	WireTransferListParamsStatusInPendingApproval   WireTransferListParamsStatusIn = "pending_approval"
	WireTransferListParamsStatusInCanceled          WireTransferListParamsStatusIn = "canceled"
	WireTransferListParamsStatusInPendingCreating   WireTransferListParamsStatusIn = "pending_creating"
	WireTransferListParamsStatusInPendingReviewing  WireTransferListParamsStatusIn = "pending_reviewing"
	WireTransferListParamsStatusInRejected          WireTransferListParamsStatusIn = "rejected"
	WireTransferListParamsStatusInRequiresAttention WireTransferListParamsStatusIn = "requires_attention"
	WireTransferListParamsStatusInReversed          WireTransferListParamsStatusIn = "reversed"
	WireTransferListParamsStatusInSubmitted         WireTransferListParamsStatusIn = "submitted"
	WireTransferListParamsStatusInComplete          WireTransferListParamsStatusIn = "complete"
)

// IsKnown reports whether WireTransferListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r WireTransferListParamsStatusIn) IsKnown() bool {
	switch r {
	case WireTransferListParamsStatusInPendingApproval, WireTransferListParamsStatusInCanceled, WireTransferListParamsStatusInPendingCreating, WireTransferListParamsStatusInPendingReviewing, WireTransferListParamsStatusInRejected, WireTransferListParamsStatusInRequiresAttention, WireTransferListParamsStatusInReversed, WireTransferListParamsStatusInSubmitted, WireTransferListParamsStatusInComplete:
		return true
	}
	return false
}
