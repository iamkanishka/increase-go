// This file models Increase API resources and requests for the
// RealTimePaymentsTransferService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// RealTimePaymentsTransfer real-Time Payments transfers move funds, within
// seconds, between your Increase
// account and any other account on the Real-Time Payments network.
type RealTimePaymentsTransfer struct {
	// The Real-Time Payments Transfer's identifier.
	ID string `json:"id"`
	// The Account from which the transfer was sent.
	AccountID string `json:"account_id"`
	// The destination account number.
	AccountNumber string `json:"account_number"`
	// If the transfer is acknowledged by the recipient bank, this will contain
	// supplemental details.
	Acknowledgement *RealTimePaymentsTransferAcknowledgement `json:"acknowledgement"`
	// The transfer amount in USD cents.
	Amount int64 `json:"amount"`
	// If your account requires approvals for transfers and the transfer was
	// approved,
	// this will contain details of the approval.
	Approval *RealTimePaymentsTransferApproval `json:"approval"`
	// If your account requires approvals for transfers and the transfer was not
	// approved, this will contain details of the cancellation.
	Cancellation *RealTimePaymentsTransferCancellation `json:"cancellation"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was created.
	CreatedAt time.Time `json:"created_at"`
	// What object created the transfer, either via the API or the dashboard.
	CreatedBy *RealTimePaymentsTransferCreatedBy `json:"created_by"`
	// The name of the transfer's recipient. This is set by the sender when
	// creating
	// the transfer.
	CreditorName string `json:"creditor_name"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transfer's
	// currency. For real-time payments transfers this is always equal to `USD`.
	Currency RealTimePaymentsTransferCurrency `json:"currency"`
	// The name of the transfer's sender. If not provided, defaults to the name of
	// the
	// account's entity.
	DebtorName *string `json:"debtor_name"`
	// The identifier of the External Account the transfer was made to, if any.
	ExternalAccountID *string `json:"external_account_id"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// The ID for the pending transaction representing the transfer. A pending
	// transaction is created when the transfer
	// [requires approval](https://increase.com/documentation/transfer-approvals#transfer-approvals)
	// by someone else in your organization.
	PendingTransactionID *string `json:"pending_transaction_id"`
	// If the transfer is rejected by Real-Time Payments or the destination
	// financial
	// institution, this will contain supplemental details.
	Rejection *RealTimePaymentsTransferRejection `json:"rejection"`
	// The destination American Bankers' Association (ABA) Routing Transit Number
	// (RTN).
	RoutingNumber string `json:"routing_number"`
	// The Account Number the recipient will see as having sent the transfer.
	SourceAccountNumberID string `json:"source_account_number_id"`
	// The lifecycle status of the transfer.
	Status RealTimePaymentsTransferStatus `json:"status"`
	// After the transfer is submitted to Real-Time Payments, this will contain
	// supplemental details.
	Submission *RealTimePaymentsTransferSubmission `json:"submission"`
	// The Transaction funding the transfer once it is complete.
	TransactionID *string `json:"transaction_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `real_time_payments_transfer`.
	Type RealTimePaymentsTransferType `json:"type"`
	// The name of the ultimate recipient of the transfer. Set this if the creditor
	// is
	// an intermediary receiving the payment for someone else.
	UltimateCreditorName *string `json:"ultimate_creditor_name"`
	// The name of the ultimate sender of the transfer. Set this if the funds are
	// being
	// sent on behalf of someone who is not the account holder at Increase.
	UltimateDebtorName *string `json:"ultimate_debtor_name"`
	// Unstructured information that will show on the recipient's bank statement.
	UnstructuredRemittanceInformation string `json:"unstructured_remittance_information"`
}

// RealTimePaymentsTransferAcknowledgement if the transfer is acknowledged by
// the recipient bank, this will contain
// supplemental details.
type RealTimePaymentsTransferAcknowledgement struct {
	// When the transfer was acknowledged.
	AcknowledgedAt time.Time `json:"acknowledged_at"`
}

// RealTimePaymentsTransferApproval if your account requires approvals for
// transfers and the transfer was approved,
// this will contain details of the approval.
type RealTimePaymentsTransferApproval struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was approved.
	ApprovedAt time.Time `json:"approved_at"`
	// If the Transfer was approved by a user in the dashboard, the email address
	// of
	// that user.
	ApprovedBy *string `json:"approved_by"`
}

