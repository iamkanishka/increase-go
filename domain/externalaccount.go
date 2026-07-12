// This file models Increase API resources and requests for the
// ExternalAccountService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// ExternalAccount external Accounts represent accounts at financial
// institutions other than
// Increase. You can use this API to store their details for reuse.
type ExternalAccount struct {
	// The External Account's identifier.
	ID string `json:"id"`
	// The type of entity that owns the External Account.
	AccountHolder ExternalAccountAccountHolder `json:"account_holder"`
	// The destination account number.
	AccountNumber string `json:"account_number"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the External Account was created.
	CreatedAt time.Time `json:"created_at"`
	// The External Account's description for display purposes.
	Description string `json:"description"`
	// The type of the account to which the transfer will be sent.
	Funding ExternalAccountFunding `json:"funding"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN).
	RoutingNumber string `json:"routing_number"`
	// The External Account's status.
	Status ExternalAccountStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `external_account`.
	Type ExternalAccountType `json:"type"`
}

// ExternalAccountCreateParams models an Increase API object.
type ExternalAccountCreateParams struct {
	// The account number for the destination account.
	AccountNumber string `json:"account_number"`
	// The name you choose for the Account.
	Description string `json:"description"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN) for the
	// destination account.
	RoutingNumber string `json:"routing_number"`
	// The type of entity that owns the External Account.
	AccountHolder *ExternalAccountCreateParamsAccountHolder `json:"account_holder,omitempty"`
	// The type of the destination account. Defaults to `checking`.
	Funding *ExternalAccountCreateParamsFunding `json:"funding,omitempty"`
}

// ExternalAccountUpdateParams models an Increase API object.
type ExternalAccountUpdateParams struct {
	// The type of entity that owns the External Account.
	AccountHolder *ExternalAccountUpdateParamsAccountHolder `json:"account_holder,omitempty"`
	// The description you choose to give the external account.
	Description *string `json:"description,omitempty"`
	// The funding type of the External Account.
	Funding *ExternalAccountUpdateParamsFunding `json:"funding,omitempty"`
	// The status of the External Account.
	Status *ExternalAccountUpdateParamsStatus `json:"status,omitempty"`
}

// ExternalAccountListParams models an Increase API object.
type ExternalAccountListParams struct {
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
	// Filter External Accounts to those with the specified Routing Number.
	RoutingNumber *string                          `json:"routing_number,omitempty"`
	Status        *ExternalAccountListParamsStatus `json:"status,omitempty"`
}

// ExternalAccountListParamsStatus models an Increase API object.
type ExternalAccountListParamsStatus struct {
	// Filter External Accounts for those with the specified status or statuses.
	// For
	// GET requests, this should be encoded as a comma-delimited string, such as
	// `?in=one,two,three`.
	In []ExternalAccountListParamsStatusIn `json:"in,omitempty"`
}

// ExternalAccountAccountHolder the type of entity that owns the External
// Account.
type ExternalAccountAccountHolder string

const (
	ExternalAccountAccountHolderBusiness   ExternalAccountAccountHolder = "business"
	ExternalAccountAccountHolderIndividual ExternalAccountAccountHolder = "individual"
	ExternalAccountAccountHolderUnknown    ExternalAccountAccountHolder = "unknown"
)

// IsKnown reports whether ExternalAccountAccountHolder is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ExternalAccountAccountHolder) IsKnown() bool {
	switch r {
	case ExternalAccountAccountHolderBusiness, ExternalAccountAccountHolderIndividual, ExternalAccountAccountHolderUnknown:
		return true
	}
	return false
}

// ExternalAccountFunding the type of the account to which the transfer will be
// sent.
type ExternalAccountFunding string

const (
	ExternalAccountFundingChecking      ExternalAccountFunding = "checking"
	ExternalAccountFundingSavings       ExternalAccountFunding = "savings"
	ExternalAccountFundingGeneralLedger ExternalAccountFunding = "general_ledger"
	ExternalAccountFundingOther         ExternalAccountFunding = "other"
)

// IsKnown reports whether ExternalAccountFunding is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ExternalAccountFunding) IsKnown() bool {
	switch r {
	case ExternalAccountFundingChecking, ExternalAccountFundingSavings, ExternalAccountFundingGeneralLedger, ExternalAccountFundingOther:
		return true
	}
	return false
}

// ExternalAccountStatus the External Account's status.
type ExternalAccountStatus string

const (
	ExternalAccountStatusActive   ExternalAccountStatus = "active"
	ExternalAccountStatusArchived ExternalAccountStatus = "archived"
)

// IsKnown reports whether ExternalAccountStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ExternalAccountStatus) IsKnown() bool {
	switch r {
	case ExternalAccountStatusActive, ExternalAccountStatusArchived:
		return true
	}
	return false
}

// ExternalAccountType A constant representing the object's type. For this
// resource it will always be
// `external_account`.
type ExternalAccountType string

const (
	ExternalAccountTypeExternalAccount ExternalAccountType = "external_account"
)

// IsKnown reports whether ExternalAccountType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ExternalAccountType) IsKnown() bool {
	return r == ExternalAccountTypeExternalAccount
}

// ExternalAccountCreateParamsAccountHolder the type of entity that owns the
// External Account.
type ExternalAccountCreateParamsAccountHolder string

const (
	ExternalAccountCreateParamsAccountHolderBusiness   ExternalAccountCreateParamsAccountHolder = "business"
	ExternalAccountCreateParamsAccountHolderIndividual ExternalAccountCreateParamsAccountHolder = "individual"
	ExternalAccountCreateParamsAccountHolderUnknown    ExternalAccountCreateParamsAccountHolder = "unknown"
)

// IsKnown reports whether ExternalAccountCreateParamsAccountHolder is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ExternalAccountCreateParamsAccountHolder) IsKnown() bool {
	switch r {
	case ExternalAccountCreateParamsAccountHolderBusiness, ExternalAccountCreateParamsAccountHolderIndividual, ExternalAccountCreateParamsAccountHolderUnknown:
		return true
	}
	return false
}

// ExternalAccountCreateParamsFunding the type of the destination account.
// Defaults to `checking`.
type ExternalAccountCreateParamsFunding string

const (
	ExternalAccountCreateParamsFundingChecking      ExternalAccountCreateParamsFunding = "checking"
	ExternalAccountCreateParamsFundingSavings       ExternalAccountCreateParamsFunding = "savings"
	ExternalAccountCreateParamsFundingGeneralLedger ExternalAccountCreateParamsFunding = "general_ledger"
	ExternalAccountCreateParamsFundingOther         ExternalAccountCreateParamsFunding = "other"
)

// IsKnown reports whether ExternalAccountCreateParamsFunding is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ExternalAccountCreateParamsFunding) IsKnown() bool {
	switch r {
	case ExternalAccountCreateParamsFundingChecking, ExternalAccountCreateParamsFundingSavings, ExternalAccountCreateParamsFundingGeneralLedger, ExternalAccountCreateParamsFundingOther:
		return true
	}
	return false
}

// ExternalAccountUpdateParamsAccountHolder the type of entity that owns the
// External Account.
type ExternalAccountUpdateParamsAccountHolder string

const (
	ExternalAccountUpdateParamsAccountHolderBusiness   ExternalAccountUpdateParamsAccountHolder = "business"
	ExternalAccountUpdateParamsAccountHolderIndividual ExternalAccountUpdateParamsAccountHolder = "individual"
)

// IsKnown reports whether ExternalAccountUpdateParamsAccountHolder is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ExternalAccountUpdateParamsAccountHolder) IsKnown() bool {
	switch r {
	case ExternalAccountUpdateParamsAccountHolderBusiness, ExternalAccountUpdateParamsAccountHolderIndividual:
		return true
	}
	return false
}

// ExternalAccountUpdateParamsFunding the funding type of the External Account.
type ExternalAccountUpdateParamsFunding string

const (
	ExternalAccountUpdateParamsFundingChecking      ExternalAccountUpdateParamsFunding = "checking"
	ExternalAccountUpdateParamsFundingSavings       ExternalAccountUpdateParamsFunding = "savings"
	ExternalAccountUpdateParamsFundingGeneralLedger ExternalAccountUpdateParamsFunding = "general_ledger"
	ExternalAccountUpdateParamsFundingOther         ExternalAccountUpdateParamsFunding = "other"
)

// IsKnown reports whether ExternalAccountUpdateParamsFunding is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ExternalAccountUpdateParamsFunding) IsKnown() bool {
	switch r {
	case ExternalAccountUpdateParamsFundingChecking, ExternalAccountUpdateParamsFundingSavings, ExternalAccountUpdateParamsFundingGeneralLedger, ExternalAccountUpdateParamsFundingOther:
		return true
	}
	return false
}

// ExternalAccountUpdateParamsStatus the status of the External Account.
type ExternalAccountUpdateParamsStatus string

const (
	ExternalAccountUpdateParamsStatusActive   ExternalAccountUpdateParamsStatus = "active"
	ExternalAccountUpdateParamsStatusArchived ExternalAccountUpdateParamsStatus = "archived"
)

// IsKnown reports whether ExternalAccountUpdateParamsStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ExternalAccountUpdateParamsStatus) IsKnown() bool {
	switch r {
	case ExternalAccountUpdateParamsStatusActive, ExternalAccountUpdateParamsStatusArchived:
		return true
	}
	return false
}

// ExternalAccountListParamsStatusIn models an Increase API object.
type ExternalAccountListParamsStatusIn string

const (
	ExternalAccountListParamsStatusInActive   ExternalAccountListParamsStatusIn = "active"
	ExternalAccountListParamsStatusInArchived ExternalAccountListParamsStatusIn = "archived"
)

// IsKnown reports whether ExternalAccountListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ExternalAccountListParamsStatusIn) IsKnown() bool {
	switch r {
	case ExternalAccountListParamsStatusInActive, ExternalAccountListParamsStatusInArchived:
		return true
	}
	return false
}
