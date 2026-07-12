// This file models Increase API resources and requests for the
// CardValidationService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// CardValidation card Validations are used to validate a card and its
// cardholder before sending
// funds to or pulling funds from a card.
type CardValidation struct {
	// The Card Validation's identifier.
	ID string `json:"id"`
	// If the validation is accepted by the recipient bank, this will contain
	// supplemental details.
	Acceptance *CardValidationAcceptance `json:"acceptance"`
	// The identifier of the Account from which to send the validation.
	AccountID string `json:"account_id"`
	// The ID of the Card Token that was used to validate the card.
	CardTokenID string `json:"card_token_id"`
	// The cardholder's first name.
	CardholderFirstName *string `json:"cardholder_first_name"`
	// The cardholder's last name.
	CardholderLastName *string `json:"cardholder_last_name"`
	// The cardholder's middle name.
	CardholderMiddleName *string `json:"cardholder_middle_name"`
	// The postal code of the cardholder's address.
	CardholderPostalCode *string `json:"cardholder_postal_code"`
	// The cardholder's street address.
	CardholderStreetAddress *string `json:"cardholder_street_address"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the validation was created.
	CreatedAt time.Time `json:"created_at"`
	// What object created the validation, either via the API or the dashboard.
	CreatedBy *CardValidationCreatedBy `json:"created_by"`
	// If the validation is rejected by the card network or the destination
	// financial
	// institution, this will contain supplemental details.
	Decline *CardValidationDecline `json:"decline"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// A four-digit code (MCC) identifying the type of business or service provided
	// by
	// the merchant.
	MerchantCategoryCode string `json:"merchant_category_code"`
	// The city where the merchant (typically your business) is located.
	MerchantCityName string `json:"merchant_city_name"`
	// The merchant name that will appear in the cardholder’s statement descriptor.
	// Typically your business name.
	MerchantName string `json:"merchant_name"`
	// The postal code for the merchant’s (typically your business’s) location.
	MerchantPostalCode string `json:"merchant_postal_code"`
	// The U.S. state where the merchant (typically your business) is located.
	MerchantState string `json:"merchant_state"`
	// The card network route used for the validation.
	Route CardValidationRoute `json:"route"`
	// The lifecycle status of the validation.
	Status CardValidationStatus `json:"status"`
	// After the validation is submitted to the card network, this will contain
	// supplemental details.
	Submission *CardValidationSubmission `json:"submission"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_validation`.
	Type CardValidationType `json:"type"`
}

// CardValidationAcceptance if the validation is accepted by the recipient
// bank, this will contain
// supplemental details.
type CardValidationAcceptance struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the validation was accepted by the issuing bank.
	AcceptedAt time.Time `json:"accepted_at"`
	// The authorization identification response from the issuing bank.
	AuthorizationIdentificationResponse string `json:"authorization_identification_response"`
	// The result of the Card Verification Value 2 match.
	CardVerificationValue2Result *CardValidationAcceptanceCardVerificationValue2Result `json:"card_verification_value2_result"`
	// The result of the cardholder first name match.
	CardholderFirstNameResult *CardValidationAcceptanceCardholderFirstNameResult `json:"cardholder_first_name_result"`
	// The result of the cardholder full name match.
	CardholderFullNameResult *CardValidationAcceptanceCardholderFullNameResult `json:"cardholder_full_name_result"`
	// The result of the cardholder last name match.
	CardholderLastNameResult *CardValidationAcceptanceCardholderLastNameResult `json:"cardholder_last_name_result"`
	// The result of the cardholder middle name match.
	CardholderMiddleNameResult *CardValidationAcceptanceCardholderMiddleNameResult `json:"cardholder_middle_name_result"`
	// The result of the cardholder postal code match.
	CardholderPostalCodeResult *CardValidationAcceptanceCardholderPostalCodeResult `json:"cardholder_postal_code_result"`
	// The result of the cardholder street address match.
	CardholderStreetAddressResult *CardValidationAcceptanceCardholderStreetAddressResult `json:"cardholder_street_address_result"`
	// A unique identifier for the transaction on the card network.
	NetworkTransactionIdentifier *string `json:"network_transaction_identifier"`
}