// RealTimePaymentsTransferCancellation if your account requires approvals for
// transfers and the transfer was not
// approved, this will contain details of the cancellation.
type RealTimePaymentsTransferCancellation struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Transfer was canceled.
	CanceledAt time.Time `json:"canceled_at"`
	// If the Transfer was canceled by a user in the dashboard, the email address
	// of
	// that user.
	CanceledBy *string `json:"canceled_by"`
}

// RealTimePaymentsTransferCreatedBy what object created the transfer, either
// via the API or the dashboard.
type RealTimePaymentsTransferCreatedBy struct {
	// The type of object that created this transfer.
	Category RealTimePaymentsTransferCreatedByCategory `json:"category"`
	// If present, details about the API key that created the transfer.
	APIKey *RealTimePaymentsTransferCreatedByAPIKey `json:"api_key"`
	// If present, details about the OAuth Application that created the transfer.
	OAuthApplication *RealTimePaymentsTransferCreatedByOAuthApplication `json:"oauth_application"`
	// If present, details about the User that created the transfer.
	User *RealTimePaymentsTransferCreatedByUser `json:"user"`
}

// RealTimePaymentsTransferCreatedByAPIKey if present, details about the API
// key that created the transfer.
type RealTimePaymentsTransferCreatedByAPIKey struct {
	// The description set for the API key when it was created.
	Description *string `json:"description"`
}

// RealTimePaymentsTransferCreatedByOAuthApplication if present, details about
// the OAuth Application that created the transfer.
type RealTimePaymentsTransferCreatedByOAuthApplication struct {
	// The name of the OAuth Application.
	Name string `json:"name"`
}

// RealTimePaymentsTransferCreatedByUser if present, details about the User
// that created the transfer.
type RealTimePaymentsTransferCreatedByUser struct {
	// The email address of the User.
	Email string `json:"email"`
}

