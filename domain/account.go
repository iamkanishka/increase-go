// This file models Increase API resources and requests for the
// AccountService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// Account accounts are your bank accounts with Increase. They store money,
// receive
// transfers, and send payments. They earn interest and have depository
// insurance.
type Account struct {
	// The Account identifier.
	ID string `json:"id"`
	// The account revenue rate currently being earned on the account, as a string
	// containing a decimal number. For example, a 1% account revenue rate would be
	// represented as "0.01". Account revenue is a type of non-interest income
	// accrued
	// on the account.
	AccountRevenueRate *string `json:"account_revenue_rate"`
	// The bank the Account is with.
	Bank AccountBank `json:"bank"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// Account
	// was closed.
	ClosedAt *time.Time `json:"closed_at"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// Account
	// was created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the Account
	// currency.
	Currency AccountCurrency `json:"currency"`
	// The identifier for the Entity the Account belongs to.
	EntityID string `json:"entity_id"`
	// Whether the Account is funded by a loan or by deposits.
	Funding AccountFunding `json:"funding"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// The identifier of an Entity that, while not owning the Account, is
	// associated
	// with its activity.
	InformationalEntityID *string `json:"informational_entity_id"`
	// The interest rate currently being earned on the account, as a string
	// containing
	// a decimal number. For example, a 1% interest rate would be represented as
	// "0.01".
	InterestRate string `json:"interest_rate"`
	// The Account's loan-related information, if the Account is a loan account.
	Loan *AccountLoan `json:"loan"`
	// The name you choose for the Account.
	Name string `json:"name"`
	// The identifier of the Program determining the compliance and commercial
	// terms of
	// this Account.
	ProgramID string `json:"program_id"`
	// The status of the Account.
	Status AccountStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `account`.
	Type AccountType `json:"type"`
}

// AccountLoan the Account's loan-related information, if the Account is a loan
// account.
type AccountLoan struct {
	// The maximum amount of money that can be borrowed on the Account.
	CreditLimit int64 `json:"credit_limit"`
	// The number of days after the statement date that the Account can be past due
	// before being considered delinquent.
	GracePeriodDays int64 `json:"grace_period_days"`
	// The date on which the loan matures.
	MaturityDate *time.Time `json:"maturity_date"`
	// The day of the month on which the loan statement is generated.
	StatementDayOfMonth int64 `json:"statement_day_of_month"`
	// The type of payment for the loan.
	StatementPaymentType AccountLoanStatementPaymentType `json:"statement_payment_type"`
}

// BalanceLookup represents a request to lookup the balance of an Account at a
// given point in
// time.
type BalanceLookup struct {
	// The identifier for the account for which the balance was queried.
	AccountID string `json:"account_id"`
	// The Account's available balance, representing the current balance less any
	// open
	// Pending Transactions on the Account.
	AvailableBalance int64 `json:"available_balance"`
	// The Account's current balance, representing the sum of all posted
	// Transactions
	// on the Account.
	CurrentBalance int64 `json:"current_balance"`
	// The loan balances for the Account.
	Loan *BalanceLookupLoan `json:"loan"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `balance_lookup`.
	Type BalanceLookupType `json:"type"`
}

// BalanceLookupLoan the loan balances for the Account.
type BalanceLookupLoan struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// loan
	// payment is due.
	DueAt *time.Time `json:"due_at"`
	// The total amount due on the loan.
	DueBalance int64 `json:"due_balance"`
	// The amount past due on the loan.
	PastDueBalance int64 `json:"past_due_balance"`
	// The receivables balances for the loan.
	Receivables *BalanceLookupLoanReceivables `json:"receivables"`
}

// BalanceLookupLoanReceivables the receivables balances for the loan.
type BalanceLookupLoanReceivables struct {
	// The balance of seasoned receivables available to be purchased.
	PurchasableBalance int64 `json:"purchasable_balance"`
	// The balance of receivables that have been purchased.
	PurchasedBalance int64 `json:"purchased_balance"`
}

