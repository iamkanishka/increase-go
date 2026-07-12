// This file models Increase API resources and requests for the
// SimulationCardTokenService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// SimulationCardTokenCreateParams models an Increase API object.
type SimulationCardTokenCreateParams struct {
	// The capabilities of the outbound card token.
	Capabilities []SimulationCardTokenCreateParamsCapability `json:"capabilities,omitempty"`
	// The expiration date of the card.
	Expiration *time.Time `json:"expiration,omitempty"`
	// The last 4 digits of the card number.
	Last4 *string `json:"last4,omitempty"`
	// The outcome to simulate for card push transfers using this token.
	Outcome *SimulationCardTokenCreateParamsOutcome `json:"outcome,omitempty"`
	// The prefix of the card number, usually the first 8 digits.
	Prefix *string `json:"prefix,omitempty"`
	// The total length of the card number, including prefix and last4.
	PrimaryAccountNumberLength *int64 `json:"primary_account_number_length,omitempty"`
}

// SimulationCardTokenCreateParamsCapability models an Increase API object.
type SimulationCardTokenCreateParamsCapability struct {
	// The cross-border push transfers capability.
	CrossBorderPushTransfers SimulationCardTokenCreateParamsCapabilitiesCrossBorderPushTransfers `json:"cross_border_push_transfers"`
	// The domestic push transfers capability.
	DomesticPushTransfers SimulationCardTokenCreateParamsCapabilitiesDomesticPushTransfers `json:"domestic_push_transfers"`
	// The route of the capability.
	Route SimulationCardTokenCreateParamsCapabilitiesRoute `json:"route"`
}

// SimulationCardTokenCreateParamsOutcome the outcome to simulate for card push
// transfers using this token.
type SimulationCardTokenCreateParamsOutcome struct {
	// Whether card push transfers or validations will be approved or declined.
	Result SimulationCardTokenCreateParamsOutcomeResult `json:"result"`
	// If the result is declined, the details of the decline.
	Decline *SimulationCardTokenCreateParamsOutcomeDecline `json:"decline,omitempty"`
}

// SimulationCardTokenCreateParamsOutcomeDecline if the result is declined, the
// details of the decline.
type SimulationCardTokenCreateParamsOutcomeDecline struct {
	// The reason for the decline.
	Reason *SimulationCardTokenCreateParamsOutcomeDeclineReason `json:"reason,omitempty"`
}

// SimulationCardTokenCreateParamsCapabilitiesCrossBorderPushTransfers the
// cross-border push transfers capability.
type SimulationCardTokenCreateParamsCapabilitiesCrossBorderPushTransfers string

const (
	SimulationCardTokenCreateParamsCapabilitiesCrossBorderPushTransfersSupported    SimulationCardTokenCreateParamsCapabilitiesCrossBorderPushTransfers = "supported"
	SimulationCardTokenCreateParamsCapabilitiesCrossBorderPushTransfersNotSupported SimulationCardTokenCreateParamsCapabilitiesCrossBorderPushTransfers = "not_supported"
)

// IsKnown reports whether SimulationCardTokenCreateParamsCapabilitiesCrossBorderPushTransfers is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationCardTokenCreateParamsCapabilitiesCrossBorderPushTransfers) IsKnown() bool {
	switch r {
	case SimulationCardTokenCreateParamsCapabilitiesCrossBorderPushTransfersSupported, SimulationCardTokenCreateParamsCapabilitiesCrossBorderPushTransfersNotSupported:
		return true
	}
	return false
}

// SimulationCardTokenCreateParamsCapabilitiesDomesticPushTransfers the
// domestic push transfers capability.
type SimulationCardTokenCreateParamsCapabilitiesDomesticPushTransfers string

const (
	SimulationCardTokenCreateParamsCapabilitiesDomesticPushTransfersSupported    SimulationCardTokenCreateParamsCapabilitiesDomesticPushTransfers = "supported"
	SimulationCardTokenCreateParamsCapabilitiesDomesticPushTransfersNotSupported SimulationCardTokenCreateParamsCapabilitiesDomesticPushTransfers = "not_supported"
)

// IsKnown reports whether SimulationCardTokenCreateParamsCapabilitiesDomesticPushTransfers is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationCardTokenCreateParamsCapabilitiesDomesticPushTransfers) IsKnown() bool {
	switch r {
	case SimulationCardTokenCreateParamsCapabilitiesDomesticPushTransfersSupported, SimulationCardTokenCreateParamsCapabilitiesDomesticPushTransfersNotSupported:
		return true
	}
	return false
}

