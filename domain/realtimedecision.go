// This file models Increase API resources and requests for the
// RealTimeDecisionService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// RealTimeDecision real Time Decisions are created when your application needs
// to take action in
// real-time to some event such as a card authorization. For more information,
// see
// our
// [Real-Time Decisions
// guide](https://increase.com/documentation/real-time-decisions).
type RealTimeDecision struct {
	// The Real-Time Decision identifier.
	ID string `json:"id"`
	// Fields related to a 3DS authentication attempt.
	CardAuthentication *RealTimeDecisionCardAuthentication `json:"card_authentication"`
	// Fields related to a 3DS authentication attempt.
	CardAuthenticationChallenge *RealTimeDecisionCardAuthenticationChallenge `json:"card_authentication_challenge"`
	// Fields related to a card authorization.
	CardAuthorization *RealTimeDecisionCardAuthorization `json:"card_authorization"`
	// Fields related to a card balance inquiry.
	CardBalanceInquiry *RealTimeDecisionCardBalanceInquiry `json:"card_balance_inquiry"`
	// The category of the Real-Time Decision.
	Category RealTimeDecisionCategory `json:"category"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Real-Time Decision was created.
	CreatedAt time.Time `json:"created_at"`
	// Fields related to a digital wallet authentication attempt.
	DigitalWalletAuthentication *RealTimeDecisionDigitalWalletAuthentication `json:"digital_wallet_authentication"`
	// Fields related to a digital wallet token provisioning attempt.
	DigitalWalletToken *RealTimeDecisionDigitalWalletToken `json:"digital_wallet_token"`
	// The status of the Real-Time Decision.
	Status RealTimeDecisionStatus `json:"status"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// your application can no longer respond to the Real-Time Decision.
	TimeoutAt time.Time `json:"timeout_at"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `real_time_decision`.
	Type RealTimeDecisionType `json:"type"`
}

// RealTimeDecisionCardAuthentication fields related to a 3DS authentication
// attempt.
type RealTimeDecisionCardAuthentication struct {
	// A unique identifier assigned by the Access Control Server (us) for this
	// transaction.
	AccessControlServerTransactionIdentifier string `json:"access_control_server_transaction_identifier"`
	// The identifier of the Account the card belongs to.
	AccountID string `json:"account_id"`
	// The city of the cardholder billing address associated with the card used for
	// this purchase.
	BillingAddressCity *string `json:"billing_address_city"`
	// The country of the cardholder billing address associated with the card used
	// for
	// this purchase.
	BillingAddressCountry *string `json:"billing_address_country"`
	// The first line of the cardholder billing address associated with the card
	// used
	// for this purchase.
	BillingAddressLine1 *string `json:"billing_address_line1"`
	// The second line of the cardholder billing address associated with the card
	// used
	// for this purchase.
	BillingAddressLine2 *string `json:"billing_address_line2"`
	// The third line of the cardholder billing address associated with the card
	// used
	// for this purchase.
	BillingAddressLine3 *string `json:"billing_address_line3"`
	// The postal code of the cardholder billing address associated with the card
	// used
	// for this purchase.
	BillingAddressPostalCode *string `json:"billing_address_postal_code"`
	// The US state of the cardholder billing address associated with the card used
	// for
	// this purchase.
	BillingAddressState *string `json:"billing_address_state"`
	// The identifier of the Card.
	CardID string `json:"card_id"`
	// The email address of the cardholder.
	CardholderEmail *string `json:"cardholder_email"`
	// The name of the cardholder.
	CardholderName *string `json:"cardholder_name"`
	// Whether or not the authentication attempt was approved.
	Decision *RealTimeDecisionCardAuthenticationDecision `json:"decision"`
	// The device channel of the card authentication attempt.
	DeviceChannel RealTimeDecisionCardAuthenticationDeviceChannel `json:"device_channel"`
	// A unique identifier assigned by the Directory Server (the card network) for
	// this
	// transaction.
	DirectoryServerTransactionIdentifier string `json:"directory_server_transaction_identifier"`
	// The merchant identifier (commonly abbreviated as MID) of the merchant the
	// card
	// is transacting with.
	MerchantAcceptorID *string `json:"merchant_acceptor_id"`
	// The Merchant Category Code (commonly abbreviated as MCC) of the merchant the
	// card is transacting with.
	MerchantCategoryCode *string `json:"merchant_category_code"`
	// The country the merchant resides in.
	MerchantCountry *string `json:"merchant_country"`
	// The name of the merchant.
	MerchantName *string `json:"merchant_name"`
	// The message category of the card authentication attempt.
	MessageCategory RealTimeDecisionCardAuthenticationMessageCategory `json:"message_category"`
	// The ID of a prior Card Authentication that the requestor used to
	// authenticate
	// this cardholder for a previous transaction.
	PriorAuthenticatedCardPaymentID *string `json:"prior_authenticated_card_payment_id"`
	// The 3DS requestor authentication indicator describes why the authentication
	// attempt is performed, such as for a recurring transaction.
	RequestorAuthenticationIndicator *RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator `json:"requestor_authentication_indicator"`
	// Indicates whether a challenge is requested for this transaction.
	RequestorChallengeIndicator *RealTimeDecisionCardAuthenticationRequestorChallengeIndicator `json:"requestor_challenge_indicator"`
	// The name of the 3DS requestor.
	RequestorName string `json:"requestor_name"`
	// The URL of the 3DS requestor.
	RequestorURL string `json:"requestor_url"`
	// The city of the shipping address associated with this purchase.
	ShippingAddressCity *string `json:"shipping_address_city"`
	// The country of the shipping address associated with this purchase.
	ShippingAddressCountry *string `json:"shipping_address_country"`
	// The first line of the shipping address associated with this purchase.
	ShippingAddressLine1 *string `json:"shipping_address_line1"`
	// The second line of the shipping address associated with this purchase.
	ShippingAddressLine2 *string `json:"shipping_address_line2"`
	// The third line of the shipping address associated with this purchase.
	ShippingAddressLine3 *string `json:"shipping_address_line3"`
	// The postal code of the shipping address associated with this purchase.
	ShippingAddressPostalCode *string `json:"shipping_address_postal_code"`
	// The US state of the shipping address associated with this purchase.
	ShippingAddressState *string `json:"shipping_address_state"`
	// A unique identifier assigned by the 3DS Server initiating the authentication
	// attempt for this transaction.
	ThreeDSecureServerTransactionIdentifier string `json:"three_d_secure_server_transaction_identifier"`
	// The identifier of the Card Payment this authentication attempt will belong
	// to.
	// Available in the API once the card authentication has completed.
	UpcomingCardPaymentID string `json:"upcoming_card_payment_id"`
}

// RealTimeDecisionCardAuthenticationDeviceChannel the device channel of the
// card authentication attempt.
type RealTimeDecisionCardAuthenticationDeviceChannel struct {
	// Fields specific to the browser device channel.
	Browser *RealTimeDecisionCardAuthenticationDeviceChannelBrowser `json:"browser"`
	// The category of the device channel.
	Category RealTimeDecisionCardAuthenticationDeviceChannelCategory `json:"category"`
	// Fields specific to merchant initiated transactions.
	MerchantInitiated *RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiated `json:"merchant_initiated"`
}

// RealTimeDecisionCardAuthenticationDeviceChannelBrowser fields specific to
// the browser device channel.
type RealTimeDecisionCardAuthenticationDeviceChannelBrowser struct {
	// The accept header from the cardholder's browser.
	AcceptHeader *string `json:"accept_header"`
	// The IP address of the cardholder's browser.
	IPAddress *string `json:"ip_address"`
	// Whether JavaScript is enabled in the cardholder's browser.
	JavascriptEnabled *RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabled `json:"javascript_enabled"`
	// The language of the cardholder's browser.
	Language *string `json:"language"`
	// The user agent of the cardholder's browser.
	UserAgent *string `json:"user_agent"`
}

// RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiated fields
// specific to merchant initiated transactions.
type RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiated struct {
	// The merchant initiated indicator for the transaction.
	Indicator RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator `json:"indicator"`
}

// RealTimeDecisionCardAuthenticationMessageCategory the message category of
// the card authentication attempt.
type RealTimeDecisionCardAuthenticationMessageCategory struct {
	// The category of the card authentication attempt.
	Category RealTimeDecisionCardAuthenticationMessageCategoryCategory `json:"category"`
	// Fields specific to non-payment authentication attempts.
	NonPayment *RealTimeDecisionCardAuthenticationMessageCategoryNonPayment `json:"non_payment"`
	// Fields specific to payment authentication attempts.
	Payment *RealTimeDecisionCardAuthenticationMessageCategoryPayment `json:"payment"`
}

// RealTimeDecisionCardAuthenticationMessageCategoryNonPayment fields specific
// to non-payment authentication attempts.
type RealTimeDecisionCardAuthenticationMessageCategoryNonPayment struct {
}

// RealTimeDecisionCardAuthenticationMessageCategoryPayment fields specific to
// payment authentication attempts.
type RealTimeDecisionCardAuthenticationMessageCategoryPayment struct {
	// The purchase amount in minor units.
	PurchaseAmount int64 `json:"purchase_amount"`
	// The purchase amount in the cardholder's currency (i.e., USD) estimated using
	// daily conversion rates from the card network.
	PurchaseAmountCardholderEstimated *int64 `json:"purchase_amount_cardholder_estimated"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// authentication attempt's purchase currency.
	PurchaseCurrency string `json:"purchase_currency"`
	// The type of transaction being authenticated.
	TransactionType *RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionType `json:"transaction_type"`
}

// RealTimeDecisionCardAuthenticationChallenge fields related to a 3DS
// authentication attempt.
type RealTimeDecisionCardAuthenticationChallenge struct {
	// The identifier of the Account the card belongs to.
	AccountID string `json:"account_id"`
	// The identifier of the Card that is being tokenized.
	CardID string `json:"card_id"`
	// The identifier of the Card Payment this authentication challenge attempt
	// belongs
	// to.
	CardPaymentID string `json:"card_payment_id"`
	// The one-time code delivered to the cardholder.
	OneTimeCode string `json:"one_time_code"`
	// Whether or not the challenge was delivered to the cardholder.
	Result *RealTimeDecisionCardAuthenticationChallengeResult `json:"result"`
}