// RealTimePaymentsTransferRejection if the transfer is rejected by Real-Time
// Payments or the destination financial
// institution, this will contain supplemental details.
type RealTimePaymentsTransferRejection struct {
	// Additional information about the rejection provided by the recipient bank
	// when
	// the `reject_reason_code` is `NARRATIVE`.
	RejectReasonAdditionalInformation *string `json:"reject_reason_additional_information"`
	// The reason the transfer was rejected as provided by the recipient bank or
	// the
	// Real-Time Payments network.
	RejectReasonCode RealTimePaymentsTransferRejectionRejectReasonCode `json:"reject_reason_code"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was rejected.
	RejectedAt *time.Time `json:"rejected_at"`
}

// RealTimePaymentsTransferSubmission after the transfer is submitted to
// Real-Time Payments, this will contain
// supplemental details.
type RealTimePaymentsTransferSubmission struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was submitted to The Clearing House.
	SubmittedAt *time.Time `json:"submitted_at"`
	// The Real-Time Payments network identification of the transfer.
	TransactionIdentification string `json:"transaction_identification"`
}

// RealTimePaymentsTransferCreateParams models an Increase API object.
type RealTimePaymentsTransferCreateParams struct {
	// The transfer amount in USD cents. For Real-Time Payments transfers, must be
	// positive.
	Amount int64 `json:"amount"`
	// The name of the transfer's recipient.
	CreditorName string `json:"creditor_name"`
	// The identifier of the Account Number from which to send the transfer.
	SourceAccountNumberID string `json:"source_account_number_id"`
	// Unstructured information that will show on the recipient's bank statement.
	UnstructuredRemittanceInformation string `json:"unstructured_remittance_information"`
	// The destination account number.
	AccountNumber *string `json:"account_number,omitempty"`
	// The name of the transfer's sender. If not provided, defaults to the name of
	// the
	// account's entity.
	DebtorName *string `json:"debtor_name,omitempty"`
	// The ID of an External Account to initiate a transfer to. If this parameter
	// is
	// provided, `account_number` and `routing_number` must be absent.
	ExternalAccountID *string `json:"external_account_id,omitempty"`
	// Whether the transfer requires explicit approval via the dashboard or API.
	RequireApproval *bool `json:"require_approval,omitempty"`
	// The destination American Bankers' Association (ABA) Routing Transit Number
	// (RTN).
	RoutingNumber *string `json:"routing_number,omitempty"`
	// The name of the ultimate recipient of the transfer. Set this if the creditor
	// is
	// an intermediary receiving the payment for someone else.
	UltimateCreditorName *string `json:"ultimate_creditor_name,omitempty"`
	// The name of the ultimate sender of the transfer. Set this if the funds are
	// being
	// sent on behalf of someone who is not the account holder at Increase.
	UltimateDebtorName *string `json:"ultimate_debtor_name,omitempty"`
}

// RealTimePaymentsTransferListParams models an Increase API object.
type RealTimePaymentsTransferListParams struct {
	// Filter Real-Time Payments Transfers to those belonging to the specified
	// Account.
	AccountID *string                                      `json:"account_id,omitempty"`
	CreatedAt *RealTimePaymentsTransferListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Filter Real-Time Payments Transfers to those made to the specified External
	// Account.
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
	Limit  *int64                                    `json:"limit,omitempty"`
	Status *RealTimePaymentsTransferListParamsStatus `json:"status,omitempty"`
}

// RealTimePaymentsTransferListParamsCreatedAt models an Increase API object.
type RealTimePaymentsTransferListParamsCreatedAt struct {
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

// RealTimePaymentsTransferListParamsStatus models an Increase API object.
type RealTimePaymentsTransferListParamsStatus struct {
	// Return results whose value is in the provided list. For GET requests, this
	// should be encoded as a comma-delimited string, such as `?in=one,two,three`.
	In []RealTimePaymentsTransferListParamsStatusIn `json:"in,omitempty"`
}

// RealTimePaymentsTransferCreatedByCategory the type of object that created
// this transfer.
type RealTimePaymentsTransferCreatedByCategory string

const (
	RealTimePaymentsTransferCreatedByCategoryAPIKey           RealTimePaymentsTransferCreatedByCategory = "api_key"
	RealTimePaymentsTransferCreatedByCategoryOAuthApplication RealTimePaymentsTransferCreatedByCategory = "oauth_application"
	RealTimePaymentsTransferCreatedByCategoryUser             RealTimePaymentsTransferCreatedByCategory = "user"
)

// IsKnown reports whether RealTimePaymentsTransferCreatedByCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimePaymentsTransferCreatedByCategory) IsKnown() bool {
	switch r {
	case RealTimePaymentsTransferCreatedByCategoryAPIKey, RealTimePaymentsTransferCreatedByCategoryOAuthApplication, RealTimePaymentsTransferCreatedByCategoryUser:
		return true
	}
	return false
}

// RealTimePaymentsTransferCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the transfer's
// currency. For real-time payments transfers this is always equal to `USD`.
type RealTimePaymentsTransferCurrency string

const (
	RealTimePaymentsTransferCurrencyUsd RealTimePaymentsTransferCurrency = "USD"
)

// IsKnown reports whether RealTimePaymentsTransferCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimePaymentsTransferCurrency) IsKnown() bool {
	return r == RealTimePaymentsTransferCurrencyUsd
}

// RealTimePaymentsTransferRejectionRejectReasonCode the reason the transfer
// was rejected as provided by the recipient bank or the
// Real-Time Payments network.
type RealTimePaymentsTransferRejectionRejectReasonCode string

const (
	RealTimePaymentsTransferRejectionRejectReasonCodeAccountClosed                                 RealTimePaymentsTransferRejectionRejectReasonCode = "account_closed"
	RealTimePaymentsTransferRejectionRejectReasonCodeAccountBlocked                                RealTimePaymentsTransferRejectionRejectReasonCode = "account_blocked"
	RealTimePaymentsTransferRejectionRejectReasonCodeInvalidCreditorAccountType                    RealTimePaymentsTransferRejectionRejectReasonCode = "invalid_creditor_account_type"
	RealTimePaymentsTransferRejectionRejectReasonCodeInvalidCreditorAccountNumber                  RealTimePaymentsTransferRejectionRejectReasonCode = "invalid_creditor_account_number"
	RealTimePaymentsTransferRejectionRejectReasonCodeInvalidCreditorFinancialInstitutionIdentifier RealTimePaymentsTransferRejectionRejectReasonCode = "invalid_creditor_financial_institution_identifier"
	RealTimePaymentsTransferRejectionRejectReasonCodeEndCustomerDeceased                           RealTimePaymentsTransferRejectionRejectReasonCode = "end_customer_deceased"
	RealTimePaymentsTransferRejectionRejectReasonCodeNarrative                                     RealTimePaymentsTransferRejectionRejectReasonCode = "narrative"
	RealTimePaymentsTransferRejectionRejectReasonCodeTransactionForbidden                          RealTimePaymentsTransferRejectionRejectReasonCode = "transaction_forbidden"
	RealTimePaymentsTransferRejectionRejectReasonCodeTransactionTypeNotSupported                   RealTimePaymentsTransferRejectionRejectReasonCode = "transaction_type_not_supported"
	RealTimePaymentsTransferRejectionRejectReasonCodeUnexpectedAmount                              RealTimePaymentsTransferRejectionRejectReasonCode = "unexpected_amount"
	RealTimePaymentsTransferRejectionRejectReasonCodeAmountExceedsBankLimits                       RealTimePaymentsTransferRejectionRejectReasonCode = "amount_exceeds_bank_limits"
	RealTimePaymentsTransferRejectionRejectReasonCodeInvalidCreditorAddress                        RealTimePaymentsTransferRejectionRejectReasonCode = "invalid_creditor_address"
	RealTimePaymentsTransferRejectionRejectReasonCodeUnknownEndCustomer                            RealTimePaymentsTransferRejectionRejectReasonCode = "unknown_end_customer"
	RealTimePaymentsTransferRejectionRejectReasonCodeInvalidDebtorAddress                          RealTimePaymentsTransferRejectionRejectReasonCode = "invalid_debtor_address"
	RealTimePaymentsTransferRejectionRejectReasonCodeTimeout                                       RealTimePaymentsTransferRejectionRejectReasonCode = "timeout"
	RealTimePaymentsTransferRejectionRejectReasonCodeUnsupportedMessageForRecipient                RealTimePaymentsTransferRejectionRejectReasonCode = "unsupported_message_for_recipient"
	RealTimePaymentsTransferRejectionRejectReasonCodeRecipientConnectionNotAvailable               RealTimePaymentsTransferRejectionRejectReasonCode = "recipient_connection_not_available"
	RealTimePaymentsTransferRejectionRejectReasonCodeRealTimePaymentsSuspended                     RealTimePaymentsTransferRejectionRejectReasonCode = "real_time_payments_suspended"
	RealTimePaymentsTransferRejectionRejectReasonCodeInstructedAgentSignedOff                      RealTimePaymentsTransferRejectionRejectReasonCode = "instructed_agent_signed_off"
	RealTimePaymentsTransferRejectionRejectReasonCodeProcessingError                               RealTimePaymentsTransferRejectionRejectReasonCode = "processing_error"
	RealTimePaymentsTransferRejectionRejectReasonCodeOther                                         RealTimePaymentsTransferRejectionRejectReasonCode = "other"
)

// IsKnown reports whether RealTimePaymentsTransferRejectionRejectReasonCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimePaymentsTransferRejectionRejectReasonCode) IsKnown() bool {
	switch r {
	case RealTimePaymentsTransferRejectionRejectReasonCodeAccountClosed, RealTimePaymentsTransferRejectionRejectReasonCodeAccountBlocked, RealTimePaymentsTransferRejectionRejectReasonCodeInvalidCreditorAccountType, RealTimePaymentsTransferRejectionRejectReasonCodeInvalidCreditorAccountNumber, RealTimePaymentsTransferRejectionRejectReasonCodeInvalidCreditorFinancialInstitutionIdentifier, RealTimePaymentsTransferRejectionRejectReasonCodeEndCustomerDeceased, RealTimePaymentsTransferRejectionRejectReasonCodeNarrative, RealTimePaymentsTransferRejectionRejectReasonCodeTransactionForbidden, RealTimePaymentsTransferRejectionRejectReasonCodeTransactionTypeNotSupported, RealTimePaymentsTransferRejectionRejectReasonCodeUnexpectedAmount, RealTimePaymentsTransferRejectionRejectReasonCodeAmountExceedsBankLimits, RealTimePaymentsTransferRejectionRejectReasonCodeInvalidCreditorAddress, RealTimePaymentsTransferRejectionRejectReasonCodeUnknownEndCustomer, RealTimePaymentsTransferRejectionRejectReasonCodeInvalidDebtorAddress, RealTimePaymentsTransferRejectionRejectReasonCodeTimeout, RealTimePaymentsTransferRejectionRejectReasonCodeUnsupportedMessageForRecipient, RealTimePaymentsTransferRejectionRejectReasonCodeRecipientConnectionNotAvailable, RealTimePaymentsTransferRejectionRejectReasonCodeRealTimePaymentsSuspended, RealTimePaymentsTransferRejectionRejectReasonCodeInstructedAgentSignedOff, RealTimePaymentsTransferRejectionRejectReasonCodeProcessingError, RealTimePaymentsTransferRejectionRejectReasonCodeOther:
		return true
	}
	return false
}

// RealTimePaymentsTransferStatus the lifecycle status of the transfer.
type RealTimePaymentsTransferStatus string

const (
	RealTimePaymentsTransferStatusPendingApproval   RealTimePaymentsTransferStatus = "pending_approval"
	RealTimePaymentsTransferStatusCanceled          RealTimePaymentsTransferStatus = "canceled"
	RealTimePaymentsTransferStatusPendingSubmission RealTimePaymentsTransferStatus = "pending_submission"
	RealTimePaymentsTransferStatusPendingReviewing  RealTimePaymentsTransferStatus = "pending_reviewing"
	RealTimePaymentsTransferStatusRequiresAttention RealTimePaymentsTransferStatus = "requires_attention"
	RealTimePaymentsTransferStatusRejected          RealTimePaymentsTransferStatus = "rejected"
	RealTimePaymentsTransferStatusSubmitted         RealTimePaymentsTransferStatus = "submitted"
	RealTimePaymentsTransferStatusComplete          RealTimePaymentsTransferStatus = "complete"
)

// IsKnown reports whether RealTimePaymentsTransferStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimePaymentsTransferStatus) IsKnown() bool {
	switch r {
	case RealTimePaymentsTransferStatusPendingApproval, RealTimePaymentsTransferStatusCanceled, RealTimePaymentsTransferStatusPendingSubmission, RealTimePaymentsTransferStatusPendingReviewing, RealTimePaymentsTransferStatusRequiresAttention, RealTimePaymentsTransferStatusRejected, RealTimePaymentsTransferStatusSubmitted, RealTimePaymentsTransferStatusComplete:
		return true
	}
	return false
}

// RealTimePaymentsTransferType A constant representing the object's type. For
// this resource it will always be
// `real_time_payments_transfer`.
type RealTimePaymentsTransferType string

const (
	RealTimePaymentsTransferTypeRealTimePaymentsTransfer RealTimePaymentsTransferType = "real_time_payments_transfer"
)

// IsKnown reports whether RealTimePaymentsTransferType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimePaymentsTransferType) IsKnown() bool {
	return r == RealTimePaymentsTransferTypeRealTimePaymentsTransfer
}

// RealTimePaymentsTransferListParamsStatusIn models an Increase API object.
type RealTimePaymentsTransferListParamsStatusIn string

const (
	RealTimePaymentsTransferListParamsStatusInPendingApproval   RealTimePaymentsTransferListParamsStatusIn = "pending_approval"
	RealTimePaymentsTransferListParamsStatusInCanceled          RealTimePaymentsTransferListParamsStatusIn = "canceled"
	RealTimePaymentsTransferListParamsStatusInPendingSubmission RealTimePaymentsTransferListParamsStatusIn = "pending_submission"
	RealTimePaymentsTransferListParamsStatusInPendingReviewing  RealTimePaymentsTransferListParamsStatusIn = "pending_reviewing"
	RealTimePaymentsTransferListParamsStatusInRequiresAttention RealTimePaymentsTransferListParamsStatusIn = "requires_attention"
	RealTimePaymentsTransferListParamsStatusInRejected          RealTimePaymentsTransferListParamsStatusIn = "rejected"
	RealTimePaymentsTransferListParamsStatusInSubmitted         RealTimePaymentsTransferListParamsStatusIn = "submitted"
	RealTimePaymentsTransferListParamsStatusInComplete          RealTimePaymentsTransferListParamsStatusIn = "complete"
)

// IsKnown reports whether RealTimePaymentsTransferListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimePaymentsTransferListParamsStatusIn) IsKnown() bool {
	switch r {
	case RealTimePaymentsTransferListParamsStatusInPendingApproval, RealTimePaymentsTransferListParamsStatusInCanceled, RealTimePaymentsTransferListParamsStatusInPendingSubmission, RealTimePaymentsTransferListParamsStatusInPendingReviewing, RealTimePaymentsTransferListParamsStatusInRequiresAttention, RealTimePaymentsTransferListParamsStatusInRejected, RealTimePaymentsTransferListParamsStatusInSubmitted, RealTimePaymentsTransferListParamsStatusInComplete:
		return true
	}
	return false
}
