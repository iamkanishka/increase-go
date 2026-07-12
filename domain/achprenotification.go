// This file models Increase API resources and requests for the
// ACHPrenotificationService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// ACHPrenotification ACH Prenotifications are one way you can verify account
// and routing numbers by
// Automated Clearing House (ACH).
type ACHPrenotification struct {
	// The ACH Prenotification's identifier.
	ID string `json:"id"`
	// The account that sent the ACH Prenotification.
	AccountID *string `json:"account_id"`
	// The destination account number.
	AccountNumber string `json:"account_number"`
	// Additional information for the recipient.
	Addendum *string `json:"addendum"`
	// The description of the date of the notification.
	CompanyDescriptiveDate *string `json:"company_descriptive_date"`
	// Optional data associated with the notification.
	CompanyDiscretionaryData *string `json:"company_discretionary_data"`
	// The description of the notification.
	CompanyEntryDescription *string `json:"company_entry_description"`
	// The name by which you know the company.
	CompanyName *string `json:"company_name"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the prenotification was created.
	CreatedAt time.Time `json:"created_at"`
	// If the notification is for a future credit or debit.
	CreditDebitIndicator *ACHPrenotificationCreditDebitIndicator `json:"credit_debit_indicator"`
	// The effective date in [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601)
	// format.
	EffectiveDate *time.Time `json:"effective_date"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// Your identifier for the recipient.
	IndividualID *string `json:"individual_id"`
	// The name of the recipient. This value is informational and not verified by
	// the
	// recipient's bank.
	IndividualName *string `json:"individual_name"`
	// If the receiving bank notifies that future transfers should use different
	// details, this will contain those details.
	NotificationsOfChange []ACHPrenotificationNotificationsOfChange `json:"notifications_of_change"`
	// If your prenotification is returned, this will contain details of the
	// return.
	PrenotificationReturn *ACHPrenotificationPrenotificationReturn `json:"prenotification_return"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN).
	RoutingNumber string `json:"routing_number"`
	// The
	// [Standard Entry Class (SEC)
	// code](/documentation/ach-standard-entry-class-codes)
	// to use for the ACH Prenotification.
	StandardEntryClassCode *ACHPrenotificationStandardEntryClassCode `json:"standard_entry_class_code"`
	// The lifecycle status of the ACH Prenotification.
	Status ACHPrenotificationStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `ach_prenotification`.
	Type ACHPrenotificationType `json:"type"`
}

// ACHPrenotificationNotificationsOfChange models an Increase API object.
type ACHPrenotificationNotificationsOfChange struct {
	// The required type of change that is being signaled by the receiving
	// financial
	// institution.
	ChangeCode ACHPrenotificationNotificationsOfChangeChangeCode `json:"change_code"`
	// The corrected account funding type that should be used in future ACHs to
	// this
	// account. This is derived from the corrected transaction code.
	CorrectedAccountFunding *ACHPrenotificationNotificationsOfChangeCorrectedAccountFunding `json:"corrected_account_funding"`
	// The corrected account number that should be used in future ACHs to this
	// account.
	CorrectedAccountNumber *string `json:"corrected_account_number"`
	// The corrected individual identifier that should be used in future ACHs.
	CorrectedIndividualID *string `json:"corrected_individual_id"`
	// The corrected routing number that should be used in future ACHs to this
	// account.
	CorrectedRoutingNumber *string `json:"corrected_routing_number"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the notification occurred.
	CreatedAt time.Time `json:"created_at"`
}

// ACHPrenotificationPrenotificationReturn if your prenotification is returned,
// this will contain details of the return.
type ACHPrenotificationPrenotificationReturn struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Prenotification was returned.
	CreatedAt time.Time `json:"created_at"`
	// Why the Prenotification was returned.
	ReturnReasonCode ACHPrenotificationPrenotificationReturnReturnReasonCode `json:"return_reason_code"`
}