// RealTimeDecisionCardAuthorization fields related to a card authorization.
type RealTimeDecisionCardAuthorization struct {
	// The identifier of the Account the authorization will debit.
	AccountID string `json:"account_id"`
	// Additional amounts associated with the card authorization, such as ATM
	// surcharges fees. These are usually a subset of the `amount` field and are
	// used
	// to provide more detailed information about the transaction.
	AdditionalAmounts RealTimeDecisionCardAuthorizationAdditionalAmounts `json:"additional_amounts"`
	// Present if and only if `decision` is `approve`. Contains information related
	// to
	// the approval of the authorization.
	Approval *RealTimeDecisionCardAuthorizationApproval `json:"approval"`
	// The identifier of the Card that is being authorized.
	CardID string `json:"card_id"`
	// Whether or not the authorization was approved.
	Decision *RealTimeDecisionCardAuthorizationDecision `json:"decision"`
	// Present if and only if `decision` is `decline`. Contains information related
	// to
	// the reason the authorization was declined.
	Decline *RealTimeDecisionCardAuthorizationDecline `json:"decline"`
	// If the authorization was made via a Digital Wallet Token (such as an Apple
	// Pay
	// purchase), the identifier of the token that was used.
	DigitalWalletTokenID *string `json:"digital_wallet_token_id"`
	// The direction describes the direction the funds will move, either from the
	// cardholder to the merchant or from the merchant to the cardholder.
	Direction RealTimeDecisionCardAuthorizationDirection `json:"direction"`
	// The healthcare-related fields for this authorization. Only present for
	// specific
	// programs.
	Healthcare *RealTimeDecisionCardAuthorizationHealthcare `json:"healthcare"`
	// The merchant identifier (commonly abbreviated as MID) of the merchant the
	// card
	// is transacting with.
	MerchantAcceptorID string `json:"merchant_acceptor_id"`
	// The Merchant Category Code (commonly abbreviated as MCC) of the merchant the
	// card is transacting with.
	MerchantCategoryCode string `json:"merchant_category_code"`
	// The city the merchant resides in.
	MerchantCity *string `json:"merchant_city"`
	// The country the merchant resides in.
	MerchantCountry string `json:"merchant_country"`
	// The merchant descriptor of the merchant the card is transacting with.
	MerchantDescriptor string `json:"merchant_descriptor"`
	// The merchant's postal code. For US merchants this is either a 5-digit or
	// 9-digit
	// ZIP code, where the first 5 and last 4 are separated by a dash.
	MerchantPostalCode *string `json:"merchant_postal_code"`
	// The state the merchant resides in.
	MerchantState *string `json:"merchant_state"`
	// Fields specific to the `network`.
	NetworkDetails RealTimeDecisionCardAuthorizationNetworkDetails `json:"network_details"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers RealTimeDecisionCardAuthorizationNetworkIdentifiers `json:"network_identifiers"`
	// The risk score generated by the card network. For Visa this is the Visa
	// Advanced
	// Authorization risk score, from 0 to 99, where 99 is the riskiest. For Pulse
	// the
	// score is from 0 to 999, where 999 is the riskiest.
	NetworkRiskScore *int64 `json:"network_risk_score"`
	// Whether or not the authorization supports partial approvals.
	PartialApprovalCapability RealTimeDecisionCardAuthorizationPartialApprovalCapability `json:"partial_approval_capability"`
	// If the authorization was made in-person with a physical card, the Physical
	// Card
	// that was used.
	PhysicalCardID *string `json:"physical_card_id"`
	// The amount of the attempted authorization in the currency the card user sees
	// at
	// the time of purchase, in the minor unit of that currency. For dollars, for
	// example, this is cents.
	PresentmentAmount int64 `json:"presentment_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the currency
	// the
	// user sees at the time of purchase.
	PresentmentCurrency string `json:"presentment_currency"`
	// The processing category describes the intent behind the authorization, such
	// as
	// whether it was used for bill payments or an automatic fuel dispenser.
	ProcessingCategory RealTimeDecisionCardAuthorizationProcessingCategory `json:"processing_category"`
	// Fields specific to the type of request, such as an incremental
	// authorization.
	RequestDetails RealTimeDecisionCardAuthorizationRequestDetails `json:"request_details"`
	// The amount of the attempted authorization in the currency it will be settled
	// in.
	// This currency is the same as that of the Account the card belongs to.
	SettlementAmount int64 `json:"settlement_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the currency
	// the
	// transaction will be settled in.
	SettlementCurrency string `json:"settlement_currency"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the
	// card
	// is transacting with.
	TerminalID *string `json:"terminal_id"`
	// The identifier of the Card Payment this authorization will belong to.
	// Available
	// in the API once the card authorization has completed.
	UpcomingCardPaymentID string `json:"upcoming_card_payment_id"`
	// Fields related to verification of cardholder-provided values.
	Verification RealTimeDecisionCardAuthorizationVerification `json:"verification"`
}

