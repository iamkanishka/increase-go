// This file models Increase API resources and requests for the
// InboundACHTransferService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// InboundACHTransfer an Inbound ACH Transfer is an ACH transfer initiated
// outside of Increase to your
// account.
type InboundACHTransfer struct {
	// The inbound ACH transfer's identifier.
	ID string `json:"id"`
	// If your transfer is accepted, this will contain details of the acceptance.
	Acceptance *InboundACHTransferAcceptance `json:"acceptance"`
	// The Account to which the transfer belongs.
	AccountID string `json:"account_id"`
	// The identifier of the Account Number to which this transfer was sent.
	AccountNumberID string `json:"account_number_id"`
	// Additional information sent from the originator.
	Addenda *InboundACHTransferAddenda `json:"addenda"`
	// The transfer amount in USD cents.
	Amount int64 `json:"amount"`
	// The time at which the transfer will be automatically resolved.
	AutomaticallyResolvesAt time.Time `json:"automatically_resolves_at"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the inbound ACH transfer was created.
	CreatedAt time.Time `json:"created_at"`
	// If your transfer is declined, this will contain details of the decline.
	Decline *InboundACHTransferDecline `json:"decline"`
	// The direction of the transfer.
	Direction InboundACHTransferDirection `json:"direction"`
	// The effective date of the transfer. This is sent by the sending bank and is
	// a
	// factor in determining funds availability.
	EffectiveDate time.Time `json:"effective_date"`
	// If the Inbound ACH Transfer has a Standard Entry Class Code of IAT, this
	// will
	// contain fields pertaining to the International ACH Transaction.
	InternationalAddenda *InboundACHTransferInternationalAddenda `json:"international_addenda"`
	// If you initiate a notification of change in response to the transfer, this
	// will
	// contain its details.
	NotificationOfChange *InboundACHTransferNotificationOfChange `json:"notification_of_change"`
	// The descriptive date of the transfer.
	OriginatorCompanyDescriptiveDate *string `json:"originator_company_descriptive_date"`
	// The additional information included with the transfer.
	OriginatorCompanyDiscretionaryData *string `json:"originator_company_discretionary_data"`
	// The description of the transfer.
	OriginatorCompanyEntryDescription string `json:"originator_company_entry_description"`
	// The id of the company that initiated the transfer.
	OriginatorCompanyID string `json:"originator_company_id"`
	// The name of the company that initiated the transfer.
	OriginatorCompanyName string `json:"originator_company_name"`
	// The American Banking Association (ABA) routing number of the bank
	// originating
	// the transfer.
	OriginatorRoutingNumber string `json:"originator_routing_number"`
	// The id of the receiver of the transfer.
	ReceiverIDNumber *string `json:"receiver_id_number"`
	// The name of the receiver of the transfer.
	ReceiverName *string `json:"receiver_name"`
	// A subhash containing information about when and how the transfer settled at
	// the
	// Federal Reserve.
	Settlement InboundACHTransferSettlement `json:"settlement"`
	// The Standard Entry Class (SEC) code of the transfer.
	StandardEntryClassCode InboundACHTransferStandardEntryClassCode `json:"standard_entry_class_code"`
	// The status of the transfer.
	Status InboundACHTransferStatus `json:"status"`
	// A 15 digit number set by the sending bank and transmitted to the receiving
	// bank.
	// Along with the amount, date, and originating routing number, this can be
	// used to
	// identify the ACH transfer. ACH trace numbers are not unique, but are
	// [used to correlate
	// returns](https://increase.com/documentation/ach-returns#ach-returns).
	TraceNumber string `json:"trace_number"`
	// If your transfer is returned, this will contain details of the return.
	TransferReturn *InboundACHTransferTransferReturn `json:"transfer_return"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `inbound_ach_transfer`.
	Type InboundACHTransferType `json:"type"`
}

// InboundACHTransferAcceptance if your transfer is accepted, this will contain
// details of the acceptance.
type InboundACHTransferAcceptance struct {
	// The time at which the transfer was accepted.
	AcceptedAt time.Time `json:"accepted_at"`
	// The id of the transaction for the accepted transfer.
	TransactionID string `json:"transaction_id"`
}

// InboundACHTransferAddenda additional information sent from the originator.
type InboundACHTransferAddenda struct {
	// The type of addendum.
	Category InboundACHTransferAddendaCategory `json:"category"`
	// Unstructured `payment_related_information` passed through by the originator.
	Freeform *InboundACHTransferAddendaFreeform `json:"freeform"`
}

// InboundACHTransferAddendaFreeform unstructured `payment_related_information`
// passed through by the originator.
type InboundACHTransferAddendaFreeform struct {
	// Each entry represents an addendum received from the originator.
	Entries []InboundACHTransferAddendaFreeformEntry `json:"entries"`
}

// InboundACHTransferAddendaFreeformEntry models an Increase API object.
type InboundACHTransferAddendaFreeformEntry struct {
	// The payment related information passed in the addendum.
	PaymentRelatedInformation string `json:"payment_related_information"`
}

// InboundACHTransferDecline if your transfer is declined, this will contain
// details of the decline.
type InboundACHTransferDecline struct {
	// The time at which the transfer was declined.
	DeclinedAt time.Time `json:"declined_at"`
	// The id of the transaction for the declined transfer.
	DeclinedTransactionID string `json:"declined_transaction_id"`
	// The reason for the transfer decline.
	Reason InboundACHTransferDeclineReason `json:"reason"`
}

