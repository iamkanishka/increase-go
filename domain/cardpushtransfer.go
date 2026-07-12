// This file models Increase API resources and requests for the
// CardPushTransferService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// CardPushTransfer card Push Transfers send funds to a recipient's payment
// card in real-time.
type CardPushTransfer struct {
	// The Card Push Transfer's identifier.
	ID string `json:"id"`
	// If the transfer is accepted by the recipient bank, this will contain
	// supplemental details.
	Acceptance *CardPushTransferAcceptance `json:"acceptance"`
	// The Account from which the transfer was sent.
	AccountID string `json:"account_id"`
	// If your account requires approvals for transfers and the transfer was
	// approved,
	// this will contain details of the approval.
	Approval *CardPushTransferApproval `json:"approval"`
	// The Business Application Identifier describes the type of transaction being
	// performed. Your program must be approved for the specified Business
	// Application
	// Identifier in order to use it.
	BusinessApplicationIdentifier CardPushTransferBusinessApplicationIdentifier `json:"business_application_identifier"`
	// If your account requires approvals for transfers and the transfer was not
	// approved, this will contain details of the cancellation.
	Cancellation *CardPushTransferCancellation `json:"cancellation"`
	// The ID of the Card Token that was used to validate the card.
	CardTokenID string `json:"card_token_id"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was created.
	CreatedAt time.Time `json:"created_at"`
	// What object created the transfer, either via the API or the dashboard.
	CreatedBy *CardPushTransferCreatedBy `json:"created_by"`
	// If the transfer is rejected by the card network or the destination financial
	// institution, this will contain supplemental details.
	Decline *CardPushTransferDecline `json:"decline"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// The merchant category code (MCC) of the merchant (generally your business)
	// sending the transfer. This is a four-digit code that describes the type of
	// business or service provided by the merchant. Your program must be approved
	// for
	// the specified MCC in order to use it.
	MerchantCategoryCode string `json:"merchant_category_code"`
	// The city name of the merchant (generally your business) sending the
	// transfer.
	MerchantCityName string `json:"merchant_city_name"`
	// The legal business name of the merchant (generally your business) sending
	// the
	// transfer.
	MerchantLegalBusinessName *string `json:"merchant_legal_business_name"`
	// The merchant name shows up as the statement descriptor for the transfer.
	// This is
	// typically the name of your business or organization.
	MerchantName string `json:"merchant_name"`
	// For certain Business Application Identifiers, the statement descriptor is
	// `merchant_name_prefix*sender_name`, where the `merchant_name_prefix` is a
	// one to
	// four character prefix that identifies the merchant.
	MerchantNamePrefix string `json:"merchant_name_prefix"`
	// The postal code of the merchant (generally your business) sending the
	// transfer.
	MerchantPostalCode string `json:"merchant_postal_code"`
	// The state of the merchant (generally your business) sending the transfer.
	MerchantState string `json:"merchant_state"`
	// The street address of the merchant (generally your business) sending the
	// transfer.
	MerchantStreetAddress *string `json:"merchant_street_address"`
	// The amount that was transferred. The receiving bank will have converted this
	// to
	// the cardholder's currency. The amount that is applied to your Increase
	// account
	// matches the currency of your account.
	PresentmentAmount CardPushTransferPresentmentAmount `json:"presentment_amount"`
	// The city of the recipient. Required if the card is issued in Canada.
	RecipientAddressCity *string `json:"recipient_address_city"`
	// The first line of the recipient's address. Required if the card is issued in
	// Canada.
	RecipientAddressLine1 *string `json:"recipient_address_line1"`
	// The postal code of the recipient. Required if the card is issued in Canada.
	RecipientAddressPostalCode *string `json:"recipient_address_postal_code"`
	// The state or province of the recipient. Required if the card is issued in
	// Canada.
	RecipientAddressState *string `json:"recipient_address_state"`
	// The name of the funds recipient.
	RecipientName string `json:"recipient_name"`
	// The card network route used for the transfer.
	Route CardPushTransferRoute `json:"route"`
	// The city of the sender.
	SenderAddressCity string `json:"sender_address_city"`
	// The address line 1 of the sender.
	SenderAddressLine1 string `json:"sender_address_line1"`
	// The postal code of the sender.
	SenderAddressPostalCode string `json:"sender_address_postal_code"`
	// The state of the sender.
	SenderAddressState string `json:"sender_address_state"`
	// The name of the funds originator.
	SenderName string `json:"sender_name"`
	// The Account Number the recipient will see as having sent the transfer.
	SourceAccountNumberID string `json:"source_account_number_id"`
	// The lifecycle status of the transfer.
	Status CardPushTransferStatus `json:"status"`
	// After the transfer is submitted to the card network, this will contain
	// supplemental details.
	Submission *CardPushTransferSubmission `json:"submission"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_push_transfer`.
	Type CardPushTransferType `json:"type"`
}

// CardPushTransferAcceptance if the transfer is accepted by the recipient
// bank, this will contain
// supplemental details.
type CardPushTransferAcceptance struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was accepted by the issuing bank.
	AcceptedAt time.Time `json:"accepted_at"`
	// The authorization identification response from the issuing bank.
	AuthorizationIdentificationResponse string `json:"authorization_identification_response"`
	// The result of the Card Verification Value 2 match.
	CardVerificationValue2Result *CardPushTransferAcceptanceCardVerificationValue2Result `json:"card_verification_value2_result"`
	// A unique identifier for the transaction on the card network.
	NetworkTransactionIdentifier *string `json:"network_transaction_identifier"`
	// The transfer amount in USD cents.
	SettlementAmount int64 `json:"settlement_amount"`
}

// CardPushTransferApproval if your account requires approvals for transfers
// and the transfer was approved,
// this will contain details of the approval.
type CardPushTransferApproval struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was approved.
	ApprovedAt time.Time `json:"approved_at"`
	// If the Transfer was approved by a user in the dashboard, the email address
	// of
	// that user.
	ApprovedBy *string `json:"approved_by"`
}

// CardPushTransferCancellation if your account requires approvals for
// transfers and the transfer was not
// approved, this will contain details of the cancellation.
type CardPushTransferCancellation struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Transfer was canceled.
	CanceledAt time.Time `json:"canceled_at"`
	// If the Transfer was canceled by a user in the dashboard, the email address
	// of
	// that user.
	CanceledBy *string `json:"canceled_by"`
}

// CardPushTransferCreatedBy what object created the transfer, either via the
// API or the dashboard.
type CardPushTransferCreatedBy struct {
	// The type of object that created this transfer.
	Category CardPushTransferCreatedByCategory `json:"category"`
	// If present, details about the API key that created the transfer.
	APIKey *CardPushTransferCreatedByAPIKey `json:"api_key"`
	// If present, details about the OAuth Application that created the transfer.
	OAuthApplication *CardPushTransferCreatedByOAuthApplication `json:"oauth_application"`
	// If present, details about the User that created the transfer.
	User *CardPushTransferCreatedByUser `json:"user"`
}

// CardPushTransferCreatedByAPIKey if present, details about the API key that
// created the transfer.
type CardPushTransferCreatedByAPIKey struct {
	// The description set for the API key when it was created.
	Description *string `json:"description"`
}

// CardPushTransferCreatedByOAuthApplication if present, details about the
// OAuth Application that created the transfer.
type CardPushTransferCreatedByOAuthApplication struct {
	// The name of the OAuth Application.
	Name string `json:"name"`
}

// CardPushTransferCreatedByUser if present, details about the User that
// created the transfer.
type CardPushTransferCreatedByUser struct {
	// The email address of the User.
	Email string `json:"email"`
}

// CardPushTransferDecline if the transfer is rejected by the card network or
// the destination financial
// institution, this will contain supplemental details.
type CardPushTransferDecline struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer declined.
	DeclinedAt time.Time `json:"declined_at"`
	// A unique identifier for the transaction on the card network.
	NetworkTransactionIdentifier *string `json:"network_transaction_identifier"`
	// The reason why the transfer was declined.
	Reason CardPushTransferDeclineReason `json:"reason"`
}

// CardPushTransferPresentmentAmount the amount that was transferred. The
// receiving bank will have converted this to
// the cardholder's currency. The amount that is applied to your Increase
// account
// matches the currency of your account.
type CardPushTransferPresentmentAmount struct {
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) currency code.
	Currency CardPushTransferPresentmentAmountCurrency `json:"currency"`
	// The amount value represented as a string containing a decimal number in
	// major
	// units (so e.g., "12.34" for $12.34).
	Value string `json:"value"`
}