// RealTimeDecisionCardAuthorizationAdditionalAmounts additional amounts
// associated with the card authorization, such as ATM
// surcharges fees. These are usually a subset of the `amount` field and are
// used
// to provide more detailed information about the transaction.
type RealTimeDecisionCardAuthorizationAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic *RealTimeDecisionCardAuthorizationAdditionalAmountsClinic `json:"clinic"`
	// The part of this transaction amount that was for dental-related services.
	Dental *RealTimeDecisionCardAuthorizationAdditionalAmountsDental `json:"dental"`
	// The original pre-authorized amount.
	Original *RealTimeDecisionCardAuthorizationAdditionalAmountsOriginal `json:"original"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription *RealTimeDecisionCardAuthorizationAdditionalAmountsPrescription `json:"prescription"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge *RealTimeDecisionCardAuthorizationAdditionalAmountsSurcharge `json:"surcharge"`
	// The total amount of a series of incremental authorizations, optionally
	// provided.
	TotalCumulative *RealTimeDecisionCardAuthorizationAdditionalAmountsTotalCumulative `json:"total_cumulative"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare *RealTimeDecisionCardAuthorizationAdditionalAmountsTotalHealthcare `json:"total_healthcare"`
	// The part of this transaction amount that was for transit-related services.
	Transit *RealTimeDecisionCardAuthorizationAdditionalAmountsTransit `json:"transit"`
	// An unknown additional amount.
	Unknown *RealTimeDecisionCardAuthorizationAdditionalAmountsUnknown `json:"unknown"`
	// The part of this transaction amount that was for vision-related services.
	Vision *RealTimeDecisionCardAuthorizationAdditionalAmountsVision `json:"vision"`
}

// RealTimeDecisionCardAuthorizationAdditionalAmountsClinic the part of this
// transaction amount that was for clinic-related services.
type RealTimeDecisionCardAuthorizationAdditionalAmountsClinic struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardAuthorizationAdditionalAmountsDental the part of this
// transaction amount that was for dental-related services.
type RealTimeDecisionCardAuthorizationAdditionalAmountsDental struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardAuthorizationAdditionalAmountsOriginal the original
// pre-authorized amount.
type RealTimeDecisionCardAuthorizationAdditionalAmountsOriginal struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardAuthorizationAdditionalAmountsPrescription the part of
// this transaction amount that was for healthcare prescriptions.
type RealTimeDecisionCardAuthorizationAdditionalAmountsPrescription struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardAuthorizationAdditionalAmountsSurcharge the surcharge
// amount charged for this transaction by the merchant.
type RealTimeDecisionCardAuthorizationAdditionalAmountsSurcharge struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardAuthorizationAdditionalAmountsTotalCumulative the total
// amount of a series of incremental authorizations, optionally provided.
type RealTimeDecisionCardAuthorizationAdditionalAmountsTotalCumulative struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardAuthorizationAdditionalAmountsTotalHealthcare the total
// amount of healthcare-related additional amounts.
type RealTimeDecisionCardAuthorizationAdditionalAmountsTotalHealthcare struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardAuthorizationAdditionalAmountsTransit the part of this
// transaction amount that was for transit-related services.
type RealTimeDecisionCardAuthorizationAdditionalAmountsTransit struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardAuthorizationAdditionalAmountsUnknown an unknown
// additional amount.
type RealTimeDecisionCardAuthorizationAdditionalAmountsUnknown struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardAuthorizationAdditionalAmountsVision the part of this
// transaction amount that was for vision-related services.
type RealTimeDecisionCardAuthorizationAdditionalAmountsVision struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardAuthorizationApproval present if and only if `decision`
// is `approve`. Contains information related to
// the approval of the authorization.
type RealTimeDecisionCardAuthorizationApproval struct {
	// If the authorization was partially approved, this field contains the
	// approved
	// amount in the minor unit of the settlement currency.
	PartialAmount *int64 `json:"partial_amount"`
}

// RealTimeDecisionCardAuthorizationDecline present if and only if `decision`
// is `decline`. Contains information related to
// the reason the authorization was declined.
type RealTimeDecisionCardAuthorizationDecline struct {
	// The reason the authorization was declined.
	Reason RealTimeDecisionCardAuthorizationDeclineReason `json:"reason"`
}

// RealTimeDecisionCardAuthorizationHealthcare the healthcare-related fields
// for this authorization. Only present for specific
// programs.
type RealTimeDecisionCardAuthorizationHealthcare struct {
	// The merchant's eligibility under the Internal Revenue Service's 90% Rule for
	// Flexible Spending Account (FSA) and Health Savings Account (HSA) eligible
	// products. The eligibility is determined based on the list of merchants
	// maintained by the Special Interest Group for IIAS Standards (SIGIS).
	MerchantNinetyPercentEligibility RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibility `json:"merchant_ninety_percent_eligibility"`
}

// RealTimeDecisionCardAuthorizationNetworkDetails fields specific to the
// `network`.
type RealTimeDecisionCardAuthorizationNetworkDetails struct {
	// The payment network used to process this card authorization.
	Category RealTimeDecisionCardAuthorizationNetworkDetailsCategory `json:"category"`
	// Fields specific to the `pulse` network.
	Pulse *RealTimeDecisionCardAuthorizationNetworkDetailsPulse `json:"pulse"`
	// Fields specific to the `visa` network.
	Visa *RealTimeDecisionCardAuthorizationNetworkDetailsVisa `json:"visa"`
}

// RealTimeDecisionCardAuthorizationNetworkDetailsPulse fields specific to the
// `pulse` network.
type RealTimeDecisionCardAuthorizationNetworkDetailsPulse struct {
}

// RealTimeDecisionCardAuthorizationNetworkDetailsVisa fields specific to the
// `visa` network.
type RealTimeDecisionCardAuthorizationNetworkDetailsVisa struct {
	// For electronic commerce transactions, this identifies the level of security
	// used
	// in obtaining the customer's payment credential. For mail or telephone order
	// transactions, identifies the type of mail or telephone order.
	ElectronicCommerceIndicator *RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator `json:"electronic_commerce_indicator"`
	// The method used to enter the cardholder's primary account number and card
	// expiration date.
	PointOfServiceEntryMode *RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode `json:"point_of_service_entry_mode"`
	// Only present when `actioner: network`. Describes why a card authorization
	// was
	// approved or declined by Visa through stand-in processing.
	StandInProcessingReason *RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason `json:"stand_in_processing_reason"`
	// The capability of the terminal being used to read the card. Shows whether a
	// terminal can e.g., accept chip cards or if it only supports magnetic stripe
	// reads. This reflects the highest capability of the terminal — for example, a
	// terminal that supports both chip and magnetic stripe will be identified as
	// chip-capable.
	TerminalEntryCapability *RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability `json:"terminal_entry_capability"`
}

// RealTimeDecisionCardAuthorizationNetworkIdentifiers network-specific
// identifiers for a specific request or transaction.
type RealTimeDecisionCardAuthorizationNetworkIdentifiers struct {
	// The randomly generated 6-character Authorization Identification Response
	// code
	// sent back to the acquirer in an approved response.
	AuthorizationIdentificationResponse *string `json:"authorization_identification_response"`
	// A life-cycle identifier used across e.g., an authorization and a reversal.
	// Expected to be unique per acquirer within a window of time. For some card
	// networks the retrieval reference number includes the trace counter.
	RetrievalReferenceNumber *string `json:"retrieval_reference_number"`
	// A counter used to verify an individual authorization. Expected to be unique
	// per
	// acquirer within a window of time.
	TraceNumber *string `json:"trace_number"`
	// A globally unique transaction identifier provided by the card network, used
	// across multiple life-cycle requests.
	TransactionID *string `json:"transaction_id"`
}

// RealTimeDecisionCardAuthorizationRequestDetails fields specific to the type
// of request, such as an incremental authorization.
type RealTimeDecisionCardAuthorizationRequestDetails struct {
	// The type of this request (e.g., an initial authorization or an incremental
	// authorization).
	Category RealTimeDecisionCardAuthorizationRequestDetailsCategory `json:"category"`
	// Fields specific to the category `incremental_authorization`.
	IncrementalAuthorization *RealTimeDecisionCardAuthorizationRequestDetailsIncrementalAuthorization `json:"incremental_authorization"`
	// Fields specific to the category `initial_authorization`.
	InitialAuthorization *RealTimeDecisionCardAuthorizationRequestDetailsInitialAuthorization `json:"initial_authorization"`
}

// RealTimeDecisionCardAuthorizationRequestDetailsIncrementalAuthorization fields
// specific to the category `incremental_authorization`.
type RealTimeDecisionCardAuthorizationRequestDetailsIncrementalAuthorization struct {
	// The card payment for this authorization and increment.
	CardPaymentID string `json:"card_payment_id"`
	// The identifier of the card authorization this request is attempting to
	// increment.
	OriginalCardAuthorizationID string `json:"original_card_authorization_id"`
}

// RealTimeDecisionCardAuthorizationRequestDetailsInitialAuthorization fields
// specific to the category `initial_authorization`.
type RealTimeDecisionCardAuthorizationRequestDetailsInitialAuthorization struct {
}

// RealTimeDecisionCardAuthorizationVerification fields related to verification
// of cardholder-provided values.
type RealTimeDecisionCardAuthorizationVerification struct {
	// Fields related to verification of the Card Verification Code, a 3-digit code
	// on
	// the back of the card.
	CardVerificationCode RealTimeDecisionCardAuthorizationVerificationCardVerificationCode `json:"card_verification_code"`
	// Cardholder address provided in the authorization request and the address on
	// file
	// we verified it against.
	CardholderAddress RealTimeDecisionCardAuthorizationVerificationCardholderAddress `json:"cardholder_address"`
	// Cardholder name provided in the authorization request.
	CardholderName *RealTimeDecisionCardAuthorizationVerificationCardholderName `json:"cardholder_name"`
}

// RealTimeDecisionCardAuthorizationVerificationCardVerificationCode fields
// related to verification of the Card Verification Code, a 3-digit code on
// the back of the card.
type RealTimeDecisionCardAuthorizationVerificationCardVerificationCode struct {
	// The result of verifying the Card Verification Code.
	Result RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResult `json:"result"`
}

// RealTimeDecisionCardAuthorizationVerificationCardholderAddress cardholder
// address provided in the authorization request and the address on file
// we verified it against.
type RealTimeDecisionCardAuthorizationVerificationCardholderAddress struct {
	// Line 1 of the address on file for the cardholder.
	ActualLine1 *string `json:"actual_line1"`
	// The postal code of the address on file for the cardholder.
	ActualPostalCode *string `json:"actual_postal_code"`
	// The cardholder address line 1 provided for verification in the authorization
	// request.
	ProvidedLine1 *string `json:"provided_line1"`
	// The postal code provided for verification in the authorization request.
	ProvidedPostalCode *string `json:"provided_postal_code"`
	// The address verification result returned to the card network.
	Result RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult `json:"result"`
}

// RealTimeDecisionCardAuthorizationVerificationCardholderName cardholder name
// provided in the authorization request.
type RealTimeDecisionCardAuthorizationVerificationCardholderName struct {
	// The first name provided for verification in the authorization request.
	ProvidedFirstName *string `json:"provided_first_name"`
	// The last name provided for verification in the authorization request.
	ProvidedLastName *string `json:"provided_last_name"`
	// The middle name provided for verification in the authorization request.
	ProvidedMiddleName *string `json:"provided_middle_name"`
}

// RealTimeDecisionCardBalanceInquiry fields related to a card balance inquiry.
type RealTimeDecisionCardBalanceInquiry struct {
	// The identifier of the Account the authorization will debit.
	AccountID string `json:"account_id"`
	// Additional amounts associated with the card authorization, such as ATM
	// surcharges fees. These are usually a subset of the `amount` field and are
	// used
	// to provide more detailed information about the transaction.
	AdditionalAmounts RealTimeDecisionCardBalanceInquiryAdditionalAmounts `json:"additional_amounts"`
	// Present if and only if `decision` is `approve`. Contains information related
	// to
	// the approval of the balance inquiry.
	Approval *RealTimeDecisionCardBalanceInquiryApproval `json:"approval"`
	// The identifier of the Card that is being authorized.
	CardID string `json:"card_id"`
	// Whether or not the authorization was approved.
	Decision *RealTimeDecisionCardBalanceInquiryDecision `json:"decision"`
	// If the authorization was made via a Digital Wallet Token (such as an Apple
	// Pay
	// purchase), the identifier of the token that was used.
	DigitalWalletTokenID *string `json:"digital_wallet_token_id"`
	// The merchant identifier (commonly abbreviated as MID) of the merchant the
	// card
	// is transacting with.
	MerchantAcceptorID string `json:"merchant_acceptor_id"`
	// The Merchant Category Code (commonly abbreviated as MCC) of the merchant the
	// card is transacting with.
	MerchantCategoryCode string `json:"merchant_category_code"`
	// The city the merchant resides in.
	MerchantCity *string `json:"merchant_city"`
	// The country the merchant resides in.
	MerchantCountry string `json:"merchant_country"`
	// The merchant descriptor of the merchant the card is transacting with.
	MerchantDescriptor string `json:"merchant_descriptor"`
	// The merchant's postal code. For US merchants this is either a 5-digit or
	// 9-digit
	// ZIP code, where the first 5 and last 4 are separated by a dash.
	MerchantPostalCode *string `json:"merchant_postal_code"`
	// The state the merchant resides in.
	MerchantState *string `json:"merchant_state"`
	// Fields specific to the `network`.
	NetworkDetails RealTimeDecisionCardBalanceInquiryNetworkDetails `json:"network_details"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers RealTimeDecisionCardBalanceInquiryNetworkIdentifiers `json:"network_identifiers"`
	// The risk score generated by the card network. For Visa this is the Visa
	// Advanced
	// Authorization risk score, from 0 to 99, where 99 is the riskiest. For Pulse
	// the
	// score is from 0 to 999, where 999 is the riskiest.
	NetworkRiskScore *int64 `json:"network_risk_score"`
	// If the authorization was made in-person with a physical card, the Physical
	// Card
	// that was used.
	PhysicalCardID *string `json:"physical_card_id"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the
	// card
	// is transacting with.
	TerminalID *string `json:"terminal_id"`
	// The identifier of the Card Payment this authorization will belong to.
	// Available
	// in the API once the card authorization has completed.
	UpcomingCardPaymentID string `json:"upcoming_card_payment_id"`
	// Fields related to verification of cardholder-provided values.
	Verification RealTimeDecisionCardBalanceInquiryVerification `json:"verification"`
}

// RealTimeDecisionCardBalanceInquiryAdditionalAmounts additional amounts
// associated with the card authorization, such as ATM
// surcharges fees. These are usually a subset of the `amount` field and are
// used
// to provide more detailed information about the transaction.
type RealTimeDecisionCardBalanceInquiryAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic *RealTimeDecisionCardBalanceInquiryAdditionalAmountsClinic `json:"clinic"`
	// The part of this transaction amount that was for dental-related services.
	Dental *RealTimeDecisionCardBalanceInquiryAdditionalAmountsDental `json:"dental"`
	// The original pre-authorized amount.
	Original *RealTimeDecisionCardBalanceInquiryAdditionalAmountsOriginal `json:"original"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription *RealTimeDecisionCardBalanceInquiryAdditionalAmountsPrescription `json:"prescription"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge *RealTimeDecisionCardBalanceInquiryAdditionalAmountsSurcharge `json:"surcharge"`
	// The total amount of a series of incremental authorizations, optionally
	// provided.
	TotalCumulative *RealTimeDecisionCardBalanceInquiryAdditionalAmountsTotalCumulative `json:"total_cumulative"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare *RealTimeDecisionCardBalanceInquiryAdditionalAmountsTotalHealthcare `json:"total_healthcare"`
	// The part of this transaction amount that was for transit-related services.
	Transit *RealTimeDecisionCardBalanceInquiryAdditionalAmountsTransit `json:"transit"`
	// An unknown additional amount.
	Unknown *RealTimeDecisionCardBalanceInquiryAdditionalAmountsUnknown `json:"unknown"`
	// The part of this transaction amount that was for vision-related services.
	Vision *RealTimeDecisionCardBalanceInquiryAdditionalAmountsVision `json:"vision"`
}

// RealTimeDecisionCardBalanceInquiryAdditionalAmountsClinic the part of this
// transaction amount that was for clinic-related services.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsClinic struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardBalanceInquiryAdditionalAmountsDental the part of this
// transaction amount that was for dental-related services.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsDental struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardBalanceInquiryAdditionalAmountsOriginal the original
// pre-authorized amount.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsOriginal struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardBalanceInquiryAdditionalAmountsPrescription the part of
// this transaction amount that was for healthcare prescriptions.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsPrescription struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardBalanceInquiryAdditionalAmountsSurcharge the surcharge
// amount charged for this transaction by the merchant.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsSurcharge struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardBalanceInquiryAdditionalAmountsTotalCumulative the total
// amount of a series of incremental authorizations, optionally provided.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsTotalCumulative struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardBalanceInquiryAdditionalAmountsTotalHealthcare the total
// amount of healthcare-related additional amounts.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsTotalHealthcare struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardBalanceInquiryAdditionalAmountsTransit the part of this
// transaction amount that was for transit-related services.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsTransit struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardBalanceInquiryAdditionalAmountsUnknown an unknown
// additional amount.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsUnknown struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardBalanceInquiryAdditionalAmountsVision the part of this
// transaction amount that was for vision-related services.
type RealTimeDecisionCardBalanceInquiryAdditionalAmountsVision struct {
	// The amount in minor units of the `currency` field. The amount is positive if
	// it
	// is added to the amount (such as an ATM surcharge fee) and negative if it is
	// subtracted from the amount (such as a discount).
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// additional
	// amount's currency.
	Currency string `json:"currency"`
}

// RealTimeDecisionCardBalanceInquiryApproval present if and only if `decision`
// is `approve`. Contains information related to
// the approval of the balance inquiry.
type RealTimeDecisionCardBalanceInquiryApproval struct {
	// If the balance inquiry was approved, this field contains the balance in the
	// minor unit of the settlement currency.
	Balance int64 `json:"balance"`
}

// RealTimeDecisionCardBalanceInquiryNetworkDetails fields specific to the
// `network`.
type RealTimeDecisionCardBalanceInquiryNetworkDetails struct {
	// The payment network used to process this card authorization.
	Category RealTimeDecisionCardBalanceInquiryNetworkDetailsCategory `json:"category"`
	// Fields specific to the `pulse` network.
	Pulse *RealTimeDecisionCardBalanceInquiryNetworkDetailsPulse `json:"pulse"`
	// Fields specific to the `visa` network.
	Visa *RealTimeDecisionCardBalanceInquiryNetworkDetailsVisa `json:"visa"`
}

// RealTimeDecisionCardBalanceInquiryNetworkDetailsPulse fields specific to the
// `pulse` network.
type RealTimeDecisionCardBalanceInquiryNetworkDetailsPulse struct {
}

