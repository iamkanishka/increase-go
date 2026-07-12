// This file models Increase API resources and requests for the
// AccountNumberService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// AccountNumber each account can have multiple account and routing numbers. We
// recommend that
// you use a set per vendor. This is similar to how you use different passwords
// for
// different websites. Account numbers can also be used to seamlessly reconcile
// inbound payments. Generating a unique account number per vendor ensures you
// always know the originator of an incoming payment.
type AccountNumber struct {
	// The Account Number identifier.
	ID string `json:"id"`
	// The identifier for the account this Account Number belongs to.
	AccountID string `json:"account_id"`
	// The account number.
	AccountNumber string `json:"account_number"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// Account
	// Number was created.
	CreatedAt time.Time `json:"created_at"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// Properties related to how this Account Number handles inbound ACH transfers.
	InboundACH AccountNumberInboundACH `json:"inbound_ach"`
	// Properties related to how this Account Number should handle inbound check
	// withdrawals.
	InboundChecks AccountNumberInboundChecks `json:"inbound_checks"`
	// The name you choose for the Account Number.
	Name string `json:"name"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN).
	RoutingNumber string `json:"routing_number"`
	// This indicates if payments can be made to the Account Number.
	Status AccountNumberStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `account_number`.
	Type AccountNumberType `json:"type"`
}

// AccountNumberInboundACH properties related to how this Account Number
// handles inbound ACH transfers.
type AccountNumberInboundACH struct {
	// Whether ACH debits are allowed against this Account Number. Note that they
	// will
	// still be declined if this is `allowed` if the Account Number is not active.
	DebitStatus AccountNumberInboundACHDebitStatus `json:"debit_status"`
}

// AccountNumberInboundChecks properties related to how this Account Number
// should handle inbound check
// withdrawals.
type AccountNumberInboundChecks struct {
	// How Increase should process checks with this account number printed on them.
	Status AccountNumberInboundChecksStatus `json:"status"`
}

// AccountNumberCreateParams models an Increase API object.
type AccountNumberCreateParams struct {
	// The Account the Account Number should belong to.
	AccountID string `json:"account_id"`
	// The name you choose for the Account Number.
	Name string `json:"name"`
	// Options related to how this Account Number should handle inbound ACH
	// transfers.
	InboundACH *AccountNumberCreateParamsInboundACH `json:"inbound_ach,omitempty"`
	// Options related to how this Account Number should handle inbound check
	// withdrawals.
	InboundChecks *AccountNumberCreateParamsInboundChecks `json:"inbound_checks,omitempty"`
}

// AccountNumberCreateParamsInboundACH options related to how this Account
// Number should handle inbound ACH transfers.
type AccountNumberCreateParamsInboundACH struct {
	// Whether ACH debits are allowed against this Account Number. Note that ACH
	// debits
	// will be declined if this is `allowed` but the Account Number is not active.
	// If
	// you do not specify this field, the default is `allowed`.
	DebitStatus AccountNumberCreateParamsInboundACHDebitStatus `json:"debit_status"`
}

// AccountNumberCreateParamsInboundChecks options related to how this Account
// Number should handle inbound check
// withdrawals.
type AccountNumberCreateParamsInboundChecks struct {
	// How Increase should process checks with this account number printed on them.
	// If
	// you do not specify this field, the default is `check_transfers_only`.
	Status AccountNumberCreateParamsInboundChecksStatus `json:"status"`
}

// AccountNumberUpdateParams models an Increase API object.
type AccountNumberUpdateParams struct {
	// Options related to how this Account Number handles inbound ACH transfers.
	InboundACH *AccountNumberUpdateParamsInboundACH `json:"inbound_ach,omitempty"`
	// Options related to how this Account Number should handle inbound check
	// withdrawals.
	InboundChecks *AccountNumberUpdateParamsInboundChecks `json:"inbound_checks,omitempty"`
	// The name you choose for the Account Number.
	Name *string `json:"name,omitempty"`
	// This indicates if transfers can be made to the Account Number.
	Status *AccountNumberUpdateParamsStatus `json:"status,omitempty"`
}

// AccountNumberUpdateParamsInboundACH options related to how this Account
// Number handles inbound ACH transfers.
type AccountNumberUpdateParamsInboundACH struct {
	// Whether ACH debits are allowed against this Account Number. Note that ACH
	// debits
	// will be declined if this is `allowed` but the Account Number is not active.
	DebitStatus *AccountNumberUpdateParamsInboundACHDebitStatus `json:"debit_status,omitempty"`
}

// AccountNumberUpdateParamsInboundChecks options related to how this Account
// Number should handle inbound check
// withdrawals.
type AccountNumberUpdateParamsInboundChecks struct {
	// How Increase should process checks with this account number printed on them.
	Status AccountNumberUpdateParamsInboundChecksStatus `json:"status"`
}

// AccountNumberListParams models an Increase API object.
type AccountNumberListParams struct {
	// Filter Account Numbers to those belonging to the specified Account.
	AccountID      *string                                `json:"account_id,omitempty"`
	ACHDebitStatus *AccountNumberListParamsACHDebitStatus `json:"ach_debit_status,omitempty"`
	CreatedAt      *AccountNumberListParamsCreatedAt      `json:"created_at,omitempty"`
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
	Status *AccountNumberListParamsStatus `json:"status,omitempty"`
}

// AccountNumberListParamsACHDebitStatus models an Increase API object.
type AccountNumberListParamsACHDebitStatus struct {
	// The ACH Debit status to retrieve Account Numbers for. For GET requests, this
	// should be encoded as a comma-delimited string, such as `?in=one,two,three`.
	In []AccountNumberListParamsACHDebitStatusIn `json:"in,omitempty"`
}

// AccountNumberListParamsCreatedAt models an Increase API object.
type AccountNumberListParamsCreatedAt struct {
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

// AccountNumberListParamsStatus models an Increase API object.
type AccountNumberListParamsStatus struct {
	// The status to retrieve Account Numbers for. For GET requests, this should be
	// encoded as a comma-delimited string, such as `?in=one,two,three`.
	In []AccountNumberListParamsStatusIn `json:"in,omitempty"`
}

// AccountNumberInboundACHDebitStatus whether ACH debits are allowed against
// this Account Number. Note that they will
// still be declined if this is `allowed` if the Account Number is not active.
type AccountNumberInboundACHDebitStatus string

const (
	AccountNumberInboundACHDebitStatusAllowed AccountNumberInboundACHDebitStatus = "allowed"
	AccountNumberInboundACHDebitStatusBlocked AccountNumberInboundACHDebitStatus = "blocked"
)

// IsKnown reports whether AccountNumberInboundACHDebitStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountNumberInboundACHDebitStatus) IsKnown() bool {
	switch r {
	case AccountNumberInboundACHDebitStatusAllowed, AccountNumberInboundACHDebitStatusBlocked:
		return true
	}
	return false
}

// AccountNumberInboundChecksStatus how Increase should process checks with
// this account number printed on them.
type AccountNumberInboundChecksStatus string

const (
	AccountNumberInboundChecksStatusAllowed            AccountNumberInboundChecksStatus = "allowed"
	AccountNumberInboundChecksStatusCheckTransfersOnly AccountNumberInboundChecksStatus = "check_transfers_only"
)

// IsKnown reports whether AccountNumberInboundChecksStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountNumberInboundChecksStatus) IsKnown() bool {
	switch r {
	case AccountNumberInboundChecksStatusAllowed, AccountNumberInboundChecksStatusCheckTransfersOnly:
		return true
	}
	return false
}

// AccountNumberStatus this indicates if payments can be made to the Account
// Number.
type AccountNumberStatus string

const (
	AccountNumberStatusActive   AccountNumberStatus = "active"
	AccountNumberStatusDisabled AccountNumberStatus = "disabled"
	AccountNumberStatusCanceled AccountNumberStatus = "canceled"
)

// IsKnown reports whether AccountNumberStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountNumberStatus) IsKnown() bool {
	switch r {
	case AccountNumberStatusActive, AccountNumberStatusDisabled, AccountNumberStatusCanceled:
		return true
	}
	return false
}

// AccountNumberType A constant representing the object's type. For this
// resource it will always be
// `account_number`.
type AccountNumberType string

const (
	AccountNumberTypeAccountNumber AccountNumberType = "account_number"
)

// IsKnown reports whether AccountNumberType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountNumberType) IsKnown() bool {
	return r == AccountNumberTypeAccountNumber
}

// AccountNumberCreateParamsInboundACHDebitStatus whether ACH debits are
// allowed against this Account Number. Note that ACH debits
// will be declined if this is `allowed` but the Account Number is not active.
// If
// you do not specify this field, the default is `allowed`.
type AccountNumberCreateParamsInboundACHDebitStatus string

const (
	AccountNumberCreateParamsInboundACHDebitStatusAllowed AccountNumberCreateParamsInboundACHDebitStatus = "allowed"
	AccountNumberCreateParamsInboundACHDebitStatusBlocked AccountNumberCreateParamsInboundACHDebitStatus = "blocked"
)

// IsKnown reports whether AccountNumberCreateParamsInboundACHDebitStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountNumberCreateParamsInboundACHDebitStatus) IsKnown() bool {
	switch r {
	case AccountNumberCreateParamsInboundACHDebitStatusAllowed, AccountNumberCreateParamsInboundACHDebitStatusBlocked:
		return true
	}
	return false
}

// AccountNumberCreateParamsInboundChecksStatus how Increase should process
// checks with this account number printed on them. If
// you do not specify this field, the default is `check_transfers_only`.
type AccountNumberCreateParamsInboundChecksStatus string

const (
	AccountNumberCreateParamsInboundChecksStatusAllowed            AccountNumberCreateParamsInboundChecksStatus = "allowed"
	AccountNumberCreateParamsInboundChecksStatusCheckTransfersOnly AccountNumberCreateParamsInboundChecksStatus = "check_transfers_only"
)

// IsKnown reports whether AccountNumberCreateParamsInboundChecksStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountNumberCreateParamsInboundChecksStatus) IsKnown() bool {
	switch r {
	case AccountNumberCreateParamsInboundChecksStatusAllowed, AccountNumberCreateParamsInboundChecksStatusCheckTransfersOnly:
		return true
	}
	return false
}

// AccountNumberUpdateParamsInboundACHDebitStatus whether ACH debits are
// allowed against this Account Number. Note that ACH debits
// will be declined if this is `allowed` but the Account Number is not active.
type AccountNumberUpdateParamsInboundACHDebitStatus string

const (
	AccountNumberUpdateParamsInboundACHDebitStatusAllowed AccountNumberUpdateParamsInboundACHDebitStatus = "allowed"
	AccountNumberUpdateParamsInboundACHDebitStatusBlocked AccountNumberUpdateParamsInboundACHDebitStatus = "blocked"
)

// IsKnown reports whether AccountNumberUpdateParamsInboundACHDebitStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountNumberUpdateParamsInboundACHDebitStatus) IsKnown() bool {
	switch r {
	case AccountNumberUpdateParamsInboundACHDebitStatusAllowed, AccountNumberUpdateParamsInboundACHDebitStatusBlocked:
		return true
	}
	return false
}

// AccountNumberUpdateParamsInboundChecksStatus how Increase should process
// checks with this account number printed on them.
type AccountNumberUpdateParamsInboundChecksStatus string

const (
	AccountNumberUpdateParamsInboundChecksStatusAllowed            AccountNumberUpdateParamsInboundChecksStatus = "allowed"
	AccountNumberUpdateParamsInboundChecksStatusCheckTransfersOnly AccountNumberUpdateParamsInboundChecksStatus = "check_transfers_only"
)

// IsKnown reports whether AccountNumberUpdateParamsInboundChecksStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountNumberUpdateParamsInboundChecksStatus) IsKnown() bool {
	switch r {
	case AccountNumberUpdateParamsInboundChecksStatusAllowed, AccountNumberUpdateParamsInboundChecksStatusCheckTransfersOnly:
		return true
	}
	return false
}

// AccountNumberUpdateParamsStatus this indicates if transfers can be made to
// the Account Number.
type AccountNumberUpdateParamsStatus string

const (
	AccountNumberUpdateParamsStatusActive   AccountNumberUpdateParamsStatus = "active"
	AccountNumberUpdateParamsStatusDisabled AccountNumberUpdateParamsStatus = "disabled"
	AccountNumberUpdateParamsStatusCanceled AccountNumberUpdateParamsStatus = "canceled"
)

// IsKnown reports whether AccountNumberUpdateParamsStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountNumberUpdateParamsStatus) IsKnown() bool {
	switch r {
	case AccountNumberUpdateParamsStatusActive, AccountNumberUpdateParamsStatusDisabled, AccountNumberUpdateParamsStatusCanceled:
		return true
	}
	return false
}

// AccountNumberListParamsACHDebitStatusIn models an Increase API object.
type AccountNumberListParamsACHDebitStatusIn string

const (
	AccountNumberListParamsACHDebitStatusInAllowed AccountNumberListParamsACHDebitStatusIn = "allowed"
	AccountNumberListParamsACHDebitStatusInBlocked AccountNumberListParamsACHDebitStatusIn = "blocked"
)

// IsKnown reports whether AccountNumberListParamsACHDebitStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountNumberListParamsACHDebitStatusIn) IsKnown() bool {
	switch r {
	case AccountNumberListParamsACHDebitStatusInAllowed, AccountNumberListParamsACHDebitStatusInBlocked:
		return true
	}
	return false
}

// AccountNumberListParamsStatusIn models an Increase API object.
type AccountNumberListParamsStatusIn string

const (
	AccountNumberListParamsStatusInActive   AccountNumberListParamsStatusIn = "active"
	AccountNumberListParamsStatusInDisabled AccountNumberListParamsStatusIn = "disabled"
	AccountNumberListParamsStatusInCanceled AccountNumberListParamsStatusIn = "canceled"
)

// IsKnown reports whether AccountNumberListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r AccountNumberListParamsStatusIn) IsKnown() bool {
	switch r {
	case AccountNumberListParamsStatusInActive, AccountNumberListParamsStatusInDisabled, AccountNumberListParamsStatusInCanceled:
		return true
	}
	return false
}