// ACHPrenotificationCreateParams models an Increase API object.
type ACHPrenotificationCreateParams struct {
	// The Increase identifier for the account that will send the ACH
	// Prenotification.
	AccountID string `json:"account_id"`
	// The account number for the destination account.
	AccountNumber string `json:"account_number"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN) for the
	// destination account.
	RoutingNumber string `json:"routing_number"`
	// Additional information that will be sent to the recipient.
	Addendum *string `json:"addendum,omitempty"`
	// The description of the date of the ACH Prenotification.
	CompanyDescriptiveDate *string `json:"company_descriptive_date,omitempty"`
	// The data you choose to associate with the ACH Prenotification.
	CompanyDiscretionaryData *string `json:"company_discretionary_data,omitempty"`
	// The description you wish to be shown to the recipient.
	CompanyEntryDescription *string `json:"company_entry_description,omitempty"`
	// The name by which the recipient knows you.
	CompanyName *string `json:"company_name,omitempty"`
	// Whether the Prenotification is for a future debit or credit.
	CreditDebitIndicator *ACHPrenotificationCreateParamsCreditDebitIndicator `json:"credit_debit_indicator,omitempty"`
	// The ACH Prenotification effective date in
	// [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) format.
	EffectiveDate *time.Time `json:"effective_date,omitempty"`
	// Your identifier for the recipient.
	IndividualID *string `json:"individual_id,omitempty"`
	// The name of therecipient. This value is informational and not verified by
	// the
	// recipient's bank.
	IndividualName *string `json:"individual_name,omitempty"`
	// The
	// [Standard Entry Class (SEC)
	// code](/documentation/ach-standard-entry-class-codes)
	// to use for the ACH Prenotification.
	StandardEntryClassCode *ACHPrenotificationCreateParamsStandardEntryClassCode `json:"standard_entry_class_code,omitempty"`
}

// ACHPrenotificationListParams models an Increase API object.
type ACHPrenotificationListParams struct {
	CreatedAt *ACHPrenotificationListParamsCreatedAt `json:"created_at,omitempty"`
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

// ACHPrenotificationListParamsCreatedAt models an Increase API object.
type ACHPrenotificationListParamsCreatedAt struct {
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

// ACHPrenotificationCreditDebitIndicator if the notification is for a future
// credit or debit.
type ACHPrenotificationCreditDebitIndicator string

const (
	ACHPrenotificationCreditDebitIndicatorCredit ACHPrenotificationCreditDebitIndicator = "credit"
	ACHPrenotificationCreditDebitIndicatorDebit  ACHPrenotificationCreditDebitIndicator = "debit"
)

// IsKnown reports whether ACHPrenotificationCreditDebitIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHPrenotificationCreditDebitIndicator) IsKnown() bool {
	switch r {
	case ACHPrenotificationCreditDebitIndicatorCredit, ACHPrenotificationCreditDebitIndicatorDebit:
		return true
	}
	return false
}

// ACHPrenotificationNotificationsOfChangeChangeCode the required type of
// change that is being signaled by the receiving financial
// institution.
type ACHPrenotificationNotificationsOfChangeChangeCode string

const (
	ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectAccountNumber                                                      ACHPrenotificationNotificationsOfChangeChangeCode = "incorrect_account_number"
	ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectRoutingNumber                                                      ACHPrenotificationNotificationsOfChangeChangeCode = "incorrect_routing_number"
	ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectRoutingNumberAndAccountNumber                                      ACHPrenotificationNotificationsOfChangeChangeCode = "incorrect_routing_number_and_account_number"
	ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectTransactionCode                                                    ACHPrenotificationNotificationsOfChangeChangeCode = "incorrect_transaction_code"
	ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectAccountNumberAndTransactionCode                                    ACHPrenotificationNotificationsOfChangeChangeCode = "incorrect_account_number_and_transaction_code"
	ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectRoutingNumberAccountNumberAndTransactionCode                       ACHPrenotificationNotificationsOfChangeChangeCode = "incorrect_routing_number_account_number_and_transaction_code"
	ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectReceivingDepositoryFinancialInstitutionIdentification              ACHPrenotificationNotificationsOfChangeChangeCode = "incorrect_receiving_depository_financial_institution_identification"
	ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectIndividualIdentificationNumber                                     ACHPrenotificationNotificationsOfChangeChangeCode = "incorrect_individual_identification_number"
	ACHPrenotificationNotificationsOfChangeChangeCodeAddendaFormatError                                                          ACHPrenotificationNotificationsOfChangeChangeCode = "addenda_format_error"
	ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectStandardEntryClassCodeForOutboundInternationalPayment              ACHPrenotificationNotificationsOfChangeChangeCode = "incorrect_standard_entry_class_code_for_outbound_international_payment"
	ACHPrenotificationNotificationsOfChangeChangeCodeMisroutedNotificationOfChange                                               ACHPrenotificationNotificationsOfChangeChangeCode = "misrouted_notification_of_change"
	ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectTraceNumber                                                        ACHPrenotificationNotificationsOfChangeChangeCode = "incorrect_trace_number"
	ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectCompanyIdentificationNumber                                        ACHPrenotificationNotificationsOfChangeChangeCode = "incorrect_company_identification_number"
	ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectIdentificationNumber                                               ACHPrenotificationNotificationsOfChangeChangeCode = "incorrect_identification_number"
	ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectlyFormattedCorrectedData                                           ACHPrenotificationNotificationsOfChangeChangeCode = "incorrectly_formatted_corrected_data"
	ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectDiscretionaryData                                                  ACHPrenotificationNotificationsOfChangeChangeCode = "incorrect_discretionary_data"
	ACHPrenotificationNotificationsOfChangeChangeCodeRoutingNumberNotFromOriginalEntryDetailRecord                               ACHPrenotificationNotificationsOfChangeChangeCode = "routing_number_not_from_original_entry_detail_record"
	ACHPrenotificationNotificationsOfChangeChangeCodeDepositoryFinancialInstitutionAccountNumberNotFromOriginalEntryDetailRecord ACHPrenotificationNotificationsOfChangeChangeCode = "depository_financial_institution_account_number_not_from_original_entry_detail_record"
	ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectTransactionCodeByOriginatingDepositoryFinancialInstitution         ACHPrenotificationNotificationsOfChangeChangeCode = "incorrect_transaction_code_by_originating_depository_financial_institution"
)

// IsKnown reports whether ACHPrenotificationNotificationsOfChangeChangeCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHPrenotificationNotificationsOfChangeChangeCode) IsKnown() bool {
	switch r {
	case ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectAccountNumber, ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectRoutingNumber, ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectRoutingNumberAndAccountNumber, ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectTransactionCode, ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectAccountNumberAndTransactionCode, ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectRoutingNumberAccountNumberAndTransactionCode, ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectReceivingDepositoryFinancialInstitutionIdentification, ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectIndividualIdentificationNumber, ACHPrenotificationNotificationsOfChangeChangeCodeAddendaFormatError, ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectStandardEntryClassCodeForOutboundInternationalPayment, ACHPrenotificationNotificationsOfChangeChangeCodeMisroutedNotificationOfChange, ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectTraceNumber, ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectCompanyIdentificationNumber, ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectIdentificationNumber, ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectlyFormattedCorrectedData, ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectDiscretionaryData, ACHPrenotificationNotificationsOfChangeChangeCodeRoutingNumberNotFromOriginalEntryDetailRecord, ACHPrenotificationNotificationsOfChangeChangeCodeDepositoryFinancialInstitutionAccountNumberNotFromOriginalEntryDetailRecord, ACHPrenotificationNotificationsOfChangeChangeCodeIncorrectTransactionCodeByOriginatingDepositoryFinancialInstitution:
		return true
	}
	return false
}

// ACHPrenotificationNotificationsOfChangeCorrectedAccountFunding the corrected
// account funding type that should be used in future ACHs to this
// account. This is derived from the corrected transaction code.
type ACHPrenotificationNotificationsOfChangeCorrectedAccountFunding string

const (
	ACHPrenotificationNotificationsOfChangeCorrectedAccountFundingChecking      ACHPrenotificationNotificationsOfChangeCorrectedAccountFunding = "checking"
	ACHPrenotificationNotificationsOfChangeCorrectedAccountFundingSavings       ACHPrenotificationNotificationsOfChangeCorrectedAccountFunding = "savings"
	ACHPrenotificationNotificationsOfChangeCorrectedAccountFundingLoan          ACHPrenotificationNotificationsOfChangeCorrectedAccountFunding = "loan"
	ACHPrenotificationNotificationsOfChangeCorrectedAccountFundingGeneralLedger ACHPrenotificationNotificationsOfChangeCorrectedAccountFunding = "general_ledger"
)

// IsKnown reports whether ACHPrenotificationNotificationsOfChangeCorrectedAccountFunding is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHPrenotificationNotificationsOfChangeCorrectedAccountFunding) IsKnown() bool {
	switch r {
	case ACHPrenotificationNotificationsOfChangeCorrectedAccountFundingChecking, ACHPrenotificationNotificationsOfChangeCorrectedAccountFundingSavings, ACHPrenotificationNotificationsOfChangeCorrectedAccountFundingLoan, ACHPrenotificationNotificationsOfChangeCorrectedAccountFundingGeneralLedger:
		return true
	}
	return false
}

// ACHPrenotificationPrenotificationReturnReturnReasonCode why the
// Prenotification was returned.
type ACHPrenotificationPrenotificationReturnReturnReasonCode string

const (
	ACHPrenotificationPrenotificationReturnReturnReasonCodeInsufficientFund                                            ACHPrenotificationPrenotificationReturnReturnReasonCode = "insufficient_fund"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeNoAccount                                                   ACHPrenotificationPrenotificationReturnReturnReasonCode = "no_account"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeAccountClosed                                               ACHPrenotificationPrenotificationReturnReturnReasonCode = "account_closed"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeInvalidAccountNumberStructure                               ACHPrenotificationPrenotificationReturnReturnReasonCode = "invalid_account_number_structure"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeAccountFrozenEntryReturnedPerOfacInstruction                ACHPrenotificationPrenotificationReturnReturnReasonCode = "account_frozen_entry_returned_per_ofac_instruction"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeCreditEntryRefusedByReceiver                                ACHPrenotificationPrenotificationReturnReturnReasonCode = "credit_entry_refused_by_receiver"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeUnauthorizedDebitToConsumerAccountUsingCorporateSecCode     ACHPrenotificationPrenotificationReturnReturnReasonCode = "unauthorized_debit_to_consumer_account_using_corporate_sec_code"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeCorporateCustomerAdvisedNotAuthorized                       ACHPrenotificationPrenotificationReturnReturnReasonCode = "corporate_customer_advised_not_authorized"
	ACHPrenotificationPrenotificationReturnReturnReasonCodePaymentStopped                                              ACHPrenotificationPrenotificationReturnReturnReasonCode = "payment_stopped"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeNonTransactionAccount                                       ACHPrenotificationPrenotificationReturnReturnReasonCode = "non_transaction_account"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeUncollectedFunds                                            ACHPrenotificationPrenotificationReturnReturnReasonCode = "uncollected_funds"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeRoutingNumberCheckDigitError                                ACHPrenotificationPrenotificationReturnReturnReasonCode = "routing_number_check_digit_error"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeCustomerAdvisedUnauthorizedImproperIneligibleOrIncomplete   ACHPrenotificationPrenotificationReturnReturnReasonCode = "customer_advised_unauthorized_improper_ineligible_or_incomplete"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeAmountFieldError                                            ACHPrenotificationPrenotificationReturnReturnReasonCode = "amount_field_error"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeAuthorizationRevokedByCustomer                              ACHPrenotificationPrenotificationReturnReturnReasonCode = "authorization_revoked_by_customer"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeInvalidACHRoutingNumber                                     ACHPrenotificationPrenotificationReturnReturnReasonCode = "invalid_ach_routing_number"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeFileRecordEditCriteria                                      ACHPrenotificationPrenotificationReturnReturnReasonCode = "file_record_edit_criteria"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeEnrInvalidIndividualName                                    ACHPrenotificationPrenotificationReturnReturnReasonCode = "enr_invalid_individual_name"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeReturnedPerOdfiRequest                                      ACHPrenotificationPrenotificationReturnReturnReasonCode = "returned_per_odfi_request"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeLimitedParticipationDfi                                     ACHPrenotificationPrenotificationReturnReturnReasonCode = "limited_participation_dfi"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeIncorrectlyCodedOutboundInternationalPayment                ACHPrenotificationPrenotificationReturnReturnReasonCode = "incorrectly_coded_outbound_international_payment"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeAccountSoldToAnotherDfi                                     ACHPrenotificationPrenotificationReturnReturnReasonCode = "account_sold_to_another_dfi"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeAddendaError                                                ACHPrenotificationPrenotificationReturnReturnReasonCode = "addenda_error"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeBeneficiaryOrAccountHolderDeceased                          ACHPrenotificationPrenotificationReturnReturnReasonCode = "beneficiary_or_account_holder_deceased"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeCustomerAdvisedNotWithinAuthorizationTerms                  ACHPrenotificationPrenotificationReturnReturnReasonCode = "customer_advised_not_within_authorization_terms"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeCorrectedReturn                                             ACHPrenotificationPrenotificationReturnReturnReasonCode = "corrected_return"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeDuplicateEntry                                              ACHPrenotificationPrenotificationReturnReturnReasonCode = "duplicate_entry"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeDuplicateReturn                                             ACHPrenotificationPrenotificationReturnReturnReasonCode = "duplicate_return"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeEnrDuplicateEnrollment                                      ACHPrenotificationPrenotificationReturnReturnReasonCode = "enr_duplicate_enrollment"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeEnrInvalidDfiAccountNumber                                  ACHPrenotificationPrenotificationReturnReturnReasonCode = "enr_invalid_dfi_account_number"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeEnrInvalidIndividualIDNumber                                ACHPrenotificationPrenotificationReturnReturnReasonCode = "enr_invalid_individual_id_number"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeEnrInvalidRepresentativePayeeIndicator                      ACHPrenotificationPrenotificationReturnReturnReasonCode = "enr_invalid_representative_payee_indicator"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeEnrInvalidTransactionCode                                   ACHPrenotificationPrenotificationReturnReturnReasonCode = "enr_invalid_transaction_code"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeEnrReturnOfEnrEntry                                         ACHPrenotificationPrenotificationReturnReturnReasonCode = "enr_return_of_enr_entry"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeEnrRoutingNumberCheckDigitError                             ACHPrenotificationPrenotificationReturnReturnReasonCode = "enr_routing_number_check_digit_error"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeEntryNotProcessedByGateway                                  ACHPrenotificationPrenotificationReturnReturnReasonCode = "entry_not_processed_by_gateway"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeFieldError                                                  ACHPrenotificationPrenotificationReturnReturnReasonCode = "field_error"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeForeignReceivingDfiUnableToSettle                           ACHPrenotificationPrenotificationReturnReturnReasonCode = "foreign_receiving_dfi_unable_to_settle"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeIatEntryCodingError                                         ACHPrenotificationPrenotificationReturnReturnReasonCode = "iat_entry_coding_error"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeImproperEffectiveEntryDate                                  ACHPrenotificationPrenotificationReturnReturnReasonCode = "improper_effective_entry_date"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeImproperSourceDocumentSourceDocumentPresented               ACHPrenotificationPrenotificationReturnReturnReasonCode = "improper_source_document_source_document_presented"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeInvalidCompanyID                                            ACHPrenotificationPrenotificationReturnReturnReasonCode = "invalid_company_id"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeInvalidForeignReceivingDfiIdentification                    ACHPrenotificationPrenotificationReturnReturnReasonCode = "invalid_foreign_receiving_dfi_identification"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeInvalidIndividualIDNumber                                   ACHPrenotificationPrenotificationReturnReturnReasonCode = "invalid_individual_id_number"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeItemAndRckEntryPresentedForPayment                          ACHPrenotificationPrenotificationReturnReturnReasonCode = "item_and_rck_entry_presented_for_payment"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeItemRelatedToRckEntryIsIneligible                           ACHPrenotificationPrenotificationReturnReturnReasonCode = "item_related_to_rck_entry_is_ineligible"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeMandatoryFieldError                                         ACHPrenotificationPrenotificationReturnReturnReasonCode = "mandatory_field_error"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeMisroutedDishonoredReturn                                   ACHPrenotificationPrenotificationReturnReturnReasonCode = "misrouted_dishonored_return"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeMisroutedReturn                                             ACHPrenotificationPrenotificationReturnReturnReasonCode = "misrouted_return"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeNoErrorsFound                                               ACHPrenotificationPrenotificationReturnReturnReasonCode = "no_errors_found"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeNonAcceptanceOfR62DishonoredReturn                          ACHPrenotificationPrenotificationReturnReturnReasonCode = "non_acceptance_of_r62_dishonored_return"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeNonParticipantInIatProgram                                  ACHPrenotificationPrenotificationReturnReturnReasonCode = "non_participant_in_iat_program"
	ACHPrenotificationPrenotificationReturnReturnReasonCodePermissibleReturnEntry                                      ACHPrenotificationPrenotificationReturnReturnReasonCode = "permissible_return_entry"
	ACHPrenotificationPrenotificationReturnReturnReasonCodePermissibleReturnEntryNotAccepted                           ACHPrenotificationPrenotificationReturnReturnReasonCode = "permissible_return_entry_not_accepted"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeRdfiNonSettlement                                           ACHPrenotificationPrenotificationReturnReturnReasonCode = "rdfi_non_settlement"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeRdfiParticipantInCheckTruncationProgram                     ACHPrenotificationPrenotificationReturnReturnReasonCode = "rdfi_participant_in_check_truncation_program"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeRepresentativePayeeDeceasedOrUnableToContinueInThatCapacity ACHPrenotificationPrenotificationReturnReturnReasonCode = "representative_payee_deceased_or_unable_to_continue_in_that_capacity"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeReturnNotADuplicate                                         ACHPrenotificationPrenotificationReturnReturnReasonCode = "return_not_a_duplicate"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeReturnOfErroneousOrReversingDebit                           ACHPrenotificationPrenotificationReturnReturnReasonCode = "return_of_erroneous_or_reversing_debit"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeReturnOfImproperCreditEntry                                 ACHPrenotificationPrenotificationReturnReturnReasonCode = "return_of_improper_credit_entry"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeReturnOfImproperDebitEntry                                  ACHPrenotificationPrenotificationReturnReturnReasonCode = "return_of_improper_debit_entry"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeReturnOfXckEntry                                            ACHPrenotificationPrenotificationReturnReturnReasonCode = "return_of_xck_entry"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeSourceDocumentPresentedForPayment                           ACHPrenotificationPrenotificationReturnReturnReasonCode = "source_document_presented_for_payment"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeStateLawAffectingRckAcceptance                              ACHPrenotificationPrenotificationReturnReturnReasonCode = "state_law_affecting_rck_acceptance"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeStopPaymentOnItemRelatedToRckEntry                          ACHPrenotificationPrenotificationReturnReturnReasonCode = "stop_payment_on_item_related_to_rck_entry"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeStopPaymentOnSourceDocument                                 ACHPrenotificationPrenotificationReturnReturnReasonCode = "stop_payment_on_source_document"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeTimelyOriginalReturn                                        ACHPrenotificationPrenotificationReturnReturnReasonCode = "timely_original_return"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeTraceNumberError                                            ACHPrenotificationPrenotificationReturnReturnReasonCode = "trace_number_error"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeUntimelyDishonoredReturn                                    ACHPrenotificationPrenotificationReturnReturnReasonCode = "untimely_dishonored_return"
	ACHPrenotificationPrenotificationReturnReturnReasonCodeUntimelyReturn                                              ACHPrenotificationPrenotificationReturnReturnReasonCode = "untimely_return"
)

// IsKnown reports whether ACHPrenotificationPrenotificationReturnReturnReasonCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHPrenotificationPrenotificationReturnReturnReasonCode) IsKnown() bool {
	switch r {
	case ACHPrenotificationPrenotificationReturnReturnReasonCodeInsufficientFund, ACHPrenotificationPrenotificationReturnReturnReasonCodeNoAccount, ACHPrenotificationPrenotificationReturnReturnReasonCodeAccountClosed, ACHPrenotificationPrenotificationReturnReturnReasonCodeInvalidAccountNumberStructure, ACHPrenotificationPrenotificationReturnReturnReasonCodeAccountFrozenEntryReturnedPerOfacInstruction, ACHPrenotificationPrenotificationReturnReturnReasonCodeCreditEntryRefusedByReceiver, ACHPrenotificationPrenotificationReturnReturnReasonCodeUnauthorizedDebitToConsumerAccountUsingCorporateSecCode, ACHPrenotificationPrenotificationReturnReturnReasonCodeCorporateCustomerAdvisedNotAuthorized, ACHPrenotificationPrenotificationReturnReturnReasonCodePaymentStopped, ACHPrenotificationPrenotificationReturnReturnReasonCodeNonTransactionAccount, ACHPrenotificationPrenotificationReturnReturnReasonCodeUncollectedFunds, ACHPrenotificationPrenotificationReturnReturnReasonCodeRoutingNumberCheckDigitError, ACHPrenotificationPrenotificationReturnReturnReasonCodeCustomerAdvisedUnauthorizedImproperIneligibleOrIncomplete, ACHPrenotificationPrenotificationReturnReturnReasonCodeAmountFieldError, ACHPrenotificationPrenotificationReturnReturnReasonCodeAuthorizationRevokedByCustomer, ACHPrenotificationPrenotificationReturnReturnReasonCodeInvalidACHRoutingNumber, ACHPrenotificationPrenotificationReturnReturnReasonCodeFileRecordEditCriteria, ACHPrenotificationPrenotificationReturnReturnReasonCodeEnrInvalidIndividualName, ACHPrenotificationPrenotificationReturnReturnReasonCodeReturnedPerOdfiRequest, ACHPrenotificationPrenotificationReturnReturnReasonCodeLimitedParticipationDfi, ACHPrenotificationPrenotificationReturnReturnReasonCodeIncorrectlyCodedOutboundInternationalPayment, ACHPrenotificationPrenotificationReturnReturnReasonCodeAccountSoldToAnotherDfi, ACHPrenotificationPrenotificationReturnReturnReasonCodeAddendaError, ACHPrenotificationPrenotificationReturnReturnReasonCodeBeneficiaryOrAccountHolderDeceased, ACHPrenotificationPrenotificationReturnReturnReasonCodeCustomerAdvisedNotWithinAuthorizationTerms, ACHPrenotificationPrenotificationReturnReturnReasonCodeCorrectedReturn, ACHPrenotificationPrenotificationReturnReturnReasonCodeDuplicateEntry, ACHPrenotificationPrenotificationReturnReturnReasonCodeDuplicateReturn, ACHPrenotificationPrenotificationReturnReturnReasonCodeEnrDuplicateEnrollment, ACHPrenotificationPrenotificationReturnReturnReasonCodeEnrInvalidDfiAccountNumber, ACHPrenotificationPrenotificationReturnReturnReasonCodeEnrInvalidIndividualIDNumber, ACHPrenotificationPrenotificationReturnReturnReasonCodeEnrInvalidRepresentativePayeeIndicator, ACHPrenotificationPrenotificationReturnReturnReasonCodeEnrInvalidTransactionCode, ACHPrenotificationPrenotificationReturnReturnReasonCodeEnrReturnOfEnrEntry, ACHPrenotificationPrenotificationReturnReturnReasonCodeEnrRoutingNumberCheckDigitError, ACHPrenotificationPrenotificationReturnReturnReasonCodeEntryNotProcessedByGateway, ACHPrenotificationPrenotificationReturnReturnReasonCodeFieldError, ACHPrenotificationPrenotificationReturnReturnReasonCodeForeignReceivingDfiUnableToSettle, ACHPrenotificationPrenotificationReturnReturnReasonCodeIatEntryCodingError, ACHPrenotificationPrenotificationReturnReturnReasonCodeImproperEffectiveEntryDate, ACHPrenotificationPrenotificationReturnReturnReasonCodeImproperSourceDocumentSourceDocumentPresented, ACHPrenotificationPrenotificationReturnReturnReasonCodeInvalidCompanyID, ACHPrenotificationPrenotificationReturnReturnReasonCodeInvalidForeignReceivingDfiIdentification, ACHPrenotificationPrenotificationReturnReturnReasonCodeInvalidIndividualIDNumber, ACHPrenotificationPrenotificationReturnReturnReasonCodeItemAndRckEntryPresentedForPayment, ACHPrenotificationPrenotificationReturnReturnReasonCodeItemRelatedToRckEntryIsIneligible, ACHPrenotificationPrenotificationReturnReturnReasonCodeMandatoryFieldError, ACHPrenotificationPrenotificationReturnReturnReasonCodeMisroutedDishonoredReturn, ACHPrenotificationPrenotificationReturnReturnReasonCodeMisroutedReturn, ACHPrenotificationPrenotificationReturnReturnReasonCodeNoErrorsFound, ACHPrenotificationPrenotificationReturnReturnReasonCodeNonAcceptanceOfR62DishonoredReturn, ACHPrenotificationPrenotificationReturnReturnReasonCodeNonParticipantInIatProgram, ACHPrenotificationPrenotificationReturnReturnReasonCodePermissibleReturnEntry, ACHPrenotificationPrenotificationReturnReturnReasonCodePermissibleReturnEntryNotAccepted, ACHPrenotificationPrenotificationReturnReturnReasonCodeRdfiNonSettlement, ACHPrenotificationPrenotificationReturnReturnReasonCodeRdfiParticipantInCheckTruncationProgram, ACHPrenotificationPrenotificationReturnReturnReasonCodeRepresentativePayeeDeceasedOrUnableToContinueInThatCapacity, ACHPrenotificationPrenotificationReturnReturnReasonCodeReturnNotADuplicate, ACHPrenotificationPrenotificationReturnReturnReasonCodeReturnOfErroneousOrReversingDebit, ACHPrenotificationPrenotificationReturnReturnReasonCodeReturnOfImproperCreditEntry, ACHPrenotificationPrenotificationReturnReturnReasonCodeReturnOfImproperDebitEntry, ACHPrenotificationPrenotificationReturnReturnReasonCodeReturnOfXckEntry, ACHPrenotificationPrenotificationReturnReturnReasonCodeSourceDocumentPresentedForPayment, ACHPrenotificationPrenotificationReturnReturnReasonCodeStateLawAffectingRckAcceptance, ACHPrenotificationPrenotificationReturnReturnReasonCodeStopPaymentOnItemRelatedToRckEntry, ACHPrenotificationPrenotificationReturnReturnReasonCodeStopPaymentOnSourceDocument, ACHPrenotificationPrenotificationReturnReturnReasonCodeTimelyOriginalReturn, ACHPrenotificationPrenotificationReturnReturnReasonCodeTraceNumberError, ACHPrenotificationPrenotificationReturnReturnReasonCodeUntimelyDishonoredReturn, ACHPrenotificationPrenotificationReturnReturnReasonCodeUntimelyReturn:
		return true
	}
	return false
}

// ACHPrenotificationStandardEntryClassCode the
// [Standard Entry Class (SEC)
// code](/documentation/ach-standard-entry-class-codes)
// to use for the ACH Prenotification.
type ACHPrenotificationStandardEntryClassCode string

const (
	ACHPrenotificationStandardEntryClassCodeCorporateCreditOrDebit        ACHPrenotificationStandardEntryClassCode = "corporate_credit_or_debit"
	ACHPrenotificationStandardEntryClassCodeCorporateTradeExchange        ACHPrenotificationStandardEntryClassCode = "corporate_trade_exchange"
	ACHPrenotificationStandardEntryClassCodePrearrangedPaymentsAndDeposit ACHPrenotificationStandardEntryClassCode = "prearranged_payments_and_deposit"
	ACHPrenotificationStandardEntryClassCodeInternetInitiated             ACHPrenotificationStandardEntryClassCode = "internet_initiated"
)

// IsKnown reports whether ACHPrenotificationStandardEntryClassCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHPrenotificationStandardEntryClassCode) IsKnown() bool {
	switch r {
	case ACHPrenotificationStandardEntryClassCodeCorporateCreditOrDebit, ACHPrenotificationStandardEntryClassCodeCorporateTradeExchange, ACHPrenotificationStandardEntryClassCodePrearrangedPaymentsAndDeposit, ACHPrenotificationStandardEntryClassCodeInternetInitiated:
		return true
	}
	return false
}

// ACHPrenotificationStatus the lifecycle status of the ACH Prenotification.
type ACHPrenotificationStatus string

const (
	ACHPrenotificationStatusPendingSubmitting ACHPrenotificationStatus = "pending_submitting"
	ACHPrenotificationStatusReturned          ACHPrenotificationStatus = "returned"
	ACHPrenotificationStatusSubmitted         ACHPrenotificationStatus = "submitted"
	ACHPrenotificationStatusRequiresAttention ACHPrenotificationStatus = "requires_attention"
)

// IsKnown reports whether ACHPrenotificationStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHPrenotificationStatus) IsKnown() bool {
	switch r {
	case ACHPrenotificationStatusPendingSubmitting, ACHPrenotificationStatusReturned, ACHPrenotificationStatusSubmitted, ACHPrenotificationStatusRequiresAttention:
		return true
	}
	return false
}

// ACHPrenotificationType A constant representing the object's type. For this
// resource it will always be
// `ach_prenotification`.
type ACHPrenotificationType string

const (
	ACHPrenotificationTypeACHPrenotification ACHPrenotificationType = "ach_prenotification"
)

// IsKnown reports whether ACHPrenotificationType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHPrenotificationType) IsKnown() bool {
	return r == ACHPrenotificationTypeACHPrenotification
}

// ACHPrenotificationCreateParamsCreditDebitIndicator whether the
// Prenotification is for a future debit or credit.
type ACHPrenotificationCreateParamsCreditDebitIndicator string

const (
	ACHPrenotificationCreateParamsCreditDebitIndicatorCredit ACHPrenotificationCreateParamsCreditDebitIndicator = "credit"
	ACHPrenotificationCreateParamsCreditDebitIndicatorDebit  ACHPrenotificationCreateParamsCreditDebitIndicator = "debit"
)

// IsKnown reports whether ACHPrenotificationCreateParamsCreditDebitIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHPrenotificationCreateParamsCreditDebitIndicator) IsKnown() bool {
	switch r {
	case ACHPrenotificationCreateParamsCreditDebitIndicatorCredit, ACHPrenotificationCreateParamsCreditDebitIndicatorDebit:
		return true
	}
	return false
}

// ACHPrenotificationCreateParamsStandardEntryClassCode the
// [Standard Entry Class (SEC)
// code](/documentation/ach-standard-entry-class-codes)
// to use for the ACH Prenotification.
type ACHPrenotificationCreateParamsStandardEntryClassCode string

const (
	ACHPrenotificationCreateParamsStandardEntryClassCodeCorporateCreditOrDebit        ACHPrenotificationCreateParamsStandardEntryClassCode = "corporate_credit_or_debit"
	ACHPrenotificationCreateParamsStandardEntryClassCodeCorporateTradeExchange        ACHPrenotificationCreateParamsStandardEntryClassCode = "corporate_trade_exchange"
	ACHPrenotificationCreateParamsStandardEntryClassCodePrearrangedPaymentsAndDeposit ACHPrenotificationCreateParamsStandardEntryClassCode = "prearranged_payments_and_deposit"
	ACHPrenotificationCreateParamsStandardEntryClassCodeInternetInitiated             ACHPrenotificationCreateParamsStandardEntryClassCode = "internet_initiated"
)

// IsKnown reports whether ACHPrenotificationCreateParamsStandardEntryClassCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHPrenotificationCreateParamsStandardEntryClassCode) IsKnown() bool {
	switch r {
	case ACHPrenotificationCreateParamsStandardEntryClassCodeCorporateCreditOrDebit, ACHPrenotificationCreateParamsStandardEntryClassCodeCorporateTradeExchange, ACHPrenotificationCreateParamsStandardEntryClassCodePrearrangedPaymentsAndDeposit, ACHPrenotificationCreateParamsStandardEntryClassCodeInternetInitiated:
		return true
	}
	return false
}