// AccountCreateParams models an Increase API object.
type AccountCreateParams struct {
	// The name you choose for the Account.
	Name string `json:"name"`
	// The identifier for the Entity that will own the Account.
	EntityID *string `json:"entity_id,omitempty"`
	// Whether the Account is funded by a loan or by deposits.
	Funding *AccountCreateParamsFunding `json:"funding,omitempty"`
	// The identifier of an Entity that, while not owning the Account, is
	// associated
	// with its activity. This is generally the beneficiary of the funds.
	InformationalEntityID *string `json:"informational_entity_id,omitempty"`
	// The loan details for the account.
	Loan *AccountCreateParamsLoan `json:"loan,omitempty"`
	// The identifier for the Program that this Account falls under. Required if
	// your
	// Group operates more than one Program. List your [Programs](#programs) to
	// find
	// their identifiers.
	ProgramID *string `json:"program_id,omitempty"`
}

// AccountCreateParamsLoan the loan details for the account.
type AccountCreateParamsLoan struct {
	// The maximum amount of money that can be drawn from the Account.
	CreditLimit int64 `json:"credit_limit"`
	// The number of days after the statement date that the Account can be past due
	// before being considered delinquent.
	GracePeriodDays int64 `json:"grace_period_days"`
	// The day of the month on which the loan statement is generated.
	StatementDayOfMonth int64 `json:"statement_day_of_month"`
	// The type of statement payment for the account.
	StatementPaymentType AccountCreateParamsLoanStatementPaymentType `json:"statement_payment_type"`
	// The date on which the loan matures.
	MaturityDate *time.Time `json:"maturity_date,omitempty"`
}

// AccountUpdateParams models an Increase API object.
type AccountUpdateParams struct {
	// The loan details for the account.
	Loan *AccountUpdateParamsLoan `json:"loan,omitempty"`
	// The new name of the Account.
	Name *string `json:"name,omitempty"`
}

// AccountUpdateParamsLoan the loan details for the account.
type AccountUpdateParamsLoan struct {
	// The maximum amount of money that can be drawn from the Account.
	CreditLimit int64 `json:"credit_limit"`
}