// SimulationCardTokenCreateParamsCapabilitiesRoute the route of the
// capability.
type SimulationCardTokenCreateParamsCapabilitiesRoute string

const (
	SimulationCardTokenCreateParamsCapabilitiesRouteVisa       SimulationCardTokenCreateParamsCapabilitiesRoute = "visa"
	SimulationCardTokenCreateParamsCapabilitiesRouteMastercard SimulationCardTokenCreateParamsCapabilitiesRoute = "mastercard"
	SimulationCardTokenCreateParamsCapabilitiesRoutePulse      SimulationCardTokenCreateParamsCapabilitiesRoute = "pulse"
)

// IsKnown reports whether SimulationCardTokenCreateParamsCapabilitiesRoute is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationCardTokenCreateParamsCapabilitiesRoute) IsKnown() bool {
	switch r {
	case SimulationCardTokenCreateParamsCapabilitiesRouteVisa, SimulationCardTokenCreateParamsCapabilitiesRouteMastercard, SimulationCardTokenCreateParamsCapabilitiesRoutePulse:
		return true
	}
	return false
}

// SimulationCardTokenCreateParamsOutcomeResult whether card push transfers or
// validations will be approved or declined.
type SimulationCardTokenCreateParamsOutcomeResult string

const (
	SimulationCardTokenCreateParamsOutcomeResultApprove SimulationCardTokenCreateParamsOutcomeResult = "approve"
	SimulationCardTokenCreateParamsOutcomeResultDecline SimulationCardTokenCreateParamsOutcomeResult = "decline"
)

// IsKnown reports whether SimulationCardTokenCreateParamsOutcomeResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationCardTokenCreateParamsOutcomeResult) IsKnown() bool {
	switch r {
	case SimulationCardTokenCreateParamsOutcomeResultApprove, SimulationCardTokenCreateParamsOutcomeResultDecline:
		return true
	}
	return false
}

// SimulationCardTokenCreateParamsOutcomeDeclineReason the reason for the
// decline.
type SimulationCardTokenCreateParamsOutcomeDeclineReason string