// InboundACHTransferInternationalAddenda if the Inbound ACH Transfer has a
// Standard Entry Class Code of IAT, this will
// contain fields pertaining to the International ACH Transaction.
type InboundACHTransferInternationalAddenda struct {
	// The [ISO 3166](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2), Alpha-2
	// country code of the destination country.
	DestinationCountryCode string `json:"destination_country_code"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) currency code for the
	// destination bank account.
	DestinationCurrencyCode string `json:"destination_currency_code"`
	// A description of how the foreign exchange rate was calculated.
	ForeignExchangeIndicator InboundACHTransferInternationalAddendaForeignExchangeIndicator `json:"foreign_exchange_indicator"`
	// Depending on the `foreign_exchange_reference_indicator`, an exchange rate or
	// a
	// reference to a well-known rate.
	ForeignExchangeReference *string `json:"foreign_exchange_reference"`
	// An instruction of how to interpret the `foreign_exchange_reference` field
	// for
	// this Transaction.
	ForeignExchangeReferenceIndicator InboundACHTransferInternationalAddendaForeignExchangeReferenceIndicator `json:"foreign_exchange_reference_indicator"`
	// The amount in the minor unit of the foreign payment currency. For dollars,
	// for
	// example, this is cents.
	ForeignPaymentAmount int64 `json:"foreign_payment_amount"`
	// A reference number in the foreign banking infrastructure.
	ForeignTraceNumber *string `json:"foreign_trace_number"`
	// The type of transfer. Set by the originator.
	InternationalTransactionTypeCode InboundACHTransferInternationalAddendaInternationalTransactionTypeCode `json:"international_transaction_type_code"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) currency code for the
	// originating bank account.
	OriginatingCurrencyCode string `json:"originating_currency_code"`
	// The [ISO 3166](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2), Alpha-2
	// country code of the originating branch country.
	OriginatingDepositoryFinancialInstitutionBranchCountry string `json:"originating_depository_financial_institution_branch_country"`
	// An identifier for the originating bank. One of an International Bank Account
	// Number (IBAN) bank identifier, SWIFT Bank Identification Code (BIC), or a
	// domestic identifier like a US Routing Number.
	OriginatingDepositoryFinancialInstitutionID string `json:"originating_depository_financial_institution_id"`
	// An instruction of how to interpret the
	// `originating_depository_financial_institution_id` field for this
	// Transaction.
	OriginatingDepositoryFinancialInstitutionIDQualifier InboundACHTransferInternationalAddendaOriginatingDepositoryFinancialInstitutionIDQualifier `json:"originating_depository_financial_institution_id_qualifier"`
	// The name of the originating bank. Sometimes this will refer to an American
	// bank
	// and obscure the correspondent foreign bank.
	OriginatingDepositoryFinancialInstitutionName string `json:"originating_depository_financial_institution_name"`
	// A portion of the originator address. This may be incomplete.
	OriginatorCity string `json:"originator_city"`
	// A portion of the originator address. The
	// [ISO 3166](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2), Alpha-2
	// country
	// code of the originator country.
	OriginatorCountry string `json:"originator_country"`
	// An identifier for the originating company. This is generally stable across
	// multiple ACH transfers.
	OriginatorIdentification string `json:"originator_identification"`
	// Either the name of the originator or an intermediary money transmitter.
	OriginatorName string `json:"originator_name"`
	// A portion of the originator address. This may be incomplete.
	OriginatorPostalCode *string `json:"originator_postal_code"`
	// A portion of the originator address. This may be incomplete.
	OriginatorStateOrProvince *string `json:"originator_state_or_province"`
	// A portion of the originator address. This may be incomplete.
	OriginatorStreetAddress string `json:"originator_street_address"`
	// A description field set by the originator.
	PaymentRelatedInformation *string `json:"payment_related_information"`
	// A description field set by the originator.
	PaymentRelatedInformation2 *string `json:"payment_related_information2"`
	// A portion of the receiver address. This may be incomplete.
	ReceiverCity string `json:"receiver_city"`
	// A portion of the receiver address. The
	// [ISO 3166](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2), Alpha-2
	// country
	// code of the receiver country.
	ReceiverCountry string `json:"receiver_country"`
	// An identification number the originator uses for the receiver.
	ReceiverIdentificationNumber *string `json:"receiver_identification_number"`
	// A portion of the receiver address. This may be incomplete.
	ReceiverPostalCode *string `json:"receiver_postal_code"`
	// A portion of the receiver address. This may be incomplete.
	ReceiverStateOrProvince *string `json:"receiver_state_or_province"`
	// A portion of the receiver address. This may be incomplete.
	ReceiverStreetAddress string `json:"receiver_street_address"`
	// The name of the receiver of the transfer. This is not verified by Increase.
	ReceivingCompanyOrIndividualName string `json:"receiving_company_or_individual_name"`
	// The [ISO 3166](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2), Alpha-2
	// country code of the receiving bank country.
	ReceivingDepositoryFinancialInstitutionCountry string `json:"receiving_depository_financial_institution_country"`
	// An identifier for the receiving bank. One of an International Bank Account
	// Number (IBAN) bank identifier, SWIFT Bank Identification Code (BIC), or a
	// domestic identifier like a US Routing Number.
	ReceivingDepositoryFinancialInstitutionID string `json:"receiving_depository_financial_institution_id"`
	// An instruction of how to interpret the
	// `receiving_depository_financial_institution_id` field for this Transaction.
	ReceivingDepositoryFinancialInstitutionIDQualifier InboundACHTransferInternationalAddendaReceivingDepositoryFinancialInstitutionIDQualifier `json:"receiving_depository_financial_institution_id_qualifier"`
	// The name of the receiving bank, as set by the sending financial institution.
	ReceivingDepositoryFinancialInstitutionName string `json:"receiving_depository_financial_institution_name"`
}

