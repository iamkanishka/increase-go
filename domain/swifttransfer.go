// This file models Increase API resources and requests for the
// SwiftTransferService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// SwiftTransfer swift Transfers send funds internationally.
type SwiftTransfer struct {
	// The Swift transfer's identifier.
	ID string `json:"id"`
	// The Account to which the transfer belongs.
	AccountID string `json:"account_id"`
	// The creditor's account number.
	AccountNumber string `json:"account_number"`
	// The transfer amount in USD cents.
	Amount int64 `json:"amount"`
	// The bank identification code (BIC) of the creditor.
	BankIdentificationCode string `json:"bank_identification_code"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was created.
	CreatedAt time.Time `json:"created_at"`
	// What object created the transfer, either via the API or the dashboard.
	CreatedBy SwiftTransferCreatedBy `json:"created_by"`
	// The creditor's address.
	CreditorAddress SwiftTransferCreditorAddress `json:"creditor_address"`
	// The creditor's name.
	CreditorName string `json:"creditor_name"`
	// The debtor's address.
	DebtorAddress SwiftTransferDebtorAddress `json:"debtor_address"`
	// The debtor's name.
	DebtorName string `json:"debtor_name"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// The amount that was instructed to be transferred in minor units of the
	// `instructed_currency`.
	InstructedAmount int64 `json:"instructed_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) currency code of the
	// instructed amount.
	InstructedCurrency SwiftTransferInstructedCurrency `json:"instructed_currency"`
	// The ID for the pending transaction representing the transfer.
	PendingTransactionID *string `json:"pending_transaction_id"`
	// The creditor's bank account routing or transit number. Required in certain
	// countries.
	RoutingNumber *string `json:"routing_number"`
	// The Account Number included in the transfer as the debtor's account number.
	SourceAccountNumberID string `json:"source_account_number_id"`
	// The lifecycle status of the transfer.
	Status SwiftTransferStatus `json:"status"`
	// The ID for the transaction funding the transfer. This will be populated
	// after
	// the transfer is initiated.
	TransactionID *string `json:"transaction_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `swift_transfer`.
	Type SwiftTransferType `json:"type"`
	// The Unique End-to-end Transaction Reference
	// ([UETR](https://www.swift.com/payments/what-unique-end-end-transaction-reference-uetr))
	// for the transfer.
	UniqueEndToEndTransactionReference string `json:"unique_end_to_end_transaction_reference"`
	// The unstructured remittance information that was included with the transfer.
	UnstructuredRemittanceInformation string `json:"unstructured_remittance_information"`
}

// SwiftTransferCreatedBy what object created the transfer, either via the API
// or the dashboard.
type SwiftTransferCreatedBy struct {
	// The type of object that created this transfer.
	Category SwiftTransferCreatedByCategory `json:"category"`
	// If present, details about the API key that created the transfer.
	APIKey *SwiftTransferCreatedByAPIKey `json:"api_key"`
	// If present, details about the OAuth Application that created the transfer.
	OAuthApplication *SwiftTransferCreatedByOAuthApplication `json:"oauth_application"`
	// If present, details about the User that created the transfer.
	User *SwiftTransferCreatedByUser `json:"user"`
}

// SwiftTransferCreatedByAPIKey if present, details about the API key that
// created the transfer.
type SwiftTransferCreatedByAPIKey struct {
	// The description set for the API key when it was created.
	Description *string `json:"description"`
}

// SwiftTransferCreatedByOAuthApplication if present, details about the OAuth
// Application that created the transfer.
type SwiftTransferCreatedByOAuthApplication struct {
	// The name of the OAuth Application.
	Name string `json:"name"`
}

// SwiftTransferCreatedByUser if present, details about the User that created
// the transfer.
type SwiftTransferCreatedByUser struct {
	// The email address of the User.
	Email string `json:"email"`
}

// SwiftTransferCreditorAddress the creditor's address.
type SwiftTransferCreditorAddress struct {
	// The city, district, town, or village of the address.
	City *string `json:"city"`
	// The two-letter
	// [ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2) code
	// for
	// the country of the address.
	Country string `json:"country"`
	// The first line of the address.
	Line1 string `json:"line1"`
	// The second line of the address.
	Line2 *string `json:"line2"`
	// The ZIP or postal code of the address.
	PostalCode *string `json:"postal_code"`
	// The state, province, or region of the address. Required in certain
	// countries.
	State *string `json:"state"`
}