// CardPushTransferSubmission after the transfer is submitted to the card
// network, this will contain
// supplemental details.
type CardPushTransferSubmission struct {
	// A 12-digit retrieval reference number that identifies the transfer. Usually
	// a
	// combination of a timestamp and the trace number.
	RetrievalReferenceNumber string `json:"retrieval_reference_number"`
	// A unique reference for the transfer.
	SenderReference string `json:"sender_reference"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was submitted to the card network.
	SubmittedAt time.Time `json:"submitted_at"`
	// A 6-digit trace number that identifies the transfer within a small window of
	// time.
	TraceNumber string `json:"trace_number"`
}

// CardPushTransferCreateParams models an Increase API object.
type CardPushTransferCreateParams struct {
	// The Business Application Identifier describes the type of transaction being
	// performed. Your program must be approved for the specified Business
	// Application
	// Identifier in order to use it.
	BusinessApplicationIdentifier CardPushTransferCreateParamsBusinessApplicationIdentifier `json:"business_application_identifier"`
	// The Increase identifier for the Card Token that represents the card number
	// you're pushing funds to.
	CardTokenID string `json:"card_token_id"`
	// The merchant category code (MCC) of the merchant (generally your business)
	// sending the transfer. This is a four-digit code that describes the type of
	// business or service provided by the merchant. Your program must be approved
	// for
	// the specified MCC in order to use it.
	MerchantCategoryCode string `json:"merchant_category_code"`
	// The city name of the merchant (generally your business) sending the
	// transfer.
	MerchantCityName string `json:"merchant_city_name"`
	// The merchant name shows up as the statement descriptor for the transfer.
	// This is
	// typically the name of your business or organization.
	MerchantName string `json:"merchant_name"`
	// For certain Business Application Identifiers, the statement descriptor is
	// `merchant_name_prefix*sender_name`, where the `merchant_name_prefix` is a
	// one to
	// four character prefix that identifies the merchant.
	MerchantNamePrefix string `json:"merchant_name_prefix"`
	// The postal code of the merchant (generally your business) sending the
	// transfer.
	MerchantPostalCode string `json:"merchant_postal_code"`
	// The state of the merchant (generally your business) sending the transfer.
	MerchantState string `json:"merchant_state"`
	// The amount to transfer. The receiving bank will convert this to the
	// cardholder's
	// currency. The amount that is applied to your Increase account matches the
	// currency of your account.
	PresentmentAmount CardPushTransferCreateParamsPresentmentAmount `json:"presentment_amount"`
	// The name of the funds recipient.
	RecipientName string `json:"recipient_name"`
	// The city of the sender.
	SenderAddressCity string `json:"sender_address_city"`
	// The address line 1 of the sender.
	SenderAddressLine1 string `json:"sender_address_line1"`
	// The postal code of the sender.
	SenderAddressPostalCode string `json:"sender_address_postal_code"`
	// The state of the sender.
	SenderAddressState string `json:"sender_address_state"`
	// The name of the funds originator.
	SenderName string `json:"sender_name"`
	// The identifier of the Account Number from which to send the transfer.
	SourceAccountNumberID string `json:"source_account_number_id"`
	// The legal business name of the merchant (generally your business) sending
	// the
	// transfer. Required if the card is issued in Canada.
	MerchantLegalBusinessName *string `json:"merchant_legal_business_name,omitempty"`
	// The street address of the merchant (generally your business) sending the
	// transfer. Required if the card is issued in Canada.
	MerchantStreetAddress *string `json:"merchant_street_address,omitempty"`
	// The city of the recipient. Required if the card is issued in Canada.
	RecipientAddressCity *string `json:"recipient_address_city,omitempty"`
	// The first line of the recipient's address. Required if the card is issued in
	// Canada.
	RecipientAddressLine1 *string `json:"recipient_address_line1,omitempty"`
	// The postal code of the recipient. Required if the card is issued in Canada.
	RecipientAddressPostalCode *string `json:"recipient_address_postal_code,omitempty"`
	// The state or province of the recipient. Required if the card is issued in
	// Canada.
	RecipientAddressState *string `json:"recipient_address_state,omitempty"`
	// Whether the transfer requires explicit approval via the dashboard or API.
	RequireApproval *bool `json:"require_approval,omitempty"`
}

// CardPushTransferCreateParamsPresentmentAmount the amount to transfer. The
// receiving bank will convert this to the cardholder's
// currency. The amount that is applied to your Increase account matches the
// currency of your account.
type CardPushTransferCreateParamsPresentmentAmount struct {
	// The ISO 4217 currency code representing the currency of the amount.
	Currency CardPushTransferCreateParamsPresentmentAmountCurrency `json:"currency"`
	// The amount value as a decimal string in the currency's major unit. For
	// example,
	// for USD, '1234.56' represents 1234 dollars and 56 cents. For JPY, '1234'
	// represents 1234 yen. A currency with minor units requires at least one
	// decimal
	// place and supports up to the number of decimal places defined by the
	// currency's
	// minor units. A currency without minor units does not support any decimal
	// places.
	Value string `json:"value"`
}

// CardPushTransferListParams models an Increase API object.
type CardPushTransferListParams struct {
	// Filter Card Push Transfers to ones belonging to the specified Account.
	AccountID *string                              `json:"account_id,omitempty"`
	CreatedAt *CardPushTransferListParamsCreatedAt `json:"created_at,omitempty"`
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
	Limit  *int64                            `json:"limit,omitempty"`
	Status *CardPushTransferListParamsStatus `json:"status,omitempty"`
}

// CardPushTransferListParamsCreatedAt models an Increase API object.
type CardPushTransferListParamsCreatedAt struct {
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

// CardPushTransferListParamsStatus models an Increase API object.
type CardPushTransferListParamsStatus struct {
	// Filter Card Push Transfers by status. For GET requests, this should be
	// encoded
	// as a comma-delimited string, such as `?in=one,two,three`.
	In []CardPushTransferListParamsStatusIn `json:"in,omitempty"`
}

// CardPushTransferAcceptanceCardVerificationValue2Result the result of the
// Card Verification Value 2 match.
type CardPushTransferAcceptanceCardVerificationValue2Result string

const (
	CardPushTransferAcceptanceCardVerificationValue2ResultMatch   CardPushTransferAcceptanceCardVerificationValue2Result = "match"
	CardPushTransferAcceptanceCardVerificationValue2ResultNoMatch CardPushTransferAcceptanceCardVerificationValue2Result = "no_match"
)

// IsKnown reports whether CardPushTransferAcceptanceCardVerificationValue2Result is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPushTransferAcceptanceCardVerificationValue2Result) IsKnown() bool {
	switch r {
	case CardPushTransferAcceptanceCardVerificationValue2ResultMatch, CardPushTransferAcceptanceCardVerificationValue2ResultNoMatch:
		return true
	}
	return false
}

// CardPushTransferBusinessApplicationIdentifier the Business Application
// Identifier describes the type of transaction being
// performed. Your program must be approved for the specified Business
// Application
// Identifier in order to use it.
type CardPushTransferBusinessApplicationIdentifier string

const (
	CardPushTransferBusinessApplicationIdentifierAccountToAccount           CardPushTransferBusinessApplicationIdentifier = "account_to_account"
	CardPushTransferBusinessApplicationIdentifierBusinessToBusiness         CardPushTransferBusinessApplicationIdentifier = "business_to_business"
	CardPushTransferBusinessApplicationIdentifierMoneyTransferBankInitiated CardPushTransferBusinessApplicationIdentifier = "money_transfer_bank_initiated"
	CardPushTransferBusinessApplicationIdentifierNonCardBillPayment         CardPushTransferBusinessApplicationIdentifier = "non_card_bill_payment"
	CardPushTransferBusinessApplicationIdentifierConsumerBillPayment        CardPushTransferBusinessApplicationIdentifier = "consumer_bill_payment"
	CardPushTransferBusinessApplicationIdentifierCardBillPayment            CardPushTransferBusinessApplicationIdentifier = "card_bill_payment"
	CardPushTransferBusinessApplicationIdentifierFundsDisbursement          CardPushTransferBusinessApplicationIdentifier = "funds_disbursement"
	CardPushTransferBusinessApplicationIdentifierFundsTransfer              CardPushTransferBusinessApplicationIdentifier = "funds_transfer"
	CardPushTransferBusinessApplicationIdentifierLoyaltyAndOffers           CardPushTransferBusinessApplicationIdentifier = "loyalty_and_offers"
	CardPushTransferBusinessApplicationIdentifierMerchantDisbursement       CardPushTransferBusinessApplicationIdentifier = "merchant_disbursement"
	CardPushTransferBusinessApplicationIdentifierMerchantPayment            CardPushTransferBusinessApplicationIdentifier = "merchant_payment"
	CardPushTransferBusinessApplicationIdentifierPersonToPerson             CardPushTransferBusinessApplicationIdentifier = "person_to_person"
	CardPushTransferBusinessApplicationIdentifierTopUp                      CardPushTransferBusinessApplicationIdentifier = "top_up"
	CardPushTransferBusinessApplicationIdentifierWalletTransfer             CardPushTransferBusinessApplicationIdentifier = "wallet_transfer"
)

// IsKnown reports whether CardPushTransferBusinessApplicationIdentifier is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPushTransferBusinessApplicationIdentifier) IsKnown() bool {
	switch r {
	case CardPushTransferBusinessApplicationIdentifierAccountToAccount, CardPushTransferBusinessApplicationIdentifierBusinessToBusiness, CardPushTransferBusinessApplicationIdentifierMoneyTransferBankInitiated, CardPushTransferBusinessApplicationIdentifierNonCardBillPayment, CardPushTransferBusinessApplicationIdentifierConsumerBillPayment, CardPushTransferBusinessApplicationIdentifierCardBillPayment, CardPushTransferBusinessApplicationIdentifierFundsDisbursement, CardPushTransferBusinessApplicationIdentifierFundsTransfer, CardPushTransferBusinessApplicationIdentifierLoyaltyAndOffers, CardPushTransferBusinessApplicationIdentifierMerchantDisbursement, CardPushTransferBusinessApplicationIdentifierMerchantPayment, CardPushTransferBusinessApplicationIdentifierPersonToPerson, CardPushTransferBusinessApplicationIdentifierTopUp, CardPushTransferBusinessApplicationIdentifierWalletTransfer:
		return true
	}
	return false
}

// CardPushTransferCreatedByCategory the type of object that created this
// transfer.
type CardPushTransferCreatedByCategory string

const (
	CardPushTransferCreatedByCategoryAPIKey           CardPushTransferCreatedByCategory = "api_key"
	CardPushTransferCreatedByCategoryOAuthApplication CardPushTransferCreatedByCategory = "oauth_application"
	CardPushTransferCreatedByCategoryUser             CardPushTransferCreatedByCategory = "user"
)

// IsKnown reports whether CardPushTransferCreatedByCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPushTransferCreatedByCategory) IsKnown() bool {
	switch r {
	case CardPushTransferCreatedByCategoryAPIKey, CardPushTransferCreatedByCategoryOAuthApplication, CardPushTransferCreatedByCategoryUser:
		return true
	}
	return false
}

// CardPushTransferDeclineReason the reason why the transfer was declined.
type CardPushTransferDeclineReason string

const (
	CardPushTransferDeclineReasonDoNotHonor                                              CardPushTransferDeclineReason = "do_not_honor"
	CardPushTransferDeclineReasonActivityCountLimitExceeded                              CardPushTransferDeclineReason = "activity_count_limit_exceeded"
	CardPushTransferDeclineReasonReferToCardIssuer                                       CardPushTransferDeclineReason = "refer_to_card_issuer"
	CardPushTransferDeclineReasonReferToCardIssuerSpecialCondition                       CardPushTransferDeclineReason = "refer_to_card_issuer_special_condition"
	CardPushTransferDeclineReasonInvalidMerchant                                         CardPushTransferDeclineReason = "invalid_merchant"
	CardPushTransferDeclineReasonPickUpCard                                              CardPushTransferDeclineReason = "pick_up_card"
	CardPushTransferDeclineReasonError                                                   CardPushTransferDeclineReason = "error"
	CardPushTransferDeclineReasonPickUpCardSpecial                                       CardPushTransferDeclineReason = "pick_up_card_special"
	CardPushTransferDeclineReasonInvalidTransaction                                      CardPushTransferDeclineReason = "invalid_transaction"
	CardPushTransferDeclineReasonInvalidAmount                                           CardPushTransferDeclineReason = "invalid_amount"
	CardPushTransferDeclineReasonInvalidAccountNumber                                    CardPushTransferDeclineReason = "invalid_account_number"
	CardPushTransferDeclineReasonNoSuchIssuer                                            CardPushTransferDeclineReason = "no_such_issuer"
	CardPushTransferDeclineReasonReEnterTransaction                                      CardPushTransferDeclineReason = "re_enter_transaction"
	CardPushTransferDeclineReasonNoCreditAccount                                         CardPushTransferDeclineReason = "no_credit_account"
	CardPushTransferDeclineReasonPickUpCardLost                                          CardPushTransferDeclineReason = "pick_up_card_lost"
	CardPushTransferDeclineReasonPickUpCardStolen                                        CardPushTransferDeclineReason = "pick_up_card_stolen"
	CardPushTransferDeclineReasonClosedAccount                                           CardPushTransferDeclineReason = "closed_account"
	CardPushTransferDeclineReasonInsufficientFunds                                       CardPushTransferDeclineReason = "insufficient_funds"
	CardPushTransferDeclineReasonNoCheckingAccount                                       CardPushTransferDeclineReason = "no_checking_account"
	CardPushTransferDeclineReasonNoSavingsAccount                                        CardPushTransferDeclineReason = "no_savings_account"
	CardPushTransferDeclineReasonExpiredCard                                             CardPushTransferDeclineReason = "expired_card"
	CardPushTransferDeclineReasonTransactionNotPermittedToCardholder                     CardPushTransferDeclineReason = "transaction_not_permitted_to_cardholder"
	CardPushTransferDeclineReasonTransactionNotAllowedAtTerminal                         CardPushTransferDeclineReason = "transaction_not_allowed_at_terminal"
	CardPushTransferDeclineReasonTransactionNotSupportedOrBlockedByIssuer                CardPushTransferDeclineReason = "transaction_not_supported_or_blocked_by_issuer"
	CardPushTransferDeclineReasonSuspectedFraud                                          CardPushTransferDeclineReason = "suspected_fraud"
	CardPushTransferDeclineReasonActivityAmountLimitExceeded                             CardPushTransferDeclineReason = "activity_amount_limit_exceeded"
	CardPushTransferDeclineReasonRestrictedCard                                          CardPushTransferDeclineReason = "restricted_card"
	CardPushTransferDeclineReasonSecurityViolation                                       CardPushTransferDeclineReason = "security_violation"
	CardPushTransferDeclineReasonTransactionDoesNotFulfillAntiMoneyLaunderingRequirement CardPushTransferDeclineReason = "transaction_does_not_fulfill_anti_money_laundering_requirement"
	CardPushTransferDeclineReasonBlockedByCardholder                                     CardPushTransferDeclineReason = "blocked_by_cardholder"
	CardPushTransferDeclineReasonBlockedFirstUse                                         CardPushTransferDeclineReason = "blocked_first_use"
	CardPushTransferDeclineReasonCreditIssuerUnavailable                                 CardPushTransferDeclineReason = "credit_issuer_unavailable"
	CardPushTransferDeclineReasonNegativeCardVerificationValueResults                    CardPushTransferDeclineReason = "negative_card_verification_value_results"
	CardPushTransferDeclineReasonIssuerUnavailable                                       CardPushTransferDeclineReason = "issuer_unavailable"
	CardPushTransferDeclineReasonFinancialInstitutionCannotBeFound                       CardPushTransferDeclineReason = "financial_institution_cannot_be_found"
	CardPushTransferDeclineReasonTransactionCannotBeCompleted                            CardPushTransferDeclineReason = "transaction_cannot_be_completed"
	CardPushTransferDeclineReasonDuplicateTransaction                                    CardPushTransferDeclineReason = "duplicate_transaction"
	CardPushTransferDeclineReasonSystemMalfunction                                       CardPushTransferDeclineReason = "system_malfunction"
	CardPushTransferDeclineReasonAdditionalCustomerAuthenticationRequired                CardPushTransferDeclineReason = "additional_customer_authentication_required"
	CardPushTransferDeclineReasonSurchargeAmountNotPermitted                             CardPushTransferDeclineReason = "surcharge_amount_not_permitted"
	CardPushTransferDeclineReasonDeclineForCvv2Failure                                   CardPushTransferDeclineReason = "decline_for_cvv2_failure"
	CardPushTransferDeclineReasonStopPaymentOrder                                        CardPushTransferDeclineReason = "stop_payment_order"
	CardPushTransferDeclineReasonRevocationOfAuthorizationOrder                          CardPushTransferDeclineReason = "revocation_of_authorization_order"
	CardPushTransferDeclineReasonRevocationOfAllAuthorizationsOrder                      CardPushTransferDeclineReason = "revocation_of_all_authorizations_order"
	CardPushTransferDeclineReasonUnableToLocateRecord                                    CardPushTransferDeclineReason = "unable_to_locate_record"
	CardPushTransferDeclineReasonFileIsTemporarilyUnavailable                            CardPushTransferDeclineReason = "file_is_temporarily_unavailable"
	CardPushTransferDeclineReasonIncorrectPin                                            CardPushTransferDeclineReason = "incorrect_pin"
	CardPushTransferDeclineReasonAllowableNumberOfPinEntryTriesExceeded                  CardPushTransferDeclineReason = "allowable_number_of_pin_entry_tries_exceeded"
	CardPushTransferDeclineReasonUnableToLocatePreviousMessage                           CardPushTransferDeclineReason = "unable_to_locate_previous_message"
	CardPushTransferDeclineReasonPinErrorFound                                           CardPushTransferDeclineReason = "pin_error_found"
	CardPushTransferDeclineReasonCannotVerifyPin                                         CardPushTransferDeclineReason = "cannot_verify_pin"
	CardPushTransferDeclineReasonVerificationDataFailed                                  CardPushTransferDeclineReason = "verification_data_failed"
	CardPushTransferDeclineReasonSurchargeAmountNotSupportedByDebitNetworkIssuer         CardPushTransferDeclineReason = "surcharge_amount_not_supported_by_debit_network_issuer"
	CardPushTransferDeclineReasonCashServiceNotAvailable                                 CardPushTransferDeclineReason = "cash_service_not_available"
	CardPushTransferDeclineReasonCashbackRequestExceedsIssuerLimit                       CardPushTransferDeclineReason = "cashback_request_exceeds_issuer_limit"
	CardPushTransferDeclineReasonTransactionAmountExceedsPreAuthorizedApprovalAmount     CardPushTransferDeclineReason = "transaction_amount_exceeds_pre_authorized_approval_amount"
	CardPushTransferDeclineReasonTransactionDoesNotQualifyForVisaPin                     CardPushTransferDeclineReason = "transaction_does_not_qualify_for_visa_pin"
	CardPushTransferDeclineReasonOfflineDeclined                                         CardPushTransferDeclineReason = "offline_declined"
	CardPushTransferDeclineReasonUnableToGoOnline                                        CardPushTransferDeclineReason = "unable_to_go_online"
	CardPushTransferDeclineReasonValidAccountButAmountNotSupported                       CardPushTransferDeclineReason = "valid_account_but_amount_not_supported"
	CardPushTransferDeclineReasonInvalidUseOfMerchantCategoryCodeCorrectAndReattempt     CardPushTransferDeclineReason = "invalid_use_of_merchant_category_code_correct_and_reattempt"
	CardPushTransferDeclineReasonCardAuthenticationFailed                                CardPushTransferDeclineReason = "card_authentication_failed"
)

// IsKnown reports whether CardPushTransferDeclineReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPushTransferDeclineReason) IsKnown() bool {
	switch r {
	case CardPushTransferDeclineReasonDoNotHonor, CardPushTransferDeclineReasonActivityCountLimitExceeded, CardPushTransferDeclineReasonReferToCardIssuer, CardPushTransferDeclineReasonReferToCardIssuerSpecialCondition, CardPushTransferDeclineReasonInvalidMerchant, CardPushTransferDeclineReasonPickUpCard, CardPushTransferDeclineReasonError, CardPushTransferDeclineReasonPickUpCardSpecial, CardPushTransferDeclineReasonInvalidTransaction, CardPushTransferDeclineReasonInvalidAmount, CardPushTransferDeclineReasonInvalidAccountNumber, CardPushTransferDeclineReasonNoSuchIssuer, CardPushTransferDeclineReasonReEnterTransaction, CardPushTransferDeclineReasonNoCreditAccount, CardPushTransferDeclineReasonPickUpCardLost, CardPushTransferDeclineReasonPickUpCardStolen, CardPushTransferDeclineReasonClosedAccount, CardPushTransferDeclineReasonInsufficientFunds, CardPushTransferDeclineReasonNoCheckingAccount, CardPushTransferDeclineReasonNoSavingsAccount, CardPushTransferDeclineReasonExpiredCard, CardPushTransferDeclineReasonTransactionNotPermittedToCardholder, CardPushTransferDeclineReasonTransactionNotAllowedAtTerminal, CardPushTransferDeclineReasonTransactionNotSupportedOrBlockedByIssuer, CardPushTransferDeclineReasonSuspectedFraud, CardPushTransferDeclineReasonActivityAmountLimitExceeded, CardPushTransferDeclineReasonRestrictedCard, CardPushTransferDeclineReasonSecurityViolation, CardPushTransferDeclineReasonTransactionDoesNotFulfillAntiMoneyLaunderingRequirement, CardPushTransferDeclineReasonBlockedByCardholder, CardPushTransferDeclineReasonBlockedFirstUse, CardPushTransferDeclineReasonCreditIssuerUnavailable, CardPushTransferDeclineReasonNegativeCardVerificationValueResults, CardPushTransferDeclineReasonIssuerUnavailable, CardPushTransferDeclineReasonFinancialInstitutionCannotBeFound, CardPushTransferDeclineReasonTransactionCannotBeCompleted, CardPushTransferDeclineReasonDuplicateTransaction, CardPushTransferDeclineReasonSystemMalfunction, CardPushTransferDeclineReasonAdditionalCustomerAuthenticationRequired, CardPushTransferDeclineReasonSurchargeAmountNotPermitted, CardPushTransferDeclineReasonDeclineForCvv2Failure, CardPushTransferDeclineReasonStopPaymentOrder, CardPushTransferDeclineReasonRevocationOfAuthorizationOrder, CardPushTransferDeclineReasonRevocationOfAllAuthorizationsOrder, CardPushTransferDeclineReasonUnableToLocateRecord, CardPushTransferDeclineReasonFileIsTemporarilyUnavailable, CardPushTransferDeclineReasonIncorrectPin, CardPushTransferDeclineReasonAllowableNumberOfPinEntryTriesExceeded, CardPushTransferDeclineReasonUnableToLocatePreviousMessage, CardPushTransferDeclineReasonPinErrorFound, CardPushTransferDeclineReasonCannotVerifyPin, CardPushTransferDeclineReasonVerificationDataFailed, CardPushTransferDeclineReasonSurchargeAmountNotSupportedByDebitNetworkIssuer, CardPushTransferDeclineReasonCashServiceNotAvailable, CardPushTransferDeclineReasonCashbackRequestExceedsIssuerLimit, CardPushTransferDeclineReasonTransactionAmountExceedsPreAuthorizedApprovalAmount, CardPushTransferDeclineReasonTransactionDoesNotQualifyForVisaPin, CardPushTransferDeclineReasonOfflineDeclined, CardPushTransferDeclineReasonUnableToGoOnline, CardPushTransferDeclineReasonValidAccountButAmountNotSupported, CardPushTransferDeclineReasonInvalidUseOfMerchantCategoryCodeCorrectAndReattempt, CardPushTransferDeclineReasonCardAuthenticationFailed:
		return true
	}
	return false
}

// CardPushTransferPresentmentAmountCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) currency code.
type CardPushTransferPresentmentAmountCurrency string

const (
	CardPushTransferPresentmentAmountCurrencyAfn CardPushTransferPresentmentAmountCurrency = "AFN"
	CardPushTransferPresentmentAmountCurrencyEur CardPushTransferPresentmentAmountCurrency = "EUR"
	CardPushTransferPresentmentAmountCurrencyAll CardPushTransferPresentmentAmountCurrency = "ALL"
	CardPushTransferPresentmentAmountCurrencyDzd CardPushTransferPresentmentAmountCurrency = "DZD"
	CardPushTransferPresentmentAmountCurrencyUsd CardPushTransferPresentmentAmountCurrency = "USD"
	CardPushTransferPresentmentAmountCurrencyAoa CardPushTransferPresentmentAmountCurrency = "AOA"
	CardPushTransferPresentmentAmountCurrencyArs CardPushTransferPresentmentAmountCurrency = "ARS"
	CardPushTransferPresentmentAmountCurrencyAmd CardPushTransferPresentmentAmountCurrency = "AMD"
	CardPushTransferPresentmentAmountCurrencyAwg CardPushTransferPresentmentAmountCurrency = "AWG"
	CardPushTransferPresentmentAmountCurrencyAud CardPushTransferPresentmentAmountCurrency = "AUD"
	CardPushTransferPresentmentAmountCurrencyAzn CardPushTransferPresentmentAmountCurrency = "AZN"
	CardPushTransferPresentmentAmountCurrencyBsd CardPushTransferPresentmentAmountCurrency = "BSD"
	CardPushTransferPresentmentAmountCurrencyBhd CardPushTransferPresentmentAmountCurrency = "BHD"
	CardPushTransferPresentmentAmountCurrencyBdt CardPushTransferPresentmentAmountCurrency = "BDT"
	CardPushTransferPresentmentAmountCurrencyBbd CardPushTransferPresentmentAmountCurrency = "BBD"
	CardPushTransferPresentmentAmountCurrencyByn CardPushTransferPresentmentAmountCurrency = "BYN"
	CardPushTransferPresentmentAmountCurrencyBzd CardPushTransferPresentmentAmountCurrency = "BZD"
	CardPushTransferPresentmentAmountCurrencyBmd CardPushTransferPresentmentAmountCurrency = "BMD"
	CardPushTransferPresentmentAmountCurrencyInr CardPushTransferPresentmentAmountCurrency = "INR"
	CardPushTransferPresentmentAmountCurrencyBtn CardPushTransferPresentmentAmountCurrency = "BTN"
	CardPushTransferPresentmentAmountCurrencyBob CardPushTransferPresentmentAmountCurrency = "BOB"
	CardPushTransferPresentmentAmountCurrencyBov CardPushTransferPresentmentAmountCurrency = "BOV"
	CardPushTransferPresentmentAmountCurrencyBam CardPushTransferPresentmentAmountCurrency = "BAM"
	CardPushTransferPresentmentAmountCurrencyBwp CardPushTransferPresentmentAmountCurrency = "BWP"
	CardPushTransferPresentmentAmountCurrencyNok CardPushTransferPresentmentAmountCurrency = "NOK"
	CardPushTransferPresentmentAmountCurrencyBrl CardPushTransferPresentmentAmountCurrency = "BRL"
	CardPushTransferPresentmentAmountCurrencyBnd CardPushTransferPresentmentAmountCurrency = "BND"
	CardPushTransferPresentmentAmountCurrencyBgn CardPushTransferPresentmentAmountCurrency = "BGN"
	CardPushTransferPresentmentAmountCurrencyBif CardPushTransferPresentmentAmountCurrency = "BIF"
	CardPushTransferPresentmentAmountCurrencyCve CardPushTransferPresentmentAmountCurrency = "CVE"
	CardPushTransferPresentmentAmountCurrencyKhr CardPushTransferPresentmentAmountCurrency = "KHR"
	CardPushTransferPresentmentAmountCurrencyCad CardPushTransferPresentmentAmountCurrency = "CAD"
	CardPushTransferPresentmentAmountCurrencyKyd CardPushTransferPresentmentAmountCurrency = "KYD"
	CardPushTransferPresentmentAmountCurrencyClp CardPushTransferPresentmentAmountCurrency = "CLP"
	CardPushTransferPresentmentAmountCurrencyClf CardPushTransferPresentmentAmountCurrency = "CLF"
	CardPushTransferPresentmentAmountCurrencyCny CardPushTransferPresentmentAmountCurrency = "CNY"
	CardPushTransferPresentmentAmountCurrencyCop CardPushTransferPresentmentAmountCurrency = "COP"
	CardPushTransferPresentmentAmountCurrencyCou CardPushTransferPresentmentAmountCurrency = "COU"
	CardPushTransferPresentmentAmountCurrencyKmf CardPushTransferPresentmentAmountCurrency = "KMF"
	CardPushTransferPresentmentAmountCurrencyCdf CardPushTransferPresentmentAmountCurrency = "CDF"
	CardPushTransferPresentmentAmountCurrencyNzd CardPushTransferPresentmentAmountCurrency = "NZD"
	CardPushTransferPresentmentAmountCurrencyCrc CardPushTransferPresentmentAmountCurrency = "CRC"
	CardPushTransferPresentmentAmountCurrencyCup CardPushTransferPresentmentAmountCurrency = "CUP"
	CardPushTransferPresentmentAmountCurrencyCzk CardPushTransferPresentmentAmountCurrency = "CZK"
	CardPushTransferPresentmentAmountCurrencyDkk CardPushTransferPresentmentAmountCurrency = "DKK"
	CardPushTransferPresentmentAmountCurrencyDjf CardPushTransferPresentmentAmountCurrency = "DJF"
	CardPushTransferPresentmentAmountCurrencyDop CardPushTransferPresentmentAmountCurrency = "DOP"
	CardPushTransferPresentmentAmountCurrencyEgp CardPushTransferPresentmentAmountCurrency = "EGP"
	CardPushTransferPresentmentAmountCurrencySvc CardPushTransferPresentmentAmountCurrency = "SVC"
	CardPushTransferPresentmentAmountCurrencyErn CardPushTransferPresentmentAmountCurrency = "ERN"
	CardPushTransferPresentmentAmountCurrencySzl CardPushTransferPresentmentAmountCurrency = "SZL"
	CardPushTransferPresentmentAmountCurrencyEtb CardPushTransferPresentmentAmountCurrency = "ETB"
	CardPushTransferPresentmentAmountCurrencyFkp CardPushTransferPresentmentAmountCurrency = "FKP"
	CardPushTransferPresentmentAmountCurrencyFjd CardPushTransferPresentmentAmountCurrency = "FJD"
	CardPushTransferPresentmentAmountCurrencyGmd CardPushTransferPresentmentAmountCurrency = "GMD"
	CardPushTransferPresentmentAmountCurrencyGel CardPushTransferPresentmentAmountCurrency = "GEL"
	CardPushTransferPresentmentAmountCurrencyGhs CardPushTransferPresentmentAmountCurrency = "GHS"
	CardPushTransferPresentmentAmountCurrencyGip CardPushTransferPresentmentAmountCurrency = "GIP"
	CardPushTransferPresentmentAmountCurrencyGtq CardPushTransferPresentmentAmountCurrency = "GTQ"
	CardPushTransferPresentmentAmountCurrencyGbp CardPushTransferPresentmentAmountCurrency = "GBP"
	CardPushTransferPresentmentAmountCurrencyGnf CardPushTransferPresentmentAmountCurrency = "GNF"
	CardPushTransferPresentmentAmountCurrencyGyd CardPushTransferPresentmentAmountCurrency = "GYD"
	CardPushTransferPresentmentAmountCurrencyHtg CardPushTransferPresentmentAmountCurrency = "HTG"
	CardPushTransferPresentmentAmountCurrencyHnl CardPushTransferPresentmentAmountCurrency = "HNL"
	CardPushTransferPresentmentAmountCurrencyHkd CardPushTransferPresentmentAmountCurrency = "HKD"
	CardPushTransferPresentmentAmountCurrencyHuf CardPushTransferPresentmentAmountCurrency = "HUF"
	CardPushTransferPresentmentAmountCurrencyIsk CardPushTransferPresentmentAmountCurrency = "ISK"
	CardPushTransferPresentmentAmountCurrencyIdr CardPushTransferPresentmentAmountCurrency = "IDR"
	CardPushTransferPresentmentAmountCurrencyIrr CardPushTransferPresentmentAmountCurrency = "IRR"
	CardPushTransferPresentmentAmountCurrencyIqd CardPushTransferPresentmentAmountCurrency = "IQD"
	CardPushTransferPresentmentAmountCurrencyIls CardPushTransferPresentmentAmountCurrency = "ILS"
	CardPushTransferPresentmentAmountCurrencyJmd CardPushTransferPresentmentAmountCurrency = "JMD"
	CardPushTransferPresentmentAmountCurrencyJpy CardPushTransferPresentmentAmountCurrency = "JPY"
	CardPushTransferPresentmentAmountCurrencyJod CardPushTransferPresentmentAmountCurrency = "JOD"
	CardPushTransferPresentmentAmountCurrencyKzt CardPushTransferPresentmentAmountCurrency = "KZT"
	CardPushTransferPresentmentAmountCurrencyKes CardPushTransferPresentmentAmountCurrency = "KES"
	CardPushTransferPresentmentAmountCurrencyKpw CardPushTransferPresentmentAmountCurrency = "KPW"
	CardPushTransferPresentmentAmountCurrencyKrw CardPushTransferPresentmentAmountCurrency = "KRW"
	CardPushTransferPresentmentAmountCurrencyKwd CardPushTransferPresentmentAmountCurrency = "KWD"
	CardPushTransferPresentmentAmountCurrencyKgs CardPushTransferPresentmentAmountCurrency = "KGS"
	CardPushTransferPresentmentAmountCurrencyLak CardPushTransferPresentmentAmountCurrency = "LAK"
	CardPushTransferPresentmentAmountCurrencyLbp CardPushTransferPresentmentAmountCurrency = "LBP"
	CardPushTransferPresentmentAmountCurrencyLsl CardPushTransferPresentmentAmountCurrency = "LSL"
	CardPushTransferPresentmentAmountCurrencyZar CardPushTransferPresentmentAmountCurrency = "ZAR"
	CardPushTransferPresentmentAmountCurrencyLrd CardPushTransferPresentmentAmountCurrency = "LRD"
	CardPushTransferPresentmentAmountCurrencyLyd CardPushTransferPresentmentAmountCurrency = "LYD"
	CardPushTransferPresentmentAmountCurrencyChf CardPushTransferPresentmentAmountCurrency = "CHF"
	CardPushTransferPresentmentAmountCurrencyMop CardPushTransferPresentmentAmountCurrency = "MOP"
	CardPushTransferPresentmentAmountCurrencyMkd CardPushTransferPresentmentAmountCurrency = "MKD"
	CardPushTransferPresentmentAmountCurrencyMga CardPushTransferPresentmentAmountCurrency = "MGA"
	CardPushTransferPresentmentAmountCurrencyMwk CardPushTransferPresentmentAmountCurrency = "MWK"
	CardPushTransferPresentmentAmountCurrencyMyr CardPushTransferPresentmentAmountCurrency = "MYR"
	CardPushTransferPresentmentAmountCurrencyMvr CardPushTransferPresentmentAmountCurrency = "MVR"
	CardPushTransferPresentmentAmountCurrencyMru CardPushTransferPresentmentAmountCurrency = "MRU"
	CardPushTransferPresentmentAmountCurrencyMur CardPushTransferPresentmentAmountCurrency = "MUR"
	CardPushTransferPresentmentAmountCurrencyMxn CardPushTransferPresentmentAmountCurrency = "MXN"
	CardPushTransferPresentmentAmountCurrencyMxv CardPushTransferPresentmentAmountCurrency = "MXV"
	CardPushTransferPresentmentAmountCurrencyMdl CardPushTransferPresentmentAmountCurrency = "MDL"
	CardPushTransferPresentmentAmountCurrencyMnt CardPushTransferPresentmentAmountCurrency = "MNT"
	CardPushTransferPresentmentAmountCurrencyMad CardPushTransferPresentmentAmountCurrency = "MAD"
	CardPushTransferPresentmentAmountCurrencyMzn CardPushTransferPresentmentAmountCurrency = "MZN"
	CardPushTransferPresentmentAmountCurrencyMmk CardPushTransferPresentmentAmountCurrency = "MMK"
	CardPushTransferPresentmentAmountCurrencyNad CardPushTransferPresentmentAmountCurrency = "NAD"
	CardPushTransferPresentmentAmountCurrencyNpr CardPushTransferPresentmentAmountCurrency = "NPR"
	CardPushTransferPresentmentAmountCurrencyNio CardPushTransferPresentmentAmountCurrency = "NIO"
	CardPushTransferPresentmentAmountCurrencyNgn CardPushTransferPresentmentAmountCurrency = "NGN"
	CardPushTransferPresentmentAmountCurrencyOmr CardPushTransferPresentmentAmountCurrency = "OMR"
	CardPushTransferPresentmentAmountCurrencyPkr CardPushTransferPresentmentAmountCurrency = "PKR"
	CardPushTransferPresentmentAmountCurrencyPab CardPushTransferPresentmentAmountCurrency = "PAB"
	CardPushTransferPresentmentAmountCurrencyPgk CardPushTransferPresentmentAmountCurrency = "PGK"
	CardPushTransferPresentmentAmountCurrencyPyg CardPushTransferPresentmentAmountCurrency = "PYG"
	CardPushTransferPresentmentAmountCurrencyPen CardPushTransferPresentmentAmountCurrency = "PEN"
	CardPushTransferPresentmentAmountCurrencyPhp CardPushTransferPresentmentAmountCurrency = "PHP"
	CardPushTransferPresentmentAmountCurrencyPln CardPushTransferPresentmentAmountCurrency = "PLN"
	CardPushTransferPresentmentAmountCurrencyQar CardPushTransferPresentmentAmountCurrency = "QAR"
	CardPushTransferPresentmentAmountCurrencyRon CardPushTransferPresentmentAmountCurrency = "RON"
	CardPushTransferPresentmentAmountCurrencyRub CardPushTransferPresentmentAmountCurrency = "RUB"
	CardPushTransferPresentmentAmountCurrencyRwf CardPushTransferPresentmentAmountCurrency = "RWF"
	CardPushTransferPresentmentAmountCurrencyShp CardPushTransferPresentmentAmountCurrency = "SHP"
	CardPushTransferPresentmentAmountCurrencyWst CardPushTransferPresentmentAmountCurrency = "WST"
	CardPushTransferPresentmentAmountCurrencyStn CardPushTransferPresentmentAmountCurrency = "STN"
	CardPushTransferPresentmentAmountCurrencySar CardPushTransferPresentmentAmountCurrency = "SAR"
	CardPushTransferPresentmentAmountCurrencyRsd CardPushTransferPresentmentAmountCurrency = "RSD"
	CardPushTransferPresentmentAmountCurrencyScr CardPushTransferPresentmentAmountCurrency = "SCR"
	CardPushTransferPresentmentAmountCurrencySle CardPushTransferPresentmentAmountCurrency = "SLE"
	CardPushTransferPresentmentAmountCurrencySgd CardPushTransferPresentmentAmountCurrency = "SGD"
	CardPushTransferPresentmentAmountCurrencySbd CardPushTransferPresentmentAmountCurrency = "SBD"
	CardPushTransferPresentmentAmountCurrencySos CardPushTransferPresentmentAmountCurrency = "SOS"
	CardPushTransferPresentmentAmountCurrencySsp CardPushTransferPresentmentAmountCurrency = "SSP"
	CardPushTransferPresentmentAmountCurrencyLkr CardPushTransferPresentmentAmountCurrency = "LKR"
	CardPushTransferPresentmentAmountCurrencySdg CardPushTransferPresentmentAmountCurrency = "SDG"
	CardPushTransferPresentmentAmountCurrencySrd CardPushTransferPresentmentAmountCurrency = "SRD"
	CardPushTransferPresentmentAmountCurrencySek CardPushTransferPresentmentAmountCurrency = "SEK"
	CardPushTransferPresentmentAmountCurrencyChe CardPushTransferPresentmentAmountCurrency = "CHE"
	CardPushTransferPresentmentAmountCurrencyChw CardPushTransferPresentmentAmountCurrency = "CHW"
	CardPushTransferPresentmentAmountCurrencySyp CardPushTransferPresentmentAmountCurrency = "SYP"
	CardPushTransferPresentmentAmountCurrencyTwd CardPushTransferPresentmentAmountCurrency = "TWD"
	CardPushTransferPresentmentAmountCurrencyTjs CardPushTransferPresentmentAmountCurrency = "TJS"
	CardPushTransferPresentmentAmountCurrencyTzs CardPushTransferPresentmentAmountCurrency = "TZS"
	CardPushTransferPresentmentAmountCurrencyThb CardPushTransferPresentmentAmountCurrency = "THB"
	CardPushTransferPresentmentAmountCurrencyTop CardPushTransferPresentmentAmountCurrency = "TOP"
	CardPushTransferPresentmentAmountCurrencyTtd CardPushTransferPresentmentAmountCurrency = "TTD"
	CardPushTransferPresentmentAmountCurrencyTnd CardPushTransferPresentmentAmountCurrency = "TND"
	CardPushTransferPresentmentAmountCurrencyTry CardPushTransferPresentmentAmountCurrency = "TRY"
	CardPushTransferPresentmentAmountCurrencyTmt CardPushTransferPresentmentAmountCurrency = "TMT"
	CardPushTransferPresentmentAmountCurrencyUgx CardPushTransferPresentmentAmountCurrency = "UGX"
	CardPushTransferPresentmentAmountCurrencyUah CardPushTransferPresentmentAmountCurrency = "UAH"
	CardPushTransferPresentmentAmountCurrencyAed CardPushTransferPresentmentAmountCurrency = "AED"
	CardPushTransferPresentmentAmountCurrencyUsn CardPushTransferPresentmentAmountCurrency = "USN"
	CardPushTransferPresentmentAmountCurrencyUyu CardPushTransferPresentmentAmountCurrency = "UYU"
	CardPushTransferPresentmentAmountCurrencyUyi CardPushTransferPresentmentAmountCurrency = "UYI"
	CardPushTransferPresentmentAmountCurrencyUyw CardPushTransferPresentmentAmountCurrency = "UYW"
	CardPushTransferPresentmentAmountCurrencyUzs CardPushTransferPresentmentAmountCurrency = "UZS"
	CardPushTransferPresentmentAmountCurrencyVuv CardPushTransferPresentmentAmountCurrency = "VUV"
	CardPushTransferPresentmentAmountCurrencyVes CardPushTransferPresentmentAmountCurrency = "VES"
	CardPushTransferPresentmentAmountCurrencyVed CardPushTransferPresentmentAmountCurrency = "VED"
	CardPushTransferPresentmentAmountCurrencyVnd CardPushTransferPresentmentAmountCurrency = "VND"
	CardPushTransferPresentmentAmountCurrencyYer CardPushTransferPresentmentAmountCurrency = "YER"
	CardPushTransferPresentmentAmountCurrencyZmw CardPushTransferPresentmentAmountCurrency = "ZMW"
	CardPushTransferPresentmentAmountCurrencyZwg CardPushTransferPresentmentAmountCurrency = "ZWG"
)

// IsKnown reports whether CardPushTransferPresentmentAmountCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPushTransferPresentmentAmountCurrency) IsKnown() bool {
	switch r {
	case CardPushTransferPresentmentAmountCurrencyAfn, CardPushTransferPresentmentAmountCurrencyEur, CardPushTransferPresentmentAmountCurrencyAll, CardPushTransferPresentmentAmountCurrencyDzd, CardPushTransferPresentmentAmountCurrencyUsd, CardPushTransferPresentmentAmountCurrencyAoa, CardPushTransferPresentmentAmountCurrencyArs, CardPushTransferPresentmentAmountCurrencyAmd, CardPushTransferPresentmentAmountCurrencyAwg, CardPushTransferPresentmentAmountCurrencyAud, CardPushTransferPresentmentAmountCurrencyAzn, CardPushTransferPresentmentAmountCurrencyBsd, CardPushTransferPresentmentAmountCurrencyBhd, CardPushTransferPresentmentAmountCurrencyBdt, CardPushTransferPresentmentAmountCurrencyBbd, CardPushTransferPresentmentAmountCurrencyByn, CardPushTransferPresentmentAmountCurrencyBzd, CardPushTransferPresentmentAmountCurrencyBmd, CardPushTransferPresentmentAmountCurrencyInr, CardPushTransferPresentmentAmountCurrencyBtn, CardPushTransferPresentmentAmountCurrencyBob, CardPushTransferPresentmentAmountCurrencyBov, CardPushTransferPresentmentAmountCurrencyBam, CardPushTransferPresentmentAmountCurrencyBwp, CardPushTransferPresentmentAmountCurrencyNok, CardPushTransferPresentmentAmountCurrencyBrl, CardPushTransferPresentmentAmountCurrencyBnd, CardPushTransferPresentmentAmountCurrencyBgn, CardPushTransferPresentmentAmountCurrencyBif, CardPushTransferPresentmentAmountCurrencyCve, CardPushTransferPresentmentAmountCurrencyKhr, CardPushTransferPresentmentAmountCurrencyCad, CardPushTransferPresentmentAmountCurrencyKyd, CardPushTransferPresentmentAmountCurrencyClp, CardPushTransferPresentmentAmountCurrencyClf, CardPushTransferPresentmentAmountCurrencyCny, CardPushTransferPresentmentAmountCurrencyCop, CardPushTransferPresentmentAmountCurrencyCou, CardPushTransferPresentmentAmountCurrencyKmf, CardPushTransferPresentmentAmountCurrencyCdf, CardPushTransferPresentmentAmountCurrencyNzd, CardPushTransferPresentmentAmountCurrencyCrc, CardPushTransferPresentmentAmountCurrencyCup, CardPushTransferPresentmentAmountCurrencyCzk, CardPushTransferPresentmentAmountCurrencyDkk, CardPushTransferPresentmentAmountCurrencyDjf, CardPushTransferPresentmentAmountCurrencyDop, CardPushTransferPresentmentAmountCurrencyEgp, CardPushTransferPresentmentAmountCurrencySvc, CardPushTransferPresentmentAmountCurrencyErn, CardPushTransferPresentmentAmountCurrencySzl, CardPushTransferPresentmentAmountCurrencyEtb, CardPushTransferPresentmentAmountCurrencyFkp, CardPushTransferPresentmentAmountCurrencyFjd, CardPushTransferPresentmentAmountCurrencyGmd, CardPushTransferPresentmentAmountCurrencyGel, CardPushTransferPresentmentAmountCurrencyGhs, CardPushTransferPresentmentAmountCurrencyGip, CardPushTransferPresentmentAmountCurrencyGtq, CardPushTransferPresentmentAmountCurrencyGbp, CardPushTransferPresentmentAmountCurrencyGnf, CardPushTransferPresentmentAmountCurrencyGyd, CardPushTransferPresentmentAmountCurrencyHtg, CardPushTransferPresentmentAmountCurrencyHnl, CardPushTransferPresentmentAmountCurrencyHkd, CardPushTransferPresentmentAmountCurrencyHuf, CardPushTransferPresentmentAmountCurrencyIsk, CardPushTransferPresentmentAmountCurrencyIdr, CardPushTransferPresentmentAmountCurrencyIrr, CardPushTransferPresentmentAmountCurrencyIqd, CardPushTransferPresentmentAmountCurrencyIls, CardPushTransferPresentmentAmountCurrencyJmd, CardPushTransferPresentmentAmountCurrencyJpy, CardPushTransferPresentmentAmountCurrencyJod, CardPushTransferPresentmentAmountCurrencyKzt, CardPushTransferPresentmentAmountCurrencyKes, CardPushTransferPresentmentAmountCurrencyKpw, CardPushTransferPresentmentAmountCurrencyKrw, CardPushTransferPresentmentAmountCurrencyKwd, CardPushTransferPresentmentAmountCurrencyKgs, CardPushTransferPresentmentAmountCurrencyLak, CardPushTransferPresentmentAmountCurrencyLbp, CardPushTransferPresentmentAmountCurrencyLsl, CardPushTransferPresentmentAmountCurrencyZar, CardPushTransferPresentmentAmountCurrencyLrd, CardPushTransferPresentmentAmountCurrencyLyd, CardPushTransferPresentmentAmountCurrencyChf, CardPushTransferPresentmentAmountCurrencyMop, CardPushTransferPresentmentAmountCurrencyMkd, CardPushTransferPresentmentAmountCurrencyMga, CardPushTransferPresentmentAmountCurrencyMwk, CardPushTransferPresentmentAmountCurrencyMyr, CardPushTransferPresentmentAmountCurrencyMvr, CardPushTransferPresentmentAmountCurrencyMru, CardPushTransferPresentmentAmountCurrencyMur, CardPushTransferPresentmentAmountCurrencyMxn, CardPushTransferPresentmentAmountCurrencyMxv, CardPushTransferPresentmentAmountCurrencyMdl, CardPushTransferPresentmentAmountCurrencyMnt, CardPushTransferPresentmentAmountCurrencyMad, CardPushTransferPresentmentAmountCurrencyMzn, CardPushTransferPresentmentAmountCurrencyMmk, CardPushTransferPresentmentAmountCurrencyNad, CardPushTransferPresentmentAmountCurrencyNpr, CardPushTransferPresentmentAmountCurrencyNio, CardPushTransferPresentmentAmountCurrencyNgn, CardPushTransferPresentmentAmountCurrencyOmr, CardPushTransferPresentmentAmountCurrencyPkr, CardPushTransferPresentmentAmountCurrencyPab, CardPushTransferPresentmentAmountCurrencyPgk, CardPushTransferPresentmentAmountCurrencyPyg, CardPushTransferPresentmentAmountCurrencyPen, CardPushTransferPresentmentAmountCurrencyPhp, CardPushTransferPresentmentAmountCurrencyPln, CardPushTransferPresentmentAmountCurrencyQar, CardPushTransferPresentmentAmountCurrencyRon, CardPushTransferPresentmentAmountCurrencyRub, CardPushTransferPresentmentAmountCurrencyRwf, CardPushTransferPresentmentAmountCurrencyShp, CardPushTransferPresentmentAmountCurrencyWst, CardPushTransferPresentmentAmountCurrencyStn, CardPushTransferPresentmentAmountCurrencySar, CardPushTransferPresentmentAmountCurrencyRsd, CardPushTransferPresentmentAmountCurrencyScr, CardPushTransferPresentmentAmountCurrencySle, CardPushTransferPresentmentAmountCurrencySgd, CardPushTransferPresentmentAmountCurrencySbd, CardPushTransferPresentmentAmountCurrencySos, CardPushTransferPresentmentAmountCurrencySsp, CardPushTransferPresentmentAmountCurrencyLkr, CardPushTransferPresentmentAmountCurrencySdg, CardPushTransferPresentmentAmountCurrencySrd, CardPushTransferPresentmentAmountCurrencySek, CardPushTransferPresentmentAmountCurrencyChe, CardPushTransferPresentmentAmountCurrencyChw, CardPushTransferPresentmentAmountCurrencySyp, CardPushTransferPresentmentAmountCurrencyTwd, CardPushTransferPresentmentAmountCurrencyTjs, CardPushTransferPresentmentAmountCurrencyTzs, CardPushTransferPresentmentAmountCurrencyThb, CardPushTransferPresentmentAmountCurrencyTop, CardPushTransferPresentmentAmountCurrencyTtd, CardPushTransferPresentmentAmountCurrencyTnd, CardPushTransferPresentmentAmountCurrencyTry, CardPushTransferPresentmentAmountCurrencyTmt, CardPushTransferPresentmentAmountCurrencyUgx, CardPushTransferPresentmentAmountCurrencyUah, CardPushTransferPresentmentAmountCurrencyAed, CardPushTransferPresentmentAmountCurrencyUsn, CardPushTransferPresentmentAmountCurrencyUyu, CardPushTransferPresentmentAmountCurrencyUyi, CardPushTransferPresentmentAmountCurrencyUyw, CardPushTransferPresentmentAmountCurrencyUzs, CardPushTransferPresentmentAmountCurrencyVuv, CardPushTransferPresentmentAmountCurrencyVes, CardPushTransferPresentmentAmountCurrencyVed, CardPushTransferPresentmentAmountCurrencyVnd, CardPushTransferPresentmentAmountCurrencyYer, CardPushTransferPresentmentAmountCurrencyZmw, CardPushTransferPresentmentAmountCurrencyZwg:
		return true
	}
	return false
}

// CardPushTransferRoute the card network route used for the transfer.
type CardPushTransferRoute string

const (
	CardPushTransferRouteVisa       CardPushTransferRoute = "visa"
	CardPushTransferRouteMastercard CardPushTransferRoute = "mastercard"
	CardPushTransferRoutePulse      CardPushTransferRoute = "pulse"
)

// IsKnown reports whether CardPushTransferRoute is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPushTransferRoute) IsKnown() bool {
	switch r {
	case CardPushTransferRouteVisa, CardPushTransferRouteMastercard, CardPushTransferRoutePulse:
		return true
	}
	return false
}

// CardPushTransferStatus the lifecycle status of the transfer.
type CardPushTransferStatus string

const (
	CardPushTransferStatusPendingApproval   CardPushTransferStatus = "pending_approval"
	CardPushTransferStatusCanceled          CardPushTransferStatus = "canceled"
	CardPushTransferStatusPendingSubmission CardPushTransferStatus = "pending_submission"
	CardPushTransferStatusPendingReviewing  CardPushTransferStatus = "pending_reviewing"
	CardPushTransferStatusRequiresAttention CardPushTransferStatus = "requires_attention"
	CardPushTransferStatusSubmitted         CardPushTransferStatus = "submitted"
	CardPushTransferStatusComplete          CardPushTransferStatus = "complete"
	CardPushTransferStatusDeclined          CardPushTransferStatus = "declined"
)

// IsKnown reports whether CardPushTransferStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPushTransferStatus) IsKnown() bool {
	switch r {
	case CardPushTransferStatusPendingApproval, CardPushTransferStatusCanceled, CardPushTransferStatusPendingSubmission, CardPushTransferStatusPendingReviewing, CardPushTransferStatusRequiresAttention, CardPushTransferStatusSubmitted, CardPushTransferStatusComplete, CardPushTransferStatusDeclined:
		return true
	}
	return false
}

// CardPushTransferType A constant representing the object's type. For this
// resource it will always be
// `card_push_transfer`.
type CardPushTransferType string

const (
	CardPushTransferTypeCardPushTransfer CardPushTransferType = "card_push_transfer"
)

// IsKnown reports whether CardPushTransferType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPushTransferType) IsKnown() bool {
	return r == CardPushTransferTypeCardPushTransfer
}

// CardPushTransferCreateParamsBusinessApplicationIdentifier the Business
// Application Identifier describes the type of transaction being
// performed. Your program must be approved for the specified Business
// Application
// Identifier in order to use it.
type CardPushTransferCreateParamsBusinessApplicationIdentifier string

const (
	CardPushTransferCreateParamsBusinessApplicationIdentifierAccountToAccount           CardPushTransferCreateParamsBusinessApplicationIdentifier = "account_to_account"
	CardPushTransferCreateParamsBusinessApplicationIdentifierBusinessToBusiness         CardPushTransferCreateParamsBusinessApplicationIdentifier = "business_to_business"
	CardPushTransferCreateParamsBusinessApplicationIdentifierMoneyTransferBankInitiated CardPushTransferCreateParamsBusinessApplicationIdentifier = "money_transfer_bank_initiated"
	CardPushTransferCreateParamsBusinessApplicationIdentifierNonCardBillPayment         CardPushTransferCreateParamsBusinessApplicationIdentifier = "non_card_bill_payment"
	CardPushTransferCreateParamsBusinessApplicationIdentifierConsumerBillPayment        CardPushTransferCreateParamsBusinessApplicationIdentifier = "consumer_bill_payment"
	CardPushTransferCreateParamsBusinessApplicationIdentifierCardBillPayment            CardPushTransferCreateParamsBusinessApplicationIdentifier = "card_bill_payment"
	CardPushTransferCreateParamsBusinessApplicationIdentifierFundsDisbursement          CardPushTransferCreateParamsBusinessApplicationIdentifier = "funds_disbursement"
	CardPushTransferCreateParamsBusinessApplicationIdentifierFundsTransfer              CardPushTransferCreateParamsBusinessApplicationIdentifier = "funds_transfer"
	CardPushTransferCreateParamsBusinessApplicationIdentifierLoyaltyAndOffers           CardPushTransferCreateParamsBusinessApplicationIdentifier = "loyalty_and_offers"
	CardPushTransferCreateParamsBusinessApplicationIdentifierMerchantDisbursement       CardPushTransferCreateParamsBusinessApplicationIdentifier = "merchant_disbursement"
	CardPushTransferCreateParamsBusinessApplicationIdentifierMerchantPayment            CardPushTransferCreateParamsBusinessApplicationIdentifier = "merchant_payment"
	CardPushTransferCreateParamsBusinessApplicationIdentifierPersonToPerson             CardPushTransferCreateParamsBusinessApplicationIdentifier = "person_to_person"
	CardPushTransferCreateParamsBusinessApplicationIdentifierTopUp                      CardPushTransferCreateParamsBusinessApplicationIdentifier = "top_up"
	CardPushTransferCreateParamsBusinessApplicationIdentifierWalletTransfer             CardPushTransferCreateParamsBusinessApplicationIdentifier = "wallet_transfer"
)

// IsKnown reports whether CardPushTransferCreateParamsBusinessApplicationIdentifier is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPushTransferCreateParamsBusinessApplicationIdentifier) IsKnown() bool {
	switch r {
	case CardPushTransferCreateParamsBusinessApplicationIdentifierAccountToAccount, CardPushTransferCreateParamsBusinessApplicationIdentifierBusinessToBusiness, CardPushTransferCreateParamsBusinessApplicationIdentifierMoneyTransferBankInitiated, CardPushTransferCreateParamsBusinessApplicationIdentifierNonCardBillPayment, CardPushTransferCreateParamsBusinessApplicationIdentifierConsumerBillPayment, CardPushTransferCreateParamsBusinessApplicationIdentifierCardBillPayment, CardPushTransferCreateParamsBusinessApplicationIdentifierFundsDisbursement, CardPushTransferCreateParamsBusinessApplicationIdentifierFundsTransfer, CardPushTransferCreateParamsBusinessApplicationIdentifierLoyaltyAndOffers, CardPushTransferCreateParamsBusinessApplicationIdentifierMerchantDisbursement, CardPushTransferCreateParamsBusinessApplicationIdentifierMerchantPayment, CardPushTransferCreateParamsBusinessApplicationIdentifierPersonToPerson, CardPushTransferCreateParamsBusinessApplicationIdentifierTopUp, CardPushTransferCreateParamsBusinessApplicationIdentifierWalletTransfer:
		return true
	}
	return false
}

// CardPushTransferCreateParamsPresentmentAmountCurrency the ISO 4217 currency
// code representing the currency of the amount.
type CardPushTransferCreateParamsPresentmentAmountCurrency string

const (
	CardPushTransferCreateParamsPresentmentAmountCurrencyAfn CardPushTransferCreateParamsPresentmentAmountCurrency = "AFN"
	CardPushTransferCreateParamsPresentmentAmountCurrencyEur CardPushTransferCreateParamsPresentmentAmountCurrency = "EUR"
	CardPushTransferCreateParamsPresentmentAmountCurrencyAll CardPushTransferCreateParamsPresentmentAmountCurrency = "ALL"
	CardPushTransferCreateParamsPresentmentAmountCurrencyDzd CardPushTransferCreateParamsPresentmentAmountCurrency = "DZD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyUsd CardPushTransferCreateParamsPresentmentAmountCurrency = "USD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyAoa CardPushTransferCreateParamsPresentmentAmountCurrency = "AOA"
	CardPushTransferCreateParamsPresentmentAmountCurrencyArs CardPushTransferCreateParamsPresentmentAmountCurrency = "ARS"
	CardPushTransferCreateParamsPresentmentAmountCurrencyAmd CardPushTransferCreateParamsPresentmentAmountCurrency = "AMD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyAwg CardPushTransferCreateParamsPresentmentAmountCurrency = "AWG"
	CardPushTransferCreateParamsPresentmentAmountCurrencyAud CardPushTransferCreateParamsPresentmentAmountCurrency = "AUD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyAzn CardPushTransferCreateParamsPresentmentAmountCurrency = "AZN"
	CardPushTransferCreateParamsPresentmentAmountCurrencyBsd CardPushTransferCreateParamsPresentmentAmountCurrency = "BSD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyBhd CardPushTransferCreateParamsPresentmentAmountCurrency = "BHD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyBdt CardPushTransferCreateParamsPresentmentAmountCurrency = "BDT"
	CardPushTransferCreateParamsPresentmentAmountCurrencyBbd CardPushTransferCreateParamsPresentmentAmountCurrency = "BBD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyByn CardPushTransferCreateParamsPresentmentAmountCurrency = "BYN"
	CardPushTransferCreateParamsPresentmentAmountCurrencyBzd CardPushTransferCreateParamsPresentmentAmountCurrency = "BZD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyBmd CardPushTransferCreateParamsPresentmentAmountCurrency = "BMD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyInr CardPushTransferCreateParamsPresentmentAmountCurrency = "INR"
	CardPushTransferCreateParamsPresentmentAmountCurrencyBtn CardPushTransferCreateParamsPresentmentAmountCurrency = "BTN"
	CardPushTransferCreateParamsPresentmentAmountCurrencyBob CardPushTransferCreateParamsPresentmentAmountCurrency = "BOB"
	CardPushTransferCreateParamsPresentmentAmountCurrencyBov CardPushTransferCreateParamsPresentmentAmountCurrency = "BOV"
	CardPushTransferCreateParamsPresentmentAmountCurrencyBam CardPushTransferCreateParamsPresentmentAmountCurrency = "BAM"
	CardPushTransferCreateParamsPresentmentAmountCurrencyBwp CardPushTransferCreateParamsPresentmentAmountCurrency = "BWP"
	CardPushTransferCreateParamsPresentmentAmountCurrencyNok CardPushTransferCreateParamsPresentmentAmountCurrency = "NOK"
	CardPushTransferCreateParamsPresentmentAmountCurrencyBrl CardPushTransferCreateParamsPresentmentAmountCurrency = "BRL"
	CardPushTransferCreateParamsPresentmentAmountCurrencyBnd CardPushTransferCreateParamsPresentmentAmountCurrency = "BND"
	CardPushTransferCreateParamsPresentmentAmountCurrencyBgn CardPushTransferCreateParamsPresentmentAmountCurrency = "BGN"
	CardPushTransferCreateParamsPresentmentAmountCurrencyBif CardPushTransferCreateParamsPresentmentAmountCurrency = "BIF"
	CardPushTransferCreateParamsPresentmentAmountCurrencyCve CardPushTransferCreateParamsPresentmentAmountCurrency = "CVE"
	CardPushTransferCreateParamsPresentmentAmountCurrencyKhr CardPushTransferCreateParamsPresentmentAmountCurrency = "KHR"
	CardPushTransferCreateParamsPresentmentAmountCurrencyCad CardPushTransferCreateParamsPresentmentAmountCurrency = "CAD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyKyd CardPushTransferCreateParamsPresentmentAmountCurrency = "KYD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyClp CardPushTransferCreateParamsPresentmentAmountCurrency = "CLP"
	CardPushTransferCreateParamsPresentmentAmountCurrencyClf CardPushTransferCreateParamsPresentmentAmountCurrency = "CLF"
	CardPushTransferCreateParamsPresentmentAmountCurrencyCny CardPushTransferCreateParamsPresentmentAmountCurrency = "CNY"
	CardPushTransferCreateParamsPresentmentAmountCurrencyCop CardPushTransferCreateParamsPresentmentAmountCurrency = "COP"
	CardPushTransferCreateParamsPresentmentAmountCurrencyCou CardPushTransferCreateParamsPresentmentAmountCurrency = "COU"
	CardPushTransferCreateParamsPresentmentAmountCurrencyKmf CardPushTransferCreateParamsPresentmentAmountCurrency = "KMF"
	CardPushTransferCreateParamsPresentmentAmountCurrencyCdf CardPushTransferCreateParamsPresentmentAmountCurrency = "CDF"
	CardPushTransferCreateParamsPresentmentAmountCurrencyNzd CardPushTransferCreateParamsPresentmentAmountCurrency = "NZD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyCrc CardPushTransferCreateParamsPresentmentAmountCurrency = "CRC"
	CardPushTransferCreateParamsPresentmentAmountCurrencyCup CardPushTransferCreateParamsPresentmentAmountCurrency = "CUP"
	CardPushTransferCreateParamsPresentmentAmountCurrencyCzk CardPushTransferCreateParamsPresentmentAmountCurrency = "CZK"
	CardPushTransferCreateParamsPresentmentAmountCurrencyDkk CardPushTransferCreateParamsPresentmentAmountCurrency = "DKK"
	CardPushTransferCreateParamsPresentmentAmountCurrencyDjf CardPushTransferCreateParamsPresentmentAmountCurrency = "DJF"
	CardPushTransferCreateParamsPresentmentAmountCurrencyDop CardPushTransferCreateParamsPresentmentAmountCurrency = "DOP"
	CardPushTransferCreateParamsPresentmentAmountCurrencyEgp CardPushTransferCreateParamsPresentmentAmountCurrency = "EGP"
	CardPushTransferCreateParamsPresentmentAmountCurrencySvc CardPushTransferCreateParamsPresentmentAmountCurrency = "SVC"
	CardPushTransferCreateParamsPresentmentAmountCurrencyErn CardPushTransferCreateParamsPresentmentAmountCurrency = "ERN"
	CardPushTransferCreateParamsPresentmentAmountCurrencySzl CardPushTransferCreateParamsPresentmentAmountCurrency = "SZL"
	CardPushTransferCreateParamsPresentmentAmountCurrencyEtb CardPushTransferCreateParamsPresentmentAmountCurrency = "ETB"
	CardPushTransferCreateParamsPresentmentAmountCurrencyFkp CardPushTransferCreateParamsPresentmentAmountCurrency = "FKP"
	CardPushTransferCreateParamsPresentmentAmountCurrencyFjd CardPushTransferCreateParamsPresentmentAmountCurrency = "FJD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyGmd CardPushTransferCreateParamsPresentmentAmountCurrency = "GMD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyGel CardPushTransferCreateParamsPresentmentAmountCurrency = "GEL"
	CardPushTransferCreateParamsPresentmentAmountCurrencyGhs CardPushTransferCreateParamsPresentmentAmountCurrency = "GHS"
	CardPushTransferCreateParamsPresentmentAmountCurrencyGip CardPushTransferCreateParamsPresentmentAmountCurrency = "GIP"
	CardPushTransferCreateParamsPresentmentAmountCurrencyGtq CardPushTransferCreateParamsPresentmentAmountCurrency = "GTQ"
	CardPushTransferCreateParamsPresentmentAmountCurrencyGbp CardPushTransferCreateParamsPresentmentAmountCurrency = "GBP"
	CardPushTransferCreateParamsPresentmentAmountCurrencyGnf CardPushTransferCreateParamsPresentmentAmountCurrency = "GNF"
	CardPushTransferCreateParamsPresentmentAmountCurrencyGyd CardPushTransferCreateParamsPresentmentAmountCurrency = "GYD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyHtg CardPushTransferCreateParamsPresentmentAmountCurrency = "HTG"
	CardPushTransferCreateParamsPresentmentAmountCurrencyHnl CardPushTransferCreateParamsPresentmentAmountCurrency = "HNL"
	CardPushTransferCreateParamsPresentmentAmountCurrencyHkd CardPushTransferCreateParamsPresentmentAmountCurrency = "HKD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyHuf CardPushTransferCreateParamsPresentmentAmountCurrency = "HUF"
	CardPushTransferCreateParamsPresentmentAmountCurrencyIsk CardPushTransferCreateParamsPresentmentAmountCurrency = "ISK"
	CardPushTransferCreateParamsPresentmentAmountCurrencyIdr CardPushTransferCreateParamsPresentmentAmountCurrency = "IDR"
	CardPushTransferCreateParamsPresentmentAmountCurrencyIrr CardPushTransferCreateParamsPresentmentAmountCurrency = "IRR"
	CardPushTransferCreateParamsPresentmentAmountCurrencyIqd CardPushTransferCreateParamsPresentmentAmountCurrency = "IQD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyIls CardPushTransferCreateParamsPresentmentAmountCurrency = "ILS"
	CardPushTransferCreateParamsPresentmentAmountCurrencyJmd CardPushTransferCreateParamsPresentmentAmountCurrency = "JMD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyJpy CardPushTransferCreateParamsPresentmentAmountCurrency = "JPY"
	CardPushTransferCreateParamsPresentmentAmountCurrencyJod CardPushTransferCreateParamsPresentmentAmountCurrency = "JOD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyKzt CardPushTransferCreateParamsPresentmentAmountCurrency = "KZT"
	CardPushTransferCreateParamsPresentmentAmountCurrencyKes CardPushTransferCreateParamsPresentmentAmountCurrency = "KES"
	CardPushTransferCreateParamsPresentmentAmountCurrencyKpw CardPushTransferCreateParamsPresentmentAmountCurrency = "KPW"
	CardPushTransferCreateParamsPresentmentAmountCurrencyKrw CardPushTransferCreateParamsPresentmentAmountCurrency = "KRW"
	CardPushTransferCreateParamsPresentmentAmountCurrencyKwd CardPushTransferCreateParamsPresentmentAmountCurrency = "KWD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyKgs CardPushTransferCreateParamsPresentmentAmountCurrency = "KGS"
	CardPushTransferCreateParamsPresentmentAmountCurrencyLak CardPushTransferCreateParamsPresentmentAmountCurrency = "LAK"
	CardPushTransferCreateParamsPresentmentAmountCurrencyLbp CardPushTransferCreateParamsPresentmentAmountCurrency = "LBP"
	CardPushTransferCreateParamsPresentmentAmountCurrencyLsl CardPushTransferCreateParamsPresentmentAmountCurrency = "LSL"
	CardPushTransferCreateParamsPresentmentAmountCurrencyZar CardPushTransferCreateParamsPresentmentAmountCurrency = "ZAR"
	CardPushTransferCreateParamsPresentmentAmountCurrencyLrd CardPushTransferCreateParamsPresentmentAmountCurrency = "LRD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyLyd CardPushTransferCreateParamsPresentmentAmountCurrency = "LYD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyChf CardPushTransferCreateParamsPresentmentAmountCurrency = "CHF"
	CardPushTransferCreateParamsPresentmentAmountCurrencyMop CardPushTransferCreateParamsPresentmentAmountCurrency = "MOP"
	CardPushTransferCreateParamsPresentmentAmountCurrencyMkd CardPushTransferCreateParamsPresentmentAmountCurrency = "MKD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyMga CardPushTransferCreateParamsPresentmentAmountCurrency = "MGA"
	CardPushTransferCreateParamsPresentmentAmountCurrencyMwk CardPushTransferCreateParamsPresentmentAmountCurrency = "MWK"
	CardPushTransferCreateParamsPresentmentAmountCurrencyMyr CardPushTransferCreateParamsPresentmentAmountCurrency = "MYR"
	CardPushTransferCreateParamsPresentmentAmountCurrencyMvr CardPushTransferCreateParamsPresentmentAmountCurrency = "MVR"
	CardPushTransferCreateParamsPresentmentAmountCurrencyMru CardPushTransferCreateParamsPresentmentAmountCurrency = "MRU"
	CardPushTransferCreateParamsPresentmentAmountCurrencyMur CardPushTransferCreateParamsPresentmentAmountCurrency = "MUR"
	CardPushTransferCreateParamsPresentmentAmountCurrencyMxn CardPushTransferCreateParamsPresentmentAmountCurrency = "MXN"
	CardPushTransferCreateParamsPresentmentAmountCurrencyMxv CardPushTransferCreateParamsPresentmentAmountCurrency = "MXV"
	CardPushTransferCreateParamsPresentmentAmountCurrencyMdl CardPushTransferCreateParamsPresentmentAmountCurrency = "MDL"
	CardPushTransferCreateParamsPresentmentAmountCurrencyMnt CardPushTransferCreateParamsPresentmentAmountCurrency = "MNT"
	CardPushTransferCreateParamsPresentmentAmountCurrencyMad CardPushTransferCreateParamsPresentmentAmountCurrency = "MAD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyMzn CardPushTransferCreateParamsPresentmentAmountCurrency = "MZN"
	CardPushTransferCreateParamsPresentmentAmountCurrencyMmk CardPushTransferCreateParamsPresentmentAmountCurrency = "MMK"
	CardPushTransferCreateParamsPresentmentAmountCurrencyNad CardPushTransferCreateParamsPresentmentAmountCurrency = "NAD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyNpr CardPushTransferCreateParamsPresentmentAmountCurrency = "NPR"
	CardPushTransferCreateParamsPresentmentAmountCurrencyNio CardPushTransferCreateParamsPresentmentAmountCurrency = "NIO"
	CardPushTransferCreateParamsPresentmentAmountCurrencyNgn CardPushTransferCreateParamsPresentmentAmountCurrency = "NGN"
	CardPushTransferCreateParamsPresentmentAmountCurrencyOmr CardPushTransferCreateParamsPresentmentAmountCurrency = "OMR"
	CardPushTransferCreateParamsPresentmentAmountCurrencyPkr CardPushTransferCreateParamsPresentmentAmountCurrency = "PKR"
	CardPushTransferCreateParamsPresentmentAmountCurrencyPab CardPushTransferCreateParamsPresentmentAmountCurrency = "PAB"
	CardPushTransferCreateParamsPresentmentAmountCurrencyPgk CardPushTransferCreateParamsPresentmentAmountCurrency = "PGK"
	CardPushTransferCreateParamsPresentmentAmountCurrencyPyg CardPushTransferCreateParamsPresentmentAmountCurrency = "PYG"
	CardPushTransferCreateParamsPresentmentAmountCurrencyPen CardPushTransferCreateParamsPresentmentAmountCurrency = "PEN"
	CardPushTransferCreateParamsPresentmentAmountCurrencyPhp CardPushTransferCreateParamsPresentmentAmountCurrency = "PHP"
	CardPushTransferCreateParamsPresentmentAmountCurrencyPln CardPushTransferCreateParamsPresentmentAmountCurrency = "PLN"
	CardPushTransferCreateParamsPresentmentAmountCurrencyQar CardPushTransferCreateParamsPresentmentAmountCurrency = "QAR"
	CardPushTransferCreateParamsPresentmentAmountCurrencyRon CardPushTransferCreateParamsPresentmentAmountCurrency = "RON"
	CardPushTransferCreateParamsPresentmentAmountCurrencyRub CardPushTransferCreateParamsPresentmentAmountCurrency = "RUB"
	CardPushTransferCreateParamsPresentmentAmountCurrencyRwf CardPushTransferCreateParamsPresentmentAmountCurrency = "RWF"
	CardPushTransferCreateParamsPresentmentAmountCurrencyShp CardPushTransferCreateParamsPresentmentAmountCurrency = "SHP"
	CardPushTransferCreateParamsPresentmentAmountCurrencyWst CardPushTransferCreateParamsPresentmentAmountCurrency = "WST"
	CardPushTransferCreateParamsPresentmentAmountCurrencyStn CardPushTransferCreateParamsPresentmentAmountCurrency = "STN"
	CardPushTransferCreateParamsPresentmentAmountCurrencySar CardPushTransferCreateParamsPresentmentAmountCurrency = "SAR"
	CardPushTransferCreateParamsPresentmentAmountCurrencyRsd CardPushTransferCreateParamsPresentmentAmountCurrency = "RSD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyScr CardPushTransferCreateParamsPresentmentAmountCurrency = "SCR"
	CardPushTransferCreateParamsPresentmentAmountCurrencySle CardPushTransferCreateParamsPresentmentAmountCurrency = "SLE"
	CardPushTransferCreateParamsPresentmentAmountCurrencySgd CardPushTransferCreateParamsPresentmentAmountCurrency = "SGD"
	CardPushTransferCreateParamsPresentmentAmountCurrencySbd CardPushTransferCreateParamsPresentmentAmountCurrency = "SBD"
	CardPushTransferCreateParamsPresentmentAmountCurrencySos CardPushTransferCreateParamsPresentmentAmountCurrency = "SOS"
	CardPushTransferCreateParamsPresentmentAmountCurrencySsp CardPushTransferCreateParamsPresentmentAmountCurrency = "SSP"
	CardPushTransferCreateParamsPresentmentAmountCurrencyLkr CardPushTransferCreateParamsPresentmentAmountCurrency = "LKR"
	CardPushTransferCreateParamsPresentmentAmountCurrencySdg CardPushTransferCreateParamsPresentmentAmountCurrency = "SDG"
	CardPushTransferCreateParamsPresentmentAmountCurrencySrd CardPushTransferCreateParamsPresentmentAmountCurrency = "SRD"
	CardPushTransferCreateParamsPresentmentAmountCurrencySek CardPushTransferCreateParamsPresentmentAmountCurrency = "SEK"
	CardPushTransferCreateParamsPresentmentAmountCurrencyChe CardPushTransferCreateParamsPresentmentAmountCurrency = "CHE"
	CardPushTransferCreateParamsPresentmentAmountCurrencyChw CardPushTransferCreateParamsPresentmentAmountCurrency = "CHW"
	CardPushTransferCreateParamsPresentmentAmountCurrencySyp CardPushTransferCreateParamsPresentmentAmountCurrency = "SYP"
	CardPushTransferCreateParamsPresentmentAmountCurrencyTwd CardPushTransferCreateParamsPresentmentAmountCurrency = "TWD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyTjs CardPushTransferCreateParamsPresentmentAmountCurrency = "TJS"
	CardPushTransferCreateParamsPresentmentAmountCurrencyTzs CardPushTransferCreateParamsPresentmentAmountCurrency = "TZS"
	CardPushTransferCreateParamsPresentmentAmountCurrencyThb CardPushTransferCreateParamsPresentmentAmountCurrency = "THB"
	CardPushTransferCreateParamsPresentmentAmountCurrencyTop CardPushTransferCreateParamsPresentmentAmountCurrency = "TOP"
	CardPushTransferCreateParamsPresentmentAmountCurrencyTtd CardPushTransferCreateParamsPresentmentAmountCurrency = "TTD"
	CardPushTransferCreateParamsPresentmentAmountCurrencyTnd CardPushTransferCreateParamsPresentmentAmountCurrency = "TND"
	CardPushTransferCreateParamsPresentmentAmountCurrencyTry CardPushTransferCreateParamsPresentmentAmountCurrency = "TRY"
	CardPushTransferCreateParamsPresentmentAmountCurrencyTmt CardPushTransferCreateParamsPresentmentAmountCurrency = "TMT"
	CardPushTransferCreateParamsPresentmentAmountCurrencyUgx CardPushTransferCreateParamsPresentmentAmountCurrency = "UGX"
	CardPushTransferCreateParamsPresentmentAmountCurrencyUah CardPushTransferCreateParamsPresentmentAmountCurrency = "UAH"
	CardPushTransferCreateParamsPresentmentAmountCurrencyAed CardPushTransferCreateParamsPresentmentAmountCurrency = "AED"
	CardPushTransferCreateParamsPresentmentAmountCurrencyUsn CardPushTransferCreateParamsPresentmentAmountCurrency = "USN"
	CardPushTransferCreateParamsPresentmentAmountCurrencyUyu CardPushTransferCreateParamsPresentmentAmountCurrency = "UYU"
	CardPushTransferCreateParamsPresentmentAmountCurrencyUyi CardPushTransferCreateParamsPresentmentAmountCurrency = "UYI"
	CardPushTransferCreateParamsPresentmentAmountCurrencyUyw CardPushTransferCreateParamsPresentmentAmountCurrency = "UYW"
	CardPushTransferCreateParamsPresentmentAmountCurrencyUzs CardPushTransferCreateParamsPresentmentAmountCurrency = "UZS"
	CardPushTransferCreateParamsPresentmentAmountCurrencyVuv CardPushTransferCreateParamsPresentmentAmountCurrency = "VUV"
	CardPushTransferCreateParamsPresentmentAmountCurrencyVes CardPushTransferCreateParamsPresentmentAmountCurrency = "VES"
	CardPushTransferCreateParamsPresentmentAmountCurrencyVed CardPushTransferCreateParamsPresentmentAmountCurrency = "VED"
	CardPushTransferCreateParamsPresentmentAmountCurrencyVnd CardPushTransferCreateParamsPresentmentAmountCurrency = "VND"
	CardPushTransferCreateParamsPresentmentAmountCurrencyYer CardPushTransferCreateParamsPresentmentAmountCurrency = "YER"
	CardPushTransferCreateParamsPresentmentAmountCurrencyZmw CardPushTransferCreateParamsPresentmentAmountCurrency = "ZMW"
	CardPushTransferCreateParamsPresentmentAmountCurrencyZwg CardPushTransferCreateParamsPresentmentAmountCurrency = "ZWG"
)

// IsKnown reports whether CardPushTransferCreateParamsPresentmentAmountCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPushTransferCreateParamsPresentmentAmountCurrency) IsKnown() bool {
	switch r {
	case CardPushTransferCreateParamsPresentmentAmountCurrencyAfn, CardPushTransferCreateParamsPresentmentAmountCurrencyEur, CardPushTransferCreateParamsPresentmentAmountCurrencyAll, CardPushTransferCreateParamsPresentmentAmountCurrencyDzd, CardPushTransferCreateParamsPresentmentAmountCurrencyUsd, CardPushTransferCreateParamsPresentmentAmountCurrencyAoa, CardPushTransferCreateParamsPresentmentAmountCurrencyArs, CardPushTransferCreateParamsPresentmentAmountCurrencyAmd, CardPushTransferCreateParamsPresentmentAmountCurrencyAwg, CardPushTransferCreateParamsPresentmentAmountCurrencyAud, CardPushTransferCreateParamsPresentmentAmountCurrencyAzn, CardPushTransferCreateParamsPresentmentAmountCurrencyBsd, CardPushTransferCreateParamsPresentmentAmountCurrencyBhd, CardPushTransferCreateParamsPresentmentAmountCurrencyBdt, CardPushTransferCreateParamsPresentmentAmountCurrencyBbd, CardPushTransferCreateParamsPresentmentAmountCurrencyByn, CardPushTransferCreateParamsPresentmentAmountCurrencyBzd, CardPushTransferCreateParamsPresentmentAmountCurrencyBmd, CardPushTransferCreateParamsPresentmentAmountCurrencyInr, CardPushTransferCreateParamsPresentmentAmountCurrencyBtn, CardPushTransferCreateParamsPresentmentAmountCurrencyBob, CardPushTransferCreateParamsPresentmentAmountCurrencyBov, CardPushTransferCreateParamsPresentmentAmountCurrencyBam, CardPushTransferCreateParamsPresentmentAmountCurrencyBwp, CardPushTransferCreateParamsPresentmentAmountCurrencyNok, CardPushTransferCreateParamsPresentmentAmountCurrencyBrl, CardPushTransferCreateParamsPresentmentAmountCurrencyBnd, CardPushTransferCreateParamsPresentmentAmountCurrencyBgn, CardPushTransferCreateParamsPresentmentAmountCurrencyBif, CardPushTransferCreateParamsPresentmentAmountCurrencyCve, CardPushTransferCreateParamsPresentmentAmountCurrencyKhr, CardPushTransferCreateParamsPresentmentAmountCurrencyCad, CardPushTransferCreateParamsPresentmentAmountCurrencyKyd, CardPushTransferCreateParamsPresentmentAmountCurrencyClp, CardPushTransferCreateParamsPresentmentAmountCurrencyClf, CardPushTransferCreateParamsPresentmentAmountCurrencyCny, CardPushTransferCreateParamsPresentmentAmountCurrencyCop, CardPushTransferCreateParamsPresentmentAmountCurrencyCou, CardPushTransferCreateParamsPresentmentAmountCurrencyKmf, CardPushTransferCreateParamsPresentmentAmountCurrencyCdf, CardPushTransferCreateParamsPresentmentAmountCurrencyNzd, CardPushTransferCreateParamsPresentmentAmountCurrencyCrc, CardPushTransferCreateParamsPresentmentAmountCurrencyCup, CardPushTransferCreateParamsPresentmentAmountCurrencyCzk, CardPushTransferCreateParamsPresentmentAmountCurrencyDkk, CardPushTransferCreateParamsPresentmentAmountCurrencyDjf, CardPushTransferCreateParamsPresentmentAmountCurrencyDop, CardPushTransferCreateParamsPresentmentAmountCurrencyEgp, CardPushTransferCreateParamsPresentmentAmountCurrencySvc, CardPushTransferCreateParamsPresentmentAmountCurrencyErn, CardPushTransferCreateParamsPresentmentAmountCurrencySzl, CardPushTransferCreateParamsPresentmentAmountCurrencyEtb, CardPushTransferCreateParamsPresentmentAmountCurrencyFkp, CardPushTransferCreateParamsPresentmentAmountCurrencyFjd, CardPushTransferCreateParamsPresentmentAmountCurrencyGmd, CardPushTransferCreateParamsPresentmentAmountCurrencyGel, CardPushTransferCreateParamsPresentmentAmountCurrencyGhs, CardPushTransferCreateParamsPresentmentAmountCurrencyGip, CardPushTransferCreateParamsPresentmentAmountCurrencyGtq, CardPushTransferCreateParamsPresentmentAmountCurrencyGbp, CardPushTransferCreateParamsPresentmentAmountCurrencyGnf, CardPushTransferCreateParamsPresentmentAmountCurrencyGyd, CardPushTransferCreateParamsPresentmentAmountCurrencyHtg, CardPushTransferCreateParamsPresentmentAmountCurrencyHnl, CardPushTransferCreateParamsPresentmentAmountCurrencyHkd, CardPushTransferCreateParamsPresentmentAmountCurrencyHuf, CardPushTransferCreateParamsPresentmentAmountCurrencyIsk, CardPushTransferCreateParamsPresentmentAmountCurrencyIdr, CardPushTransferCreateParamsPresentmentAmountCurrencyIrr, CardPushTransferCreateParamsPresentmentAmountCurrencyIqd, CardPushTransferCreateParamsPresentmentAmountCurrencyIls, CardPushTransferCreateParamsPresentmentAmountCurrencyJmd, CardPushTransferCreateParamsPresentmentAmountCurrencyJpy, CardPushTransferCreateParamsPresentmentAmountCurrencyJod, CardPushTransferCreateParamsPresentmentAmountCurrencyKzt, CardPushTransferCreateParamsPresentmentAmountCurrencyKes, CardPushTransferCreateParamsPresentmentAmountCurrencyKpw, CardPushTransferCreateParamsPresentmentAmountCurrencyKrw, CardPushTransferCreateParamsPresentmentAmountCurrencyKwd, CardPushTransferCreateParamsPresentmentAmountCurrencyKgs, CardPushTransferCreateParamsPresentmentAmountCurrencyLak, CardPushTransferCreateParamsPresentmentAmountCurrencyLbp, CardPushTransferCreateParamsPresentmentAmountCurrencyLsl, CardPushTransferCreateParamsPresentmentAmountCurrencyZar, CardPushTransferCreateParamsPresentmentAmountCurrencyLrd, CardPushTransferCreateParamsPresentmentAmountCurrencyLyd, CardPushTransferCreateParamsPresentmentAmountCurrencyChf, CardPushTransferCreateParamsPresentmentAmountCurrencyMop, CardPushTransferCreateParamsPresentmentAmountCurrencyMkd, CardPushTransferCreateParamsPresentmentAmountCurrencyMga, CardPushTransferCreateParamsPresentmentAmountCurrencyMwk, CardPushTransferCreateParamsPresentmentAmountCurrencyMyr, CardPushTransferCreateParamsPresentmentAmountCurrencyMvr, CardPushTransferCreateParamsPresentmentAmountCurrencyMru, CardPushTransferCreateParamsPresentmentAmountCurrencyMur, CardPushTransferCreateParamsPresentmentAmountCurrencyMxn, CardPushTransferCreateParamsPresentmentAmountCurrencyMxv, CardPushTransferCreateParamsPresentmentAmountCurrencyMdl, CardPushTransferCreateParamsPresentmentAmountCurrencyMnt, CardPushTransferCreateParamsPresentmentAmountCurrencyMad, CardPushTransferCreateParamsPresentmentAmountCurrencyMzn, CardPushTransferCreateParamsPresentmentAmountCurrencyMmk, CardPushTransferCreateParamsPresentmentAmountCurrencyNad, CardPushTransferCreateParamsPresentmentAmountCurrencyNpr, CardPushTransferCreateParamsPresentmentAmountCurrencyNio, CardPushTransferCreateParamsPresentmentAmountCurrencyNgn, CardPushTransferCreateParamsPresentmentAmountCurrencyOmr, CardPushTransferCreateParamsPresentmentAmountCurrencyPkr, CardPushTransferCreateParamsPresentmentAmountCurrencyPab, CardPushTransferCreateParamsPresentmentAmountCurrencyPgk, CardPushTransferCreateParamsPresentmentAmountCurrencyPyg, CardPushTransferCreateParamsPresentmentAmountCurrencyPen, CardPushTransferCreateParamsPresentmentAmountCurrencyPhp, CardPushTransferCreateParamsPresentmentAmountCurrencyPln, CardPushTransferCreateParamsPresentmentAmountCurrencyQar, CardPushTransferCreateParamsPresentmentAmountCurrencyRon, CardPushTransferCreateParamsPresentmentAmountCurrencyRub, CardPushTransferCreateParamsPresentmentAmountCurrencyRwf, CardPushTransferCreateParamsPresentmentAmountCurrencyShp, CardPushTransferCreateParamsPresentmentAmountCurrencyWst, CardPushTransferCreateParamsPresentmentAmountCurrencyStn, CardPushTransferCreateParamsPresentmentAmountCurrencySar, CardPushTransferCreateParamsPresentmentAmountCurrencyRsd, CardPushTransferCreateParamsPresentmentAmountCurrencyScr, CardPushTransferCreateParamsPresentmentAmountCurrencySle, CardPushTransferCreateParamsPresentmentAmountCurrencySgd, CardPushTransferCreateParamsPresentmentAmountCurrencySbd, CardPushTransferCreateParamsPresentmentAmountCurrencySos, CardPushTransferCreateParamsPresentmentAmountCurrencySsp, CardPushTransferCreateParamsPresentmentAmountCurrencyLkr, CardPushTransferCreateParamsPresentmentAmountCurrencySdg, CardPushTransferCreateParamsPresentmentAmountCurrencySrd, CardPushTransferCreateParamsPresentmentAmountCurrencySek, CardPushTransferCreateParamsPresentmentAmountCurrencyChe, CardPushTransferCreateParamsPresentmentAmountCurrencyChw, CardPushTransferCreateParamsPresentmentAmountCurrencySyp, CardPushTransferCreateParamsPresentmentAmountCurrencyTwd, CardPushTransferCreateParamsPresentmentAmountCurrencyTjs, CardPushTransferCreateParamsPresentmentAmountCurrencyTzs, CardPushTransferCreateParamsPresentmentAmountCurrencyThb, CardPushTransferCreateParamsPresentmentAmountCurrencyTop, CardPushTransferCreateParamsPresentmentAmountCurrencyTtd, CardPushTransferCreateParamsPresentmentAmountCurrencyTnd, CardPushTransferCreateParamsPresentmentAmountCurrencyTry, CardPushTransferCreateParamsPresentmentAmountCurrencyTmt, CardPushTransferCreateParamsPresentmentAmountCurrencyUgx, CardPushTransferCreateParamsPresentmentAmountCurrencyUah, CardPushTransferCreateParamsPresentmentAmountCurrencyAed, CardPushTransferCreateParamsPresentmentAmountCurrencyUsn, CardPushTransferCreateParamsPresentmentAmountCurrencyUyu, CardPushTransferCreateParamsPresentmentAmountCurrencyUyi, CardPushTransferCreateParamsPresentmentAmountCurrencyUyw, CardPushTransferCreateParamsPresentmentAmountCurrencyUzs, CardPushTransferCreateParamsPresentmentAmountCurrencyVuv, CardPushTransferCreateParamsPresentmentAmountCurrencyVes, CardPushTransferCreateParamsPresentmentAmountCurrencyVed, CardPushTransferCreateParamsPresentmentAmountCurrencyVnd, CardPushTransferCreateParamsPresentmentAmountCurrencyYer, CardPushTransferCreateParamsPresentmentAmountCurrencyZmw, CardPushTransferCreateParamsPresentmentAmountCurrencyZwg:
		return true
	}
	return false
}

// CardPushTransferListParamsStatusIn models an Increase API object.
type CardPushTransferListParamsStatusIn string

const (
	CardPushTransferListParamsStatusInPendingApproval   CardPushTransferListParamsStatusIn = "pending_approval"
	CardPushTransferListParamsStatusInCanceled          CardPushTransferListParamsStatusIn = "canceled"
	CardPushTransferListParamsStatusInPendingSubmission CardPushTransferListParamsStatusIn = "pending_submission"
	CardPushTransferListParamsStatusInPendingReviewing  CardPushTransferListParamsStatusIn = "pending_reviewing"
	CardPushTransferListParamsStatusInRequiresAttention CardPushTransferListParamsStatusIn = "requires_attention"
	CardPushTransferListParamsStatusInSubmitted         CardPushTransferListParamsStatusIn = "submitted"
	CardPushTransferListParamsStatusInComplete          CardPushTransferListParamsStatusIn = "complete"
	CardPushTransferListParamsStatusInDeclined          CardPushTransferListParamsStatusIn = "declined"
)

// IsKnown reports whether CardPushTransferListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPushTransferListParamsStatusIn) IsKnown() bool {
	switch r {
	case CardPushTransferListParamsStatusInPendingApproval, CardPushTransferListParamsStatusInCanceled, CardPushTransferListParamsStatusInPendingSubmission, CardPushTransferListParamsStatusInPendingReviewing, CardPushTransferListParamsStatusInRequiresAttention, CardPushTransferListParamsStatusInSubmitted, CardPushTransferListParamsStatusInComplete, CardPushTransferListParamsStatusInDeclined:
		return true
	}
	return false
}