// InboundACHTransferNotificationOfChange if you initiate a notification of
// change in response to the transfer, this will
// contain its details.
type InboundACHTransferNotificationOfChange struct {
	// The new account number provided in the notification of change.
	UpdatedAccountNumber *string `json:"updated_account_number"`
	// The new routing number provided in the notification of change.
	UpdatedRoutingNumber *string `json:"updated_routing_number"`
}

// InboundACHTransferSettlement A subhash containing information about when and
// how the transfer settled at the
// Federal Reserve.
type InboundACHTransferSettlement struct {
	// When the funds for this transfer settle at the recipient bank at the Federal
	// Reserve.
	SettledAt time.Time `json:"settled_at"`
	// The settlement schedule this transfer follows.
	SettlementSchedule InboundACHTransferSettlementSettlementSchedule `json:"settlement_schedule"`
}

// InboundACHTransferTransferReturn if your transfer is returned, this will
// contain details of the return.
type InboundACHTransferTransferReturn struct {
	// The reason for the transfer return.
	Reason InboundACHTransferTransferReturnReason `json:"reason"`
	// The time at which the transfer was returned.
	ReturnedAt time.Time `json:"returned_at"`
	// The id of the transaction for the returned transfer.
	TransactionID string `json:"transaction_id"`
}

// InboundACHTransferListParams models an Increase API object.
type InboundACHTransferListParams struct {
	// Filter Inbound ACH Transfers to ones belonging to the specified Account.
	AccountID *string `json:"account_id,omitempty"`
	// Filter Inbound ACH Transfers to ones belonging to the specified Account
	// Number.
	AccountNumberID *string                                `json:"account_number_id,omitempty"`
	CreatedAt       *InboundACHTransferListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit  *int64                              `json:"limit,omitempty"`
	Status *InboundACHTransferListParamsStatus `json:"status,omitempty"`
}

// InboundACHTransferListParamsCreatedAt models an Increase API object.
type InboundACHTransferListParamsCreatedAt struct {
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

// InboundACHTransferListParamsStatus models an Increase API object.
type InboundACHTransferListParamsStatus struct {
	// Filter Inbound ACH Transfers to those with the specified status. For GET
	// requests, this should be encoded as a comma-delimited string, such as
	// `?in=one,two,three`.
	In []InboundACHTransferListParamsStatusIn `json:"in,omitempty"`
}

// InboundACHTransferNewNotificationOfChangeParams models an Increase API
// object.
type InboundACHTransferNewNotificationOfChangeParams struct {
	// The updated account number to send in the notification of change.
	UpdatedAccountNumber *string `json:"updated_account_number,omitempty"`
	// The updated routing number to send in the notification of change.
	UpdatedRoutingNumber *string `json:"updated_routing_number,omitempty"`
}

// InboundACHTransferDeclineParams models an Increase API object.
type InboundACHTransferDeclineParams struct {
	// The reason why this transfer will be returned. If this parameter is unset,
	// the
	// return codes will be `payment_stopped` for debits and
	// `credit_entry_refused_by_receiver` for credits.
	Reason *InboundACHTransferDeclineParamsReason `json:"reason,omitempty"`
}

// InboundACHTransferTransferReturnParams models an Increase API object.
type InboundACHTransferTransferReturnParams struct {
	// The reason why this transfer will be returned. The most usual return codes
	// are
	// `payment_stopped` for debits and `credit_entry_refused_by_receiver` for
	// credits.
	Reason InboundACHTransferTransferReturnParamsReason `json:"reason"`
}

// InboundACHTransferAddendaCategory the type of addendum.
type InboundACHTransferAddendaCategory string

const (
	InboundACHTransferAddendaCategoryFreeform InboundACHTransferAddendaCategory = "freeform"
)

// IsKnown reports whether InboundACHTransferAddendaCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundACHTransferAddendaCategory) IsKnown() bool {
	return r == InboundACHTransferAddendaCategoryFreeform
}

// InboundACHTransferDeclineReason the reason for the transfer decline.
type InboundACHTransferDeclineReason string