// SwiftTransferDebtorAddress the debtor's address.
type SwiftTransferDebtorAddress struct {
	// The city, district, town, or village of the address.
	City *string `json:"city"`
	// The two-letter
	// [ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2) code
	// for
	// the country of the address.
	Country string `json:"country"`
	// The first line of the address.
	Line1 string `json:"line1"`
	// The second line of the address.
	Line2 *string `json:"line2"`
	// The ZIP or postal code of the address.
	PostalCode *string `json:"postal_code"`
	// The state, province, or region of the address. Required in certain
	// countries.
	State *string `json:"state"`
}

// SwiftTransferCreateParams models an Increase API object.
type SwiftTransferCreateParams struct {
	// The identifier for the account that will send the transfer.
	AccountID string `json:"account_id"`
	// The creditor's account number.
	AccountNumber string `json:"account_number"`
	// The bank identification code (BIC) of the creditor. If it ends with the
	// three-character branch code, this must be 11 characters long. Otherwise this
	// must be 8 characters and the branch code will be assumed to be `XXX`.
	BankIdentificationCode string `json:"bank_identification_code"`
	// The creditor's address.
	CreditorAddress SwiftTransferCreateParamsCreditorAddress `json:"creditor_address"`
	// The creditor's name.
	CreditorName string `json:"creditor_name"`
	// The debtor's address.
	DebtorAddress SwiftTransferCreateParamsDebtorAddress `json:"debtor_address"`
	// The debtor's name.
	DebtorName string `json:"debtor_name"`
	// The amount, in minor units of `instructed_currency`, to send to the
	// creditor.
	InstructedAmount int64 `json:"instructed_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) currency code of the
	// instructed amount.
	InstructedCurrency SwiftTransferCreateParamsInstructedCurrency `json:"instructed_currency"`
	// The Account Number to include in the transfer as the debtor's account
	// number.
	SourceAccountNumberID string `json:"source_account_number_id"`
	// Unstructured remittance information to include in the transfer.
	UnstructuredRemittanceInformation string `json:"unstructured_remittance_information"`
	// Whether the transfer requires explicit approval via the dashboard or API.
	RequireApproval *bool `json:"require_approval,omitempty"`
	// The creditor's bank account routing or transit number. Required in certain
	// countries.
	RoutingNumber *string `json:"routing_number,omitempty"`
}

// SwiftTransferCreateParamsCreditorAddress the creditor's address.
type SwiftTransferCreateParamsCreditorAddress struct {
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
	// The ZIP or postal code of the address. Required in certain countries.
	PostalCode *string `json:"postal_code,omitempty"`
	// The state, province, or region of the address. Required in certain
	// countries.
	State *string `json:"state,omitempty"`
}

// SwiftTransferCreateParamsDebtorAddress the debtor's address.
type SwiftTransferCreateParamsDebtorAddress struct {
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
	// The ZIP or postal code of the address. Required in certain countries.
	PostalCode *string `json:"postal_code,omitempty"`
	// The state, province, or region of the address. Required in certain
	// countries.
	State *string `json:"state,omitempty"`
}

// SwiftTransferListParams models an Increase API object.
type SwiftTransferListParams struct {
	// Filter Swift Transfers to those that originated from the specified Account.
	AccountID *string                           `json:"account_id,omitempty"`
	CreatedAt *SwiftTransferListParamsCreatedAt `json:"created_at,omitempty"`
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
	Limit  *int64                         `json:"limit,omitempty"`
	Status *SwiftTransferListParamsStatus `json:"status,omitempty"`
}

// SwiftTransferListParamsCreatedAt models an Increase API object.
type SwiftTransferListParamsCreatedAt struct {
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

// SwiftTransferListParamsStatus models an Increase API object.
type SwiftTransferListParamsStatus struct {
	// Return results whose value is in the provided list. For GET requests, this
	// should be encoded as a comma-delimited string, such as `?in=one,two,three`.
	In []SwiftTransferListParamsStatusIn `json:"in,omitempty"`
}

// SwiftTransferCreatedByCategory the type of object that created this
// transfer.
type SwiftTransferCreatedByCategory string

const (
	SwiftTransferCreatedByCategoryAPIKey           SwiftTransferCreatedByCategory = "api_key"
	SwiftTransferCreatedByCategoryOAuthApplication SwiftTransferCreatedByCategory = "oauth_application"
	SwiftTransferCreatedByCategoryUser             SwiftTransferCreatedByCategory = "user"
)

// IsKnown reports whether SwiftTransferCreatedByCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SwiftTransferCreatedByCategory) IsKnown() bool {
	switch r {
	case SwiftTransferCreatedByCategoryAPIKey, SwiftTransferCreatedByCategoryOAuthApplication, SwiftTransferCreatedByCategoryUser:
		return true
	}
	return false
}

// SwiftTransferInstructedCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) currency code of the
// instructed amount.
type SwiftTransferInstructedCurrency string

const (
	SwiftTransferInstructedCurrencyUsd SwiftTransferInstructedCurrency = "USD"
)

// IsKnown reports whether SwiftTransferInstructedCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SwiftTransferInstructedCurrency) IsKnown() bool {
	return r == SwiftTransferInstructedCurrencyUsd
}

// SwiftTransferStatus the lifecycle status of the transfer.
type SwiftTransferStatus string

const (
	SwiftTransferStatusPendingApproval   SwiftTransferStatus = "pending_approval"
	SwiftTransferStatusCanceled          SwiftTransferStatus = "canceled"
	SwiftTransferStatusPendingInitiating SwiftTransferStatus = "pending_initiating"
	SwiftTransferStatusPendingReviewing  SwiftTransferStatus = "pending_reviewing"
	SwiftTransferStatusRequiresAttention SwiftTransferStatus = "requires_attention"
	SwiftTransferStatusInitiated         SwiftTransferStatus = "initiated"
	SwiftTransferStatusRejected          SwiftTransferStatus = "rejected"
	SwiftTransferStatusReturned          SwiftTransferStatus = "returned"
)

// IsKnown reports whether SwiftTransferStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SwiftTransferStatus) IsKnown() bool {
	switch r {
	case SwiftTransferStatusPendingApproval, SwiftTransferStatusCanceled, SwiftTransferStatusPendingInitiating, SwiftTransferStatusPendingReviewing, SwiftTransferStatusRequiresAttention, SwiftTransferStatusInitiated, SwiftTransferStatusRejected, SwiftTransferStatusReturned:
		return true
	}
	return false
}

// SwiftTransferType A constant representing the object's type. For this
// resource it will always be
// `swift_transfer`.
type SwiftTransferType string

const (
	SwiftTransferTypeSwiftTransfer SwiftTransferType = "swift_transfer"
)

// IsKnown reports whether SwiftTransferType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SwiftTransferType) IsKnown() bool {
	return r == SwiftTransferTypeSwiftTransfer
}

// SwiftTransferCreateParamsInstructedCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) currency code of the
// instructed amount.
type SwiftTransferCreateParamsInstructedCurrency string

const (
	SwiftTransferCreateParamsInstructedCurrencyUsd SwiftTransferCreateParamsInstructedCurrency = "USD"
)

// IsKnown reports whether SwiftTransferCreateParamsInstructedCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SwiftTransferCreateParamsInstructedCurrency) IsKnown() bool {
	return r == SwiftTransferCreateParamsInstructedCurrencyUsd
}

// SwiftTransferListParamsStatusIn models an Increase API object.
type SwiftTransferListParamsStatusIn string

const (
	SwiftTransferListParamsStatusInPendingApproval   SwiftTransferListParamsStatusIn = "pending_approval"
	SwiftTransferListParamsStatusInCanceled          SwiftTransferListParamsStatusIn = "canceled"
	SwiftTransferListParamsStatusInPendingInitiating SwiftTransferListParamsStatusIn = "pending_initiating"
	SwiftTransferListParamsStatusInPendingReviewing  SwiftTransferListParamsStatusIn = "pending_reviewing"
	SwiftTransferListParamsStatusInRequiresAttention SwiftTransferListParamsStatusIn = "requires_attention"
	SwiftTransferListParamsStatusInInitiated         SwiftTransferListParamsStatusIn = "initiated"
	SwiftTransferListParamsStatusInRejected          SwiftTransferListParamsStatusIn = "rejected"
	SwiftTransferListParamsStatusInReturned          SwiftTransferListParamsStatusIn = "returned"
)

// IsKnown reports whether SwiftTransferListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SwiftTransferListParamsStatusIn) IsKnown() bool {
	switch r {
	case SwiftTransferListParamsStatusInPendingApproval, SwiftTransferListParamsStatusInCanceled, SwiftTransferListParamsStatusInPendingInitiating, SwiftTransferListParamsStatusInPendingReviewing, SwiftTransferListParamsStatusInRequiresAttention, SwiftTransferListParamsStatusInInitiated, SwiftTransferListParamsStatusInRejected, SwiftTransferListParamsStatusInReturned:
		return true
	}
	return false
}