// RealTimeDecisionCardBalanceInquiryNetworkDetailsVisa fields specific to the
// `visa` network.
type RealTimeDecisionCardBalanceInquiryNetworkDetailsVisa struct {
	// For electronic commerce transactions, this identifies the level of security
	// used
	// in obtaining the customer's payment credential. For mail or telephone order
	// transactions, identifies the type of mail or telephone order.
	ElectronicCommerceIndicator *RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator `json:"electronic_commerce_indicator"`
	// The method used to enter the cardholder's primary account number and card
	// expiration date.
	PointOfServiceEntryMode *RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode `json:"point_of_service_entry_mode"`
	// Only present when `actioner: network`. Describes why a card authorization
	// was
	// approved or declined by Visa through stand-in processing.
	StandInProcessingReason *RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason `json:"stand_in_processing_reason"`
	// The capability of the terminal being used to read the card. Shows whether a
	// terminal can e.g., accept chip cards or if it only supports magnetic stripe
	// reads. This reflects the highest capability of the terminal — for example, a
	// terminal that supports both chip and magnetic stripe will be identified as
	// chip-capable.
	TerminalEntryCapability *RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability `json:"terminal_entry_capability"`
}

// RealTimeDecisionCardBalanceInquiryNetworkIdentifiers network-specific
// identifiers for a specific request or transaction.
type RealTimeDecisionCardBalanceInquiryNetworkIdentifiers struct {
	// The randomly generated 6-character Authorization Identification Response
	// code
	// sent back to the acquirer in an approved response.
	AuthorizationIdentificationResponse *string `json:"authorization_identification_response"`
	// A life-cycle identifier used across e.g., an authorization and a reversal.
	// Expected to be unique per acquirer within a window of time. For some card
	// networks the retrieval reference number includes the trace counter.
	RetrievalReferenceNumber *string `json:"retrieval_reference_number"`
	// A counter used to verify an individual authorization. Expected to be unique
	// per
	// acquirer within a window of time.
	TraceNumber *string `json:"trace_number"`
	// A globally unique transaction identifier provided by the card network, used
	// across multiple life-cycle requests.
	TransactionID *string `json:"transaction_id"`
}

// RealTimeDecisionCardBalanceInquiryVerification fields related to
// verification of cardholder-provided values.
type RealTimeDecisionCardBalanceInquiryVerification struct {
	// Fields related to verification of the Card Verification Code, a 3-digit code
	// on
	// the back of the card.
	CardVerificationCode RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCode `json:"card_verification_code"`
	// Cardholder address provided in the authorization request and the address on
	// file
	// we verified it against.
	CardholderAddress RealTimeDecisionCardBalanceInquiryVerificationCardholderAddress `json:"cardholder_address"`
	// Cardholder name provided in the authorization request.
	CardholderName *RealTimeDecisionCardBalanceInquiryVerificationCardholderName `json:"cardholder_name"`
}

// RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCode fields
// related to verification of the Card Verification Code, a 3-digit code on
// the back of the card.
type RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCode struct {
	// The result of verifying the Card Verification Code.
	Result RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResult `json:"result"`
}

// RealTimeDecisionCardBalanceInquiryVerificationCardholderAddress cardholder
// address provided in the authorization request and the address on file
// we verified it against.
type RealTimeDecisionCardBalanceInquiryVerificationCardholderAddress struct {
	// Line 1 of the address on file for the cardholder.
	ActualLine1 *string `json:"actual_line1"`
	// The postal code of the address on file for the cardholder.
	ActualPostalCode *string `json:"actual_postal_code"`
	// The cardholder address line 1 provided for verification in the authorization
	// request.
	ProvidedLine1 *string `json:"provided_line1"`
	// The postal code provided for verification in the authorization request.
	ProvidedPostalCode *string `json:"provided_postal_code"`
	// The address verification result returned to the card network.
	Result RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult `json:"result"`
}

// RealTimeDecisionCardBalanceInquiryVerificationCardholderName cardholder name
// provided in the authorization request.
type RealTimeDecisionCardBalanceInquiryVerificationCardholderName struct {
	// The first name provided for verification in the authorization request.
	ProvidedFirstName *string `json:"provided_first_name"`
	// The last name provided for verification in the authorization request.
	ProvidedLastName *string `json:"provided_last_name"`
	// The middle name provided for verification in the authorization request.
	ProvidedMiddleName *string `json:"provided_middle_name"`
}

// RealTimeDecisionDigitalWalletAuthentication fields related to a digital
// wallet authentication attempt.
type RealTimeDecisionDigitalWalletAuthentication struct {
	// The identifier of the Card that is being tokenized.
	CardID string `json:"card_id"`
	// The channel to send the card user their one-time passcode.
	Channel RealTimeDecisionDigitalWalletAuthenticationChannel `json:"channel"`
	// The digital wallet app being used.
	DigitalWallet RealTimeDecisionDigitalWalletAuthenticationDigitalWallet `json:"digital_wallet"`
	// The email to send the one-time passcode to if `channel` is equal to `email`.
	Email *string `json:"email"`
	// The one-time passcode to send the card user.
	OneTimePasscode string `json:"one_time_passcode"`
	// The phone number to send the one-time passcode to if `channel` is equal to
	// `sms`.
	Phone *string `json:"phone"`
	// Whether your application successfully delivered the one-time passcode.
	Result *RealTimeDecisionDigitalWalletAuthenticationResult `json:"result"`
}

// RealTimeDecisionDigitalWalletToken fields related to a digital wallet token
// provisioning attempt.
type RealTimeDecisionDigitalWalletToken struct {
	// The identifier of the Card that is being tokenized.
	CardID string `json:"card_id"`
	// Whether or not the provisioning request was approved. This will be null
	// until
	// the real time decision is responded to.
	Decision *RealTimeDecisionDigitalWalletTokenDecision `json:"decision"`
	// Device that is being used to provision the digital wallet token.
	Device RealTimeDecisionDigitalWalletTokenDevice `json:"device"`
	// The digital wallet app being used.
	DigitalWallet RealTimeDecisionDigitalWalletTokenDigitalWallet `json:"digital_wallet"`
}

// RealTimeDecisionDigitalWalletTokenDevice device that is being used to
// provision the digital wallet token.
type RealTimeDecisionDigitalWalletTokenDevice struct {
	// ID assigned to the device by the digital wallet provider.
	Identifier *string `json:"identifier"`
}

// RealTimeDecisionActionParams models an Increase API object.
type RealTimeDecisionActionParams struct {
	// If the Real-Time Decision relates to a 3DS card authentication attempt, this
	// object contains your response to the authentication.
	CardAuthentication *RealTimeDecisionActionParamsCardAuthentication `json:"card_authentication,omitempty"`
	// If the Real-Time Decision relates to 3DS card authentication challenge
	// delivery,
	// this object contains your response.
	CardAuthenticationChallenge *RealTimeDecisionActionParamsCardAuthenticationChallenge `json:"card_authentication_challenge,omitempty"`
	// If the Real-Time Decision relates to a card authorization attempt, this
	// object
	// contains your response to the authorization.
	CardAuthorization *RealTimeDecisionActionParamsCardAuthorization `json:"card_authorization,omitempty"`
	// If the Real-Time Decision relates to a card balance inquiry attempt, this
	// object
	// contains your response to the inquiry.
	CardBalanceInquiry *RealTimeDecisionActionParamsCardBalanceInquiry `json:"card_balance_inquiry,omitempty"`
	// If the Real-Time Decision relates to a digital wallet authentication
	// attempt,
	// this object contains your response to the authentication.
	DigitalWalletAuthentication *RealTimeDecisionActionParamsDigitalWalletAuthentication `json:"digital_wallet_authentication,omitempty"`
	// If the Real-Time Decision relates to a digital wallet token provisioning
	// attempt, this object contains your response to the attempt.
	DigitalWalletToken *RealTimeDecisionActionParamsDigitalWalletToken `json:"digital_wallet_token,omitempty"`
}

// RealTimeDecisionActionParamsCardAuthentication if the Real-Time Decision
// relates to a 3DS card authentication attempt, this
// object contains your response to the authentication.
type RealTimeDecisionActionParamsCardAuthentication struct {
	// Whether the card authentication attempt should be approved or declined.
	Decision RealTimeDecisionActionParamsCardAuthenticationDecision `json:"decision"`
}

// RealTimeDecisionActionParamsCardAuthenticationChallenge if the Real-Time
// Decision relates to 3DS card authentication challenge delivery,
// this object contains your response.
type RealTimeDecisionActionParamsCardAuthenticationChallenge struct {
	// Whether the card authentication challenge was successfully delivered to the
	// cardholder.
	Result RealTimeDecisionActionParamsCardAuthenticationChallengeResult `json:"result"`
	// If your application was able to deliver the one-time code, this contains
	// metadata about the delivery.
	Success *RealTimeDecisionActionParamsCardAuthenticationChallengeSuccess `json:"success,omitempty"`
}

// RealTimeDecisionActionParamsCardAuthenticationChallengeSuccess if your
// application was able to deliver the one-time code, this contains
// metadata about the delivery.
type RealTimeDecisionActionParamsCardAuthenticationChallengeSuccess struct {
	// The email address that was used to deliver the one-time code to the
	// cardholder.
	Email *string `json:"email,omitempty"`
	// The phone number that was used to deliver the one-time code to the
	// cardholder
	// via SMS.
	Phone *string `json:"phone,omitempty"`
}

// RealTimeDecisionActionParamsCardAuthorization if the Real-Time Decision
// relates to a card authorization attempt, this object
// contains your response to the authorization.
type RealTimeDecisionActionParamsCardAuthorization struct {
	// Whether the card authorization should be approved or declined.
	Decision RealTimeDecisionActionParamsCardAuthorizationDecision `json:"decision"`
	// If your application approves the authorization, this contains metadata about
	// your decision to approve. Your response here is advisory to the acquiring
	// bank.
	// The bank may choose to reverse the authorization if you approve the
	// transaction
	// but indicate the address does not match.
	Approval *RealTimeDecisionActionParamsCardAuthorizationApproval `json:"approval,omitempty"`
	// If your application declines the authorization, this contains details about
	// the
	// decline.
	Decline *RealTimeDecisionActionParamsCardAuthorizationDecline `json:"decline,omitempty"`
}

// RealTimeDecisionActionParamsCardAuthorizationApproval if your application
// approves the authorization, this contains metadata about
// your decision to approve. Your response here is advisory to the acquiring
// bank.
// The bank may choose to reverse the authorization if you approve the
// transaction
// but indicate the address does not match.
type RealTimeDecisionActionParamsCardAuthorizationApproval struct {
	// Your decisions on whether or not each provided address component is a match.
	// Your response here is evaluated against the customer's provided
	// `postal_code`
	// and `line1`, and an appropriate network response is generated. For more
	// information, see our
	// [Address Verification System Codes and
	// Overrides](https://increase.com/documentation/address-verification-system-codes-and-overrides)
	// guide.
	CardholderAddressVerificationResult *RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResult `json:"cardholder_address_verification_result,omitempty"`
	// If the transaction supports partial approvals
	// (`partial_approval_capability: supported`) the `partial_amount` can be
	// provided
	// in the transaction's settlement currency to approve a lower amount than was
	// requested.
	PartialAmount *int64 `json:"partial_amount,omitempty"`
}

// RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResult your
// decisions on whether or not each provided address component is a match.
// Your response here is evaluated against the customer's provided
// `postal_code`
// and `line1`, and an appropriate network response is generated. For more
// information, see our
// [Address Verification System Codes and
// Overrides](https://increase.com/documentation/address-verification-system-codes-and-overrides)
// guide.
type RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResult struct {
	// Your decision on the address line of the provided address.
	Line1 RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1 `json:"line1"`
	// Your decision on the postal code of the provided address.
	PostalCode RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCode `json:"postal_code"`
}

