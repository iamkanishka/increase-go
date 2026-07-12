// This file models Increase API resources and requests for the
// FednowTransferService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// FednowTransfer fedNow transfers move funds, within seconds, between your
// Increase account and
// any other account supporting FedNow.
type FednowTransfer struct {
	// The FedNow Transfer's identifier.
	ID string `json:"id"`
	// The Account from which the transfer was sent.
	AccountID string `json:"account_id"`
	// The destination account number.
	AccountNumber string `json:"account_number"`
	// If the transfer is acknowledged by the recipient bank, this will contain
	// supplemental details.
	Acknowledgement *FednowTransferAcknowledgement `json:"acknowledgement"`
	// The transfer amount in USD cents.
	Amount int64 `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was created.
	CreatedAt time.Time `json:"created_at"`
	// What object created the transfer, either via the API or the dashboard.
	CreatedBy *FednowTransferCreatedBy `json:"created_by"`
	// The creditor's address.
	CreditorAddress *FednowTransferCreditorAddress `json:"creditor_address"`
	// The name of the transfer's recipient. This is set by the sender when
	// creating
	// the transfer.
	CreditorName string `json:"creditor_name"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transfer's
	// currency. For FedNow transfers this is always equal to `USD`.
	Currency FednowTransferCurrency `json:"currency"`
	// The debtor's address.
	DebtorAddress *FednowTransferDebtorAddress `json:"debtor_address"`
	// The name of the transfer's sender. If not provided, defaults to the name of
	// the
	// account's entity.
	DebtorName string `json:"debtor_name"`
	// The identifier of the External Account the transfer was made to, if any.
	ExternalAccountID *string `json:"external_account_id"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// The ID for the pending transaction representing the transfer.
	PendingTransactionID *string `json:"pending_transaction_id"`
	// If the transfer is rejected by FedNow or the destination financial
	// institution,
	// this will contain supplemental details.
	Rejection *FednowTransferRejection `json:"rejection"`
	// The destination American Bankers' Association (ABA) Routing Transit Number
	// (RTN).
	RoutingNumber string `json:"routing_number"`
	// The Account Number the recipient will see as having sent the transfer.
	SourceAccountNumberID string `json:"source_account_number_id"`
	// The lifecycle status of the transfer.
	Status FednowTransferStatus `json:"status"`
	// After the transfer is submitted to FedNow, this will contain supplemental
	// details.
	Submission *FednowTransferSubmission `json:"submission"`
	// The Transaction funding the transfer once it is complete.
	TransactionID *string `json:"transaction_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `fednow_transfer`.
	Type FednowTransferType `json:"type"`
	// The Unique End-to-end Transaction Reference
	// ([UETR](https://www.swift.com/payments/what-unique-end-end-transaction-reference-uetr))
	// of the transfer.
	UniqueEndToEndTransactionReference string `json:"unique_end_to_end_transaction_reference"`
	// Unstructured information that will show on the recipient's bank statement.
	UnstructuredRemittanceInformation string `json:"unstructured_remittance_information"`
}

// FednowTransferAcknowledgement if the transfer is acknowledged by the
// recipient bank, this will contain
// supplemental details.
type FednowTransferAcknowledgement struct {
	// When the transfer was acknowledged.
	AcknowledgedAt time.Time `json:"acknowledged_at"`
}

// FednowTransferCreatedBy what object created the transfer, either via the API
// or the dashboard.
type FednowTransferCreatedBy struct {
	// The type of object that created this transfer.
	Category FednowTransferCreatedByCategory `json:"category"`
	// If present, details about the API key that created the transfer.
	APIKey *FednowTransferCreatedByAPIKey `json:"api_key"`
	// If present, details about the OAuth Application that created the transfer.
	OAuthApplication *FednowTransferCreatedByOAuthApplication `json:"oauth_application"`
	// If present, details about the User that created the transfer.
	User *FednowTransferCreatedByUser `json:"user"`
}

// FednowTransferCreatedByAPIKey if present, details about the API key that
// created the transfer.
type FednowTransferCreatedByAPIKey struct {
	// The description set for the API key when it was created.
	Description *string `json:"description"`
}

// FednowTransferCreatedByOAuthApplication if present, details about the OAuth
// Application that created the transfer.
type FednowTransferCreatedByOAuthApplication struct {
	// The name of the OAuth Application.
	Name string `json:"name"`
}

// FednowTransferCreatedByUser if present, details about the User that created
// the transfer.
type FednowTransferCreatedByUser struct {
	// The email address of the User.
	Email string `json:"email"`
}