const (
	InboundACHTransferDeclineReasonACHRouteCanceled                                            InboundACHTransferDeclineReason = "ach_route_canceled"
	InboundACHTransferDeclineReasonACHRouteDisabled                                            InboundACHTransferDeclineReason = "ach_route_disabled"
	InboundACHTransferDeclineReasonBreachesLimit                                               InboundACHTransferDeclineReason = "breaches_limit"
	InboundACHTransferDeclineReasonEntityNotActive                                             InboundACHTransferDeclineReason = "entity_not_active"
	InboundACHTransferDeclineReasonGroupLocked                                                 InboundACHTransferDeclineReason = "group_locked"
	InboundACHTransferDeclineReasonTransactionNotAllowed                                       InboundACHTransferDeclineReason = "transaction_not_allowed"
	InboundACHTransferDeclineReasonReturnedPerOdfiRequest                                      InboundACHTransferDeclineReason = "returned_per_odfi_request"
	InboundACHTransferDeclineReasonUserInitiated                                               InboundACHTransferDeclineReason = "user_initiated"
	InboundACHTransferDeclineReasonInsufficientFunds                                           InboundACHTransferDeclineReason = "insufficient_funds"
	InboundACHTransferDeclineReasonAuthorizationRevokedByCustomer                              InboundACHTransferDeclineReason = "authorization_revoked_by_customer"
	InboundACHTransferDeclineReasonPaymentStopped                                              InboundACHTransferDeclineReason = "payment_stopped"
	InboundACHTransferDeclineReasonCustomerAdvisedUnauthorizedImproperIneligibleOrIncomplete   InboundACHTransferDeclineReason = "customer_advised_unauthorized_improper_ineligible_or_incomplete"
	InboundACHTransferDeclineReasonRepresentativePayeeDeceasedOrUnableToContinueInThatCapacity InboundACHTransferDeclineReason = "representative_payee_deceased_or_unable_to_continue_in_that_capacity"
	InboundACHTransferDeclineReasonBeneficiaryOrAccountHolderDeceased                          InboundACHTransferDeclineReason = "beneficiary_or_account_holder_deceased"
	InboundACHTransferDeclineReasonCreditEntryRefusedByReceiver                                InboundACHTransferDeclineReason = "credit_entry_refused_by_receiver"
	InboundACHTransferDeclineReasonDuplicateEntry                                              InboundACHTransferDeclineReason = "duplicate_entry"
	InboundACHTransferDeclineReasonCorporateCustomerAdvisedNotAuthorized                       InboundACHTransferDeclineReason = "corporate_customer_advised_not_authorized"
)

// IsKnown reports whether InboundACHTransferDeclineReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundACHTransferDeclineReason) IsKnown() bool {
	switch r {
	case InboundACHTransferDeclineReasonACHRouteCanceled, InboundACHTransferDeclineReasonACHRouteDisabled, InboundACHTransferDeclineReasonBreachesLimit, InboundACHTransferDeclineReasonEntityNotActive, InboundACHTransferDeclineReasonGroupLocked, InboundACHTransferDeclineReasonTransactionNotAllowed, InboundACHTransferDeclineReasonReturnedPerOdfiRequest, InboundACHTransferDeclineReasonUserInitiated, InboundACHTransferDeclineReasonInsufficientFunds, InboundACHTransferDeclineReasonAuthorizationRevokedByCustomer, InboundACHTransferDeclineReasonPaymentStopped, InboundACHTransferDeclineReasonCustomerAdvisedUnauthorizedImproperIneligibleOrIncomplete, InboundACHTransferDeclineReasonRepresentativePayeeDeceasedOrUnableToContinueInThatCapacity, InboundACHTransferDeclineReasonBeneficiaryOrAccountHolderDeceased, InboundACHTransferDeclineReasonCreditEntryRefusedByReceiver, InboundACHTransferDeclineReasonDuplicateEntry, InboundACHTransferDeclineReasonCorporateCustomerAdvisedNotAuthorized:
		return true
	}
	return false
}

// InboundACHTransferDirection the direction of the transfer.
type InboundACHTransferDirection string

const (
	InboundACHTransferDirectionCredit InboundACHTransferDirection = "credit"
	InboundACHTransferDirectionDebit  InboundACHTransferDirection = "debit"
)

// IsKnown reports whether InboundACHTransferDirection is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundACHTransferDirection) IsKnown() bool {
	switch r {
	case InboundACHTransferDirectionCredit, InboundACHTransferDirectionDebit:
		return true
	}
	return false
}

// InboundACHTransferInternationalAddendaForeignExchangeIndicator A description
// of how the foreign exchange rate was calculated.
type InboundACHTransferInternationalAddendaForeignExchangeIndicator string

const (
	InboundACHTransferInternationalAddendaForeignExchangeIndicatorFixedToVariable InboundACHTransferInternationalAddendaForeignExchangeIndicator = "fixed_to_variable"
	InboundACHTransferInternationalAddendaForeignExchangeIndicatorVariableToFixed InboundACHTransferInternationalAddendaForeignExchangeIndicator = "variable_to_fixed"
	InboundACHTransferInternationalAddendaForeignExchangeIndicatorFixedToFixed    InboundACHTransferInternationalAddendaForeignExchangeIndicator = "fixed_to_fixed"
)

// IsKnown reports whether InboundACHTransferInternationalAddendaForeignExchangeIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundACHTransferInternationalAddendaForeignExchangeIndicator) IsKnown() bool {
	switch r {
	case InboundACHTransferInternationalAddendaForeignExchangeIndicatorFixedToVariable, InboundACHTransferInternationalAddendaForeignExchangeIndicatorVariableToFixed, InboundACHTransferInternationalAddendaForeignExchangeIndicatorFixedToFixed:
		return true
	}
	return false
}

// InboundACHTransferInternationalAddendaForeignExchangeReferenceIndicator an
// instruction of how to interpret the `foreign_exchange_reference` field for
// this Transaction.
type InboundACHTransferInternationalAddendaForeignExchangeReferenceIndicator string

const (
	InboundACHTransferInternationalAddendaForeignExchangeReferenceIndicatorForeignExchangeRate            InboundACHTransferInternationalAddendaForeignExchangeReferenceIndicator = "foreign_exchange_rate"
	InboundACHTransferInternationalAddendaForeignExchangeReferenceIndicatorForeignExchangeReferenceNumber InboundACHTransferInternationalAddendaForeignExchangeReferenceIndicator = "foreign_exchange_reference_number"
	InboundACHTransferInternationalAddendaForeignExchangeReferenceIndicatorBlank                          InboundACHTransferInternationalAddendaForeignExchangeReferenceIndicator = "blank"
)