// RealTimeDecisionActionParamsCardAuthorizationDecline if your application
// declines the authorization, this contains details about the
// decline.
type RealTimeDecisionActionParamsCardAuthorizationDecline struct {
	// The reason the card authorization was declined. This translates to a
	// specific
	// decline code that is sent to the card network.
	Reason RealTimeDecisionActionParamsCardAuthorizationDeclineReason `json:"reason"`
}

// RealTimeDecisionActionParamsCardBalanceInquiry if the Real-Time Decision
// relates to a card balance inquiry attempt, this object
// contains your response to the inquiry.
type RealTimeDecisionActionParamsCardBalanceInquiry struct {
	// Whether the card balance inquiry should be approved or declined.
	Decision RealTimeDecisionActionParamsCardBalanceInquiryDecision `json:"decision"`
	// If your application approves the balance inquiry, this contains metadata
	// about
	// your decision to approve.
	Approval *RealTimeDecisionActionParamsCardBalanceInquiryApproval `json:"approval,omitempty"`
}

// RealTimeDecisionActionParamsCardBalanceInquiryApproval if your application
// approves the balance inquiry, this contains metadata about
// your decision to approve.
type RealTimeDecisionActionParamsCardBalanceInquiryApproval struct {
	// The balance on the card in the settlement currency of the transaction.
	Balance int64 `json:"balance"`
}

// RealTimeDecisionActionParamsDigitalWalletAuthentication if the Real-Time
// Decision relates to a digital wallet authentication attempt,
// this object contains your response to the authentication.
type RealTimeDecisionActionParamsDigitalWalletAuthentication struct {
	// Whether your application was able to deliver the one-time passcode.
	Result RealTimeDecisionActionParamsDigitalWalletAuthenticationResult `json:"result"`
	// If your application was able to deliver the one-time passcode, this contains
	// metadata about the delivery. Exactly one of `phone` or `email` must be
	// provided.
	Success *RealTimeDecisionActionParamsDigitalWalletAuthenticationSuccess `json:"success,omitempty"`
}

// RealTimeDecisionActionParamsDigitalWalletAuthenticationSuccess if your
// application was able to deliver the one-time passcode, this contains
// metadata about the delivery. Exactly one of `phone` or `email` must be
// provided.
type RealTimeDecisionActionParamsDigitalWalletAuthenticationSuccess struct {
	// The email address that was used to verify the cardholder via one-time
	// passcode.
	Email *string `json:"email,omitempty"`
	// The phone number that was used to verify the cardholder via one-time
	// passcode
	// over SMS.
	Phone *string `json:"phone,omitempty"`
}

// RealTimeDecisionActionParamsDigitalWalletToken if the Real-Time Decision
// relates to a digital wallet token provisioning
// attempt, this object contains your response to the attempt.
type RealTimeDecisionActionParamsDigitalWalletToken struct {
	// If your application approves the provisioning attempt, this contains
	// metadata
	// about the digital wallet token that will be generated.
	Approval *RealTimeDecisionActionParamsDigitalWalletTokenApproval `json:"approval,omitempty"`
	// If your application declines the provisioning attempt, this contains details
	// about the decline.
	Decline *RealTimeDecisionActionParamsDigitalWalletTokenDecline `json:"decline,omitempty"`
}

// RealTimeDecisionActionParamsDigitalWalletTokenApproval if your application
// approves the provisioning attempt, this contains metadata
// about the digital wallet token that will be generated.
type RealTimeDecisionActionParamsDigitalWalletTokenApproval struct {
	// An email address that can be used to verify the cardholder via one-time
	// passcode.
	Email *string `json:"email,omitempty"`
	// A phone number that can be used to verify the cardholder via one-time
	// passcode
	// over SMS.
	Phone *string `json:"phone,omitempty"`
}

// RealTimeDecisionActionParamsDigitalWalletTokenDecline if your application
// declines the provisioning attempt, this contains details
// about the decline.
type RealTimeDecisionActionParamsDigitalWalletTokenDecline struct {
	// Why the tokenization attempt was declined. This is for logging purposes only
	// and
	// is not displayed to the end-user.
	Reason *string `json:"reason,omitempty"`
}

// RealTimeDecisionCardAuthenticationDecision whether or not the authentication
// attempt was approved.
type RealTimeDecisionCardAuthenticationDecision string

const (
	RealTimeDecisionCardAuthenticationDecisionApprove   RealTimeDecisionCardAuthenticationDecision = "approve"
	RealTimeDecisionCardAuthenticationDecisionChallenge RealTimeDecisionCardAuthenticationDecision = "challenge"
	RealTimeDecisionCardAuthenticationDecisionDeny      RealTimeDecisionCardAuthenticationDecision = "deny"
)

// IsKnown reports whether RealTimeDecisionCardAuthenticationDecision is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthenticationDecision) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthenticationDecisionApprove, RealTimeDecisionCardAuthenticationDecisionChallenge, RealTimeDecisionCardAuthenticationDecisionDeny:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabled whether
// JavaScript is enabled in the cardholder's browser.
type RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabled string

const (
	RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabledEnabled  RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabled = "enabled"
	RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabledDisabled RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabled = "disabled"
)

// IsKnown reports whether RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabled is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabled) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabledEnabled, RealTimeDecisionCardAuthenticationDeviceChannelBrowserJavascriptEnabledDisabled:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthenticationDeviceChannelCategory the category of the
// device channel.
type RealTimeDecisionCardAuthenticationDeviceChannelCategory string

const (
	RealTimeDecisionCardAuthenticationDeviceChannelCategoryApp                       RealTimeDecisionCardAuthenticationDeviceChannelCategory = "app"
	RealTimeDecisionCardAuthenticationDeviceChannelCategoryBrowser                   RealTimeDecisionCardAuthenticationDeviceChannelCategory = "browser"
	RealTimeDecisionCardAuthenticationDeviceChannelCategoryThreeDSRequestorInitiated RealTimeDecisionCardAuthenticationDeviceChannelCategory = "three_ds_requestor_initiated"
)

// IsKnown reports whether RealTimeDecisionCardAuthenticationDeviceChannelCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthenticationDeviceChannelCategory) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthenticationDeviceChannelCategoryApp, RealTimeDecisionCardAuthenticationDeviceChannelCategoryBrowser, RealTimeDecisionCardAuthenticationDeviceChannelCategoryThreeDSRequestorInitiated:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator the
// merchant initiated indicator for the transaction.
type RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator string

const (
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorRecurringTransaction            RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "recurring_transaction"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorInstallmentTransaction          RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "installment_transaction"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorAddCard                         RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "add_card"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorMaintainCardInformation         RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "maintain_card_information"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorAccountVerification             RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "account_verification"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorSplitDelayedShipment            RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "split_delayed_shipment"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorTopUp                           RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "top_up"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorMailOrder                       RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "mail_order"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorTelephoneOrder                  RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "telephone_order"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorWhitelistStatusCheck            RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "whitelist_status_check"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorOtherPayment                    RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "other_payment"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorBillingAgreement                RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "billing_agreement"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDeviceBindingStatusCheck        RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "device_binding_status_check"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorCardSecurityCodeStatusCheck     RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "card_security_code_status_check"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDelayedShipment                 RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "delayed_shipment"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorSplitPayment                    RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "split_payment"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorFidoCredentialDeletion          RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "fido_credential_deletion"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorFidoCredentialRegistration      RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "fido_credential_registration"
	RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDecoupledAuthenticationFallback RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "decoupled_authentication_fallback"
)

// IsKnown reports whether RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicator) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorRecurringTransaction, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorInstallmentTransaction, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorAddCard, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorMaintainCardInformation, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorAccountVerification, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorSplitDelayedShipment, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorTopUp, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorMailOrder, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorTelephoneOrder, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorWhitelistStatusCheck, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorOtherPayment, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorBillingAgreement, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDeviceBindingStatusCheck, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorCardSecurityCodeStatusCheck, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDelayedShipment, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorSplitPayment, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorFidoCredentialDeletion, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorFidoCredentialRegistration, RealTimeDecisionCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDecoupledAuthenticationFallback:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthenticationMessageCategoryCategory the category of
// the card authentication attempt.
type RealTimeDecisionCardAuthenticationMessageCategoryCategory string

const (
	RealTimeDecisionCardAuthenticationMessageCategoryCategoryPaymentAuthentication    RealTimeDecisionCardAuthenticationMessageCategoryCategory = "payment_authentication"
	RealTimeDecisionCardAuthenticationMessageCategoryCategoryNonPaymentAuthentication RealTimeDecisionCardAuthenticationMessageCategoryCategory = "non_payment_authentication"
)

// IsKnown reports whether RealTimeDecisionCardAuthenticationMessageCategoryCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthenticationMessageCategoryCategory) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthenticationMessageCategoryCategoryPaymentAuthentication, RealTimeDecisionCardAuthenticationMessageCategoryCategoryNonPaymentAuthentication:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionType the
// type of transaction being authenticated.
type RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionType string

const (
	RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypeGoodsServicePurchase     RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionType = "goods_service_purchase"
	RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypeCheckAcceptance          RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionType = "check_acceptance"
	RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypeAccountFunding           RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionType = "account_funding"
	RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypeQuasiCashTransaction     RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionType = "quasi_cash_transaction"
	RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypePrepaidActivationAndLoad RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionType = "prepaid_activation_and_load"
)

// IsKnown reports whether RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionType) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypeGoodsServicePurchase, RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypeCheckAcceptance, RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypeAccountFunding, RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypeQuasiCashTransaction, RealTimeDecisionCardAuthenticationMessageCategoryPaymentTransactionTypePrepaidActivationAndLoad:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator the 3DS
// requestor authentication indicator describes why the authentication
// attempt is performed, such as for a recurring transaction.
type RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator string

const (
	RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorPaymentTransaction             RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator = "payment_transaction"
	RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorRecurringTransaction           RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator = "recurring_transaction"
	RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorInstallmentTransaction         RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator = "installment_transaction"
	RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorAddCard                        RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator = "add_card"
	RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorMaintainCard                   RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator = "maintain_card"
	RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorEmvTokenCardholderVerification RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator = "emv_token_cardholder_verification"
	RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorBillingAgreement               RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator = "billing_agreement"
)

// IsKnown reports whether RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicator) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorPaymentTransaction, RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorRecurringTransaction, RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorInstallmentTransaction, RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorAddCard, RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorMaintainCard, RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorEmvTokenCardholderVerification, RealTimeDecisionCardAuthenticationRequestorAuthenticationIndicatorBillingAgreement:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthenticationRequestorChallengeIndicator indicates
// whether a challenge is requested for this transaction.
type RealTimeDecisionCardAuthenticationRequestorChallengeIndicator string

const (
	RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoPreference                                                       RealTimeDecisionCardAuthenticationRequestorChallengeIndicator = "no_preference"
	RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequested                                               RealTimeDecisionCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested"
	RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorChallengeRequested3DSRequestorPreference                           RealTimeDecisionCardAuthenticationRequestorChallengeIndicator = "challenge_requested_3ds_requestor_preference"
	RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorChallengeRequestedMandate                                          RealTimeDecisionCardAuthenticationRequestorChallengeIndicator = "challenge_requested_mandate"
	RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedTransactionalRiskAnalysisAlreadyPerformed      RealTimeDecisionCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested_transactional_risk_analysis_already_performed"
	RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedDataShareOnly                                  RealTimeDecisionCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested_data_share_only"
	RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedStrongConsumerAuthenticationAlreadyPerformed   RealTimeDecisionCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested_strong_consumer_authentication_already_performed"
	RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedUtilizeWhitelistExemptionIfNoChallengeRequired RealTimeDecisionCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested_utilize_whitelist_exemption_if_no_challenge_required"
	RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorChallengeRequestedWhitelistPromptRequestedIfChallengeRequired      RealTimeDecisionCardAuthenticationRequestorChallengeIndicator = "challenge_requested_whitelist_prompt_requested_if_challenge_required"
)

