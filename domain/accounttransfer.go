// This file models Increase API resources and requests for the
// AccountTransferService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// AccountTransfer account transfers move funds between your own accounts at
// Increase (accounting
// systems often refer to these as Book Transfers). Account Transfers are free
// and
// synchronous. Upon creation they create two Transactions, one negative on the
// originating account and one positive on the destination account (unless the
// transfer requires approval, in which case the Transactions will be created
// when
// the transfer is approved).
type AccountTransfer struct {
	// The Account Transfer's identifier.
	ID string `json:"id"`
	// The Account from which the transfer originated.
	AccountID string `json:"account_id"`
	// The transfer amount in cents. This will always be positive and indicates the
	// amount of money leaving the originating account.
	Amount int64 `json:"amount"`
	// If your account requires approvals for transfers and the transfer was
	// approved,
	// this will contain details of the approval.
	Approval *AccountTransferApproval `json:"approval"`
	// If your account requires approvals for transfers and the transfer was not
	// approved, this will contain details of the cancellation.
	Cancellation *AccountTransferCancellation `json:"cancellation"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was created.
	CreatedAt time.Time `json:"created_at"`
	// What object created the transfer, either via the API or the dashboard.
	CreatedBy *AccountTransferCreatedBy `json:"created_by"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transfer's
	// currency.
	Currency AccountTransferCurrency `json:"currency"`
	// An internal-facing description for the transfer for display in the API and
	// dashboard. This will also show in the description of the created
	// Transactions.
	Description string `json:"description"`
	// The destination Account's identifier.
	DestinationAccountID string `json:"destination_account_id"`
	// The identifier of the Transaction on the destination Account representing
	// the
	// received funds.
	DestinationTransactionID *string `json:"destination_transaction_id"`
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
	// The lifecycle status of the transfer.
	Status AccountTransferStatus `json:"status"`
	// The identifier of the Transaction on the originating account representing
	// the
	// transferred funds.
	TransactionID *string `json:"transaction_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `account_transfer`.
	Type AccountTransferType `json:"type"`
}

// AccountTransferApproval if your account requires approvals for transfers and
// the transfer was approved,
// this will contain details of the approval.
type AccountTransferApproval struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was approved.
	ApprovedAt time.Time `json:"approved_at"`
	// If the Transfer was approved by a user in the dashboard, the email address
	// of
	// that user.
	ApprovedBy *string `json:"approved_by"`
}

// AccountTransferCancellation if your account requires approvals for transfers
// and the transfer was not
// approved, this will contain details of the cancellation.
type AccountTransferCancellation struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Transfer was canceled.
	CanceledAt time.Time `json:"canceled_at"`
	// If the Transfer was canceled by a user in the dashboard, the email address
	// of
	// that user.
	CanceledBy *string `json:"canceled_by"`
}

// AccountTransferCreatedBy what object created the transfer, either via the
// API or the dashboard.
type AccountTransferCreatedBy struct {
	// The type of object that created this transfer.
	Category AccountTransferCreatedByCategory `json:"category"`
	// If present, details about the API key that created the transfer.
	APIKey *AccountTransferCreatedByAPIKey `json:"api_key"`
	// If present, details about the OAuth Application that created the transfer.
	OAuthApplication *AccountTransferCreatedByOAuthApplication `json:"oauth_application"`
	// If present, details about the User that created the transfer.
	User *AccountTransferCreatedByUser `json:"user"`
}

// AccountTransferCreatedByAPIKey if present, details about the API key that
// created the transfer.
type AccountTransferCreatedByAPIKey struct {
	// The description set for the API key when it was created.
	Description *string `json:"description"`
}

// AccountTransferCreatedByOAuthApplication if present, details about the OAuth
// Application that created the transfer.
type AccountTransferCreatedByOAuthApplication struct {
	// The name of the OAuth Application.
	Name string `json:"name"`
}

// AccountTransferCreatedByUser if present, details about the User that created
// the transfer.
type AccountTransferCreatedByUser struct {
	// The email address of the User.
	Email string `json:"email"`
}

// AccountTransferCreateParams models an Increase API object.
type AccountTransferCreateParams struct {
	// The identifier for the originating Account that will send the transfer.
	AccountID string `json:"account_id"`
	// The transfer amount in the minor unit of the account currency. For dollars,
	// for
	// example, this is cents.
	Amount int64 `json:"amount"`
	// An internal-facing description for the transfer for display in the API and
	// dashboard. This will also show in the description of the created
	// Transactions.
	Description string `json:"description"`
	// The identifier for the destination Account that will receive the transfer.
	DestinationAccountID string `json:"destination_account_id"`
	// Whether the transfer should require explicit approval via the dashboard or
	// API.
	// For more information, see
	// [Transfer Approvals](/documentation/transfer-approvals).
	RequireApproval *bool `json:"require_approval,omitempty"`
}

// AccountTransferListParams models an Increase API object.
type AccountTransferListParams struct {
	// Filter Account Transfers to those that originated from the specified
	// Account.
	AccountID *string                             `json:"account_id,omitempty"`
	CreatedAt *AccountTransferListParamsCreatedAt `json:"created_at,omitempty"`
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

// AccountTransferListParamsCreatedAt models an Increase API object.
type AccountTransferListParamsCreatedAt struct {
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

// AccountTransferCreatedByCategory the type of object that created this
// transfer.
type AccountTransferCreatedByCategory string

const (
	AccountTransferCreatedByCategoryAPIKey           AccountTransferCreatedByCategory = "api_key"
	AccountTransferCreatedByCategoryOAuthApplication AccountTransferCreatedByCategory = "oauth_application"
	AccountTransferCreatedByCategoryUser             AccountTransferCreatedByCategory = "user"
)

// IsKnown reports whether AccountTransferCreatedByCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountTransferCreatedByCategory) IsKnown() bool {
	switch r {
	case AccountTransferCreatedByCategoryAPIKey, AccountTransferCreatedByCategoryOAuthApplication, AccountTransferCreatedByCategoryUser:
		return true
	}
	return false
}

// AccountTransferCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the transfer's
// currency.
type AccountTransferCurrency string

const (
	AccountTransferCurrencyUsd AccountTransferCurrency = "USD"
)

// IsKnown reports whether AccountTransferCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountTransferCurrency) IsKnown() bool {
	return r == AccountTransferCurrencyUsd
}

// AccountTransferStatus the lifecycle status of the transfer.
type AccountTransferStatus string

const (
	AccountTransferStatusPendingApproval AccountTransferStatus = "pending_approval"
	AccountTransferStatusCanceled        AccountTransferStatus = "canceled"
	AccountTransferStatusComplete        AccountTransferStatus = "complete"
)

// IsKnown reports whether AccountTransferStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountTransferStatus) IsKnown() bool {
	switch r {
	case AccountTransferStatusPendingApproval, AccountTransferStatusCanceled, AccountTransferStatusComplete:
		return true
	}
	return false
}

// AccountTransferType A constant representing the object's type. For this
// resource it will always be
// `account_transfer`.
type AccountTransferType string

const (
	AccountTransferTypeAccountTransfer AccountTransferType = "account_transfer"
)

// IsKnown reports whether AccountTransferType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountTransferType) IsKnown() bool {
	return r == AccountTransferTypeAccountTransfer
}