// IsKnown reports whether InboundACHTransferInternationalAddendaForeignExchangeReferenceIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundACHTransferInternationalAddendaForeignExchangeReferenceIndicator) IsKnown() bool {
	switch r {
	case InboundACHTransferInternationalAddendaForeignExchangeReferenceIndicatorForeignExchangeRate, InboundACHTransferInternationalAddendaForeignExchangeReferenceIndicatorForeignExchangeReferenceNumber, InboundACHTransferInternationalAddendaForeignExchangeReferenceIndicatorBlank:
		return true
	}
	return false
}

// InboundACHTransferInternationalAddendaInternationalTransactionTypeCode the
// type of transfer. Set by the originator.
type InboundACHTransferInternationalAddendaInternationalTransactionTypeCode string

const (
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeAnnuity                  InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "annuity"
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeBusinessOrCommercial     InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "business_or_commercial"
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeDeposit                  InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "deposit"
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeLoan                     InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "loan"
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeMiscellaneous            InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "miscellaneous"
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeMortgage                 InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "mortgage"
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodePension                  InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "pension"
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeRemittance               InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "remittance"
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeRentOrLease              InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "rent_or_lease"
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeSalaryOrPayroll          InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "salary_or_payroll"
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeTax                      InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "tax"
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeAccountsReceivable       InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "accounts_receivable"
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeBackOfficeConversion     InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "back_office_conversion"
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeMachineTransfer          InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "machine_transfer"
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodePointOfPurchase          InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "point_of_purchase"
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodePointOfSale              InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "point_of_sale"
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeRepresentedCheck         InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "represented_check"
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeSharedNetworkTransaction InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "shared_network_transaction"
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeTelphoneInitiated        InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "telphone_initiated"
	InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeInternetInitiated        InboundACHTransferInternationalAddendaInternationalTransactionTypeCode = "internet_initiated"
)

// IsKnown reports whether InboundACHTransferInternationalAddendaInternationalTransactionTypeCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundACHTransferInternationalAddendaInternationalTransactionTypeCode) IsKnown() bool {
	switch r {
	case InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeAnnuity, InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeBusinessOrCommercial, InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeDeposit, InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeLoan, InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeMiscellaneous, InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeMortgage, InboundACHTransferInternationalAddendaInternationalTransactionTypeCodePension, InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeRemittance, InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeRentOrLease, InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeSalaryOrPayroll, InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeTax, InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeAccountsReceivable, InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeBackOfficeConversion, InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeMachineTransfer, InboundACHTransferInternationalAddendaInternationalTransactionTypeCodePointOfPurchase, InboundACHTransferInternationalAddendaInternationalTransactionTypeCodePointOfSale, InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeRepresentedCheck, InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeSharedNetworkTransaction, InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeTelphoneInitiated, InboundACHTransferInternationalAddendaInternationalTransactionTypeCodeInternetInitiated:
		return true
	}
	return false
}

// InboundACHTransferInternationalAddendaOriginatingDepositoryFinancialInstitutionIDQualifier an
// instruction of how to interpret the
// `originating_depository_financial_institution_id` field for this
// Transaction.
type InboundACHTransferInternationalAddendaOriginatingDepositoryFinancialInstitutionIDQualifier string

const (
	InboundACHTransferInternationalAddendaOriginatingDepositoryFinancialInstitutionIDQualifierNationalClearingSystemNumber InboundACHTransferInternationalAddendaOriginatingDepositoryFinancialInstitutionIDQualifier = "national_clearing_system_number"
	InboundACHTransferInternationalAddendaOriginatingDepositoryFinancialInstitutionIDQualifierBicCode                      InboundACHTransferInternationalAddendaOriginatingDepositoryFinancialInstitutionIDQualifier = "bic_code"
	InboundACHTransferInternationalAddendaOriginatingDepositoryFinancialInstitutionIDQualifierIban                         InboundACHTransferInternationalAddendaOriginatingDepositoryFinancialInstitutionIDQualifier = "iban"
)

// IsKnown reports whether InboundACHTransferInternationalAddendaOriginatingDepositoryFinancialInstitutionIDQualifier is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundACHTransferInternationalAddendaOriginatingDepositoryFinancialInstitutionIDQualifier) IsKnown() bool {
	switch r {
	case InboundACHTransferInternationalAddendaOriginatingDepositoryFinancialInstitutionIDQualifierNationalClearingSystemNumber, InboundACHTransferInternationalAddendaOriginatingDepositoryFinancialInstitutionIDQualifierBicCode, InboundACHTransferInternationalAddendaOriginatingDepositoryFinancialInstitutionIDQualifierIban:
		return true
	}
	return false
}

// InboundACHTransferInternationalAddendaReceivingDepositoryFinancialInstitutionIDQualifier an
// instruction of how to interpret the
// `receiving_depository_financial_institution_id` field for this Transaction.
type InboundACHTransferInternationalAddendaReceivingDepositoryFinancialInstitutionIDQualifier string

const (
	InboundACHTransferInternationalAddendaReceivingDepositoryFinancialInstitutionIDQualifierNationalClearingSystemNumber InboundACHTransferInternationalAddendaReceivingDepositoryFinancialInstitutionIDQualifier = "national_clearing_system_number"
	InboundACHTransferInternationalAddendaReceivingDepositoryFinancialInstitutionIDQualifierBicCode                      InboundACHTransferInternationalAddendaReceivingDepositoryFinancialInstitutionIDQualifier = "bic_code"
	InboundACHTransferInternationalAddendaReceivingDepositoryFinancialInstitutionIDQualifierIban                         InboundACHTransferInternationalAddendaReceivingDepositoryFinancialInstitutionIDQualifier = "iban"
)