// IsKnown reports whether RealTimeDecisionCardAuthenticationRequestorChallengeIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthenticationRequestorChallengeIndicator) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoPreference, RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequested, RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorChallengeRequested3DSRequestorPreference, RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorChallengeRequestedMandate, RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedTransactionalRiskAnalysisAlreadyPerformed, RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedDataShareOnly, RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedStrongConsumerAuthenticationAlreadyPerformed, RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedUtilizeWhitelistExemptionIfNoChallengeRequired, RealTimeDecisionCardAuthenticationRequestorChallengeIndicatorChallengeRequestedWhitelistPromptRequestedIfChallengeRequired:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthenticationChallengeResult whether or not the
// challenge was delivered to the cardholder.
type RealTimeDecisionCardAuthenticationChallengeResult string

const (
	RealTimeDecisionCardAuthenticationChallengeResultSuccess RealTimeDecisionCardAuthenticationChallengeResult = "success"
	RealTimeDecisionCardAuthenticationChallengeResultFailure RealTimeDecisionCardAuthenticationChallengeResult = "failure"
)

// IsKnown reports whether RealTimeDecisionCardAuthenticationChallengeResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthenticationChallengeResult) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthenticationChallengeResultSuccess, RealTimeDecisionCardAuthenticationChallengeResultFailure:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthorizationDecision whether or not the authorization
// was approved.
type RealTimeDecisionCardAuthorizationDecision string

const (
	RealTimeDecisionCardAuthorizationDecisionApprove RealTimeDecisionCardAuthorizationDecision = "approve"
	RealTimeDecisionCardAuthorizationDecisionDecline RealTimeDecisionCardAuthorizationDecision = "decline"
)

// IsKnown reports whether RealTimeDecisionCardAuthorizationDecision is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthorizationDecision) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationDecisionApprove, RealTimeDecisionCardAuthorizationDecisionDecline:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthorizationDeclineReason the reason the authorization
// was declined.
type RealTimeDecisionCardAuthorizationDeclineReason string

const (
	RealTimeDecisionCardAuthorizationDeclineReasonInsufficientFunds       RealTimeDecisionCardAuthorizationDeclineReason = "insufficient_funds"
	RealTimeDecisionCardAuthorizationDeclineReasonTransactionNeverAllowed RealTimeDecisionCardAuthorizationDeclineReason = "transaction_never_allowed"
	RealTimeDecisionCardAuthorizationDeclineReasonExceedsApprovalLimit    RealTimeDecisionCardAuthorizationDeclineReason = "exceeds_approval_limit"
	RealTimeDecisionCardAuthorizationDeclineReasonCardTemporarilyDisabled RealTimeDecisionCardAuthorizationDeclineReason = "card_temporarily_disabled"
	RealTimeDecisionCardAuthorizationDeclineReasonSuspectedFraud          RealTimeDecisionCardAuthorizationDeclineReason = "suspected_fraud"
	RealTimeDecisionCardAuthorizationDeclineReasonOther                   RealTimeDecisionCardAuthorizationDeclineReason = "other"
)

// IsKnown reports whether RealTimeDecisionCardAuthorizationDeclineReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthorizationDeclineReason) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationDeclineReasonInsufficientFunds, RealTimeDecisionCardAuthorizationDeclineReasonTransactionNeverAllowed, RealTimeDecisionCardAuthorizationDeclineReasonExceedsApprovalLimit, RealTimeDecisionCardAuthorizationDeclineReasonCardTemporarilyDisabled, RealTimeDecisionCardAuthorizationDeclineReasonSuspectedFraud, RealTimeDecisionCardAuthorizationDeclineReasonOther:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthorizationDirection the direction describes the
// direction the funds will move, either from the
// cardholder to the merchant or from the merchant to the cardholder.
type RealTimeDecisionCardAuthorizationDirection string

const (
	RealTimeDecisionCardAuthorizationDirectionSettlement RealTimeDecisionCardAuthorizationDirection = "settlement"
	RealTimeDecisionCardAuthorizationDirectionRefund     RealTimeDecisionCardAuthorizationDirection = "refund"
)

// IsKnown reports whether RealTimeDecisionCardAuthorizationDirection is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthorizationDirection) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationDirectionSettlement, RealTimeDecisionCardAuthorizationDirectionRefund:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibility the
// merchant's eligibility under the Internal Revenue Service's 90% Rule for
// Flexible Spending Account (FSA) and Health Savings Account (HSA) eligible
// products. The eligibility is determined based on the list of merchants
// maintained by the Special Interest Group for IIAS Standards (SIGIS).
type RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibility string

const (
	RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibilityEligible    RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibility = "eligible"
	RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibilityNotEligible RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibility = "not_eligible"
)

// IsKnown reports whether RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibility is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibility) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibilityEligible, RealTimeDecisionCardAuthorizationHealthcareMerchantNinetyPercentEligibilityNotEligible:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthorizationNetworkDetailsCategory the payment network
// used to process this card authorization.
type RealTimeDecisionCardAuthorizationNetworkDetailsCategory string

const (
	RealTimeDecisionCardAuthorizationNetworkDetailsCategoryVisa  RealTimeDecisionCardAuthorizationNetworkDetailsCategory = "visa"
	RealTimeDecisionCardAuthorizationNetworkDetailsCategoryPulse RealTimeDecisionCardAuthorizationNetworkDetailsCategory = "pulse"
)

// IsKnown reports whether RealTimeDecisionCardAuthorizationNetworkDetailsCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthorizationNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationNetworkDetailsCategoryVisa, RealTimeDecisionCardAuthorizationNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator for
// electronic commerce transactions, this identifies the level of security used
// in obtaining the customer's payment credential. For mail or telephone order
// transactions, identifies the type of mail or telephone order.
type RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator string

const (
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder                                          RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "mail_phone_order"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorRecurring                                               RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "recurring"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorInstallment                                             RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "installment"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder                                   RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "unknown_mail_phone_order"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce                                RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "secure_electronic_commerce"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction_at_3ds_capable_merchant"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction                                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "non_secure_transaction"
)

// IsKnown reports whether RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder, RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorRecurring, RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorInstallment, RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder, RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce, RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant, RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction, RealTimeDecisionCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode the
// method used to enter the cardholder's primary account number and card
// expiration date.
type RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode string

const (
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeUnknown                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "unknown"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeManual                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "manual"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv        RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe_no_cvv"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeOpticalCode                RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "optical_code"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard      RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactless                RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "contactless"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile           RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "credential_on_file"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe             RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe  RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "contactless_magnetic_stripe"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card_no_cvv"
)

// IsKnown reports whether RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeUnknown, RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeManual, RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv, RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeOpticalCode, RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard, RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactless, RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile, RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe, RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe, RealTimeDecisionCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason only
// present when `actioner: network`. Describes why a card authorization was
// approved or declined by Visa through stand-in processing.
type RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason string

const (
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonIssuerError                                              RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "issuer_error"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard                                      RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "invalid_physical_card"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "invalid_cryptogram"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue         RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "invalid_cardholder_authentication_verification_value"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInternalVisaError                                        RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "internal_visa_error"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "merchant_transaction_advisory_service_authentication_required"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock                      RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "payment_fraud_disruption_acquirer_block"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonOther                                                    RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "other"
)

// IsKnown reports whether RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReason) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonIssuerError, RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard, RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram, RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue, RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInternalVisaError, RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired, RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock, RealTimeDecisionCardAuthorizationNetworkDetailsVisaStandInProcessingReasonOther:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability the
// capability of the terminal being used to read the card. Shows whether a
// terminal can e.g., accept chip cards or if it only supports magnetic stripe
// reads. This reflects the highest capability of the terminal — for example, a
// terminal that supports both chip and magnetic stripe will be identified as
// chip-capable.
type RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability string

const (
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityUnknown                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "unknown"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed             RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "terminal_not_used"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe              RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "magnetic_stripe"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityBarcode                     RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "barcode"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "optical_character_recognition"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless           RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "chip_or_contactless"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly             RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "contactless_only"
	RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityNoCapability                RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "no_capability"
)

// IsKnown reports whether RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapability) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityUnknown, RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed, RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe, RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityBarcode, RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition, RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless, RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly, RealTimeDecisionCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityNoCapability:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthorizationPartialApprovalCapability whether or not
// the authorization supports partial approvals.
type RealTimeDecisionCardAuthorizationPartialApprovalCapability string

const (
	RealTimeDecisionCardAuthorizationPartialApprovalCapabilitySupported    RealTimeDecisionCardAuthorizationPartialApprovalCapability = "supported"
	RealTimeDecisionCardAuthorizationPartialApprovalCapabilityNotSupported RealTimeDecisionCardAuthorizationPartialApprovalCapability = "not_supported"
)

// IsKnown reports whether RealTimeDecisionCardAuthorizationPartialApprovalCapability is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthorizationPartialApprovalCapability) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationPartialApprovalCapabilitySupported, RealTimeDecisionCardAuthorizationPartialApprovalCapabilityNotSupported:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthorizationProcessingCategory the processing category
// describes the intent behind the authorization, such as
// whether it was used for bill payments or an automatic fuel dispenser.
type RealTimeDecisionCardAuthorizationProcessingCategory string

const (
	RealTimeDecisionCardAuthorizationProcessingCategoryAccountFunding         RealTimeDecisionCardAuthorizationProcessingCategory = "account_funding"
	RealTimeDecisionCardAuthorizationProcessingCategoryAutomaticFuelDispenser RealTimeDecisionCardAuthorizationProcessingCategory = "automatic_fuel_dispenser"
	RealTimeDecisionCardAuthorizationProcessingCategoryBillPayment            RealTimeDecisionCardAuthorizationProcessingCategory = "bill_payment"
	RealTimeDecisionCardAuthorizationProcessingCategoryOriginalCredit         RealTimeDecisionCardAuthorizationProcessingCategory = "original_credit"
	RealTimeDecisionCardAuthorizationProcessingCategoryPurchase               RealTimeDecisionCardAuthorizationProcessingCategory = "purchase"
	RealTimeDecisionCardAuthorizationProcessingCategoryQuasiCash              RealTimeDecisionCardAuthorizationProcessingCategory = "quasi_cash"
	RealTimeDecisionCardAuthorizationProcessingCategoryRefund                 RealTimeDecisionCardAuthorizationProcessingCategory = "refund"
	RealTimeDecisionCardAuthorizationProcessingCategoryCashDisbursement       RealTimeDecisionCardAuthorizationProcessingCategory = "cash_disbursement"
	RealTimeDecisionCardAuthorizationProcessingCategoryCashDeposit            RealTimeDecisionCardAuthorizationProcessingCategory = "cash_deposit"
	RealTimeDecisionCardAuthorizationProcessingCategoryBalanceInquiry         RealTimeDecisionCardAuthorizationProcessingCategory = "balance_inquiry"
	RealTimeDecisionCardAuthorizationProcessingCategoryUnknown                RealTimeDecisionCardAuthorizationProcessingCategory = "unknown"
)