// FednowTransferCreditorAddress the creditor's address.
type FednowTransferCreditorAddress struct {
	// The city, district, town, or village of the address.
	City *string `json:"city"`
	// The first line of the address.
	Line1 *string `json:"line1"`
	// The ZIP code of the address.
	PostalCode *string `json:"postal_code"`
	// The address state.
	State *string `json:"state"`
}

// FednowTransferDebtorAddress the debtor's address.
type FednowTransferDebtorAddress struct {
	// The city, district, town, or village of the address.
	City *string `json:"city"`
	// The first line of the address.
	Line1 *string `json:"line1"`
	// The ZIP code of the address.
	PostalCode *string `json:"postal_code"`
	// The address state.
	State *string `json:"state"`
}

// FednowTransferRejection if the transfer is rejected by FedNow or the
// destination financial institution,
// this will contain supplemental details.
type FednowTransferRejection struct {
	// Additional information about the rejection provided by the recipient bank.
	RejectReasonAdditionalInformation *string `json:"reject_reason_additional_information"`
	// The reason the transfer was rejected as provided by the recipient bank or
	// the
	// FedNow network.
	RejectReasonCode FednowTransferRejectionRejectReasonCode `json:"reject_reason_code"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was rejected.
	RejectedAt *time.Time `json:"rejected_at"`
}

// FednowTransferSubmission after the transfer is submitted to FedNow, this
// will contain supplemental
// details.
type FednowTransferSubmission struct {
	// The FedNow network identification of the message submitted.
	MessageIdentification string `json:"message_identification"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was submitted to FedNow.
	SubmittedAt *time.Time `json:"submitted_at"`
}

// FednowTransferCreateParams models an Increase API object.
type FednowTransferCreateParams struct {
	// The amount, in minor units, to send to the creditor.
	Amount int64 `json:"amount"`
	// The creditor's name.
	CreditorName string `json:"creditor_name"`
	// The debtor's name.
	DebtorName string `json:"debtor_name"`
	// The Account Number to include in the transfer as the debtor's account
	// number.
	SourceAccountNumberID string `json:"source_account_number_id"`
	// Unstructured remittance information to include in the transfer.
	UnstructuredRemittanceInformation string `json:"unstructured_remittance_information"`
	// The creditor's account number.
	AccountNumber *string `json:"account_number,omitempty"`
	// The creditor's address.
	CreditorAddress *FednowTransferCreateParamsCreditorAddress `json:"creditor_address,omitempty"`
	// The debtor's address.
	DebtorAddress *FednowTransferCreateParamsDebtorAddress `json:"debtor_address,omitempty"`
	// The ID of an External Account to initiate a transfer to. If this parameter
	// is
	// provided, `account_number` and `routing_number` must be absent.
	ExternalAccountID *string `json:"external_account_id,omitempty"`
	// Whether the transfer requires explicit approval via the dashboard or API.
	RequireApproval *bool `json:"require_approval,omitempty"`
	// The creditor's bank account routing number.
	RoutingNumber *string `json:"routing_number,omitempty"`
}

// FednowTransferCreateParamsCreditorAddress the creditor's address.
type FednowTransferCreateParamsCreditorAddress struct {
	// The city, district, town, or village of the address.
	City string `json:"city"`
	// The postal code component of the address.
	PostalCode string `json:"postal_code"`
	// The US state component of the address.
	State string `json:"state"`
	// The first line of the address. This is usually the street number and street.
	Line1 *string `json:"line1,omitempty"`
}

// FednowTransferCreateParamsDebtorAddress the debtor's address.
type FednowTransferCreateParamsDebtorAddress struct {
	// The city, district, town, or village of the address.
	City string `json:"city"`
	// The postal code component of the address.
	PostalCode string `json:"postal_code"`
	// The US state component of the address.
	State string `json:"state"`
	// The first line of the address. This is usually the street number and street.
	Line1 *string `json:"line1,omitempty"`
}

// FednowTransferListParams models an Increase API object.
type FednowTransferListParams struct {
	// Filter FedNow Transfers to those that originated from the specified Account.
	AccountID *string                            `json:"account_id,omitempty"`
	CreatedAt *FednowTransferListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Filter FedNow Transfers to those made to the specified External Account.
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
	Limit  *int64                          `json:"limit,omitempty"`
	Status *FednowTransferListParamsStatus `json:"status,omitempty"`
}