// IsKnown reports whether InboundACHTransferInternationalAddendaReceivingDepositoryFinancialInstitutionIDQualifier is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundACHTransferInternationalAddendaReceivingDepositoryFinancialInstitutionIDQualifier) IsKnown() bool {
	switch r {
	case InboundACHTransferInternationalAddendaReceivingDepositoryFinancialInstitutionIDQualifierNationalClearingSystemNumber, InboundACHTransferInternationalAddendaReceivingDepositoryFinancialInstitutionIDQualifierBicCode, InboundACHTransferInternationalAddendaReceivingDepositoryFinancialInstitutionIDQualifierIban:
		return true
	}
	return false
}

// InboundACHTransferSettlementSettlementSchedule the settlement schedule this
// transfer follows.
type InboundACHTransferSettlementSettlementSchedule string

const (
	InboundACHTransferSettlementSettlementScheduleSameDay     InboundACHTransferSettlementSettlementSchedule = "same_day"
	InboundACHTransferSettlementSettlementScheduleFutureDated InboundACHTransferSettlementSettlementSchedule = "future_dated"
)

// IsKnown reports whether InboundACHTransferSettlementSettlementSchedule is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundACHTransferSettlementSettlementSchedule) IsKnown() bool {
	switch r {
	case InboundACHTransferSettlementSettlementScheduleSameDay, InboundACHTransferSettlementSettlementScheduleFutureDated:
		return true
	}
	return false
}

// InboundACHTransferStandardEntryClassCode the Standard Entry Class (SEC) code
// of the transfer.
type InboundACHTransferStandardEntryClassCode string

const (
	InboundACHTransferStandardEntryClassCodeCorporateCreditOrDebit        InboundACHTransferStandardEntryClassCode = "corporate_credit_or_debit"
	InboundACHTransferStandardEntryClassCodeCorporateTradeExchange        InboundACHTransferStandardEntryClassCode = "corporate_trade_exchange"
	InboundACHTransferStandardEntryClassCodePrearrangedPaymentsAndDeposit InboundACHTransferStandardEntryClassCode = "prearranged_payments_and_deposit"
	InboundACHTransferStandardEntryClassCodeInternetInitiated             InboundACHTransferStandardEntryClassCode = "internet_initiated"
	InboundACHTransferStandardEntryClassCodePointOfSale                   InboundACHTransferStandardEntryClassCode = "point_of_sale"
	InboundACHTransferStandardEntryClassCodeTelephoneInitiated            InboundACHTransferStandardEntryClassCode = "telephone_initiated"
	InboundACHTransferStandardEntryClassCodeCustomerInitiated             InboundACHTransferStandardEntryClassCode = "customer_initiated"
	InboundACHTransferStandardEntryClassCodeAccountsReceivable            InboundACHTransferStandardEntryClassCode = "accounts_receivable"
	InboundACHTransferStandardEntryClassCodeMachineTransfer               InboundACHTransferStandardEntryClassCode = "machine_transfer"
	InboundACHTransferStandardEntryClassCodeSharedNetworkTransaction      InboundACHTransferStandardEntryClassCode = "shared_network_transaction"
	InboundACHTransferStandardEntryClassCodeRepresentedCheck              InboundACHTransferStandardEntryClassCode = "represented_check"
	InboundACHTransferStandardEntryClassCodeBackOfficeConversion          InboundACHTransferStandardEntryClassCode = "back_office_conversion"
	InboundACHTransferStandardEntryClassCodePointOfPurchase               InboundACHTransferStandardEntryClassCode = "point_of_purchase"
	InboundACHTransferStandardEntryClassCodeCheckTruncation               InboundACHTransferStandardEntryClassCode = "check_truncation"
	InboundACHTransferStandardEntryClassCodeDestroyedCheck                InboundACHTransferStandardEntryClassCode = "destroyed_check"
	InboundACHTransferStandardEntryClassCodeInternationalACHTransaction   InboundACHTransferStandardEntryClassCode = "international_ach_transaction"
)

// IsKnown reports whether InboundACHTransferStandardEntryClassCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundACHTransferStandardEntryClassCode) IsKnown() bool {
	switch r {
	case InboundACHTransferStandardEntryClassCodeCorporateCreditOrDebit, InboundACHTransferStandardEntryClassCodeCorporateTradeExchange, InboundACHTransferStandardEntryClassCodePrearrangedPaymentsAndDeposit, InboundACHTransferStandardEntryClassCodeInternetInitiated, InboundACHTransferStandardEntryClassCodePointOfSale, InboundACHTransferStandardEntryClassCodeTelephoneInitiated, InboundACHTransferStandardEntryClassCodeCustomerInitiated, InboundACHTransferStandardEntryClassCodeAccountsReceivable, InboundACHTransferStandardEntryClassCodeMachineTransfer, InboundACHTransferStandardEntryClassCodeSharedNetworkTransaction, InboundACHTransferStandardEntryClassCodeRepresentedCheck, InboundACHTransferStandardEntryClassCodeBackOfficeConversion, InboundACHTransferStandardEntryClassCodePointOfPurchase, InboundACHTransferStandardEntryClassCodeCheckTruncation, InboundACHTransferStandardEntryClassCodeDestroyedCheck, InboundACHTransferStandardEntryClassCodeInternationalACHTransaction:
		return true
	}
	return false
}