const (
	SimulationCardTokenCreateParamsOutcomeDeclineReasonDoNotHonor                                              SimulationCardTokenCreateParamsOutcomeDeclineReason = "do_not_honor"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonActivityCountLimitExceeded                              SimulationCardTokenCreateParamsOutcomeDeclineReason = "activity_count_limit_exceeded"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonReferToCardIssuer                                       SimulationCardTokenCreateParamsOutcomeDeclineReason = "refer_to_card_issuer"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonReferToCardIssuerSpecialCondition                       SimulationCardTokenCreateParamsOutcomeDeclineReason = "refer_to_card_issuer_special_condition"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonInvalidMerchant                                         SimulationCardTokenCreateParamsOutcomeDeclineReason = "invalid_merchant"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonPickUpCard                                              SimulationCardTokenCreateParamsOutcomeDeclineReason = "pick_up_card"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonError                                                   SimulationCardTokenCreateParamsOutcomeDeclineReason = "error"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonPickUpCardSpecial                                       SimulationCardTokenCreateParamsOutcomeDeclineReason = "pick_up_card_special"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonInvalidTransaction                                      SimulationCardTokenCreateParamsOutcomeDeclineReason = "invalid_transaction"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonInvalidAmount                                           SimulationCardTokenCreateParamsOutcomeDeclineReason = "invalid_amount"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonInvalidAccountNumber                                    SimulationCardTokenCreateParamsOutcomeDeclineReason = "invalid_account_number"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonNoSuchIssuer                                            SimulationCardTokenCreateParamsOutcomeDeclineReason = "no_such_issuer"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonReEnterTransaction                                      SimulationCardTokenCreateParamsOutcomeDeclineReason = "re_enter_transaction"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonNoCreditAccount                                         SimulationCardTokenCreateParamsOutcomeDeclineReason = "no_credit_account"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonPickUpCardLost                                          SimulationCardTokenCreateParamsOutcomeDeclineReason = "pick_up_card_lost"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonPickUpCardStolen                                        SimulationCardTokenCreateParamsOutcomeDeclineReason = "pick_up_card_stolen"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonClosedAccount                                           SimulationCardTokenCreateParamsOutcomeDeclineReason = "closed_account"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonInsufficientFunds                                       SimulationCardTokenCreateParamsOutcomeDeclineReason = "insufficient_funds"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonNoCheckingAccount                                       SimulationCardTokenCreateParamsOutcomeDeclineReason = "no_checking_account"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonNoSavingsAccount                                        SimulationCardTokenCreateParamsOutcomeDeclineReason = "no_savings_account"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonExpiredCard                                             SimulationCardTokenCreateParamsOutcomeDeclineReason = "expired_card"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonTransactionNotPermittedToCardholder                     SimulationCardTokenCreateParamsOutcomeDeclineReason = "transaction_not_permitted_to_cardholder"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonTransactionNotAllowedAtTerminal                         SimulationCardTokenCreateParamsOutcomeDeclineReason = "transaction_not_allowed_at_terminal"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonTransactionNotSupportedOrBlockedByIssuer                SimulationCardTokenCreateParamsOutcomeDeclineReason = "transaction_not_supported_or_blocked_by_issuer"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonSuspectedFraud                                          SimulationCardTokenCreateParamsOutcomeDeclineReason = "suspected_fraud"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonActivityAmountLimitExceeded                             SimulationCardTokenCreateParamsOutcomeDeclineReason = "activity_amount_limit_exceeded"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonRestrictedCard                                          SimulationCardTokenCreateParamsOutcomeDeclineReason = "restricted_card"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonSecurityViolation                                       SimulationCardTokenCreateParamsOutcomeDeclineReason = "security_violation"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonTransactionDoesNotFulfillAntiMoneyLaunderingRequirement SimulationCardTokenCreateParamsOutcomeDeclineReason = "transaction_does_not_fulfill_anti_money_laundering_requirement"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonBlockedByCardholder                                     SimulationCardTokenCreateParamsOutcomeDeclineReason = "blocked_by_cardholder"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonBlockedFirstUse                                         SimulationCardTokenCreateParamsOutcomeDeclineReason = "blocked_first_use"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonCreditIssuerUnavailable                                 SimulationCardTokenCreateParamsOutcomeDeclineReason = "credit_issuer_unavailable"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonNegativeCardVerificationValueResults                    SimulationCardTokenCreateParamsOutcomeDeclineReason = "negative_card_verification_value_results"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonIssuerUnavailable                                       SimulationCardTokenCreateParamsOutcomeDeclineReason = "issuer_unavailable"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonFinancialInstitutionCannotBeFound                       SimulationCardTokenCreateParamsOutcomeDeclineReason = "financial_institution_cannot_be_found"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonTransactionCannotBeCompleted                            SimulationCardTokenCreateParamsOutcomeDeclineReason = "transaction_cannot_be_completed"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonDuplicateTransaction                                    SimulationCardTokenCreateParamsOutcomeDeclineReason = "duplicate_transaction"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonSystemMalfunction                                       SimulationCardTokenCreateParamsOutcomeDeclineReason = "system_malfunction"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonAdditionalCustomerAuthenticationRequired                SimulationCardTokenCreateParamsOutcomeDeclineReason = "additional_customer_authentication_required"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonSurchargeAmountNotPermitted                             SimulationCardTokenCreateParamsOutcomeDeclineReason = "surcharge_amount_not_permitted"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonDeclineForCvv2Failure                                   SimulationCardTokenCreateParamsOutcomeDeclineReason = "decline_for_cvv2_failure"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonStopPaymentOrder                                        SimulationCardTokenCreateParamsOutcomeDeclineReason = "stop_payment_order"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonRevocationOfAuthorizationOrder                          SimulationCardTokenCreateParamsOutcomeDeclineReason = "revocation_of_authorization_order"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonRevocationOfAllAuthorizationsOrder                      SimulationCardTokenCreateParamsOutcomeDeclineReason = "revocation_of_all_authorizations_order"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonUnableToLocateRecord                                    SimulationCardTokenCreateParamsOutcomeDeclineReason = "unable_to_locate_record"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonFileIsTemporarilyUnavailable                            SimulationCardTokenCreateParamsOutcomeDeclineReason = "file_is_temporarily_unavailable"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonIncorrectPin                                            SimulationCardTokenCreateParamsOutcomeDeclineReason = "incorrect_pin"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonAllowableNumberOfPinEntryTriesExceeded                  SimulationCardTokenCreateParamsOutcomeDeclineReason = "allowable_number_of_pin_entry_tries_exceeded"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonUnableToLocatePreviousMessage                           SimulationCardTokenCreateParamsOutcomeDeclineReason = "unable_to_locate_previous_message"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonPinErrorFound                                           SimulationCardTokenCreateParamsOutcomeDeclineReason = "pin_error_found"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonCannotVerifyPin                                         SimulationCardTokenCreateParamsOutcomeDeclineReason = "cannot_verify_pin"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonVerificationDataFailed                                  SimulationCardTokenCreateParamsOutcomeDeclineReason = "verification_data_failed"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonSurchargeAmountNotSupportedByDebitNetworkIssuer         SimulationCardTokenCreateParamsOutcomeDeclineReason = "surcharge_amount_not_supported_by_debit_network_issuer"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonCashServiceNotAvailable                                 SimulationCardTokenCreateParamsOutcomeDeclineReason = "cash_service_not_available"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonCashbackRequestExceedsIssuerLimit                       SimulationCardTokenCreateParamsOutcomeDeclineReason = "cashback_request_exceeds_issuer_limit"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonTransactionAmountExceedsPreAuthorizedApprovalAmount     SimulationCardTokenCreateParamsOutcomeDeclineReason = "transaction_amount_exceeds_pre_authorized_approval_amount"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonTransactionDoesNotQualifyForVisaPin                     SimulationCardTokenCreateParamsOutcomeDeclineReason = "transaction_does_not_qualify_for_visa_pin"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonOfflineDeclined                                         SimulationCardTokenCreateParamsOutcomeDeclineReason = "offline_declined"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonUnableToGoOnline                                        SimulationCardTokenCreateParamsOutcomeDeclineReason = "unable_to_go_online"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonValidAccountButAmountNotSupported                       SimulationCardTokenCreateParamsOutcomeDeclineReason = "valid_account_but_amount_not_supported"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonInvalidUseOfMerchantCategoryCodeCorrectAndReattempt     SimulationCardTokenCreateParamsOutcomeDeclineReason = "invalid_use_of_merchant_category_code_correct_and_reattempt"
	SimulationCardTokenCreateParamsOutcomeDeclineReasonCardAuthenticationFailed                                SimulationCardTokenCreateParamsOutcomeDeclineReason = "card_authentication_failed"
)