// FednowTransferListParamsCreatedAt models an Increase API object.
type FednowTransferListParamsCreatedAt struct {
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

// FednowTransferListParamsStatus models an Increase API object.
type FednowTransferListParamsStatus struct {
	// Return results whose value is in the provided list. For GET requests, this
	// should be encoded as a comma-delimited string, such as `?in=one,two,three`.
	In []FednowTransferListParamsStatusIn `json:"in,omitempty"`
}

// FednowTransferCreatedByCategory the type of object that created this
// transfer.
type FednowTransferCreatedByCategory string

const (
	FednowTransferCreatedByCategoryAPIKey           FednowTransferCreatedByCategory = "api_key"
	FednowTransferCreatedByCategoryOAuthApplication FednowTransferCreatedByCategory = "oauth_application"
	FednowTransferCreatedByCategoryUser             FednowTransferCreatedByCategory = "user"
)

// IsKnown reports whether FednowTransferCreatedByCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r FednowTransferCreatedByCategory) IsKnown() bool {
	switch r {
	case FednowTransferCreatedByCategoryAPIKey, FednowTransferCreatedByCategoryOAuthApplication, FednowTransferCreatedByCategoryUser:
		return true
	}
	return false
}

// FednowTransferCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the transfer's
// currency. For FedNow transfers this is always equal to `USD`.
type FednowTransferCurrency string

const (
	FednowTransferCurrencyUsd FednowTransferCurrency = "USD"
)

// IsKnown reports whether FednowTransferCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r FednowTransferCurrency) IsKnown() bool {
	return r == FednowTransferCurrencyUsd
}

// FednowTransferRejectionRejectReasonCode the reason the transfer was rejected
// as provided by the recipient bank or the
// FedNow network.
type FednowTransferRejectionRejectReasonCode string

const (
	FednowTransferRejectionRejectReasonCodeAccountClosed                                 FednowTransferRejectionRejectReasonCode = "account_closed"
	FednowTransferRejectionRejectReasonCodeAccountBlocked                                FednowTransferRejectionRejectReasonCode = "account_blocked"
	FednowTransferRejectionRejectReasonCodeInvalidCreditorAccountType                    FednowTransferRejectionRejectReasonCode = "invalid_creditor_account_type"
	FednowTransferRejectionRejectReasonCodeInvalidCreditorAccountNumber                  FednowTransferRejectionRejectReasonCode = "invalid_creditor_account_number"
	FednowTransferRejectionRejectReasonCodeInvalidCreditorFinancialInstitutionIdentifier FednowTransferRejectionRejectReasonCode = "invalid_creditor_financial_institution_identifier"
	FednowTransferRejectionRejectReasonCodeEndCustomerDeceased                           FednowTransferRejectionRejectReasonCode = "end_customer_deceased"
	FednowTransferRejectionRejectReasonCodeNarrative                                     FednowTransferRejectionRejectReasonCode = "narrative"
	FednowTransferRejectionRejectReasonCodeTransactionForbidden                          FednowTransferRejectionRejectReasonCode = "transaction_forbidden"
	FednowTransferRejectionRejectReasonCodeTransactionTypeNotSupported                   FednowTransferRejectionRejectReasonCode = "transaction_type_not_supported"
	FednowTransferRejectionRejectReasonCodeAmountExceedsBankLimits                       FednowTransferRejectionRejectReasonCode = "amount_exceeds_bank_limits"
	FednowTransferRejectionRejectReasonCodeInvalidCreditorAddress                        FednowTransferRejectionRejectReasonCode = "invalid_creditor_address"
	FednowTransferRejectionRejectReasonCodeInvalidDebtorAddress                          FednowTransferRejectionRejectReasonCode = "invalid_debtor_address"
	FednowTransferRejectionRejectReasonCodeTimeout                                       FednowTransferRejectionRejectReasonCode = "timeout"
	FednowTransferRejectionRejectReasonCodeProcessingError                               FednowTransferRejectionRejectReasonCode = "processing_error"
	FednowTransferRejectionRejectReasonCodeOther                                         FednowTransferRejectionRejectReasonCode = "other"
)