// InboundACHTransferStatus the status of the transfer.
type InboundACHTransferStatus string

const (
	InboundACHTransferStatusPending  InboundACHTransferStatus = "pending"
	InboundACHTransferStatusDeclined InboundACHTransferStatus = "declined"
	InboundACHTransferStatusAccepted InboundACHTransferStatus = "accepted"
	InboundACHTransferStatusReturned InboundACHTransferStatus = "returned"
)

// IsKnown reports whether InboundACHTransferStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundACHTransferStatus) IsKnown() bool {
	switch r {
	case InboundACHTransferStatusPending, InboundACHTransferStatusDeclined, InboundACHTransferStatusAccepted, InboundACHTransferStatusReturned:
		return true
	}
	return false
}

// InboundACHTransferTransferReturnReason the reason for the transfer return.
type InboundACHTransferTransferReturnReason string

const (
	InboundACHTransferTransferReturnReasonInsufficientFunds                                           InboundACHTransferTransferReturnReason = "insufficient_funds"
	InboundACHTransferTransferReturnReasonReturnedPerOdfiRequest                                      InboundACHTransferTransferReturnReason = "returned_per_odfi_request"
	InboundACHTransferTransferReturnReasonAuthorizationRevokedByCustomer                              InboundACHTransferTransferReturnReason = "authorization_revoked_by_customer"
	InboundACHTransferTransferReturnReasonPaymentStopped                                              InboundACHTransferTransferReturnReason = "payment_stopped"
	InboundACHTransferTransferReturnReasonCustomerAdvisedUnauthorizedImproperIneligibleOrIncomplete   InboundACHTransferTransferReturnReason = "customer_advised_unauthorized_improper_ineligible_or_incomplete"
	InboundACHTransferTransferReturnReasonRepresentativePayeeDeceasedOrUnableToContinueInThatCapacity InboundACHTransferTransferReturnReason = "representative_payee_deceased_or_unable_to_continue_in_that_capacity"
	InboundACHTransferTransferReturnReasonBeneficiaryOrAccountHolderDeceased                          InboundACHTransferTransferReturnReason = "beneficiary_or_account_holder_deceased"
	InboundACHTransferTransferReturnReasonCreditEntryRefusedByReceiver                                InboundACHTransferTransferReturnReason = "credit_entry_refused_by_receiver"
	InboundACHTransferTransferReturnReasonDuplicateEntry                                              InboundACHTransferTransferReturnReason = "duplicate_entry"
	InboundACHTransferTransferReturnReasonCorporateCustomerAdvisedNotAuthorized                       InboundACHTransferTransferReturnReason = "corporate_customer_advised_not_authorized"
)

// IsKnown reports whether InboundACHTransferTransferReturnReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundACHTransferTransferReturnReason) IsKnown() bool {
	switch r {
	case InboundACHTransferTransferReturnReasonInsufficientFunds, InboundACHTransferTransferReturnReasonReturnedPerOdfiRequest, InboundACHTransferTransferReturnReasonAuthorizationRevokedByCustomer, InboundACHTransferTransferReturnReasonPaymentStopped, InboundACHTransferTransferReturnReasonCustomerAdvisedUnauthorizedImproperIneligibleOrIncomplete, InboundACHTransferTransferReturnReasonRepresentativePayeeDeceasedOrUnableToContinueInThatCapacity, InboundACHTransferTransferReturnReasonBeneficiaryOrAccountHolderDeceased, InboundACHTransferTransferReturnReasonCreditEntryRefusedByReceiver, InboundACHTransferTransferReturnReasonDuplicateEntry, InboundACHTransferTransferReturnReasonCorporateCustomerAdvisedNotAuthorized:
		return true
	}
	return false
}

// InboundACHTransferType A constant representing the object's type. For this
// resource it will always be
// `inbound_ach_transfer`.
type InboundACHTransferType string

const (
	InboundACHTransferTypeInboundACHTransfer InboundACHTransferType = "inbound_ach_transfer"
)

// IsKnown reports whether InboundACHTransferType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundACHTransferType) IsKnown() bool {
	return r == InboundACHTransferTypeInboundACHTransfer
}

// InboundACHTransferListParamsStatusIn models an Increase API object.
type InboundACHTransferListParamsStatusIn string

const (
	InboundACHTransferListParamsStatusInPending  InboundACHTransferListParamsStatusIn = "pending"
	InboundACHTransferListParamsStatusInDeclined InboundACHTransferListParamsStatusIn = "declined"
	InboundACHTransferListParamsStatusInAccepted InboundACHTransferListParamsStatusIn = "accepted"
	InboundACHTransferListParamsStatusInReturned InboundACHTransferListParamsStatusIn = "returned"
)

// IsKnown reports whether InboundACHTransferListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundACHTransferListParamsStatusIn) IsKnown() bool {
	switch r {
	case InboundACHTransferListParamsStatusInPending, InboundACHTransferListParamsStatusInDeclined, InboundACHTransferListParamsStatusInAccepted, InboundACHTransferListParamsStatusInReturned:
		return true
	}
	return false
}

// InboundACHTransferDeclineParamsReason the reason why this transfer will be
// returned. If this parameter is unset, the
// return codes will be `payment_stopped` for debits and
// `credit_entry_refused_by_receiver` for credits.
type InboundACHTransferDeclineParamsReason string