// IsKnown reports whether RealTimeDecisionCardAuthorizationProcessingCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthorizationProcessingCategory) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationProcessingCategoryAccountFunding, RealTimeDecisionCardAuthorizationProcessingCategoryAutomaticFuelDispenser, RealTimeDecisionCardAuthorizationProcessingCategoryBillPayment, RealTimeDecisionCardAuthorizationProcessingCategoryOriginalCredit, RealTimeDecisionCardAuthorizationProcessingCategoryPurchase, RealTimeDecisionCardAuthorizationProcessingCategoryQuasiCash, RealTimeDecisionCardAuthorizationProcessingCategoryRefund, RealTimeDecisionCardAuthorizationProcessingCategoryCashDisbursement, RealTimeDecisionCardAuthorizationProcessingCategoryCashDeposit, RealTimeDecisionCardAuthorizationProcessingCategoryBalanceInquiry, RealTimeDecisionCardAuthorizationProcessingCategoryUnknown:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthorizationRequestDetailsCategory the type of this
// request (e.g., an initial authorization or an incremental
// authorization).
type RealTimeDecisionCardAuthorizationRequestDetailsCategory string

const (
	RealTimeDecisionCardAuthorizationRequestDetailsCategoryInitialAuthorization     RealTimeDecisionCardAuthorizationRequestDetailsCategory = "initial_authorization"
	RealTimeDecisionCardAuthorizationRequestDetailsCategoryIncrementalAuthorization RealTimeDecisionCardAuthorizationRequestDetailsCategory = "incremental_authorization"
)

// IsKnown reports whether RealTimeDecisionCardAuthorizationRequestDetailsCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthorizationRequestDetailsCategory) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationRequestDetailsCategoryInitialAuthorization, RealTimeDecisionCardAuthorizationRequestDetailsCategoryIncrementalAuthorization:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResult the
// result of verifying the Card Verification Code.
type RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResult string

const (
	RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResultNotChecked RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResult = "not_checked"
	RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResultMatch      RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResult = "match"
	RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResultNoMatch    RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResult = "no_match"
)

// IsKnown reports whether RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResult) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResultNotChecked, RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResultMatch, RealTimeDecisionCardAuthorizationVerificationCardVerificationCodeResultNoMatch:
		return true
	}
	return false
}

// RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult the
// address verification result returned to the card network.
type RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult string

const (
	RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultNotChecked                       RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult = "not_checked"
	RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultMatch                            RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult = "match"
	RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultNoMatch                          RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult = "no_match"
	RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

// IsKnown reports whether RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardAuthorizationVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultNotChecked, RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultMatch, RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultNoMatch, RealTimeDecisionCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// RealTimeDecisionCardBalanceInquiryDecision whether or not the authorization
// was approved.
type RealTimeDecisionCardBalanceInquiryDecision string

const (
	RealTimeDecisionCardBalanceInquiryDecisionApprove RealTimeDecisionCardBalanceInquiryDecision = "approve"
	RealTimeDecisionCardBalanceInquiryDecisionDecline RealTimeDecisionCardBalanceInquiryDecision = "decline"
)

// IsKnown reports whether RealTimeDecisionCardBalanceInquiryDecision is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardBalanceInquiryDecision) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardBalanceInquiryDecisionApprove, RealTimeDecisionCardBalanceInquiryDecisionDecline:
		return true
	}
	return false
}

// RealTimeDecisionCardBalanceInquiryNetworkDetailsCategory the payment network
// used to process this card authorization.
type RealTimeDecisionCardBalanceInquiryNetworkDetailsCategory string

const (
	RealTimeDecisionCardBalanceInquiryNetworkDetailsCategoryVisa  RealTimeDecisionCardBalanceInquiryNetworkDetailsCategory = "visa"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsCategoryPulse RealTimeDecisionCardBalanceInquiryNetworkDetailsCategory = "pulse"
)

// IsKnown reports whether RealTimeDecisionCardBalanceInquiryNetworkDetailsCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardBalanceInquiryNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardBalanceInquiryNetworkDetailsCategoryVisa, RealTimeDecisionCardBalanceInquiryNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator for
// electronic commerce transactions, this identifies the level of security used
// in obtaining the customer's payment credential. For mail or telephone order
// transactions, identifies the type of mail or telephone order.
type RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator string

const (
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder                                          RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "mail_phone_order"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorRecurring                                               RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "recurring"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorInstallment                                             RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "installment"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder                                   RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "unknown_mail_phone_order"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce                                RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "secure_electronic_commerce"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction_at_3ds_capable_merchant"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction                                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "non_secure_transaction"
)

// IsKnown reports whether RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorRecurring, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorInstallment, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction:
		return true
	}
	return false
}

// RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode the
// method used to enter the cardholder's primary account number and card
// expiration date.
type RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode string

const (
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeUnknown                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "unknown"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeManual                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "manual"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe_no_cvv"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeOpticalCode                RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "optical_code"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeContactless                RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "contactless"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile           RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "credential_on_file"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe             RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe  RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "contactless_magnetic_stripe"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card_no_cvv"
)

// IsKnown reports whether RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeUnknown, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeManual, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeOpticalCode, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeContactless, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv:
		return true
	}
	return false
}

// RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason only
// present when `actioner: network`. Describes why a card authorization was
// approved or declined by Visa through stand-in processing.
type RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason string

const (
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonIssuerError                                              RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "issuer_error"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard                                      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "invalid_physical_card"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "invalid_cryptogram"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue         RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "invalid_cardholder_authentication_verification_value"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInternalVisaError                                        RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "internal_visa_error"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "merchant_transaction_advisory_service_authentication_required"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock                      RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "payment_fraud_disruption_acquirer_block"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonOther                                                    RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "other"
)

// IsKnown reports whether RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonIssuerError, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInternalVisaError, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonOther:
		return true
	}
	return false
}

// RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability the
// capability of the terminal being used to read the card. Shows whether a
// terminal can e.g., accept chip cards or if it only supports magnetic stripe
// reads. This reflects the highest capability of the terminal — for example, a
// terminal that supports both chip and magnetic stripe will be identified as
// chip-capable.
type RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability string

const (
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityUnknown                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "unknown"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed             RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "terminal_not_used"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe              RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "magnetic_stripe"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityBarcode                     RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "barcode"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "optical_character_recognition"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless           RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "chip_or_contactless"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly             RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "contactless_only"
	RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityNoCapability                RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "no_capability"
)

// IsKnown reports whether RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityUnknown, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityBarcode, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly, RealTimeDecisionCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityNoCapability:
		return true
	}
	return false
}

// RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResult the
// result of verifying the Card Verification Code.
type RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResult string

const (
	RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResultNotChecked RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResult = "not_checked"
	RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResultMatch      RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResult = "match"
	RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResultNoMatch    RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResult = "no_match"
)

// IsKnown reports whether RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResult) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResultNotChecked, RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResultMatch, RealTimeDecisionCardBalanceInquiryVerificationCardVerificationCodeResultNoMatch:
		return true
	}
	return false
}

// RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult the
// address verification result returned to the card network.
type RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult string

const (
	RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultNotChecked                       RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult = "not_checked"
	RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultMatch                            RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult = "match"
	RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultNoMatch                          RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult = "no_match"
	RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

// IsKnown reports whether RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultNotChecked, RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultMatch, RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultNoMatch, RealTimeDecisionCardBalanceInquiryVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// RealTimeDecisionCategory the category of the Real-Time Decision.
type RealTimeDecisionCategory string

const (
	RealTimeDecisionCategoryCardAuthorizationRequested           RealTimeDecisionCategory = "card_authorization_requested"
	RealTimeDecisionCategoryCardBalanceInquiryRequested          RealTimeDecisionCategory = "card_balance_inquiry_requested"
	RealTimeDecisionCategoryCardAuthenticationRequested          RealTimeDecisionCategory = "card_authentication_requested"
	RealTimeDecisionCategoryCardAuthenticationChallengeRequested RealTimeDecisionCategory = "card_authentication_challenge_requested"
	RealTimeDecisionCategoryDigitalWalletTokenRequested          RealTimeDecisionCategory = "digital_wallet_token_requested"
	RealTimeDecisionCategoryDigitalWalletAuthenticationRequested RealTimeDecisionCategory = "digital_wallet_authentication_requested"
)

// IsKnown reports whether RealTimeDecisionCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionCategory) IsKnown() bool {
	switch r {
	case RealTimeDecisionCategoryCardAuthorizationRequested, RealTimeDecisionCategoryCardBalanceInquiryRequested, RealTimeDecisionCategoryCardAuthenticationRequested, RealTimeDecisionCategoryCardAuthenticationChallengeRequested, RealTimeDecisionCategoryDigitalWalletTokenRequested, RealTimeDecisionCategoryDigitalWalletAuthenticationRequested:
		return true
	}
	return false
}

// RealTimeDecisionDigitalWalletAuthenticationChannel the channel to send the
// card user their one-time passcode.
type RealTimeDecisionDigitalWalletAuthenticationChannel string

const (
	RealTimeDecisionDigitalWalletAuthenticationChannelSMS   RealTimeDecisionDigitalWalletAuthenticationChannel = "sms"
	RealTimeDecisionDigitalWalletAuthenticationChannelEmail RealTimeDecisionDigitalWalletAuthenticationChannel = "email"
)

// IsKnown reports whether RealTimeDecisionDigitalWalletAuthenticationChannel is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionDigitalWalletAuthenticationChannel) IsKnown() bool {
	switch r {
	case RealTimeDecisionDigitalWalletAuthenticationChannelSMS, RealTimeDecisionDigitalWalletAuthenticationChannelEmail:
		return true
	}
	return false
}

// RealTimeDecisionDigitalWalletAuthenticationDigitalWallet the digital wallet
// app being used.
type RealTimeDecisionDigitalWalletAuthenticationDigitalWallet string

const (
	RealTimeDecisionDigitalWalletAuthenticationDigitalWalletApplePay   RealTimeDecisionDigitalWalletAuthenticationDigitalWallet = "apple_pay"
	RealTimeDecisionDigitalWalletAuthenticationDigitalWalletGooglePay  RealTimeDecisionDigitalWalletAuthenticationDigitalWallet = "google_pay"
	RealTimeDecisionDigitalWalletAuthenticationDigitalWalletSamsungPay RealTimeDecisionDigitalWalletAuthenticationDigitalWallet = "samsung_pay"
	RealTimeDecisionDigitalWalletAuthenticationDigitalWalletUnknown    RealTimeDecisionDigitalWalletAuthenticationDigitalWallet = "unknown"
)

// IsKnown reports whether RealTimeDecisionDigitalWalletAuthenticationDigitalWallet is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionDigitalWalletAuthenticationDigitalWallet) IsKnown() bool {
	switch r {
	case RealTimeDecisionDigitalWalletAuthenticationDigitalWalletApplePay, RealTimeDecisionDigitalWalletAuthenticationDigitalWalletGooglePay, RealTimeDecisionDigitalWalletAuthenticationDigitalWalletSamsungPay, RealTimeDecisionDigitalWalletAuthenticationDigitalWalletUnknown:
		return true
	}
	return false
}

// RealTimeDecisionDigitalWalletAuthenticationResult whether your application
// successfully delivered the one-time passcode.
type RealTimeDecisionDigitalWalletAuthenticationResult string

