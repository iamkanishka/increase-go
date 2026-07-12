// This file models Increase API resources and requests for the
// SimulationInboundACHTransferService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// SimulationInboundACHTransferCreateParams models an Increase API object.
type SimulationInboundACHTransferCreateParams struct {
	// The identifier of the Account Number the inbound ACH Transfer is for.
	AccountNumberID string `json:"account_number_id"`
	// The transfer amount in cents. A positive amount originates a credit transfer
	// pushing funds to the receiving account. A negative amount originates a debit
	// transfer pulling funds from the receiving account.
	Amount int64 `json:"amount"`
	// Additional information to include in the transfer.
	Addenda *SimulationInboundACHTransferCreateParamsAddenda `json:"addenda,omitempty"`
	// The description of the date of the transfer.
	CompanyDescriptiveDate *string `json:"company_descriptive_date,omitempty"`
	// Data associated with the transfer set by the sender.
	CompanyDiscretionaryData *string `json:"company_discretionary_data,omitempty"`
	// The description of the transfer set by the sender.
	CompanyEntryDescription *string `json:"company_entry_description,omitempty"`
	// The sender's company ID.
	CompanyID *string `json:"company_id,omitempty"`
	// The name of the sender. This corresponds to the `originator_company_name`
	// field
	// on the resulting Inbound ACH Transfer.
	CompanyName *string `json:"company_name,omitempty"`
	// The ID of the receiver of the transfer.
	ReceiverIDNumber *string `json:"receiver_id_number,omitempty"`
	// The name of the receiver of the transfer.
	ReceiverName *string `json:"receiver_name,omitempty"`
	// The time at which the transfer should be resolved. If not provided will
	// resolve
	// immediately.
	ResolveAt *time.Time `json:"resolve_at,omitempty"`
	// The standard entry class code for the transfer.
	StandardEntryClassCode *SimulationInboundACHTransferCreateParamsStandardEntryClassCode `json:"standard_entry_class_code,omitempty"`
}

// SimulationInboundACHTransferCreateParamsAddenda additional information to
// include in the transfer.
type SimulationInboundACHTransferCreateParamsAddenda struct {
	// The type of addenda to simulate being sent with the transfer.
	Category SimulationInboundACHTransferCreateParamsAddendaCategory `json:"category"`
	// Unstructured `payment_related_information` passed through with the transfer.
	Freeform *SimulationInboundACHTransferCreateParamsAddendaFreeform `json:"freeform,omitempty"`
}

// SimulationInboundACHTransferCreateParamsAddendaFreeform unstructured
// `payment_related_information` passed through with the transfer.
type SimulationInboundACHTransferCreateParamsAddendaFreeform struct {
	// Each entry represents an addendum sent with the transfer.
	Entries []SimulationInboundACHTransferCreateParamsAddendaFreeformEntry `json:"entries"`
}

// SimulationInboundACHTransferCreateParamsAddendaFreeformEntry models an
// Increase API object.
type SimulationInboundACHTransferCreateParamsAddendaFreeformEntry struct {
	// The payment related information passed in the addendum.
	PaymentRelatedInformation string `json:"payment_related_information"`
}

// SimulationInboundACHTransferCreateParamsAddendaCategory the type of addenda
// to simulate being sent with the transfer.
type SimulationInboundACHTransferCreateParamsAddendaCategory string

const (
	SimulationInboundACHTransferCreateParamsAddendaCategoryFreeform SimulationInboundACHTransferCreateParamsAddendaCategory = "freeform"
)

// IsKnown reports whether SimulationInboundACHTransferCreateParamsAddendaCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationInboundACHTransferCreateParamsAddendaCategory) IsKnown() bool {
	return r == SimulationInboundACHTransferCreateParamsAddendaCategoryFreeform
}

// SimulationInboundACHTransferCreateParamsStandardEntryClassCode the standard
// entry class code for the transfer.
type SimulationInboundACHTransferCreateParamsStandardEntryClassCode string

