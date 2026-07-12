// This file models Increase API resources and requests for the
// AccountStatementService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// AccountStatement account Statements are generated monthly for every active
// Account. You can
// access the statement's data via the API or retrieve a PDF with its details
// via
// its associated File.
type AccountStatement struct {
	// The Account Statement identifier.
	ID string `json:"id"`
	// The identifier for the Account this Account Statement belongs to.
	AccountID string `json:"account_id"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// Account
	// Statement was created.
	CreatedAt time.Time `json:"created_at"`
	// The Account's balance at the end of its statement period.
	EndingBalance int64 `json:"ending_balance"`
	// The identifier of the File containing a PDF of the statement.
	FileID string `json:"file_id"`
	// The loan balances.
	Loan *AccountStatementLoan `json:"loan"`
	// The Account's balance at the start of its statement period.
	StartingBalance int64 `json:"starting_balance"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time representing the
	// end
	// of the period the Account Statement covers.
	StatementPeriodEnd time.Time `json:"statement_period_end"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time representing the
	// start of the period the Account Statement covers.
	StatementPeriodStart time.Time `json:"statement_period_start"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `account_statement`.
	Type AccountStatementType `json:"type"`
}

// AccountStatementLoan the loan balances.
type AccountStatementLoan struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// loan
	// payment is due.
	DueAt *time.Time `json:"due_at"`
	// The total amount due on the loan.
	DueBalance int64 `json:"due_balance"`
	// The amount past due on the loan.
	PastDueBalance int64 `json:"past_due_balance"`
}

// AccountStatementListParams models an Increase API object.
type AccountStatementListParams struct {
	// Filter Account Statements to those belonging to the specified Account.
	AccountID *string `json:"account_id,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit                *int64                                          `json:"limit,omitempty"`
	StatementPeriodStart *AccountStatementListParamsStatementPeriodStart `json:"statement_period_start,omitempty"`
}

// AccountStatementListParamsStatementPeriodStart models an Increase API
// object.
type AccountStatementListParamsStatementPeriodStart struct {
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

// AccountStatementType A constant representing the object's type. For this
// resource it will always be
// `account_statement`.
type AccountStatementType string

const (
	AccountStatementTypeAccountStatement AccountStatementType = "account_statement"
)

// IsKnown reports whether AccountStatementType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountStatementType) IsKnown() bool {
	return r == AccountStatementTypeAccountStatement
}