const (
	InboundACHTransferDeclineParamsReasonInsufficientFunds                                           InboundACHTransferDeclineParamsReason = "insufficient_funds"
	InboundACHTransferDeclineParamsReasonAuthorizationRevokedByCustomer                              InboundACHTransferDeclineParamsReason = "authorization_revoked_by_customer"
	InboundACHTransferDeclineParamsReasonPaymentStopped                                              InboundACHTransferDeclineParamsReason = "payment_stopped"
	InboundACHTransferDeclineParamsReasonCustomerAdvisedUnauthorizedImproperIneligibleOrIncomplete   InboundACHTransferDeclineParamsReason = "customer_advised_unauthorized_improper_ineligible_or_incomplete"
	InboundACHTransferDeclineParamsReasonRepresentativePayeeDeceasedOrUnableToContinueInThatCapacity InboundACHTransferDeclineParamsReason = "representative_payee_deceased_or_unable_to_continue_in_that_capacity"
	InboundACHTransferDeclineParamsReasonBeneficiaryOrAccountHolderDeceased                          InboundACHTransferDeclineParamsReason = "beneficiary_or_account_holder_deceased"
	InboundACHTransferDeclineParamsReasonCreditEntryRefusedByReceiver                                InboundACHTransferDeclineParamsReason = "credit_entry_refused_by_receiver"
	InboundACHTransferDeclineParamsReasonDuplicateEntry                                              InboundACHTransferDeclineParamsReason = "duplicate_entry"
	InboundACHTransferDeclineParamsReasonCorporateCustomerAdvisedNotAuthorized                       InboundACHTransferDeclineParamsReason = "corporate_customer_advised_not_authorized"
)

// IsKnown reports whether InboundACHTransferDeclineParamsReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundACHTransferDeclineParamsReason) IsKnown() bool {
	switch r {
	case InboundACHTransferDeclineParamsReasonInsufficientFunds, InboundACHTransferDeclineParamsReasonAuthorizationRevokedByCustomer, InboundACHTransferDeclineParamsReasonPaymentStopped, InboundACHTransferDeclineParamsReasonCustomerAdvisedUnauthorizedImproperIneligibleOrIncomplete, InboundACHTransferDeclineParamsReasonRepresentativePayeeDeceasedOrUnableToContinueInThatCapacity, InboundACHTransferDeclineParamsReasonBeneficiaryOrAccountHolderDeceased, InboundACHTransferDeclineParamsReasonCreditEntryRefusedByReceiver, InboundACHTransferDeclineParamsReasonDuplicateEntry, InboundACHTransferDeclineParamsReasonCorporateCustomerAdvisedNotAuthorized:
		return true
	}
	return false
}

// InboundACHTransferTransferReturnParamsReason the reason why this transfer
// will be returned. The most usual return codes are
// `payment_stopped` for debits and `credit_entry_refused_by_receiver` for
// credits.
type InboundACHTransferTransferReturnParamsReason string

const (
	InboundACHTransferTransferReturnParamsReasonInsufficientFunds                                           InboundACHTransferTransferReturnParamsReason = "insufficient_funds"
	InboundACHTransferTransferReturnParamsReasonAuthorizationRevokedByCustomer                              InboundACHTransferTransferReturnParamsReason = "authorization_revoked_by_customer"
	InboundACHTransferTransferReturnParamsReasonPaymentStopped                                              InboundACHTransferTransferReturnParamsReason = "payment_stopped"
	InboundACHTransferTransferReturnParamsReasonCustomerAdvisedUnauthorizedImproperIneligibleOrIncomplete   InboundACHTransferTransferReturnParamsReason = "customer_advised_unauthorized_improper_ineligible_or_incomplete"
	InboundACHTransferTransferReturnParamsReasonRepresentativePayeeDeceasedOrUnableToContinueInThatCapacity InboundACHTransferTransferReturnParamsReason = "representative_payee_deceased_or_unable_to_continue_in_that_capacity"
	InboundACHTransferTransferReturnParamsReasonBeneficiaryOrAccountHolderDeceased                          InboundACHTransferTransferReturnParamsReason = "beneficiary_or_account_holder_deceased"
	InboundACHTransferTransferReturnParamsReasonCreditEntryRefusedByReceiver                                InboundACHTransferTransferReturnParamsReason = "credit_entry_refused_by_receiver"
	InboundACHTransferTransferReturnParamsReasonDuplicateEntry                                              InboundACHTransferTransferReturnParamsReason = "duplicate_entry"
	InboundACHTransferTransferReturnParamsReasonCorporateCustomerAdvisedNotAuthorized                       InboundACHTransferTransferReturnParamsReason = "corporate_customer_advised_not_authorized"
)

// IsKnown reports whether InboundACHTransferTransferReturnParamsReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r InboundACHTransferTransferReturnParamsReason) IsKnown() bool {
	switch r {
	case InboundACHTransferTransferReturnParamsReasonInsufficientFunds, InboundACHTransferTransferReturnParamsReasonAuthorizationRevokedByCustomer, InboundACHTransferTransferReturnParamsReasonPaymentStopped, InboundACHTransferTransferReturnParamsReasonCustomerAdvisedUnauthorizedImproperIneligibleOrIncomplete, InboundACHTransferTransferReturnParamsReasonRepresentativePayeeDeceasedOrUnableToContinueInThatCapacity, InboundACHTransferTransferReturnParamsReasonBeneficiaryOrAccountHolderDeceased, InboundACHTransferTransferReturnParamsReasonCreditEntryRefusedByReceiver, InboundACHTransferTransferReturnParamsReasonDuplicateEntry, InboundACHTransferTransferReturnParamsReasonCorporateCustomerAdvisedNotAuthorized:
		return true
	}
	return false
}