const (
	RealTimeDecisionDigitalWalletAuthenticationResultSuccess RealTimeDecisionDigitalWalletAuthenticationResult = "success"
	RealTimeDecisionDigitalWalletAuthenticationResultFailure RealTimeDecisionDigitalWalletAuthenticationResult = "failure"
)

// IsKnown reports whether RealTimeDecisionDigitalWalletAuthenticationResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionDigitalWalletAuthenticationResult) IsKnown() bool {
	switch r {
	case RealTimeDecisionDigitalWalletAuthenticationResultSuccess, RealTimeDecisionDigitalWalletAuthenticationResultFailure:
		return true
	}
	return false
}

// RealTimeDecisionDigitalWalletTokenDecision whether or not the provisioning
// request was approved. This will be null until
// the real time decision is responded to.
type RealTimeDecisionDigitalWalletTokenDecision string

const (
	RealTimeDecisionDigitalWalletTokenDecisionApprove RealTimeDecisionDigitalWalletTokenDecision = "approve"
	RealTimeDecisionDigitalWalletTokenDecisionDecline RealTimeDecisionDigitalWalletTokenDecision = "decline"
)

// IsKnown reports whether RealTimeDecisionDigitalWalletTokenDecision is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionDigitalWalletTokenDecision) IsKnown() bool {
	switch r {
	case RealTimeDecisionDigitalWalletTokenDecisionApprove, RealTimeDecisionDigitalWalletTokenDecisionDecline:
		return true
	}
	return false
}

// RealTimeDecisionDigitalWalletTokenDigitalWallet the digital wallet app being
// used.
type RealTimeDecisionDigitalWalletTokenDigitalWallet string

const (
	RealTimeDecisionDigitalWalletTokenDigitalWalletApplePay   RealTimeDecisionDigitalWalletTokenDigitalWallet = "apple_pay"
	RealTimeDecisionDigitalWalletTokenDigitalWalletGooglePay  RealTimeDecisionDigitalWalletTokenDigitalWallet = "google_pay"
	RealTimeDecisionDigitalWalletTokenDigitalWalletSamsungPay RealTimeDecisionDigitalWalletTokenDigitalWallet = "samsung_pay"
	RealTimeDecisionDigitalWalletTokenDigitalWalletUnknown    RealTimeDecisionDigitalWalletTokenDigitalWallet = "unknown"
)

// IsKnown reports whether RealTimeDecisionDigitalWalletTokenDigitalWallet is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionDigitalWalletTokenDigitalWallet) IsKnown() bool {
	switch r {
	case RealTimeDecisionDigitalWalletTokenDigitalWalletApplePay, RealTimeDecisionDigitalWalletTokenDigitalWalletGooglePay, RealTimeDecisionDigitalWalletTokenDigitalWalletSamsungPay, RealTimeDecisionDigitalWalletTokenDigitalWalletUnknown:
		return true
	}
	return false
}

// RealTimeDecisionStatus the status of the Real-Time Decision.
type RealTimeDecisionStatus string

const (
	RealTimeDecisionStatusPending   RealTimeDecisionStatus = "pending"
	RealTimeDecisionStatusResponded RealTimeDecisionStatus = "responded"
	RealTimeDecisionStatusTimedOut  RealTimeDecisionStatus = "timed_out"
)

// IsKnown reports whether RealTimeDecisionStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionStatus) IsKnown() bool {
	switch r {
	case RealTimeDecisionStatusPending, RealTimeDecisionStatusResponded, RealTimeDecisionStatusTimedOut:
		return true
	}
	return false
}

// RealTimeDecisionType A constant representing the object's type. For this
// resource it will always be
// `real_time_decision`.
type RealTimeDecisionType string

const (
	RealTimeDecisionTypeRealTimeDecision RealTimeDecisionType = "real_time_decision"
)

// IsKnown reports whether RealTimeDecisionType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionType) IsKnown() bool {
	return r == RealTimeDecisionTypeRealTimeDecision
}

// RealTimeDecisionActionParamsCardAuthenticationDecision whether the card
// authentication attempt should be approved or declined.
type RealTimeDecisionActionParamsCardAuthenticationDecision string

const (
	RealTimeDecisionActionParamsCardAuthenticationDecisionApprove   RealTimeDecisionActionParamsCardAuthenticationDecision = "approve"
	RealTimeDecisionActionParamsCardAuthenticationDecisionChallenge RealTimeDecisionActionParamsCardAuthenticationDecision = "challenge"
	RealTimeDecisionActionParamsCardAuthenticationDecisionDeny      RealTimeDecisionActionParamsCardAuthenticationDecision = "deny"
)

// IsKnown reports whether RealTimeDecisionActionParamsCardAuthenticationDecision is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionActionParamsCardAuthenticationDecision) IsKnown() bool {
	switch r {
	case RealTimeDecisionActionParamsCardAuthenticationDecisionApprove, RealTimeDecisionActionParamsCardAuthenticationDecisionChallenge, RealTimeDecisionActionParamsCardAuthenticationDecisionDeny:
		return true
	}
	return false
}

// RealTimeDecisionActionParamsCardAuthenticationChallengeResult whether the
// card authentication challenge was successfully delivered to the
// cardholder.
type RealTimeDecisionActionParamsCardAuthenticationChallengeResult string

const (
	RealTimeDecisionActionParamsCardAuthenticationChallengeResultSuccess RealTimeDecisionActionParamsCardAuthenticationChallengeResult = "success"
	RealTimeDecisionActionParamsCardAuthenticationChallengeResultFailure RealTimeDecisionActionParamsCardAuthenticationChallengeResult = "failure"
)

// IsKnown reports whether RealTimeDecisionActionParamsCardAuthenticationChallengeResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionActionParamsCardAuthenticationChallengeResult) IsKnown() bool {
	switch r {
	case RealTimeDecisionActionParamsCardAuthenticationChallengeResultSuccess, RealTimeDecisionActionParamsCardAuthenticationChallengeResultFailure:
		return true
	}
	return false
}

// RealTimeDecisionActionParamsCardAuthorizationDecision whether the card
// authorization should be approved or declined.
type RealTimeDecisionActionParamsCardAuthorizationDecision string

const (
	RealTimeDecisionActionParamsCardAuthorizationDecisionApprove RealTimeDecisionActionParamsCardAuthorizationDecision = "approve"
	RealTimeDecisionActionParamsCardAuthorizationDecisionDecline RealTimeDecisionActionParamsCardAuthorizationDecision = "decline"
)

// IsKnown reports whether RealTimeDecisionActionParamsCardAuthorizationDecision is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionActionParamsCardAuthorizationDecision) IsKnown() bool {
	switch r {
	case RealTimeDecisionActionParamsCardAuthorizationDecisionApprove, RealTimeDecisionActionParamsCardAuthorizationDecisionDecline:
		return true
	}
	return false
}

// RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1 your
// decision on the address line of the provided address.
type RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1 string

const (
	RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1Match   RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1 = "match"
	RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1NoMatch RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1 = "no_match"
)

// IsKnown reports whether RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1 is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1) IsKnown() bool {
	switch r {
	case RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1Match, RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultLine1NoMatch:
		return true
	}
	return false
}

// RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCode your
// decision on the postal code of the provided address.
type RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCode string

const (
	RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCodeMatch   RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCode = "match"
	RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCodeNoMatch RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCode = "no_match"
)

// IsKnown reports whether RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCode) IsKnown() bool {
	switch r {
	case RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCodeMatch, RealTimeDecisionActionParamsCardAuthorizationApprovalCardholderAddressVerificationResultPostalCodeNoMatch:
		return true
	}
	return false
}

// RealTimeDecisionActionParamsCardAuthorizationDeclineReason the reason the
// card authorization was declined. This translates to a specific
// decline code that is sent to the card network.
type RealTimeDecisionActionParamsCardAuthorizationDeclineReason string

const (
	RealTimeDecisionActionParamsCardAuthorizationDeclineReasonInsufficientFunds       RealTimeDecisionActionParamsCardAuthorizationDeclineReason = "insufficient_funds"
	RealTimeDecisionActionParamsCardAuthorizationDeclineReasonTransactionNeverAllowed RealTimeDecisionActionParamsCardAuthorizationDeclineReason = "transaction_never_allowed"
	RealTimeDecisionActionParamsCardAuthorizationDeclineReasonExceedsApprovalLimit    RealTimeDecisionActionParamsCardAuthorizationDeclineReason = "exceeds_approval_limit"
	RealTimeDecisionActionParamsCardAuthorizationDeclineReasonCardTemporarilyDisabled RealTimeDecisionActionParamsCardAuthorizationDeclineReason = "card_temporarily_disabled"
	RealTimeDecisionActionParamsCardAuthorizationDeclineReasonSuspectedFraud          RealTimeDecisionActionParamsCardAuthorizationDeclineReason = "suspected_fraud"
	RealTimeDecisionActionParamsCardAuthorizationDeclineReasonOther                   RealTimeDecisionActionParamsCardAuthorizationDeclineReason = "other"
)

// IsKnown reports whether RealTimeDecisionActionParamsCardAuthorizationDeclineReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionActionParamsCardAuthorizationDeclineReason) IsKnown() bool {
	switch r {
	case RealTimeDecisionActionParamsCardAuthorizationDeclineReasonInsufficientFunds, RealTimeDecisionActionParamsCardAuthorizationDeclineReasonTransactionNeverAllowed, RealTimeDecisionActionParamsCardAuthorizationDeclineReasonExceedsApprovalLimit, RealTimeDecisionActionParamsCardAuthorizationDeclineReasonCardTemporarilyDisabled, RealTimeDecisionActionParamsCardAuthorizationDeclineReasonSuspectedFraud, RealTimeDecisionActionParamsCardAuthorizationDeclineReasonOther:
		return true
	}
	return false
}

// RealTimeDecisionActionParamsCardBalanceInquiryDecision whether the card
// balance inquiry should be approved or declined.
type RealTimeDecisionActionParamsCardBalanceInquiryDecision string

const (
	RealTimeDecisionActionParamsCardBalanceInquiryDecisionApprove RealTimeDecisionActionParamsCardBalanceInquiryDecision = "approve"
	RealTimeDecisionActionParamsCardBalanceInquiryDecisionDecline RealTimeDecisionActionParamsCardBalanceInquiryDecision = "decline"
)

// IsKnown reports whether RealTimeDecisionActionParamsCardBalanceInquiryDecision is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionActionParamsCardBalanceInquiryDecision) IsKnown() bool {
	switch r {
	case RealTimeDecisionActionParamsCardBalanceInquiryDecisionApprove, RealTimeDecisionActionParamsCardBalanceInquiryDecisionDecline:
		return true
	}
	return false
}

// RealTimeDecisionActionParamsDigitalWalletAuthenticationResult whether your
// application was able to deliver the one-time passcode.
type RealTimeDecisionActionParamsDigitalWalletAuthenticationResult string

const (
	RealTimeDecisionActionParamsDigitalWalletAuthenticationResultSuccess RealTimeDecisionActionParamsDigitalWalletAuthenticationResult = "success"
	RealTimeDecisionActionParamsDigitalWalletAuthenticationResultFailure RealTimeDecisionActionParamsDigitalWalletAuthenticationResult = "failure"
)

// IsKnown reports whether RealTimeDecisionActionParamsDigitalWalletAuthenticationResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r RealTimeDecisionActionParamsDigitalWalletAuthenticationResult) IsKnown() bool {
	switch r {
	case RealTimeDecisionActionParamsDigitalWalletAuthenticationResultSuccess, RealTimeDecisionActionParamsDigitalWalletAuthenticationResultFailure:
		return true
	}
	return false
}