// IsKnown reports whether SimulationCardTokenCreateParamsOutcomeDeclineReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r SimulationCardTokenCreateParamsOutcomeDeclineReason) IsKnown() bool {
	switch r {
	case SimulationCardTokenCreateParamsOutcomeDeclineReasonDoNotHonor, SimulationCardTokenCreateParamsOutcomeDeclineReasonActivityCountLimitExceeded, SimulationCardTokenCreateParamsOutcomeDeclineReasonReferToCardIssuer, SimulationCardTokenCreateParamsOutcomeDeclineReasonReferToCardIssuerSpecialCondition, SimulationCardTokenCreateParamsOutcomeDeclineReasonInvalidMerchant, SimulationCardTokenCreateParamsOutcomeDeclineReasonPickUpCard, SimulationCardTokenCreateParamsOutcomeDeclineReasonError, SimulationCardTokenCreateParamsOutcomeDeclineReasonPickUpCardSpecial, SimulationCardTokenCreateParamsOutcomeDeclineReasonInvalidTransaction, SimulationCardTokenCreateParamsOutcomeDeclineReasonInvalidAmount, SimulationCardTokenCreateParamsOutcomeDeclineReasonInvalidAccountNumber, SimulationCardTokenCreateParamsOutcomeDeclineReasonNoSuchIssuer, SimulationCardTokenCreateParamsOutcomeDeclineReasonReEnterTransaction, SimulationCardTokenCreateParamsOutcomeDeclineReasonNoCreditAccount, SimulationCardTokenCreateParamsOutcomeDeclineReasonPickUpCardLost, SimulationCardTokenCreateParamsOutcomeDeclineReasonPickUpCardStolen, SimulationCardTokenCreateParamsOutcomeDeclineReasonClosedAccount, SimulationCardTokenCreateParamsOutcomeDeclineReasonInsufficientFunds, SimulationCardTokenCreateParamsOutcomeDeclineReasonNoCheckingAccount, SimulationCardTokenCreateParamsOutcomeDeclineReasonNoSavingsAccount, SimulationCardTokenCreateParamsOutcomeDeclineReasonExpiredCard, SimulationCardTokenCreateParamsOutcomeDeclineReasonTransactionNotPermittedToCardholder, SimulationCardTokenCreateParamsOutcomeDeclineReasonTransactionNotAllowedAtTerminal, SimulationCardTokenCreateParamsOutcomeDeclineReasonTransactionNotSupportedOrBlockedByIssuer, SimulationCardTokenCreateParamsOutcomeDeclineReasonSuspectedFraud, SimulationCardTokenCreateParamsOutcomeDeclineReasonActivityAmountLimitExceeded, SimulationCardTokenCreateParamsOutcomeDeclineReasonRestrictedCard, SimulationCardTokenCreateParamsOutcomeDeclineReasonSecurityViolation, SimulationCardTokenCreateParamsOutcomeDeclineReasonTransactionDoesNotFulfillAntiMoneyLaunderingRequirement, SimulationCardTokenCreateParamsOutcomeDeclineReasonBlockedByCardholder, SimulationCardTokenCreateParamsOutcomeDeclineReasonBlockedFirstUse, SimulationCardTokenCreateParamsOutcomeDeclineReasonCreditIssuerUnavailable, SimulationCardTokenCreateParamsOutcomeDeclineReasonNegativeCardVerificationValueResults, SimulationCardTokenCreateParamsOutcomeDeclineReasonIssuerUnavailable, SimulationCardTokenCreateParamsOutcomeDeclineReasonFinancialInstitutionCannotBeFound, SimulationCardTokenCreateParamsOutcomeDeclineReasonTransactionCannotBeCompleted, SimulationCardTokenCreateParamsOutcomeDeclineReasonDuplicateTransaction, SimulationCardTokenCreateParamsOutcomeDeclineReasonSystemMalfunction, SimulationCardTokenCreateParamsOutcomeDeclineReasonAdditionalCustomerAuthenticationRequired, SimulationCardTokenCreateParamsOutcomeDeclineReasonSurchargeAmountNotPermitted, SimulationCardTokenCreateParamsOutcomeDeclineReasonDeclineForCvv2Failure, SimulationCardTokenCreateParamsOutcomeDeclineReasonStopPaymentOrder, SimulationCardTokenCreateParamsOutcomeDeclineReasonRevocationOfAuthorizationOrder, SimulationCardTokenCreateParamsOutcomeDeclineReasonRevocationOfAllAuthorizationsOrder, SimulationCardTokenCreateParamsOutcomeDeclineReasonUnableToLocateRecord, SimulationCardTokenCreateParamsOutcomeDeclineReasonFileIsTemporarilyUnavailable, SimulationCardTokenCreateParamsOutcomeDeclineReasonIncorrectPin, SimulationCardTokenCreateParamsOutcomeDeclineReasonAllowableNumberOfPinEntryTriesExceeded, SimulationCardTokenCreateParamsOutcomeDeclineReasonUnableToLocatePreviousMessage, SimulationCardTokenCreateParamsOutcomeDeclineReasonPinErrorFound, SimulationCardTokenCreateParamsOutcomeDeclineReasonCannotVerifyPin, SimulationCardTokenCreateParamsOutcomeDeclineReasonVerificationDataFailed, SimulationCardTokenCreateParamsOutcomeDeclineReasonSurchargeAmountNotSupportedByDebitNetworkIssuer, SimulationCardTokenCreateParamsOutcomeDeclineReasonCashServiceNotAvailable, SimulationCardTokenCreateParamsOutcomeDeclineReasonCashbackRequestExceedsIssuerLimit, SimulationCardTokenCreateParamsOutcomeDeclineReasonTransactionAmountExceedsPreAuthorizedApprovalAmount, SimulationCardTokenCreateParamsOutcomeDeclineReasonTransactionDoesNotQualifyForVisaPin, SimulationCardTokenCreateParamsOutcomeDeclineReasonOfflineDeclined, SimulationCardTokenCreateParamsOutcomeDeclineReasonUnableToGoOnline, SimulationCardTokenCreateParamsOutcomeDeclineReasonValidAccountButAmountNotSupported, SimulationCardTokenCreateParamsOutcomeDeclineReasonInvalidUseOfMerchantCategoryCodeCorrectAndReattempt, SimulationCardTokenCreateParamsOutcomeDeclineReasonCardAuthenticationFailed:
		return true
	}
	return false
}