// CardValidationCreatedBy what object created the validation, either via the
// API or the dashboard.
type CardValidationCreatedBy struct {
	// The type of object that created this transfer.
	Category CardValidationCreatedByCategory `json:"category"`
	// If present, details about the API key that created the transfer.
	APIKey *CardValidationCreatedByAPIKey `json:"api_key"`
	// If present, details about the OAuth Application that created the transfer.
	OAuthApplication *CardValidationCreatedByOAuthApplication `json:"oauth_application"`
	// If present, details about the User that created the transfer.
	User *CardValidationCreatedByUser `json:"user"`
}

// CardValidationCreatedByAPIKey if present, details about the API key that
// created the transfer.
type CardValidationCreatedByAPIKey struct {
	// The description set for the API key when it was created.
	Description *string `json:"description"`
}

// CardValidationCreatedByOAuthApplication if present, details about the OAuth
// Application that created the transfer.
type CardValidationCreatedByOAuthApplication struct {
	// The name of the OAuth Application.
	Name string `json:"name"`
}

// CardValidationCreatedByUser if present, details about the User that created
// the transfer.
type CardValidationCreatedByUser struct {
	// The email address of the User.
	Email string `json:"email"`
}

// CardValidationDecline if the validation is rejected by the card network or
// the destination financial
// institution, this will contain supplemental details.
type CardValidationDecline struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the validation was declined.
	DeclinedAt time.Time `json:"declined_at"`
	// A unique identifier for the transaction on the card network.
	NetworkTransactionIdentifier *string `json:"network_transaction_identifier"`
	// The reason why the validation was declined.
	Reason CardValidationDeclineReason `json:"reason"`
}