const (
	SimulationInboundACHTransferCreateParamsStandardEntryClassCodeCorporateCreditOrDebit        SimulationInboundACHTransferCreateParamsStandardEntryClassCode = "corporate_credit_or_debit"
	SimulationInboundACHTransferCreateParamsStandardEntryClassCodeCorporateTradeExchange        SimulationInboundACHTransferCreateParamsStandardEntryClassCode = "corporate_trade_exchange"
	SimulationInboundACHTransferCreateParamsStandardEntryClassCodePrearrangedPaymentsAndDeposit SimulationInboundACHTransferCreateParamsStandardEntryClassCode = "prearranged_payments_and_deposit"
	SimulationInboundACHTransferCreateParamsStandardEntryClassCodeInternetInitiated             SimulationInboundACHTransferCreateParamsStandardEntryClassCode = "internet_initiated"
	SimulationInboundACHTransferCreateParamsStandardEntryClassCodePointOfSale                   SimulationInboundACHTransferCreateParamsStandardEntryClassCode = "point_of_sale"
	SimulationInboundACHTransferCreateParamsStandardEntryClassCodeTelephoneInitiated            SimulationInboundACHTransferCreateParamsStandardEntryClassCode = "telephone_initiated"
	SimulationInboundACHTransferCreateParamsStandardEntryClassCodeCustomerInitiated             SimulationInboundACHTransferCreateParamsStandardEntryClassCode = "customer_initiated"
	SimulationInboundACHTransferCreateParamsStandardEntryClassCodeAccountsReceivable            SimulationInboundACHTransferCreateParamsStandardEntryClassCode = "accounts_receivable"
	SimulationInboundACHTransferCreateParamsStandardEntryClassCodeMachineTransfer               SimulationInboundACHTransferCreateParamsStandardEntryClassCode = "machine_transfer"
	SimulationInboundACHTransferCreateParamsStandardEntryClassCodeSharedNetworkTransaction      SimulationInboundACHTransferCreateParamsStandardEntryClassCode = "shared_network_transaction"
	SimulationInboundACHTransferCreateParamsStandardEntryClassCodeRepresentedCheck              SimulationInboundACHTransferCreateParamsStandardEntryClassCode = "represented_check"
	SimulationInboundACHTransferCreateParamsStandardEntryClassCodeBackOfficeConversion          SimulationInboundACHTransferCreateParamsStandardEntryClassCode = "back_office_conversion"
	SimulationInboundACHTransferCreateParamsStandardEntryClassCodePointOfPurchase               SimulationInboundACHTransferCreateParamsStandardEntryClassCode = "point_of_purchase"
	SimulationInboundACHTransferCreateParamsStandardEntryClassCodeCheckTruncation               SimulationInboundACHTransferCreateParamsStandardEntryClassCode = "check_truncation"
	SimulationInboundACHTransferCreateParamsStandardEntryClassCodeDestroyedCheck                SimulationInboundACHTransferCreateParamsStandardEntryClassCode = "destroyed_check"
	SimulationInboundACHTransferCreateParamsStandardEntryClassCodeInternationalACHTransaction   SimulationInboundACHTransferCreateParamsStandardEntryClassCode = "international_ach_transaction"
)

// IsKnown reports whether SimulationInboundACHTransferCreateParamsStandardEntryClassCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationInboundACHTransferCreateParamsStandardEntryClassCode) IsKnown() bool {
	switch r {
	case SimulationInboundACHTransferCreateParamsStandardEntryClassCodeCorporateCreditOrDebit, SimulationInboundACHTransferCreateParamsStandardEntryClassCodeCorporateTradeExchange, SimulationInboundACHTransferCreateParamsStandardEntryClassCodePrearrangedPaymentsAndDeposit, SimulationInboundACHTransferCreateParamsStandardEntryClassCodeInternetInitiated, SimulationInboundACHTransferCreateParamsStandardEntryClassCodePointOfSale, SimulationInboundACHTransferCreateParamsStandardEntryClassCodeTelephoneInitiated, SimulationInboundACHTransferCreateParamsStandardEntryClassCodeCustomerInitiated, SimulationInboundACHTransferCreateParamsStandardEntryClassCodeAccountsReceivable, SimulationInboundACHTransferCreateParamsStandardEntryClassCodeMachineTransfer, SimulationInboundACHTransferCreateParamsStandardEntryClassCodeSharedNetworkTransaction, SimulationInboundACHTransferCreateParamsStandardEntryClassCodeRepresentedCheck, SimulationInboundACHTransferCreateParamsStandardEntryClassCodeBackOfficeConversion, SimulationInboundACHTransferCreateParamsStandardEntryClassCodePointOfPurchase, SimulationInboundACHTransferCreateParamsStandardEntryClassCodeCheckTruncation, SimulationInboundACHTransferCreateParamsStandardEntryClassCodeDestroyedCheck, SimulationInboundACHTransferCreateParamsStandardEntryClassCodeInternationalACHTransaction:
		return true
	}
	return false
}