// AccountListParams models an Increase API object.
type AccountListParams struct {
	CreatedAt *AccountListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Filter Accounts for those belonging to the specified Entity.
	EntityID *string `json:"entity_id,omitempty"`
	// Filter records to the one with the specified `idempotency_key` you chose for
	// that object. This value is unique across Increase and is used to ensure that
	// a
	// request is only processed once. Learn more about
	// [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key,omitempty"`
	// Filter Accounts for those belonging to the specified Entity as
	// informational.
	InformationalEntityID *string `json:"informational_entity_id,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
	// Filter Accounts for those in a specific Program.
	ProgramID *string                  `json:"program_id,omitempty"`
	Status    *AccountListParamsStatus `json:"status,omitempty"`
}

// AccountListParamsCreatedAt models an Increase API object.
type AccountListParamsCreatedAt struct {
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

// AccountListParamsStatus models an Increase API object.
type AccountListParamsStatus struct {
	// Filter Accounts for those with the specified status. For GET requests, this
	// should be encoded as a comma-delimited string, such as `?in=one,two,three`.
	In []AccountListParamsStatusIn `json:"in,omitempty"`
}

// AccountBalanceParams models an Increase API object.
type AccountBalanceParams struct {
	// The moment to query the balance at. If not set, returns the current
	// balances.
	AtTime *time.Time `json:"at_time,omitempty"`
}

// AccountBank the bank the Account is with.
type AccountBank string

const (
	AccountBankCoreBank          AccountBank = "core_bank"
	AccountBankFirstInternetBank AccountBank = "first_internet_bank"
	AccountBankGrasshopperBank   AccountBank = "grasshopper_bank"
)

// IsKnown reports whether AccountBank is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountBank) IsKnown() bool {
	switch r {
	case AccountBankCoreBank, AccountBankFirstInternetBank, AccountBankGrasshopperBank:
		return true
	}
	return false
}

// AccountCurrency the [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code
// for the Account
// currency.
type AccountCurrency string

const (
	AccountCurrencyUsd AccountCurrency = "USD"
)

// IsKnown reports whether AccountCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountCurrency) IsKnown() bool {
	return r == AccountCurrencyUsd
}

// AccountFunding whether the Account is funded by a loan or by deposits.
type AccountFunding string

const (
	AccountFundingLoan     AccountFunding = "loan"
	AccountFundingDeposits AccountFunding = "deposits"
)

// IsKnown reports whether AccountFunding is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountFunding) IsKnown() bool {
	switch r {
	case AccountFundingLoan, AccountFundingDeposits:
		return true
	}
	return false
}

// AccountLoanStatementPaymentType the type of payment for the loan.
type AccountLoanStatementPaymentType string

const (
	AccountLoanStatementPaymentTypeBalance               AccountLoanStatementPaymentType = "balance"
	AccountLoanStatementPaymentTypeInterestUntilMaturity AccountLoanStatementPaymentType = "interest_until_maturity"
)

// IsKnown reports whether AccountLoanStatementPaymentType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountLoanStatementPaymentType) IsKnown() bool {
	switch r {
	case AccountLoanStatementPaymentTypeBalance, AccountLoanStatementPaymentTypeInterestUntilMaturity:
		return true
	}
	return false
}

// AccountStatus the status of the Account.
type AccountStatus string

const (
	AccountStatusClosed AccountStatus = "closed"
	AccountStatusOpen   AccountStatus = "open"
)

// IsKnown reports whether AccountStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountStatus) IsKnown() bool {
	switch r {
	case AccountStatusClosed, AccountStatusOpen:
		return true
	}
	return false
}

// AccountType A constant representing the object's type. For this resource it
// will always be
// `account`.
type AccountType string

const (
	AccountTypeAccount AccountType = "account"
)

// IsKnown reports whether AccountType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountType) IsKnown() bool {
	return r == AccountTypeAccount
}

// BalanceLookupType A constant representing the object's type. For this
// resource it will always be
// `balance_lookup`.
type BalanceLookupType string

const (
	BalanceLookupTypeBalanceLookup BalanceLookupType = "balance_lookup"
)

// IsKnown reports whether BalanceLookupType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r BalanceLookupType) IsKnown() bool {
	return r == BalanceLookupTypeBalanceLookup
}

// AccountCreateParamsFunding whether the Account is funded by a loan or by
// deposits.
type AccountCreateParamsFunding string

const (
	AccountCreateParamsFundingLoan     AccountCreateParamsFunding = "loan"
	AccountCreateParamsFundingDeposits AccountCreateParamsFunding = "deposits"
)

// IsKnown reports whether AccountCreateParamsFunding is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountCreateParamsFunding) IsKnown() bool {
	switch r {
	case AccountCreateParamsFundingLoan, AccountCreateParamsFundingDeposits:
		return true
	}
	return false
}

// AccountCreateParamsLoanStatementPaymentType the type of statement payment
// for the account.
type AccountCreateParamsLoanStatementPaymentType string

const (
	AccountCreateParamsLoanStatementPaymentTypeBalance               AccountCreateParamsLoanStatementPaymentType = "balance"
	AccountCreateParamsLoanStatementPaymentTypeInterestUntilMaturity AccountCreateParamsLoanStatementPaymentType = "interest_until_maturity"
)

// IsKnown reports whether AccountCreateParamsLoanStatementPaymentType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountCreateParamsLoanStatementPaymentType) IsKnown() bool {
	switch r {
	case AccountCreateParamsLoanStatementPaymentTypeBalance, AccountCreateParamsLoanStatementPaymentTypeInterestUntilMaturity:
		return true
	}
	return false
}

// AccountListParamsStatusIn models an Increase API object.
type AccountListParamsStatusIn string

const (
	AccountListParamsStatusInClosed AccountListParamsStatusIn = "closed"
	AccountListParamsStatusInOpen   AccountListParamsStatusIn = "open"
)

// IsKnown reports whether AccountListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountListParamsStatusIn) IsKnown() bool {
	switch r {
	case AccountListParamsStatusInClosed, AccountListParamsStatusInOpen:
		return true
	}
	return false
}