// CardValidationSubmission after the validation is submitted to the card
// network, this will contain
// supplemental details.
type CardValidationSubmission struct {
	// A 12-digit retrieval reference number that identifies the validation.
	// Usually a
	// combination of a timestamp and the trace number.
	RetrievalReferenceNumber string `json:"retrieval_reference_number"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the validation was submitted to the card network.
	SubmittedAt time.Time `json:"submitted_at"`
	// A 6-digit trace number that identifies the validation within a short time
	// window.
	TraceNumber string `json:"trace_number"`
}

// CardValidationCreateParams models an Increase API object.
type CardValidationCreateParams struct {
	// The identifier of the Account from which to send the validation.
	AccountID string `json:"account_id"`
	// The Increase identifier for the Card Token that represents the card number
	// you're validating.
	CardTokenID string `json:"card_token_id"`
	// A four-digit code (MCC) identifying the type of business or service provided
	// by
	// the merchant.
	MerchantCategoryCode string `json:"merchant_category_code"`
	// The city where the merchant (typically your business) is located.
	MerchantCityName string `json:"merchant_city_name"`
	// The merchant name that will appear in the cardholder’s statement descriptor.
	// Typically your business name.
	MerchantName string `json:"merchant_name"`
	// The postal code for the merchant’s (typically your business’s) location.
	MerchantPostalCode string `json:"merchant_postal_code"`
	// The U.S. state where the merchant (typically your business) is located.
	MerchantState string `json:"merchant_state"`
	// The cardholder's first name.
	CardholderFirstName *string `json:"cardholder_first_name,omitempty"`
	// The cardholder's last name.
	CardholderLastName *string `json:"cardholder_last_name,omitempty"`
	// The cardholder's middle name.
	CardholderMiddleName *string `json:"cardholder_middle_name,omitempty"`
	// The postal code of the cardholder's address.
	CardholderPostalCode *string `json:"cardholder_postal_code,omitempty"`
	// The cardholder's street address.
	CardholderStreetAddress *string `json:"cardholder_street_address,omitempty"`
}

// CardValidationListParams models an Increase API object.
type CardValidationListParams struct {
	// Filter Card Validations to ones belonging to the specified Account.
	AccountID *string                            `json:"account_id,omitempty"`
	CreatedAt *CardValidationListParamsCreatedAt `json:"created_at,omitempty"`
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
	Limit  *int64                          `json:"limit,omitempty"`
	Status *CardValidationListParamsStatus `json:"status,omitempty"`
}

// CardValidationListParamsCreatedAt models an Increase API object.
type CardValidationListParamsCreatedAt struct {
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

// CardValidationListParamsStatus models an Increase API object.
type CardValidationListParamsStatus struct {
	// Filter Card Validations by status. For GET requests, this should be encoded
	// as a
	// comma-delimited string, such as `?in=one,two,three`.
	In []CardValidationListParamsStatusIn `json:"in,omitempty"`
}

// CardValidationAcceptanceCardVerificationValue2Result the result of the Card
// Verification Value 2 match.
type CardValidationAcceptanceCardVerificationValue2Result string

const (
	CardValidationAcceptanceCardVerificationValue2ResultMatch   CardValidationAcceptanceCardVerificationValue2Result = "match"
	CardValidationAcceptanceCardVerificationValue2ResultNoMatch CardValidationAcceptanceCardVerificationValue2Result = "no_match"
)

// IsKnown reports whether CardValidationAcceptanceCardVerificationValue2Result is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardValidationAcceptanceCardVerificationValue2Result) IsKnown() bool {
	switch r {
	case CardValidationAcceptanceCardVerificationValue2ResultMatch, CardValidationAcceptanceCardVerificationValue2ResultNoMatch:
		return true
	}
	return false
}

// CardValidationAcceptanceCardholderFirstNameResult the result of the
// cardholder first name match.
type CardValidationAcceptanceCardholderFirstNameResult string

const (
	CardValidationAcceptanceCardholderFirstNameResultMatch        CardValidationAcceptanceCardholderFirstNameResult = "match"
	CardValidationAcceptanceCardholderFirstNameResultNoMatch      CardValidationAcceptanceCardholderFirstNameResult = "no_match"
	CardValidationAcceptanceCardholderFirstNameResultPartialMatch CardValidationAcceptanceCardholderFirstNameResult = "partial_match"
)

// IsKnown reports whether CardValidationAcceptanceCardholderFirstNameResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardValidationAcceptanceCardholderFirstNameResult) IsKnown() bool {
	switch r {
	case CardValidationAcceptanceCardholderFirstNameResultMatch, CardValidationAcceptanceCardholderFirstNameResultNoMatch, CardValidationAcceptanceCardholderFirstNameResultPartialMatch:
		return true
	}
	return false
}

// CardValidationAcceptanceCardholderFullNameResult the result of the
// cardholder full name match.
type CardValidationAcceptanceCardholderFullNameResult string

const (
	CardValidationAcceptanceCardholderFullNameResultMatch        CardValidationAcceptanceCardholderFullNameResult = "match"
	CardValidationAcceptanceCardholderFullNameResultNoMatch      CardValidationAcceptanceCardholderFullNameResult = "no_match"
	CardValidationAcceptanceCardholderFullNameResultPartialMatch CardValidationAcceptanceCardholderFullNameResult = "partial_match"
)

// IsKnown reports whether CardValidationAcceptanceCardholderFullNameResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardValidationAcceptanceCardholderFullNameResult) IsKnown() bool {
	switch r {
	case CardValidationAcceptanceCardholderFullNameResultMatch, CardValidationAcceptanceCardholderFullNameResultNoMatch, CardValidationAcceptanceCardholderFullNameResultPartialMatch:
		return true
	}
	return false
}

// CardValidationAcceptanceCardholderLastNameResult the result of the
// cardholder last name match.
type CardValidationAcceptanceCardholderLastNameResult string

const (
	CardValidationAcceptanceCardholderLastNameResultMatch        CardValidationAcceptanceCardholderLastNameResult = "match"
	CardValidationAcceptanceCardholderLastNameResultNoMatch      CardValidationAcceptanceCardholderLastNameResult = "no_match"
	CardValidationAcceptanceCardholderLastNameResultPartialMatch CardValidationAcceptanceCardholderLastNameResult = "partial_match"
)

// IsKnown reports whether CardValidationAcceptanceCardholderLastNameResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardValidationAcceptanceCardholderLastNameResult) IsKnown() bool {
	switch r {
	case CardValidationAcceptanceCardholderLastNameResultMatch, CardValidationAcceptanceCardholderLastNameResultNoMatch, CardValidationAcceptanceCardholderLastNameResultPartialMatch:
		return true
	}
	return false
}

// CardValidationAcceptanceCardholderMiddleNameResult the result of the
// cardholder middle name match.
type CardValidationAcceptanceCardholderMiddleNameResult string

const (
	CardValidationAcceptanceCardholderMiddleNameResultMatch        CardValidationAcceptanceCardholderMiddleNameResult = "match"
	CardValidationAcceptanceCardholderMiddleNameResultNoMatch      CardValidationAcceptanceCardholderMiddleNameResult = "no_match"
	CardValidationAcceptanceCardholderMiddleNameResultPartialMatch CardValidationAcceptanceCardholderMiddleNameResult = "partial_match"
)

// IsKnown reports whether CardValidationAcceptanceCardholderMiddleNameResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardValidationAcceptanceCardholderMiddleNameResult) IsKnown() bool {
	switch r {
	case CardValidationAcceptanceCardholderMiddleNameResultMatch, CardValidationAcceptanceCardholderMiddleNameResultNoMatch, CardValidationAcceptanceCardholderMiddleNameResultPartialMatch:
		return true
	}
	return false
}

// CardValidationAcceptanceCardholderPostalCodeResult the result of the
// cardholder postal code match.
type CardValidationAcceptanceCardholderPostalCodeResult string

const (
	CardValidationAcceptanceCardholderPostalCodeResultMatch   CardValidationAcceptanceCardholderPostalCodeResult = "match"
	CardValidationAcceptanceCardholderPostalCodeResultNoMatch CardValidationAcceptanceCardholderPostalCodeResult = "no_match"
)

// IsKnown reports whether CardValidationAcceptanceCardholderPostalCodeResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardValidationAcceptanceCardholderPostalCodeResult) IsKnown() bool {
	switch r {
	case CardValidationAcceptanceCardholderPostalCodeResultMatch, CardValidationAcceptanceCardholderPostalCodeResultNoMatch:
		return true
	}
	return false
}

// CardValidationAcceptanceCardholderStreetAddressResult the result of the
// cardholder street address match.
type CardValidationAcceptanceCardholderStreetAddressResult string

const (
	CardValidationAcceptanceCardholderStreetAddressResultMatch   CardValidationAcceptanceCardholderStreetAddressResult = "match"
	CardValidationAcceptanceCardholderStreetAddressResultNoMatch CardValidationAcceptanceCardholderStreetAddressResult = "no_match"
)

// IsKnown reports whether CardValidationAcceptanceCardholderStreetAddressResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardValidationAcceptanceCardholderStreetAddressResult) IsKnown() bool {
	switch r {
	case CardValidationAcceptanceCardholderStreetAddressResultMatch, CardValidationAcceptanceCardholderStreetAddressResultNoMatch:
		return true
	}
	return false
}

// CardValidationCreatedByCategory the type of object that created this
// transfer.
type CardValidationCreatedByCategory string

const (
	CardValidationCreatedByCategoryAPIKey           CardValidationCreatedByCategory = "api_key"
	CardValidationCreatedByCategoryOAuthApplication CardValidationCreatedByCategory = "oauth_application"
	CardValidationCreatedByCategoryUser             CardValidationCreatedByCategory = "user"
)

// IsKnown reports whether CardValidationCreatedByCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardValidationCreatedByCategory) IsKnown() bool {
	switch r {
	case CardValidationCreatedByCategoryAPIKey, CardValidationCreatedByCategoryOAuthApplication, CardValidationCreatedByCategoryUser:
		return true
	}
	return false
}

// CardValidationDeclineReason the reason why the validation was declined.
type CardValidationDeclineReason string

const (
	CardValidationDeclineReasonDoNotHonor                                              CardValidationDeclineReason = "do_not_honor"
	CardValidationDeclineReasonActivityCountLimitExceeded                              CardValidationDeclineReason = "activity_count_limit_exceeded"
	CardValidationDeclineReasonReferToCardIssuer                                       CardValidationDeclineReason = "refer_to_card_issuer"
	CardValidationDeclineReasonReferToCardIssuerSpecialCondition                       CardValidationDeclineReason = "refer_to_card_issuer_special_condition"
	CardValidationDeclineReasonInvalidMerchant                                         CardValidationDeclineReason = "invalid_merchant"
	CardValidationDeclineReasonPickUpCard                                              CardValidationDeclineReason = "pick_up_card"
	CardValidationDeclineReasonError                                                   CardValidationDeclineReason = "error"
	CardValidationDeclineReasonPickUpCardSpecial                                       CardValidationDeclineReason = "pick_up_card_special"
	CardValidationDeclineReasonInvalidTransaction                                      CardValidationDeclineReason = "invalid_transaction"
	CardValidationDeclineReasonInvalidAmount                                           CardValidationDeclineReason = "invalid_amount"
	CardValidationDeclineReasonInvalidAccountNumber                                    CardValidationDeclineReason = "invalid_account_number"
	CardValidationDeclineReasonNoSuchIssuer                                            CardValidationDeclineReason = "no_such_issuer"
	CardValidationDeclineReasonReEnterTransaction                                      CardValidationDeclineReason = "re_enter_transaction"
	CardValidationDeclineReasonNoCreditAccount                                         CardValidationDeclineReason = "no_credit_account"
	CardValidationDeclineReasonPickUpCardLost                                          CardValidationDeclineReason = "pick_up_card_lost"
	CardValidationDeclineReasonPickUpCardStolen                                        CardValidationDeclineReason = "pick_up_card_stolen"
	CardValidationDeclineReasonClosedAccount                                           CardValidationDeclineReason = "closed_account"
	CardValidationDeclineReasonInsufficientFunds                                       CardValidationDeclineReason = "insufficient_funds"
	CardValidationDeclineReasonNoCheckingAccount                                       CardValidationDeclineReason = "no_checking_account"
	CardValidationDeclineReasonNoSavingsAccount                                        CardValidationDeclineReason = "no_savings_account"
	CardValidationDeclineReasonExpiredCard                                             CardValidationDeclineReason = "expired_card"
	CardValidationDeclineReasonTransactionNotPermittedToCardholder                     CardValidationDeclineReason = "transaction_not_permitted_to_cardholder"
	CardValidationDeclineReasonTransactionNotAllowedAtTerminal                         CardValidationDeclineReason = "transaction_not_allowed_at_terminal"
	CardValidationDeclineReasonTransactionNotSupportedOrBlockedByIssuer                CardValidationDeclineReason = "transaction_not_supported_or_blocked_by_issuer"
	CardValidationDeclineReasonSuspectedFraud                                          CardValidationDeclineReason = "suspected_fraud"
	CardValidationDeclineReasonActivityAmountLimitExceeded                             CardValidationDeclineReason = "activity_amount_limit_exceeded"
	CardValidationDeclineReasonRestrictedCard                                          CardValidationDeclineReason = "restricted_card"
	CardValidationDeclineReasonSecurityViolation                                       CardValidationDeclineReason = "security_violation"
	CardValidationDeclineReasonTransactionDoesNotFulfillAntiMoneyLaunderingRequirement CardValidationDeclineReason = "transaction_does_not_fulfill_anti_money_laundering_requirement"
	CardValidationDeclineReasonBlockedByCardholder                                     CardValidationDeclineReason = "blocked_by_cardholder"
	CardValidationDeclineReasonBlockedFirstUse                                         CardValidationDeclineReason = "blocked_first_use"
	CardValidationDeclineReasonCreditIssuerUnavailable                                 CardValidationDeclineReason = "credit_issuer_unavailable"
	CardValidationDeclineReasonNegativeCardVerificationValueResults                    CardValidationDeclineReason = "negative_card_verification_value_results"
	CardValidationDeclineReasonIssuerUnavailable                                       CardValidationDeclineReason = "issuer_unavailable"
	CardValidationDeclineReasonFinancialInstitutionCannotBeFound                       CardValidationDeclineReason = "financial_institution_cannot_be_found"
	CardValidationDeclineReasonTransactionCannotBeCompleted                            CardValidationDeclineReason = "transaction_cannot_be_completed"
	CardValidationDeclineReasonDuplicateTransaction                                    CardValidationDeclineReason = "duplicate_transaction"
	CardValidationDeclineReasonSystemMalfunction                                       CardValidationDeclineReason = "system_malfunction"
	CardValidationDeclineReasonAdditionalCustomerAuthenticationRequired                CardValidationDeclineReason = "additional_customer_authentication_required"
	CardValidationDeclineReasonSurchargeAmountNotPermitted                             CardValidationDeclineReason = "surcharge_amount_not_permitted"
	CardValidationDeclineReasonDeclineForCvv2Failure                                   CardValidationDeclineReason = "decline_for_cvv2_failure"
	CardValidationDeclineReasonStopPaymentOrder                                        CardValidationDeclineReason = "stop_payment_order"
	CardValidationDeclineReasonRevocationOfAuthorizationOrder                          CardValidationDeclineReason = "revocation_of_authorization_order"
	CardValidationDeclineReasonRevocationOfAllAuthorizationsOrder                      CardValidationDeclineReason = "revocation_of_all_authorizations_order"
	CardValidationDeclineReasonUnableToLocateRecord                                    CardValidationDeclineReason = "unable_to_locate_record"
	CardValidationDeclineReasonFileIsTemporarilyUnavailable                            CardValidationDeclineReason = "file_is_temporarily_unavailable"
	CardValidationDeclineReasonIncorrectPin                                            CardValidationDeclineReason = "incorrect_pin"
	CardValidationDeclineReasonAllowableNumberOfPinEntryTriesExceeded                  CardValidationDeclineReason = "allowable_number_of_pin_entry_tries_exceeded"
	CardValidationDeclineReasonUnableToLocatePreviousMessage                           CardValidationDeclineReason = "unable_to_locate_previous_message"
	CardValidationDeclineReasonPinErrorFound                                           CardValidationDeclineReason = "pin_error_found"
	CardValidationDeclineReasonCannotVerifyPin                                         CardValidationDeclineReason = "cannot_verify_pin"
	CardValidationDeclineReasonVerificationDataFailed                                  CardValidationDeclineReason = "verification_data_failed"
	CardValidationDeclineReasonSurchargeAmountNotSupportedByDebitNetworkIssuer         CardValidationDeclineReason = "surcharge_amount_not_supported_by_debit_network_issuer"
	CardValidationDeclineReasonCashServiceNotAvailable                                 CardValidationDeclineReason = "cash_service_not_available"
	CardValidationDeclineReasonCashbackRequestExceedsIssuerLimit                       CardValidationDeclineReason = "cashback_request_exceeds_issuer_limit"
	CardValidationDeclineReasonTransactionAmountExceedsPreAuthorizedApprovalAmount     CardValidationDeclineReason = "transaction_amount_exceeds_pre_authorized_approval_amount"
	CardValidationDeclineReasonTransactionDoesNotQualifyForVisaPin                     CardValidationDeclineReason = "transaction_does_not_qualify_for_visa_pin"
	CardValidationDeclineReasonOfflineDeclined                                         CardValidationDeclineReason = "offline_declined"
	CardValidationDeclineReasonUnableToGoOnline                                        CardValidationDeclineReason = "unable_to_go_online"
	CardValidationDeclineReasonValidAccountButAmountNotSupported                       CardValidationDeclineReason = "valid_account_but_amount_not_supported"
	CardValidationDeclineReasonInvalidUseOfMerchantCategoryCodeCorrectAndReattempt     CardValidationDeclineReason = "invalid_use_of_merchant_category_code_correct_and_reattempt"
	CardValidationDeclineReasonCardAuthenticationFailed                                CardValidationDeclineReason = "card_authentication_failed"
)

// IsKnown reports whether CardValidationDeclineReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardValidationDeclineReason) IsKnown() bool {
	switch r {
	case CardValidationDeclineReasonDoNotHonor, CardValidationDeclineReasonActivityCountLimitExceeded, CardValidationDeclineReasonReferToCardIssuer, CardValidationDeclineReasonReferToCardIssuerSpecialCondition, CardValidationDeclineReasonInvalidMerchant, CardValidationDeclineReasonPickUpCard, CardValidationDeclineReasonError, CardValidationDeclineReasonPickUpCardSpecial, CardValidationDeclineReasonInvalidTransaction, CardValidationDeclineReasonInvalidAmount, CardValidationDeclineReasonInvalidAccountNumber, CardValidationDeclineReasonNoSuchIssuer, CardValidationDeclineReasonReEnterTransaction, CardValidationDeclineReasonNoCreditAccount, CardValidationDeclineReasonPickUpCardLost, CardValidationDeclineReasonPickUpCardStolen, CardValidationDeclineReasonClosedAccount, CardValidationDeclineReasonInsufficientFunds, CardValidationDeclineReasonNoCheckingAccount, CardValidationDeclineReasonNoSavingsAccount, CardValidationDeclineReasonExpiredCard, CardValidationDeclineReasonTransactionNotPermittedToCardholder, CardValidationDeclineReasonTransactionNotAllowedAtTerminal, CardValidationDeclineReasonTransactionNotSupportedOrBlockedByIssuer, CardValidationDeclineReasonSuspectedFraud, CardValidationDeclineReasonActivityAmountLimitExceeded, CardValidationDeclineReasonRestrictedCard, CardValidationDeclineReasonSecurityViolation, CardValidationDeclineReasonTransactionDoesNotFulfillAntiMoneyLaunderingRequirement, CardValidationDeclineReasonBlockedByCardholder, CardValidationDeclineReasonBlockedFirstUse, CardValidationDeclineReasonCreditIssuerUnavailable, CardValidationDeclineReasonNegativeCardVerificationValueResults, CardValidationDeclineReasonIssuerUnavailable, CardValidationDeclineReasonFinancialInstitutionCannotBeFound, CardValidationDeclineReasonTransactionCannotBeCompleted, CardValidationDeclineReasonDuplicateTransaction, CardValidationDeclineReasonSystemMalfunction, CardValidationDeclineReasonAdditionalCustomerAuthenticationRequired, CardValidationDeclineReasonSurchargeAmountNotPermitted, CardValidationDeclineReasonDeclineForCvv2Failure, CardValidationDeclineReasonStopPaymentOrder, CardValidationDeclineReasonRevocationOfAuthorizationOrder, CardValidationDeclineReasonRevocationOfAllAuthorizationsOrder, CardValidationDeclineReasonUnableToLocateRecord, CardValidationDeclineReasonFileIsTemporarilyUnavailable, CardValidationDeclineReasonIncorrectPin, CardValidationDeclineReasonAllowableNumberOfPinEntryTriesExceeded, CardValidationDeclineReasonUnableToLocatePreviousMessage, CardValidationDeclineReasonPinErrorFound, CardValidationDeclineReasonCannotVerifyPin, CardValidationDeclineReasonVerificationDataFailed, CardValidationDeclineReasonSurchargeAmountNotSupportedByDebitNetworkIssuer, CardValidationDeclineReasonCashServiceNotAvailable, CardValidationDeclineReasonCashbackRequestExceedsIssuerLimit, CardValidationDeclineReasonTransactionAmountExceedsPreAuthorizedApprovalAmount, CardValidationDeclineReasonTransactionDoesNotQualifyForVisaPin, CardValidationDeclineReasonOfflineDeclined, CardValidationDeclineReasonUnableToGoOnline, CardValidationDeclineReasonValidAccountButAmountNotSupported, CardValidationDeclineReasonInvalidUseOfMerchantCategoryCodeCorrectAndReattempt, CardValidationDeclineReasonCardAuthenticationFailed:
		return true
	}
	return false
}

// CardValidationRoute the card network route used for the validation.
type CardValidationRoute string

const (
	CardValidationRouteVisa       CardValidationRoute = "visa"
	CardValidationRouteMastercard CardValidationRoute = "mastercard"
	CardValidationRoutePulse      CardValidationRoute = "pulse"
)

// IsKnown reports whether CardValidationRoute is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardValidationRoute) IsKnown() bool {
	switch r {
	case CardValidationRouteVisa, CardValidationRouteMastercard, CardValidationRoutePulse:
		return true
	}
	return false
}

// CardValidationStatus the lifecycle status of the validation.
type CardValidationStatus string

const (
	CardValidationStatusRequiresAttention CardValidationStatus = "requires_attention"
	CardValidationStatusPendingSubmission CardValidationStatus = "pending_submission"
	CardValidationStatusSubmitted         CardValidationStatus = "submitted"
	CardValidationStatusComplete          CardValidationStatus = "complete"
	CardValidationStatusDeclined          CardValidationStatus = "declined"
)

// IsKnown reports whether CardValidationStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardValidationStatus) IsKnown() bool {
	switch r {
	case CardValidationStatusRequiresAttention, CardValidationStatusPendingSubmission, CardValidationStatusSubmitted, CardValidationStatusComplete, CardValidationStatusDeclined:
		return true
	}
	return false
}

// CardValidationType A constant representing the object's type. For this
// resource it will always be
// `card_validation`.
type CardValidationType string

const (
	CardValidationTypeCardValidation CardValidationType = "card_validation"
)

// IsKnown reports whether CardValidationType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardValidationType) IsKnown() bool {
	return r == CardValidationTypeCardValidation
}

// CardValidationListParamsStatusIn models an Increase API object.
type CardValidationListParamsStatusIn string

const (
	CardValidationListParamsStatusInRequiresAttention CardValidationListParamsStatusIn = "requires_attention"
	CardValidationListParamsStatusInPendingSubmission CardValidationListParamsStatusIn = "pending_submission"
	CardValidationListParamsStatusInSubmitted         CardValidationListParamsStatusIn = "submitted"
	CardValidationListParamsStatusInComplete          CardValidationListParamsStatusIn = "complete"
	CardValidationListParamsStatusInDeclined          CardValidationListParamsStatusIn = "declined"
)

// IsKnown reports whether CardValidationListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardValidationListParamsStatusIn) IsKnown() bool {
	switch r {
	case CardValidationListParamsStatusInRequiresAttention, CardValidationListParamsStatusInPendingSubmission, CardValidationListParamsStatusInSubmitted, CardValidationListParamsStatusInComplete, CardValidationListParamsStatusInDeclined:
		return true
	}
	return false
}
