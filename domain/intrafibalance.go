// This file models Increase API resources and requests for the
// IntrafiBalanceService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// IntrafiBalance when using IntraFi, each account's balance over the standard
// FDIC insurance
// amount is swept to various other institutions. Funds are rebalanced across
// banks
// as needed once per business day.
type IntrafiBalance struct {
	// Each entry represents a balance held at a different bank. IntraFi separates
	// the
	// total balance across many participating banks in the network.
	Balances []IntrafiBalanceBalance `json:"balances"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the account
	// currency.
	Currency IntrafiBalanceCurrency `json:"currency"`
	// The date this balance reflects.
	EffectiveDate time.Time `json:"effective_date"`
	// The total balance, in minor units of `currency`. Increase reports this
	// balance
	// to IntraFi daily.
	TotalBalance int64 `json:"total_balance"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `intrafi_balance`.
	Type IntrafiBalanceType `json:"type"`
}

// IntrafiBalanceBalance models an Increase API object.
type IntrafiBalanceBalance struct {
	// The balance, in minor units of `currency`, held with this bank.
	Balance int64 `json:"balance"`
	// The name of the bank holding these funds.
	Bank string `json:"bank"`
	// The primary location of the bank.
	BankLocation *IntrafiBalanceBalancesBankLocation `json:"bank_location"`
	// The Federal Deposit Insurance Corporation (FDIC) certificate number of the
	// bank.
	// Because many banks have the same or similar names, this can be used to
	// uniquely
	// identify the institution.
	FdicCertificateNumber string `json:"fdic_certificate_number"`
}

// IntrafiBalanceBalancesBankLocation the primary location of the bank.
type IntrafiBalanceBalancesBankLocation struct {
	// The bank's city.
	City string `json:"city"`
	// The bank's state.
	State string `json:"state"`
}

// IntrafiBalanceCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the account
// currency.
type IntrafiBalanceCurrency string

const (
	IntrafiBalanceCurrencyUsd IntrafiBalanceCurrency = "USD"
)

// IsKnown reports whether IntrafiBalanceCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r IntrafiBalanceCurrency) IsKnown() bool {
	return r == IntrafiBalanceCurrencyUsd
}

// IntrafiBalanceType A constant representing the object's type. For this
// resource it will always be
// `intrafi_balance`.
type IntrafiBalanceType string

const (
	IntrafiBalanceTypeIntrafiBalance IntrafiBalanceType = "intrafi_balance"
)

// IsKnown reports whether IntrafiBalanceType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r IntrafiBalanceType) IsKnown() bool {
	return r == IntrafiBalanceTypeIntrafiBalance
}
