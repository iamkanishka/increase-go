// This file models Increase API resources and requests for the
// ProgramService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// Program programs determine the compliance and commercial terms of Accounts.
// By default,
// you have a Commercial Banking program for managing your own funds. If you
// are
// lending or managing funds on behalf of your customers, or otherwise engaged
// in
// regulated activity, we will work together to create additional Programs for
// you.
type Program struct {
	// The Program identifier.
	ID string `json:"id"`
	// The Bank the Program is with.
	Bank ProgramBank `json:"bank"`
	// The Program billing account.
	BillingAccountID *string `json:"billing_account_id"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// Program
	// was created.
	CreatedAt time.Time `json:"created_at"`
	// The default configuration for digital cards attached to this Program.
	DefaultDigitalCardProfileID *string `json:"default_digital_card_profile_id"`
	// The Interest Rate currently being earned on the accounts in this program, as
	// a
	// string containing a decimal number. For example, a 1% interest rate would be
	// represented as "0.01".
	InterestRate string `json:"interest_rate"`
	// The lending details for the program.
	Lending *ProgramLending `json:"lending"`
	// The name of the Program.
	Name string `json:"name"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `program`.
	Type ProgramType `json:"type"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// Program
	// was last updated.
	UpdatedAt time.Time `json:"updated_at"`
}

// ProgramLending the lending details for the program.
type ProgramLending struct {
	// The maximum extendable credit of the program.
	MaximumExtendableCredit int64 `json:"maximum_extendable_credit"`
}

// ProgramListParams models an Increase API object.
type ProgramListParams struct {
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
}

// ProgramBank the Bank the Program is with.
type ProgramBank string

const (
	ProgramBankCoreBank          ProgramBank = "core_bank"
	ProgramBankFirstInternetBank ProgramBank = "first_internet_bank"
	ProgramBankGrasshopperBank   ProgramBank = "grasshopper_bank"
)

// IsKnown reports whether ProgramBank is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ProgramBank) IsKnown() bool {
	switch r {
	case ProgramBankCoreBank, ProgramBankFirstInternetBank, ProgramBankGrasshopperBank:
		return true
	}
	return false
}

// ProgramType A constant representing the object's type. For this resource it
// will always be
// `program`.
type ProgramType string

const (
	ProgramTypeProgram ProgramType = "program"
)

// IsKnown reports whether ProgramType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ProgramType) IsKnown() bool {
	return r == ProgramTypeProgram
}