// IsKnown reports whether FednowTransferRejectionRejectReasonCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r FednowTransferRejectionRejectReasonCode) IsKnown() bool {
	switch r {
	case FednowTransferRejectionRejectReasonCodeAccountClosed, FednowTransferRejectionRejectReasonCodeAccountBlocked, FednowTransferRejectionRejectReasonCodeInvalidCreditorAccountType, FednowTransferRejectionRejectReasonCodeInvalidCreditorAccountNumber, FednowTransferRejectionRejectReasonCodeInvalidCreditorFinancialInstitutionIdentifier, FednowTransferRejectionRejectReasonCodeEndCustomerDeceased, FednowTransferRejectionRejectReasonCodeNarrative, FednowTransferRejectionRejectReasonCodeTransactionForbidden, FednowTransferRejectionRejectReasonCodeTransactionTypeNotSupported, FednowTransferRejectionRejectReasonCodeAmountExceedsBankLimits, FednowTransferRejectionRejectReasonCodeInvalidCreditorAddress, FednowTransferRejectionRejectReasonCodeInvalidDebtorAddress, FednowTransferRejectionRejectReasonCodeTimeout, FednowTransferRejectionRejectReasonCodeProcessingError, FednowTransferRejectionRejectReasonCodeOther:
		return true
	}
	return false
}

// FednowTransferStatus the lifecycle status of the transfer.
type FednowTransferStatus string

const (
	FednowTransferStatusPendingSubmitting FednowTransferStatus = "pending_submitting"
	FednowTransferStatusPendingReviewing  FednowTransferStatus = "pending_reviewing"
	FednowTransferStatusCanceled          FednowTransferStatus = "canceled"
	FednowTransferStatusReviewingRejected FednowTransferStatus = "reviewing_rejected"
	FednowTransferStatusRequiresAttention FednowTransferStatus = "requires_attention"
	FednowTransferStatusPendingApproval   FednowTransferStatus = "pending_approval"
	FednowTransferStatusPendingResponse   FednowTransferStatus = "pending_response"
	FednowTransferStatusComplete          FednowTransferStatus = "complete"
	FednowTransferStatusRejected          FednowTransferStatus = "rejected"
)

// IsKnown reports whether FednowTransferStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r FednowTransferStatus) IsKnown() bool {
	switch r {
	case FednowTransferStatusPendingSubmitting, FednowTransferStatusPendingReviewing, FednowTransferStatusCanceled, FednowTransferStatusReviewingRejected, FednowTransferStatusRequiresAttention, FednowTransferStatusPendingApproval, FednowTransferStatusPendingResponse, FednowTransferStatusComplete, FednowTransferStatusRejected:
		return true
	}
	return false
}

// FednowTransferType A constant representing the object's type. For this
// resource it will always be
// `fednow_transfer`.
type FednowTransferType string

const (
	FednowTransferTypeFednowTransfer FednowTransferType = "fednow_transfer"
)

// IsKnown reports whether FednowTransferType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r FednowTransferType) IsKnown() bool {
	return r == FednowTransferTypeFednowTransfer
}

// FednowTransferListParamsStatusIn models an Increase API object.
type FednowTransferListParamsStatusIn string

const (
	FednowTransferListParamsStatusInPendingSubmitting FednowTransferListParamsStatusIn = "pending_submitting"
	FednowTransferListParamsStatusInPendingReviewing  FednowTransferListParamsStatusIn = "pending_reviewing"
	FednowTransferListParamsStatusInCanceled          FednowTransferListParamsStatusIn = "canceled"
	FednowTransferListParamsStatusInReviewingRejected FednowTransferListParamsStatusIn = "reviewing_rejected"
	FednowTransferListParamsStatusInRequiresAttention FednowTransferListParamsStatusIn = "requires_attention"
	FednowTransferListParamsStatusInPendingApproval   FednowTransferListParamsStatusIn = "pending_approval"
	FednowTransferListParamsStatusInPendingResponse   FednowTransferListParamsStatusIn = "pending_response"
	FednowTransferListParamsStatusInComplete          FednowTransferListParamsStatusIn = "complete"
	FednowTransferListParamsStatusInRejected          FednowTransferListParamsStatusIn = "rejected"
)

// IsKnown reports whether FednowTransferListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r FednowTransferListParamsStatusIn) IsKnown() bool {
	switch r {
	case FednowTransferListParamsStatusInPendingSubmitting, FednowTransferListParamsStatusInPendingReviewing, FednowTransferListParamsStatusInCanceled, FednowTransferListParamsStatusInReviewingRejected, FednowTransferListParamsStatusInRequiresAttention, FednowTransferListParamsStatusInPendingApproval, FednowTransferListParamsStatusInPendingResponse, FednowTransferListParamsStatusInComplete, FednowTransferListParamsStatusInRejected:
		return true
	}
	return false
}
