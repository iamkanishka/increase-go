// This file models Increase API resources and requests for the
// CardPaymentService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// CardPayment card Payments group together interactions related to a single
// card payment, such
// as an authorization and its corresponding settlement.
type CardPayment struct {
	// The Card Payment identifier.
	ID string `json:"id"`
	// The identifier for the Account the Transaction belongs to.
	AccountID string `json:"account_id"`
	// The Card identifier for this payment.
	CardID string `json:"card_id"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// Card
	// Payment was created.
	CreatedAt time.Time `json:"created_at"`
	// The Digital Wallet Token identifier for this payment.
	DigitalWalletTokenID *string `json:"digital_wallet_token_id"`
	// The interactions related to this card payment.
	Elements []CardPaymentElement `json:"elements"`
	// The Physical Card identifier for this payment.
	PhysicalCardID *string `json:"physical_card_id"`
	// The summarized state of this card payment.
	State CardPaymentState `json:"state"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_payment`.
	Type CardPaymentType `json:"type"`
}

// CardPaymentElement models an Increase API object.
type CardPaymentElement struct {
	// The type of the resource. We may add additional possible values for this
	// enum
	// over time; your application should be able to handle such additions
	// gracefully.
	Category CardPaymentElementsCategory `json:"category"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the card payment element was created.
	CreatedAt time.Time `json:"created_at"`
	// A Card Authentication object. This field will be present in the JSON
	// response if
	// and only if `category` is equal to `card_authentication`. Card
	// Authentications
	// are attempts to authenticate a transaction or a card with 3DS.
	CardAuthentication *CardPaymentElementsCardAuthentication `json:"card_authentication"`
	// A Card Authorization object. This field will be present in the JSON response
	// if
	// and only if `category` is equal to `card_authorization`. Card Authorizations
	// are
	// temporary holds placed on a customer's funds with the intent to later clear
	// a
	// transaction.
	CardAuthorization *CardPaymentElementsCardAuthorization `json:"card_authorization"`
	// A Card Authorization Expiration object. This field will be present in the
	// JSON
	// response if and only if `category` is equal to
	// `card_authorization_expiration`.
	// Card Authorization Expirations are cancellations of authorizations that were
	// never settled by the acquirer.
	CardAuthorizationExpiration *CardPaymentElementsCardAuthorizationExpiration `json:"card_authorization_expiration"`
	// A Card Balance Inquiry object. This field will be present in the JSON
	// response
	// if and only if `category` is equal to `card_balance_inquiry`. Card Balance
	// Inquiries are transactions that allow merchants to check the available
	// balance
	// on a card without placing a hold on funds, commonly used when a customer
	// requests their balance at an ATM.
	CardBalanceInquiry *CardPaymentElementsCardBalanceInquiry `json:"card_balance_inquiry"`
	// A Card Decline object. This field will be present in the JSON response if
	// and
	// only if `category` is equal to `card_decline`.
	CardDecline *CardPaymentElementsCardDecline `json:"card_decline"`
	// A Card Financial object. This field will be present in the JSON response if
	// and
	// only if `category` is equal to `card_financial`. Card Financials are card
	// transactions that have cleared and settled. Unlike a Card Settlement, which
	// clears a previous authorization, a Card Financial is authorized and cleared
	// in a
	// single message.
	CardFinancial *CardPaymentElementsCardFinancial `json:"card_financial"`
	// A Card Fuel Confirmation object. This field will be present in the JSON
	// response
	// if and only if `category` is equal to `card_fuel_confirmation`. Card Fuel
	// Confirmations update the amount of a Card Authorization after a fuel pump
	// transaction is completed.
	CardFuelConfirmation *CardPaymentElementsCardFuelConfirmation `json:"card_fuel_confirmation"`
	// A Card Increment object. This field will be present in the JSON response if
	// and
	// only if `category` is equal to `card_increment`. Card Increments increase
	// the
	// pending amount of an authorized transaction.
	CardIncrement *CardPaymentElementsCardIncrement `json:"card_increment"`
	// A Card Refund object. This field will be present in the JSON response if and
	// only if `category` is equal to `card_refund`. Card Refunds move money back
	// to
	// the cardholder. While they are usually connected to a Card Settlement, an
	// acquirer can also refund money directly to a card without relation to a
	// transaction.
	CardRefund *CardPaymentElementsCardRefund `json:"card_refund"`
	// A Card Reversal object. This field will be present in the JSON response if
	// and
	// only if `category` is equal to `card_reversal`. Card Reversals cancel parts
	// of
	// or the entirety of an existing Card Authorization.
	CardReversal *CardPaymentElementsCardReversal `json:"card_reversal"`
	// A Card Settlement object. This field will be present in the JSON response if
	// and
	// only if `category` is equal to `card_settlement`. Card Settlements are card
	// transactions that have cleared and settled. While a settlement is usually
	// preceded by an authorization, an acquirer can also directly clear a
	// transaction
	// without first authorizing it.
	CardSettlement *CardPaymentElementsCardSettlement `json:"card_settlement"`
	// An Inbound Card Validation object. This field will be present in the JSON
	// response if and only if `category` is equal to `card_validation`. Inbound
	// Card
	// Validations are requests from a merchant to verify that a card number and
	// optionally its address and/or Card Verification Value are valid.
	CardValidation *CardPaymentElementsCardValidation `json:"card_validation"`
	// If the category of this Transaction source is equal to `other`, this field
	// will
	// contain an empty object, otherwise it will contain null.
	Other *CardPaymentElementsOther `json:"other"`
}

// CardPaymentElementsCardAuthentication A Card Authentication object. This
// field will be present in the JSON response if
// and only if `category` is equal to `card_authentication`. Card
// Authentications
// are attempts to authenticate a transaction or a card with 3DS.
type CardPaymentElementsCardAuthentication struct {
	// The Card Authentication identifier.
	ID string `json:"id"`
	// A unique identifier assigned by the Access Control Server (us) for this
	// transaction.
	AccessControlServerTransactionIdentifier string `json:"access_control_server_transaction_identifier"`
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
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id"`
	// The email address of the cardholder.
	CardholderEmail *string `json:"cardholder_email"`
	// The name of the cardholder.
	CardholderName *string `json:"cardholder_name"`
	// Details about the challenge, if one was requested.
	Challenge *CardPaymentElementsCardAuthenticationChallenge `json:"challenge"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// Card
	// Authentication was attempted.
	CreatedAt time.Time `json:"created_at"`
	// The reason why this authentication attempt was denied, if it was.
	DenyReason *CardPaymentElementsCardAuthenticationDenyReason `json:"deny_reason"`
	// The device channel of the card authentication attempt.
	DeviceChannel CardPaymentElementsCardAuthenticationDeviceChannel `json:"device_channel"`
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
	MessageCategory CardPaymentElementsCardAuthenticationMessageCategory `json:"message_category"`
	// The ID of a prior Card Authentication that the requestor used to
	// authenticate
	// this cardholder for a previous transaction.
	PriorAuthenticatedCardPaymentID *string `json:"prior_authenticated_card_payment_id"`
	// The identifier of the Real-Time Decision sent to approve or decline this
	// authentication attempt.
	RealTimeDecisionID *string `json:"real_time_decision_id"`
	// The 3DS requestor authentication indicator describes why the authentication
	// attempt is performed, such as for a recurring transaction.
	RequestorAuthenticationIndicator *CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator `json:"requestor_authentication_indicator"`
	// Indicates whether a challenge is requested for this transaction.
	RequestorChallengeIndicator *CardPaymentElementsCardAuthenticationRequestorChallengeIndicator `json:"requestor_challenge_indicator"`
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
	// The status of the card authentication.
	Status CardPaymentElementsCardAuthenticationStatus `json:"status"`
	// A unique identifier assigned by the 3DS Server initiating the authentication
	// attempt for this transaction.
	ThreeDSecureServerTransactionIdentifier string `json:"three_d_secure_server_transaction_identifier"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_authentication`.
	Type CardPaymentElementsCardAuthenticationType `json:"type"`
}

// CardPaymentElementsCardAuthenticationChallenge details about the challenge,
// if one was requested.
type CardPaymentElementsCardAuthenticationChallenge struct {
	// Details about the challenge verification attempts, if any happened.
	Attempts []CardPaymentElementsCardAuthenticationChallengeAttempt `json:"attempts"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// Card
	// Authentication Challenge was started.
	CreatedAt time.Time `json:"created_at"`
	// The one-time code used for the Card Authentication Challenge.
	OneTimeCode string `json:"one_time_code"`
	// The identifier of the Real-Time Decision used to deliver this challenge.
	RealTimeDecisionID *string `json:"real_time_decision_id"`
	// The method used to verify the Card Authentication Challenge.
	VerificationMethod CardPaymentElementsCardAuthenticationChallengeVerificationMethod `json:"verification_method"`
	// E.g., the email address or phone number used for the Card Authentication
	// Challenge.
	VerificationValue *string `json:"verification_value"`
}

// CardPaymentElementsCardAuthenticationChallengeAttempt models an Increase API
// object.
type CardPaymentElementsCardAuthenticationChallengeAttempt struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time of the Card
	// Authentication Challenge Attempt.
	CreatedAt time.Time `json:"created_at"`
	// The outcome of the Card Authentication Challenge Attempt.
	Outcome CardPaymentElementsCardAuthenticationChallengeAttemptsOutcome `json:"outcome"`
}

// CardPaymentElementsCardAuthenticationDeviceChannel the device channel of the
// card authentication attempt.
type CardPaymentElementsCardAuthenticationDeviceChannel struct {
	// Fields specific to the browser device channel.
	Browser *CardPaymentElementsCardAuthenticationDeviceChannelBrowser `json:"browser"`
	// The category of the device channel.
	Category CardPaymentElementsCardAuthenticationDeviceChannelCategory `json:"category"`
	// Fields specific to merchant initiated transactions.
	MerchantInitiated *CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiated `json:"merchant_initiated"`
}

// CardPaymentElementsCardAuthenticationDeviceChannelBrowser fields specific to
// the browser device channel.
type CardPaymentElementsCardAuthenticationDeviceChannelBrowser struct {
	// The accept header from the cardholder's browser.
	AcceptHeader *string `json:"accept_header"`
	// The IP address of the cardholder's browser.
	IPAddress *string `json:"ip_address"`
	// Whether JavaScript is enabled in the cardholder's browser.
	JavascriptEnabled *CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabled `json:"javascript_enabled"`
	// The language of the cardholder's browser.
	Language *string `json:"language"`
	// The user agent of the cardholder's browser.
	UserAgent *string `json:"user_agent"`
}

// CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiated fields
// specific to merchant initiated transactions.
type CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiated struct {
	// The merchant initiated indicator for the transaction.
	Indicator CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator `json:"indicator"`
}

// CardPaymentElementsCardAuthenticationMessageCategory the message category of
// the card authentication attempt.
type CardPaymentElementsCardAuthenticationMessageCategory struct {
	// The category of the card authentication attempt.
	Category CardPaymentElementsCardAuthenticationMessageCategoryCategory `json:"category"`
	// Fields specific to non-payment authentication attempts.
	NonPayment *CardPaymentElementsCardAuthenticationMessageCategoryNonPayment `json:"non_payment"`
	// Fields specific to payment authentication attempts.
	Payment *CardPaymentElementsCardAuthenticationMessageCategoryPayment `json:"payment"`
}

// CardPaymentElementsCardAuthenticationMessageCategoryNonPayment fields
// specific to non-payment authentication attempts.
type CardPaymentElementsCardAuthenticationMessageCategoryNonPayment struct {
}

// CardPaymentElementsCardAuthenticationMessageCategoryPayment fields specific
// to payment authentication attempts.
type CardPaymentElementsCardAuthenticationMessageCategoryPayment struct {
	// The purchase amount in minor units.
	PurchaseAmount int64 `json:"purchase_amount"`
	// The purchase amount in the cardholder's currency (i.e., USD) estimated using
	// daily conversion rates from the card network.
	PurchaseAmountCardholderEstimated *int64 `json:"purchase_amount_cardholder_estimated"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// authentication attempt's purchase currency.
	PurchaseCurrency string `json:"purchase_currency"`
	// The type of transaction being authenticated.
	TransactionType *CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionType `json:"transaction_type"`
}

// CardPaymentElementsCardAuthorization A Card Authorization object. This field
// will be present in the JSON response if
// and only if `category` is equal to `card_authorization`. Card Authorizations
// are
// temporary holds placed on a customer's funds with the intent to later clear
// a
// transaction.
type CardPaymentElementsCardAuthorization struct {
	// The Card Authorization identifier.
	ID string `json:"id"`
	// Whether this authorization was approved by Increase, the card network
	// through
	// stand-in processing, or the user through a real-time decision.
	Actioner CardPaymentElementsCardAuthorizationActioner `json:"actioner"`
	// Additional amounts associated with the card authorization, such as ATM
	// surcharges fees. These are usually a subset of the `amount` field and are
	// used
	// to provide more detailed information about the transaction.
	AdditionalAmounts CardPaymentElementsCardAuthorizationAdditionalAmounts `json:"additional_amounts"`
	// The pending amount in the minor unit of the transaction's currency. For
	// dollars,
	// for example, this is cents.
	Amount int64 `json:"amount"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's currency.
	Currency CardPaymentElementsCardAuthorizationCurrency `json:"currency"`
	// If the authorization was made via a Digital Wallet Token (such as an Apple
	// Pay
	// purchase), the identifier of the token that was used.
	DigitalWalletTokenID *string `json:"digital_wallet_token_id"`
	// The direction describes the direction the funds will move, either from the
	// cardholder to the merchant or from the merchant to the cardholder.
	Direction CardPaymentElementsCardAuthorizationDirection `json:"direction"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) when this
	// authorization
	// will expire and the pending transaction will be released.
	ExpiresAt time.Time `json:"expires_at"`
	// The healthcare-related fields for this authorization. Only present for
	// specific
	// programs.
	Healthcare *CardPaymentElementsCardAuthorizationHealthcare `json:"healthcare"`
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
	NetworkDetails CardPaymentElementsCardAuthorizationNetworkDetails `json:"network_details"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers CardPaymentElementsCardAuthorizationNetworkIdentifiers `json:"network_identifiers"`
	// The risk score generated by the card network. For Visa this is the Visa
	// Advanced
	// Authorization risk score, from 0 to 99, where 99 is the riskiest. For Pulse
	// the
	// score is from 0 to 999, where 999 is the riskiest.
	NetworkRiskScore *int64 `json:"network_risk_score"`
	// The identifier of the Pending Transaction associated with this Transaction.
	PendingTransactionID *string `json:"pending_transaction_id"`
	// If the authorization was made in-person with a physical card, the Physical
	// Card
	// that was used.
	PhysicalCardID *string `json:"physical_card_id"`
	// The pending amount in the minor unit of the transaction's presentment
	// currency.
	PresentmentAmount int64 `json:"presentment_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's presentment currency.
	PresentmentCurrency string `json:"presentment_currency"`
	// The processing category describes the intent behind the authorization, such
	// as
	// whether it was used for bill payments or an automatic fuel dispenser.
	ProcessingCategory CardPaymentElementsCardAuthorizationProcessingCategory `json:"processing_category"`
	// The identifier of the Real-Time Decision sent to approve or decline this
	// transaction.
	RealTimeDecisionID *string `json:"real_time_decision_id"`
	// The scheme fees associated with this card authorization.
	SchemeFees []CardPaymentElementsCardAuthorizationSchemeFee `json:"scheme_fees"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the
	// card
	// is transacting with.
	TerminalID *string `json:"terminal_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_authorization`.
	Type CardPaymentElementsCardAuthorizationType `json:"type"`
	// Fields related to verification of cardholder-provided values.
	Verification CardPaymentElementsCardAuthorizationVerification `json:"verification"`
}

// CardPaymentElementsCardAuthorizationAdditionalAmounts additional amounts
// associated with the card authorization, such as ATM
// surcharges fees. These are usually a subset of the `amount` field and are
// used
// to provide more detailed information about the transaction.
type CardPaymentElementsCardAuthorizationAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic *CardPaymentElementsCardAuthorizationAdditionalAmountsClinic `json:"clinic"`
	// The part of this transaction amount that was for dental-related services.
	Dental *CardPaymentElementsCardAuthorizationAdditionalAmountsDental `json:"dental"`
	// The original pre-authorized amount.
	Original *CardPaymentElementsCardAuthorizationAdditionalAmountsOriginal `json:"original"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription *CardPaymentElementsCardAuthorizationAdditionalAmountsPrescription `json:"prescription"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge *CardPaymentElementsCardAuthorizationAdditionalAmountsSurcharge `json:"surcharge"`
	// The total amount of a series of incremental authorizations, optionally
	// provided.
	TotalCumulative *CardPaymentElementsCardAuthorizationAdditionalAmountsTotalCumulative `json:"total_cumulative"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare *CardPaymentElementsCardAuthorizationAdditionalAmountsTotalHealthcare `json:"total_healthcare"`
	// The part of this transaction amount that was for transit-related services.
	Transit *CardPaymentElementsCardAuthorizationAdditionalAmountsTransit `json:"transit"`
	// An unknown additional amount.
	Unknown *CardPaymentElementsCardAuthorizationAdditionalAmountsUnknown `json:"unknown"`
	// The part of this transaction amount that was for vision-related services.
	Vision *CardPaymentElementsCardAuthorizationAdditionalAmountsVision `json:"vision"`
}

// CardPaymentElementsCardAuthorizationAdditionalAmountsClinic the part of this
// transaction amount that was for clinic-related services.
type CardPaymentElementsCardAuthorizationAdditionalAmountsClinic struct {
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

// CardPaymentElementsCardAuthorizationAdditionalAmountsDental the part of this
// transaction amount that was for dental-related services.
type CardPaymentElementsCardAuthorizationAdditionalAmountsDental struct {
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

// CardPaymentElementsCardAuthorizationAdditionalAmountsOriginal the original
// pre-authorized amount.
type CardPaymentElementsCardAuthorizationAdditionalAmountsOriginal struct {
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

// CardPaymentElementsCardAuthorizationAdditionalAmountsPrescription the part
// of this transaction amount that was for healthcare prescriptions.
type CardPaymentElementsCardAuthorizationAdditionalAmountsPrescription struct {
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

// CardPaymentElementsCardAuthorizationAdditionalAmountsSurcharge the surcharge
// amount charged for this transaction by the merchant.
type CardPaymentElementsCardAuthorizationAdditionalAmountsSurcharge struct {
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

// CardPaymentElementsCardAuthorizationAdditionalAmountsTotalCumulative the
// total amount of a series of incremental authorizations, optionally provided.
type CardPaymentElementsCardAuthorizationAdditionalAmountsTotalCumulative struct {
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

// CardPaymentElementsCardAuthorizationAdditionalAmountsTotalHealthcare the
// total amount of healthcare-related additional amounts.
type CardPaymentElementsCardAuthorizationAdditionalAmountsTotalHealthcare struct {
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

// CardPaymentElementsCardAuthorizationAdditionalAmountsTransit the part of
// this transaction amount that was for transit-related services.
type CardPaymentElementsCardAuthorizationAdditionalAmountsTransit struct {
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

// CardPaymentElementsCardAuthorizationAdditionalAmountsUnknown an unknown
// additional amount.
type CardPaymentElementsCardAuthorizationAdditionalAmountsUnknown struct {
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

// CardPaymentElementsCardAuthorizationAdditionalAmountsVision the part of this
// transaction amount that was for vision-related services.
type CardPaymentElementsCardAuthorizationAdditionalAmountsVision struct {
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

// CardPaymentElementsCardAuthorizationHealthcare the healthcare-related fields
// for this authorization. Only present for specific
// programs.
type CardPaymentElementsCardAuthorizationHealthcare struct {
	// The merchant's eligibility under the Internal Revenue Service's 90% Rule for
	// Flexible Spending Account (FSA) and Health Savings Account (HSA) eligible
	// products. The eligibility is determined based on the list of merchants
	// maintained by the Special Interest Group for IIAS Standards (SIGIS).
	MerchantNinetyPercentEligibility CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibility `json:"merchant_ninety_percent_eligibility"`
}

// CardPaymentElementsCardAuthorizationNetworkDetails fields specific to the
// `network`.
type CardPaymentElementsCardAuthorizationNetworkDetails struct {
	// The payment network used to process this card authorization.
	Category CardPaymentElementsCardAuthorizationNetworkDetailsCategory `json:"category"`
	// Fields specific to the `pulse` network.
	Pulse *CardPaymentElementsCardAuthorizationNetworkDetailsPulse `json:"pulse"`
	// Fields specific to the `visa` network.
	Visa *CardPaymentElementsCardAuthorizationNetworkDetailsVisa `json:"visa"`
}

// CardPaymentElementsCardAuthorizationNetworkDetailsPulse fields specific to
// the `pulse` network.
type CardPaymentElementsCardAuthorizationNetworkDetailsPulse struct {
}

// CardPaymentElementsCardAuthorizationNetworkDetailsVisa fields specific to
// the `visa` network.
type CardPaymentElementsCardAuthorizationNetworkDetailsVisa struct {
	// For electronic commerce transactions, this identifies the level of security
	// used
	// in obtaining the customer's payment credential. For mail or telephone order
	// transactions, identifies the type of mail or telephone order.
	ElectronicCommerceIndicator *CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator `json:"electronic_commerce_indicator"`
	// The method used to enter the cardholder's primary account number and card
	// expiration date.
	PointOfServiceEntryMode *CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode `json:"point_of_service_entry_mode"`
	// Only present when `actioner: network`. Describes why a card authorization
	// was
	// approved or declined by Visa through stand-in processing.
	StandInProcessingReason *CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason `json:"stand_in_processing_reason"`
	// The capability of the terminal being used to read the card. Shows whether a
	// terminal can e.g., accept chip cards or if it only supports magnetic stripe
	// reads. This reflects the highest capability of the terminal — for example, a
	// terminal that supports both chip and magnetic stripe will be identified as
	// chip-capable.
	TerminalEntryCapability *CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability `json:"terminal_entry_capability"`
}

// CardPaymentElementsCardAuthorizationNetworkIdentifiers network-specific
// identifiers for a specific request or transaction.
type CardPaymentElementsCardAuthorizationNetworkIdentifiers struct {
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

// CardPaymentElementsCardAuthorizationSchemeFee models an Increase API object.
type CardPaymentElementsCardAuthorizationSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee
	// was
	// created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardAuthorizationSchemeFeesCurrency `json:"currency"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardAuthorizationSchemeFeesFeeType `json:"fee_type"`
	// The fixed component of the fee, if applicable, given in major units of the
	// fee
	// amount.
	FixedComponent *string `json:"fixed_component"`
	// The variable rate component of the fee, if applicable, given as a decimal
	// (e.g.,
	// 0.015 for 1.5%).
	VariableRate *string `json:"variable_rate"`
}

// CardPaymentElementsCardAuthorizationVerification fields related to
// verification of cardholder-provided values.
type CardPaymentElementsCardAuthorizationVerification struct {
	// Fields related to verification of the Card Verification Code, a 3-digit code
	// on
	// the back of the card.
	CardVerificationCode CardPaymentElementsCardAuthorizationVerificationCardVerificationCode `json:"card_verification_code"`
	// Cardholder address provided in the authorization request and the address on
	// file
	// we verified it against.
	CardholderAddress CardPaymentElementsCardAuthorizationVerificationCardholderAddress `json:"cardholder_address"`
	// Cardholder name provided in the authorization request.
	CardholderName *CardPaymentElementsCardAuthorizationVerificationCardholderName `json:"cardholder_name"`
}

// CardPaymentElementsCardAuthorizationVerificationCardVerificationCode fields
// related to verification of the Card Verification Code, a 3-digit code on
// the back of the card.
type CardPaymentElementsCardAuthorizationVerificationCardVerificationCode struct {
	// The result of verifying the Card Verification Code.
	Result CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResult `json:"result"`
}

// CardPaymentElementsCardAuthorizationVerificationCardholderAddress cardholder
// address provided in the authorization request and the address on file
// we verified it against.
type CardPaymentElementsCardAuthorizationVerificationCardholderAddress struct {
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
	Result CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult `json:"result"`
}

// CardPaymentElementsCardAuthorizationVerificationCardholderName cardholder
// name provided in the authorization request.
type CardPaymentElementsCardAuthorizationVerificationCardholderName struct {
	// The first name provided for verification in the authorization request.
	ProvidedFirstName *string `json:"provided_first_name"`
	// The last name provided for verification in the authorization request.
	ProvidedLastName *string `json:"provided_last_name"`
	// The middle name provided for verification in the authorization request.
	ProvidedMiddleName *string `json:"provided_middle_name"`
}

// CardPaymentElementsCardAuthorizationExpiration A Card Authorization
// Expiration object. This field will be present in the JSON
// response if and only if `category` is equal to
// `card_authorization_expiration`.
// Card Authorization Expirations are cancellations of authorizations that were
// never settled by the acquirer.
type CardPaymentElementsCardAuthorizationExpiration struct {
	// The Card Authorization Expiration identifier.
	ID string `json:"id"`
	// The identifier for the Card Authorization this reverses.
	CardAuthorizationID string `json:"card_authorization_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// reversal's
	// currency.
	Currency CardPaymentElementsCardAuthorizationExpirationCurrency `json:"currency"`
	// The amount of this authorization expiration in the minor unit of the
	// transaction's currency. For dollars, for example, this is cents.
	ExpiredAmount int64 `json:"expired_amount"`
	// The card network used to process this card authorization.
	Network CardPaymentElementsCardAuthorizationExpirationNetwork `json:"network"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_authorization_expiration`.
	Type CardPaymentElementsCardAuthorizationExpirationType `json:"type"`
}

// CardPaymentElementsCardBalanceInquiry A Card Balance Inquiry object. This
// field will be present in the JSON response
// if and only if `category` is equal to `card_balance_inquiry`. Card Balance
// Inquiries are transactions that allow merchants to check the available
// balance
// on a card without placing a hold on funds, commonly used when a customer
// requests their balance at an ATM.
type CardPaymentElementsCardBalanceInquiry struct {
	// The Card Balance Inquiry identifier.
	ID string `json:"id"`
	// Additional amounts associated with the card authorization, such as ATM
	// surcharges fees. These are usually a subset of the `amount` field and are
	// used
	// to provide more detailed information about the transaction.
	AdditionalAmounts CardPaymentElementsCardBalanceInquiryAdditionalAmounts `json:"additional_amounts"`
	// The balance amount in the minor unit of the account's currency. For dollars,
	// for
	// example, this is cents.
	Balance int64 `json:"balance"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// account's
	// currency.
	Currency CardPaymentElementsCardBalanceInquiryCurrency `json:"currency"`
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
	NetworkDetails CardPaymentElementsCardBalanceInquiryNetworkDetails `json:"network_details"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers CardPaymentElementsCardBalanceInquiryNetworkIdentifiers `json:"network_identifiers"`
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
	// The identifier of the Real-Time Decision sent to approve or decline this
	// transaction.
	RealTimeDecisionID *string `json:"real_time_decision_id"`
	// The scheme fees associated with this card balance inquiry.
	SchemeFees []CardPaymentElementsCardBalanceInquirySchemeFee `json:"scheme_fees"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the
	// card
	// is transacting with.
	TerminalID *string `json:"terminal_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_balance_inquiry`.
	Type CardPaymentElementsCardBalanceInquiryType `json:"type"`
	// Fields related to verification of cardholder-provided values.
	Verification CardPaymentElementsCardBalanceInquiryVerification `json:"verification"`
}

// CardPaymentElementsCardBalanceInquiryAdditionalAmounts additional amounts
// associated with the card authorization, such as ATM
// surcharges fees. These are usually a subset of the `amount` field and are
// used
// to provide more detailed information about the transaction.
type CardPaymentElementsCardBalanceInquiryAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic *CardPaymentElementsCardBalanceInquiryAdditionalAmountsClinic `json:"clinic"`
	// The part of this transaction amount that was for dental-related services.
	Dental *CardPaymentElementsCardBalanceInquiryAdditionalAmountsDental `json:"dental"`
	// The original pre-authorized amount.
	Original *CardPaymentElementsCardBalanceInquiryAdditionalAmountsOriginal `json:"original"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription *CardPaymentElementsCardBalanceInquiryAdditionalAmountsPrescription `json:"prescription"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge *CardPaymentElementsCardBalanceInquiryAdditionalAmountsSurcharge `json:"surcharge"`
	// The total amount of a series of incremental authorizations, optionally
	// provided.
	TotalCumulative *CardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalCumulative `json:"total_cumulative"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare *CardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalHealthcare `json:"total_healthcare"`
	// The part of this transaction amount that was for transit-related services.
	Transit *CardPaymentElementsCardBalanceInquiryAdditionalAmountsTransit `json:"transit"`
	// An unknown additional amount.
	Unknown *CardPaymentElementsCardBalanceInquiryAdditionalAmountsUnknown `json:"unknown"`
	// The part of this transaction amount that was for vision-related services.
	Vision *CardPaymentElementsCardBalanceInquiryAdditionalAmountsVision `json:"vision"`
}

// CardPaymentElementsCardBalanceInquiryAdditionalAmountsClinic the part of
// this transaction amount that was for clinic-related services.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsClinic struct {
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

// CardPaymentElementsCardBalanceInquiryAdditionalAmountsDental the part of
// this transaction amount that was for dental-related services.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsDental struct {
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

// CardPaymentElementsCardBalanceInquiryAdditionalAmountsOriginal the original
// pre-authorized amount.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsOriginal struct {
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

// CardPaymentElementsCardBalanceInquiryAdditionalAmountsPrescription the part
// of this transaction amount that was for healthcare prescriptions.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsPrescription struct {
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

// CardPaymentElementsCardBalanceInquiryAdditionalAmountsSurcharge the
// surcharge amount charged for this transaction by the merchant.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsSurcharge struct {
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

// CardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalCumulative the
// total amount of a series of incremental authorizations, optionally provided.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalCumulative struct {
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

// CardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalHealthcare the
// total amount of healthcare-related additional amounts.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsTotalHealthcare struct {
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

// CardPaymentElementsCardBalanceInquiryAdditionalAmountsTransit the part of
// this transaction amount that was for transit-related services.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsTransit struct {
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

// CardPaymentElementsCardBalanceInquiryAdditionalAmountsUnknown an unknown
// additional amount.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsUnknown struct {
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

// CardPaymentElementsCardBalanceInquiryAdditionalAmountsVision the part of
// this transaction amount that was for vision-related services.
type CardPaymentElementsCardBalanceInquiryAdditionalAmountsVision struct {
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

// CardPaymentElementsCardBalanceInquiryNetworkDetails fields specific to the
// `network`.
type CardPaymentElementsCardBalanceInquiryNetworkDetails struct {
	// The payment network used to process this card authorization.
	Category CardPaymentElementsCardBalanceInquiryNetworkDetailsCategory `json:"category"`
	// Fields specific to the `pulse` network.
	Pulse *CardPaymentElementsCardBalanceInquiryNetworkDetailsPulse `json:"pulse"`
	// Fields specific to the `visa` network.
	Visa *CardPaymentElementsCardBalanceInquiryNetworkDetailsVisa `json:"visa"`
}

// CardPaymentElementsCardBalanceInquiryNetworkDetailsPulse fields specific to
// the `pulse` network.
type CardPaymentElementsCardBalanceInquiryNetworkDetailsPulse struct {
}

// CardPaymentElementsCardBalanceInquiryNetworkDetailsVisa fields specific to
// the `visa` network.
type CardPaymentElementsCardBalanceInquiryNetworkDetailsVisa struct {
	// For electronic commerce transactions, this identifies the level of security
	// used
	// in obtaining the customer's payment credential. For mail or telephone order
	// transactions, identifies the type of mail or telephone order.
	ElectronicCommerceIndicator *CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator `json:"electronic_commerce_indicator"`
	// The method used to enter the cardholder's primary account number and card
	// expiration date.
	PointOfServiceEntryMode *CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode `json:"point_of_service_entry_mode"`
	// Only present when `actioner: network`. Describes why a card authorization
	// was
	// approved or declined by Visa through stand-in processing.
	StandInProcessingReason *CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason `json:"stand_in_processing_reason"`
	// The capability of the terminal being used to read the card. Shows whether a
	// terminal can e.g., accept chip cards or if it only supports magnetic stripe
	// reads. This reflects the highest capability of the terminal — for example, a
	// terminal that supports both chip and magnetic stripe will be identified as
	// chip-capable.
	TerminalEntryCapability *CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability `json:"terminal_entry_capability"`
}

// CardPaymentElementsCardBalanceInquiryNetworkIdentifiers network-specific
// identifiers for a specific request or transaction.
type CardPaymentElementsCardBalanceInquiryNetworkIdentifiers struct {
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

// CardPaymentElementsCardBalanceInquirySchemeFee models an Increase API
// object.
type CardPaymentElementsCardBalanceInquirySchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee
	// was
	// created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardBalanceInquirySchemeFeesCurrency `json:"currency"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardBalanceInquirySchemeFeesFeeType `json:"fee_type"`
	// The fixed component of the fee, if applicable, given in major units of the
	// fee
	// amount.
	FixedComponent *string `json:"fixed_component"`
	// The variable rate component of the fee, if applicable, given as a decimal
	// (e.g.,
	// 0.015 for 1.5%).
	VariableRate *string `json:"variable_rate"`
}

// CardPaymentElementsCardBalanceInquiryVerification fields related to
// verification of cardholder-provided values.
type CardPaymentElementsCardBalanceInquiryVerification struct {
	// Fields related to verification of the Card Verification Code, a 3-digit code
	// on
	// the back of the card.
	CardVerificationCode CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCode `json:"card_verification_code"`
	// Cardholder address provided in the authorization request and the address on
	// file
	// we verified it against.
	CardholderAddress CardPaymentElementsCardBalanceInquiryVerificationCardholderAddress `json:"cardholder_address"`
	// Cardholder name provided in the authorization request.
	CardholderName *CardPaymentElementsCardBalanceInquiryVerificationCardholderName `json:"cardholder_name"`
}

// CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCode fields
// related to verification of the Card Verification Code, a 3-digit code on
// the back of the card.
type CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCode struct {
	// The result of verifying the Card Verification Code.
	Result CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResult `json:"result"`
}

// CardPaymentElementsCardBalanceInquiryVerificationCardholderAddress cardholder
// address provided in the authorization request and the address on file
// we verified it against.
type CardPaymentElementsCardBalanceInquiryVerificationCardholderAddress struct {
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
	Result CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult `json:"result"`
}

// CardPaymentElementsCardBalanceInquiryVerificationCardholderName cardholder
// name provided in the authorization request.
type CardPaymentElementsCardBalanceInquiryVerificationCardholderName struct {
	// The first name provided for verification in the authorization request.
	ProvidedFirstName *string `json:"provided_first_name"`
	// The last name provided for verification in the authorization request.
	ProvidedLastName *string `json:"provided_last_name"`
	// The middle name provided for verification in the authorization request.
	ProvidedMiddleName *string `json:"provided_middle_name"`
}

// CardPaymentElementsCardDecline A Card Decline object. This field will be
// present in the JSON response if and
// only if `category` is equal to `card_decline`.
type CardPaymentElementsCardDecline struct {
	// The Card Decline identifier.
	ID string `json:"id"`
	// Whether this authorization was approved by Increase, the card network
	// through
	// stand-in processing, or the user through a real-time decision.
	Actioner CardPaymentElementsCardDeclineActioner `json:"actioner"`
	// Additional amounts associated with the card authorization, such as ATM
	// surcharges fees. These are usually a subset of the `amount` field and are
	// used
	// to provide more detailed information about the transaction.
	AdditionalAmounts CardPaymentElementsCardDeclineAdditionalAmounts `json:"additional_amounts"`
	// The declined amount in the minor unit of the destination account currency.
	// For
	// dollars, for example, this is cents.
	Amount int64 `json:"amount"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// destination
	// account currency.
	Currency CardPaymentElementsCardDeclineCurrency `json:"currency"`
	// The identifier of the declined transaction created for this Card Decline.
	DeclinedTransactionID string `json:"declined_transaction_id"`
	// If the authorization was made via a Digital Wallet Token (such as an Apple
	// Pay
	// purchase), the identifier of the token that was used.
	DigitalWalletTokenID *string `json:"digital_wallet_token_id"`
	// The direction describes the direction the funds will move, either from the
	// cardholder to the merchant or from the merchant to the cardholder.
	Direction CardPaymentElementsCardDeclineDirection `json:"direction"`
	// The identifier of the card authorization this request attempted to
	// incrementally
	// authorize.
	IncrementedCardAuthorizationID *string `json:"incremented_card_authorization_id"`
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
	NetworkDetails CardPaymentElementsCardDeclineNetworkDetails `json:"network_details"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers CardPaymentElementsCardDeclineNetworkIdentifiers `json:"network_identifiers"`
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
	// The declined amount in the minor unit of the transaction's presentment
	// currency.
	PresentmentAmount int64 `json:"presentment_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's presentment currency.
	PresentmentCurrency string `json:"presentment_currency"`
	// The processing category describes the intent behind the authorization, such
	// as
	// whether it was used for bill payments or an automatic fuel dispenser.
	ProcessingCategory CardPaymentElementsCardDeclineProcessingCategory `json:"processing_category"`
	// The identifier of the Real-Time Decision sent to approve or decline this
	// transaction.
	RealTimeDecisionID *string `json:"real_time_decision_id"`
	// This is present if a specific decline reason was given in the real-time
	// decision.
	RealTimeDecisionReason *CardPaymentElementsCardDeclineRealTimeDecisionReason `json:"real_time_decision_reason"`
	// Why the transaction was declined.
	Reason CardPaymentElementsCardDeclineReason `json:"reason"`
	// The scheme fees associated with this card decline.
	SchemeFees []CardPaymentElementsCardDeclineSchemeFee `json:"scheme_fees"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the
	// card
	// is transacting with.
	TerminalID *string `json:"terminal_id"`
	// Fields related to verification of cardholder-provided values.
	Verification CardPaymentElementsCardDeclineVerification `json:"verification"`
}

// CardPaymentElementsCardDeclineAdditionalAmounts additional amounts
// associated with the card authorization, such as ATM
// surcharges fees. These are usually a subset of the `amount` field and are
// used
// to provide more detailed information about the transaction.
type CardPaymentElementsCardDeclineAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic *CardPaymentElementsCardDeclineAdditionalAmountsClinic `json:"clinic"`
	// The part of this transaction amount that was for dental-related services.
	Dental *CardPaymentElementsCardDeclineAdditionalAmountsDental `json:"dental"`
	// The original pre-authorized amount.
	Original *CardPaymentElementsCardDeclineAdditionalAmountsOriginal `json:"original"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription *CardPaymentElementsCardDeclineAdditionalAmountsPrescription `json:"prescription"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge *CardPaymentElementsCardDeclineAdditionalAmountsSurcharge `json:"surcharge"`
	// The total amount of a series of incremental authorizations, optionally
	// provided.
	TotalCumulative *CardPaymentElementsCardDeclineAdditionalAmountsTotalCumulative `json:"total_cumulative"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare *CardPaymentElementsCardDeclineAdditionalAmountsTotalHealthcare `json:"total_healthcare"`
	// The part of this transaction amount that was for transit-related services.
	Transit *CardPaymentElementsCardDeclineAdditionalAmountsTransit `json:"transit"`
	// An unknown additional amount.
	Unknown *CardPaymentElementsCardDeclineAdditionalAmountsUnknown `json:"unknown"`
	// The part of this transaction amount that was for vision-related services.
	Vision *CardPaymentElementsCardDeclineAdditionalAmountsVision `json:"vision"`
}

// CardPaymentElementsCardDeclineAdditionalAmountsClinic the part of this
// transaction amount that was for clinic-related services.
type CardPaymentElementsCardDeclineAdditionalAmountsClinic struct {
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

// CardPaymentElementsCardDeclineAdditionalAmountsDental the part of this
// transaction amount that was for dental-related services.
type CardPaymentElementsCardDeclineAdditionalAmountsDental struct {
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

// CardPaymentElementsCardDeclineAdditionalAmountsOriginal the original
// pre-authorized amount.
type CardPaymentElementsCardDeclineAdditionalAmountsOriginal struct {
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

// CardPaymentElementsCardDeclineAdditionalAmountsPrescription the part of this
// transaction amount that was for healthcare prescriptions.
type CardPaymentElementsCardDeclineAdditionalAmountsPrescription struct {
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

// CardPaymentElementsCardDeclineAdditionalAmountsSurcharge the surcharge
// amount charged for this transaction by the merchant.
type CardPaymentElementsCardDeclineAdditionalAmountsSurcharge struct {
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

// CardPaymentElementsCardDeclineAdditionalAmountsTotalCumulative the total
// amount of a series of incremental authorizations, optionally provided.
type CardPaymentElementsCardDeclineAdditionalAmountsTotalCumulative struct {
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

// CardPaymentElementsCardDeclineAdditionalAmountsTotalHealthcare the total
// amount of healthcare-related additional amounts.
type CardPaymentElementsCardDeclineAdditionalAmountsTotalHealthcare struct {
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

// CardPaymentElementsCardDeclineAdditionalAmountsTransit the part of this
// transaction amount that was for transit-related services.
type CardPaymentElementsCardDeclineAdditionalAmountsTransit struct {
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

// CardPaymentElementsCardDeclineAdditionalAmountsUnknown an unknown additional
// amount.
type CardPaymentElementsCardDeclineAdditionalAmountsUnknown struct {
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

// CardPaymentElementsCardDeclineAdditionalAmountsVision the part of this
// transaction amount that was for vision-related services.
type CardPaymentElementsCardDeclineAdditionalAmountsVision struct {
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

// CardPaymentElementsCardDeclineNetworkDetails fields specific to the
// `network`.
type CardPaymentElementsCardDeclineNetworkDetails struct {
	// The payment network used to process this card authorization.
	Category CardPaymentElementsCardDeclineNetworkDetailsCategory `json:"category"`
	// Fields specific to the `pulse` network.
	Pulse *CardPaymentElementsCardDeclineNetworkDetailsPulse `json:"pulse"`
	// Fields specific to the `visa` network.
	Visa *CardPaymentElementsCardDeclineNetworkDetailsVisa `json:"visa"`
}

// CardPaymentElementsCardDeclineNetworkDetailsPulse fields specific to the
// `pulse` network.
type CardPaymentElementsCardDeclineNetworkDetailsPulse struct {
}

// CardPaymentElementsCardDeclineNetworkDetailsVisa fields specific to the
// `visa` network.
type CardPaymentElementsCardDeclineNetworkDetailsVisa struct {
	// For electronic commerce transactions, this identifies the level of security
	// used
	// in obtaining the customer's payment credential. For mail or telephone order
	// transactions, identifies the type of mail or telephone order.
	ElectronicCommerceIndicator *CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator `json:"electronic_commerce_indicator"`
	// The method used to enter the cardholder's primary account number and card
	// expiration date.
	PointOfServiceEntryMode *CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode `json:"point_of_service_entry_mode"`
	// Only present when `actioner: network`. Describes why a card authorization
	// was
	// approved or declined by Visa through stand-in processing.
	StandInProcessingReason *CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason `json:"stand_in_processing_reason"`
	// The capability of the terminal being used to read the card. Shows whether a
	// terminal can e.g., accept chip cards or if it only supports magnetic stripe
	// reads. This reflects the highest capability of the terminal — for example, a
	// terminal that supports both chip and magnetic stripe will be identified as
	// chip-capable.
	TerminalEntryCapability *CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability `json:"terminal_entry_capability"`
}

// CardPaymentElementsCardDeclineNetworkIdentifiers network-specific
// identifiers for a specific request or transaction.
type CardPaymentElementsCardDeclineNetworkIdentifiers struct {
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

// CardPaymentElementsCardDeclineSchemeFee models an Increase API object.
type CardPaymentElementsCardDeclineSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee
	// was
	// created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardDeclineSchemeFeesCurrency `json:"currency"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardDeclineSchemeFeesFeeType `json:"fee_type"`
	// The fixed component of the fee, if applicable, given in major units of the
	// fee
	// amount.
	FixedComponent *string `json:"fixed_component"`
	// The variable rate component of the fee, if applicable, given as a decimal
	// (e.g.,
	// 0.015 for 1.5%).
	VariableRate *string `json:"variable_rate"`
}

// CardPaymentElementsCardDeclineVerification fields related to verification of
// cardholder-provided values.
type CardPaymentElementsCardDeclineVerification struct {
	// Fields related to verification of the Card Verification Code, a 3-digit code
	// on
	// the back of the card.
	CardVerificationCode CardPaymentElementsCardDeclineVerificationCardVerificationCode `json:"card_verification_code"`
	// Cardholder address provided in the authorization request and the address on
	// file
	// we verified it against.
	CardholderAddress CardPaymentElementsCardDeclineVerificationCardholderAddress `json:"cardholder_address"`
	// Cardholder name provided in the authorization request.
	CardholderName *CardPaymentElementsCardDeclineVerificationCardholderName `json:"cardholder_name"`
}

// CardPaymentElementsCardDeclineVerificationCardVerificationCode fields
// related to verification of the Card Verification Code, a 3-digit code on
// the back of the card.
type CardPaymentElementsCardDeclineVerificationCardVerificationCode struct {
	// The result of verifying the Card Verification Code.
	Result CardPaymentElementsCardDeclineVerificationCardVerificationCodeResult `json:"result"`
}

// CardPaymentElementsCardDeclineVerificationCardholderAddress cardholder
// address provided in the authorization request and the address on file
// we verified it against.
type CardPaymentElementsCardDeclineVerificationCardholderAddress struct {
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
	Result CardPaymentElementsCardDeclineVerificationCardholderAddressResult `json:"result"`
}

// CardPaymentElementsCardDeclineVerificationCardholderName cardholder name
// provided in the authorization request.
type CardPaymentElementsCardDeclineVerificationCardholderName struct {
	// The first name provided for verification in the authorization request.
	ProvidedFirstName *string `json:"provided_first_name"`
	// The last name provided for verification in the authorization request.
	ProvidedLastName *string `json:"provided_last_name"`
	// The middle name provided for verification in the authorization request.
	ProvidedMiddleName *string `json:"provided_middle_name"`
}

// CardPaymentElementsCardFinancial A Card Financial object. This field will be
// present in the JSON response if and
// only if `category` is equal to `card_financial`. Card Financials are card
// transactions that have cleared and settled. Unlike a Card Settlement, which
// clears a previous authorization, a Card Financial is authorized and cleared
// in a
// single message.
type CardPaymentElementsCardFinancial struct {
	// The Card Financial identifier.
	ID string `json:"id"`
	// Whether this financial was approved by Increase, the card network through
	// stand-in processing, or the user through a real-time decision.
	Actioner CardPaymentElementsCardFinancialActioner `json:"actioner"`
	// Additional amounts associated with the card authorization, such as ATM
	// surcharges fees. These are usually a subset of the `amount` field and are
	// used
	// to provide more detailed information about the transaction.
	AdditionalAmounts CardPaymentElementsCardFinancialAdditionalAmounts `json:"additional_amounts"`
	// The pending amount in the minor unit of the transaction's currency. For
	// dollars,
	// for example, this is cents.
	Amount int64 `json:"amount"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's currency.
	Currency CardPaymentElementsCardFinancialCurrency `json:"currency"`
	// If the authorization was made via a Digital Wallet Token (such as an Apple
	// Pay
	// purchase), the identifier of the token that was used.
	DigitalWalletTokenID *string `json:"digital_wallet_token_id"`
	// The direction describes the direction the funds will move, either from the
	// cardholder to the merchant or from the merchant to the cardholder.
	Direction CardPaymentElementsCardFinancialDirection `json:"direction"`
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
	NetworkDetails CardPaymentElementsCardFinancialNetworkDetails `json:"network_details"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers CardPaymentElementsCardFinancialNetworkIdentifiers `json:"network_identifiers"`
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
	// The pending amount in the minor unit of the transaction's presentment
	// currency.
	PresentmentAmount int64 `json:"presentment_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's presentment currency.
	PresentmentCurrency string `json:"presentment_currency"`
	// The processing category describes the intent behind the financial, such as
	// whether it was used for bill payments or an automatic fuel dispenser.
	ProcessingCategory CardPaymentElementsCardFinancialProcessingCategory `json:"processing_category"`
	// The identifier of the Real-Time Decision sent to approve or decline this
	// transaction.
	RealTimeDecisionID *string `json:"real_time_decision_id"`
	// The scheme fees associated with this card financial.
	SchemeFees []CardPaymentElementsCardFinancialSchemeFee `json:"scheme_fees"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the
	// card
	// is transacting with.
	TerminalID *string `json:"terminal_id"`
	// The identifier of the Transaction associated with this Transaction.
	TransactionID string `json:"transaction_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_financial`.
	Type CardPaymentElementsCardFinancialType `json:"type"`
	// Fields related to verification of cardholder-provided values.
	Verification CardPaymentElementsCardFinancialVerification `json:"verification"`
}

// CardPaymentElementsCardFinancialAdditionalAmounts additional amounts
// associated with the card authorization, such as ATM
// surcharges fees. These are usually a subset of the `amount` field and are
// used
// to provide more detailed information about the transaction.
type CardPaymentElementsCardFinancialAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic *CardPaymentElementsCardFinancialAdditionalAmountsClinic `json:"clinic"`
	// The part of this transaction amount that was for dental-related services.
	Dental *CardPaymentElementsCardFinancialAdditionalAmountsDental `json:"dental"`
	// The original pre-authorized amount.
	Original *CardPaymentElementsCardFinancialAdditionalAmountsOriginal `json:"original"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription *CardPaymentElementsCardFinancialAdditionalAmountsPrescription `json:"prescription"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge *CardPaymentElementsCardFinancialAdditionalAmountsSurcharge `json:"surcharge"`
	// The total amount of a series of incremental authorizations, optionally
	// provided.
	TotalCumulative *CardPaymentElementsCardFinancialAdditionalAmountsTotalCumulative `json:"total_cumulative"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare *CardPaymentElementsCardFinancialAdditionalAmountsTotalHealthcare `json:"total_healthcare"`
	// The part of this transaction amount that was for transit-related services.
	Transit *CardPaymentElementsCardFinancialAdditionalAmountsTransit `json:"transit"`
	// An unknown additional amount.
	Unknown *CardPaymentElementsCardFinancialAdditionalAmountsUnknown `json:"unknown"`
	// The part of this transaction amount that was for vision-related services.
	Vision *CardPaymentElementsCardFinancialAdditionalAmountsVision `json:"vision"`
}

// CardPaymentElementsCardFinancialAdditionalAmountsClinic the part of this
// transaction amount that was for clinic-related services.
type CardPaymentElementsCardFinancialAdditionalAmountsClinic struct {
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

// CardPaymentElementsCardFinancialAdditionalAmountsDental the part of this
// transaction amount that was for dental-related services.
type CardPaymentElementsCardFinancialAdditionalAmountsDental struct {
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

// CardPaymentElementsCardFinancialAdditionalAmountsOriginal the original
// pre-authorized amount.
type CardPaymentElementsCardFinancialAdditionalAmountsOriginal struct {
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

// CardPaymentElementsCardFinancialAdditionalAmountsPrescription the part of
// this transaction amount that was for healthcare prescriptions.
type CardPaymentElementsCardFinancialAdditionalAmountsPrescription struct {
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

// CardPaymentElementsCardFinancialAdditionalAmountsSurcharge the surcharge
// amount charged for this transaction by the merchant.
type CardPaymentElementsCardFinancialAdditionalAmountsSurcharge struct {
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

// CardPaymentElementsCardFinancialAdditionalAmountsTotalCumulative the total
// amount of a series of incremental authorizations, optionally provided.
type CardPaymentElementsCardFinancialAdditionalAmountsTotalCumulative struct {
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

// CardPaymentElementsCardFinancialAdditionalAmountsTotalHealthcare the total
// amount of healthcare-related additional amounts.
type CardPaymentElementsCardFinancialAdditionalAmountsTotalHealthcare struct {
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

// CardPaymentElementsCardFinancialAdditionalAmountsTransit the part of this
// transaction amount that was for transit-related services.
type CardPaymentElementsCardFinancialAdditionalAmountsTransit struct {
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

// CardPaymentElementsCardFinancialAdditionalAmountsUnknown an unknown
// additional amount.
type CardPaymentElementsCardFinancialAdditionalAmountsUnknown struct {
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

// CardPaymentElementsCardFinancialAdditionalAmountsVision the part of this
// transaction amount that was for vision-related services.
type CardPaymentElementsCardFinancialAdditionalAmountsVision struct {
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

// CardPaymentElementsCardFinancialNetworkDetails fields specific to the
// `network`.
type CardPaymentElementsCardFinancialNetworkDetails struct {
	// The payment network used to process this card authorization.
	Category CardPaymentElementsCardFinancialNetworkDetailsCategory `json:"category"`
	// Fields specific to the `pulse` network.
	Pulse *CardPaymentElementsCardFinancialNetworkDetailsPulse `json:"pulse"`
	// Fields specific to the `visa` network.
	Visa *CardPaymentElementsCardFinancialNetworkDetailsVisa `json:"visa"`
}

// CardPaymentElementsCardFinancialNetworkDetailsPulse fields specific to the
// `pulse` network.
type CardPaymentElementsCardFinancialNetworkDetailsPulse struct {
}

// CardPaymentElementsCardFinancialNetworkDetailsVisa fields specific to the
// `visa` network.
type CardPaymentElementsCardFinancialNetworkDetailsVisa struct {
	// For electronic commerce transactions, this identifies the level of security
	// used
	// in obtaining the customer's payment credential. For mail or telephone order
	// transactions, identifies the type of mail or telephone order.
	ElectronicCommerceIndicator *CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator `json:"electronic_commerce_indicator"`
	// The method used to enter the cardholder's primary account number and card
	// expiration date.
	PointOfServiceEntryMode *CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode `json:"point_of_service_entry_mode"`
	// Only present when `actioner: network`. Describes why a card authorization
	// was
	// approved or declined by Visa through stand-in processing.
	StandInProcessingReason *CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason `json:"stand_in_processing_reason"`
	// The capability of the terminal being used to read the card. Shows whether a
	// terminal can e.g., accept chip cards or if it only supports magnetic stripe
	// reads. This reflects the highest capability of the terminal — for example, a
	// terminal that supports both chip and magnetic stripe will be identified as
	// chip-capable.
	TerminalEntryCapability *CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability `json:"terminal_entry_capability"`
}

// CardPaymentElementsCardFinancialNetworkIdentifiers network-specific
// identifiers for a specific request or transaction.
type CardPaymentElementsCardFinancialNetworkIdentifiers struct {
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

// CardPaymentElementsCardFinancialSchemeFee models an Increase API object.
type CardPaymentElementsCardFinancialSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee
	// was
	// created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardFinancialSchemeFeesCurrency `json:"currency"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardFinancialSchemeFeesFeeType `json:"fee_type"`
	// The fixed component of the fee, if applicable, given in major units of the
	// fee
	// amount.
	FixedComponent *string `json:"fixed_component"`
	// The variable rate component of the fee, if applicable, given as a decimal
	// (e.g.,
	// 0.015 for 1.5%).
	VariableRate *string `json:"variable_rate"`
}

// CardPaymentElementsCardFinancialVerification fields related to verification
// of cardholder-provided values.
type CardPaymentElementsCardFinancialVerification struct {
	// Fields related to verification of the Card Verification Code, a 3-digit code
	// on
	// the back of the card.
	CardVerificationCode CardPaymentElementsCardFinancialVerificationCardVerificationCode `json:"card_verification_code"`
	// Cardholder address provided in the authorization request and the address on
	// file
	// we verified it against.
	CardholderAddress CardPaymentElementsCardFinancialVerificationCardholderAddress `json:"cardholder_address"`
	// Cardholder name provided in the authorization request.
	CardholderName *CardPaymentElementsCardFinancialVerificationCardholderName `json:"cardholder_name"`
}

// CardPaymentElementsCardFinancialVerificationCardVerificationCode fields
// related to verification of the Card Verification Code, a 3-digit code on
// the back of the card.
type CardPaymentElementsCardFinancialVerificationCardVerificationCode struct {
	// The result of verifying the Card Verification Code.
	Result CardPaymentElementsCardFinancialVerificationCardVerificationCodeResult `json:"result"`
}

// CardPaymentElementsCardFinancialVerificationCardholderAddress cardholder
// address provided in the authorization request and the address on file
// we verified it against.
type CardPaymentElementsCardFinancialVerificationCardholderAddress struct {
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
	Result CardPaymentElementsCardFinancialVerificationCardholderAddressResult `json:"result"`
}

// CardPaymentElementsCardFinancialVerificationCardholderName cardholder name
// provided in the authorization request.
type CardPaymentElementsCardFinancialVerificationCardholderName struct {
	// The first name provided for verification in the authorization request.
	ProvidedFirstName *string `json:"provided_first_name"`
	// The last name provided for verification in the authorization request.
	ProvidedLastName *string `json:"provided_last_name"`
	// The middle name provided for verification in the authorization request.
	ProvidedMiddleName *string `json:"provided_middle_name"`
}

// CardPaymentElementsCardFuelConfirmation A Card Fuel Confirmation object.
// This field will be present in the JSON response
// if and only if `category` is equal to `card_fuel_confirmation`. Card Fuel
// Confirmations update the amount of a Card Authorization after a fuel pump
// transaction is completed.
type CardPaymentElementsCardFuelConfirmation struct {
	// The Card Fuel Confirmation identifier.
	ID string `json:"id"`
	// The identifier for the Card Authorization this updates.
	CardAuthorizationID string `json:"card_authorization_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// increment's
	// currency.
	Currency CardPaymentElementsCardFuelConfirmationCurrency `json:"currency"`
	// The card network used to process this card authorization.
	Network CardPaymentElementsCardFuelConfirmationNetwork `json:"network"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers CardPaymentElementsCardFuelConfirmationNetworkIdentifiers `json:"network_identifiers"`
	// The identifier of the Pending Transaction associated with this Card Fuel
	// Confirmation.
	PendingTransactionID *string `json:"pending_transaction_id"`
	// The scheme fees associated with this card fuel confirmation.
	SchemeFees []CardPaymentElementsCardFuelConfirmationSchemeFee `json:"scheme_fees"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_fuel_confirmation`.
	Type CardPaymentElementsCardFuelConfirmationType `json:"type"`
	// The updated authorization amount after this fuel confirmation, in the minor
	// unit
	// of the transaction's currency. For dollars, for example, this is cents.
	UpdatedAuthorizationAmount int64 `json:"updated_authorization_amount"`
}

// CardPaymentElementsCardFuelConfirmationNetworkIdentifiers network-specific
// identifiers for a specific request or transaction.
type CardPaymentElementsCardFuelConfirmationNetworkIdentifiers struct {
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

// CardPaymentElementsCardFuelConfirmationSchemeFee models an Increase API
// object.
type CardPaymentElementsCardFuelConfirmationSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee
	// was
	// created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardFuelConfirmationSchemeFeesCurrency `json:"currency"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType `json:"fee_type"`
	// The fixed component of the fee, if applicable, given in major units of the
	// fee
	// amount.
	FixedComponent *string `json:"fixed_component"`
	// The variable rate component of the fee, if applicable, given as a decimal
	// (e.g.,
	// 0.015 for 1.5%).
	VariableRate *string `json:"variable_rate"`
}

// CardPaymentElementsCardIncrement A Card Increment object. This field will be
// present in the JSON response if and
// only if `category` is equal to `card_increment`. Card Increments increase
// the
// pending amount of an authorized transaction.
type CardPaymentElementsCardIncrement struct {
	// The Card Increment identifier.
	ID string `json:"id"`
	// Whether this authorization was approved by Increase, the card network
	// through
	// stand-in processing, or the user through a real-time decision.
	Actioner CardPaymentElementsCardIncrementActioner `json:"actioner"`
	// Additional amounts associated with the card authorization, such as ATM
	// surcharges fees. These are usually a subset of the `amount` field and are
	// used
	// to provide more detailed information about the transaction.
	AdditionalAmounts CardPaymentElementsCardIncrementAdditionalAmounts `json:"additional_amounts"`
	// The amount of this increment in the minor unit of the transaction's
	// currency.
	// For dollars, for example, this is cents.
	Amount int64 `json:"amount"`
	// The identifier for the Card Authorization this increments.
	CardAuthorizationID string `json:"card_authorization_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// increment's
	// currency.
	Currency CardPaymentElementsCardIncrementCurrency `json:"currency"`
	// The card network used to process this card authorization.
	Network CardPaymentElementsCardIncrementNetwork `json:"network"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers CardPaymentElementsCardIncrementNetworkIdentifiers `json:"network_identifiers"`
	// The risk score generated by the card network. For Visa this is the Visa
	// Advanced
	// Authorization risk score, from 0 to 99, where 99 is the riskiest.
	NetworkRiskScore *int64 `json:"network_risk_score"`
	// The identifier of the Pending Transaction associated with this Card
	// Increment.
	PendingTransactionID *string `json:"pending_transaction_id"`
	// The amount of this increment in the minor unit of the transaction's
	// presentment
	// currency.
	PresentmentAmount int64 `json:"presentment_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's presentment currency.
	PresentmentCurrency string `json:"presentment_currency"`
	// The identifier of the Real-Time Decision sent to approve or decline this
	// incremental authorization.
	RealTimeDecisionID *string `json:"real_time_decision_id"`
	// The scheme fees associated with this card increment.
	SchemeFees []CardPaymentElementsCardIncrementSchemeFee `json:"scheme_fees"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_increment`.
	Type CardPaymentElementsCardIncrementType `json:"type"`
	// The updated authorization amount after this increment, in the minor unit of
	// the
	// transaction's currency. For dollars, for example, this is cents.
	UpdatedAuthorizationAmount int64 `json:"updated_authorization_amount"`
}

// CardPaymentElementsCardIncrementAdditionalAmounts additional amounts
// associated with the card authorization, such as ATM
// surcharges fees. These are usually a subset of the `amount` field and are
// used
// to provide more detailed information about the transaction.
type CardPaymentElementsCardIncrementAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic *CardPaymentElementsCardIncrementAdditionalAmountsClinic `json:"clinic"`
	// The part of this transaction amount that was for dental-related services.
	Dental *CardPaymentElementsCardIncrementAdditionalAmountsDental `json:"dental"`
	// The original pre-authorized amount.
	Original *CardPaymentElementsCardIncrementAdditionalAmountsOriginal `json:"original"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription *CardPaymentElementsCardIncrementAdditionalAmountsPrescription `json:"prescription"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge *CardPaymentElementsCardIncrementAdditionalAmountsSurcharge `json:"surcharge"`
	// The total amount of a series of incremental authorizations, optionally
	// provided.
	TotalCumulative *CardPaymentElementsCardIncrementAdditionalAmountsTotalCumulative `json:"total_cumulative"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare *CardPaymentElementsCardIncrementAdditionalAmountsTotalHealthcare `json:"total_healthcare"`
	// The part of this transaction amount that was for transit-related services.
	Transit *CardPaymentElementsCardIncrementAdditionalAmountsTransit `json:"transit"`
	// An unknown additional amount.
	Unknown *CardPaymentElementsCardIncrementAdditionalAmountsUnknown `json:"unknown"`
	// The part of this transaction amount that was for vision-related services.
	Vision *CardPaymentElementsCardIncrementAdditionalAmountsVision `json:"vision"`
}

// CardPaymentElementsCardIncrementAdditionalAmountsClinic the part of this
// transaction amount that was for clinic-related services.
type CardPaymentElementsCardIncrementAdditionalAmountsClinic struct {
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

// CardPaymentElementsCardIncrementAdditionalAmountsDental the part of this
// transaction amount that was for dental-related services.
type CardPaymentElementsCardIncrementAdditionalAmountsDental struct {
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

// CardPaymentElementsCardIncrementAdditionalAmountsOriginal the original
// pre-authorized amount.
type CardPaymentElementsCardIncrementAdditionalAmountsOriginal struct {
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

// CardPaymentElementsCardIncrementAdditionalAmountsPrescription the part of
// this transaction amount that was for healthcare prescriptions.
type CardPaymentElementsCardIncrementAdditionalAmountsPrescription struct {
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

// CardPaymentElementsCardIncrementAdditionalAmountsSurcharge the surcharge
// amount charged for this transaction by the merchant.
type CardPaymentElementsCardIncrementAdditionalAmountsSurcharge struct {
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

// CardPaymentElementsCardIncrementAdditionalAmountsTotalCumulative the total
// amount of a series of incremental authorizations, optionally provided.
type CardPaymentElementsCardIncrementAdditionalAmountsTotalCumulative struct {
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

// CardPaymentElementsCardIncrementAdditionalAmountsTotalHealthcare the total
// amount of healthcare-related additional amounts.
type CardPaymentElementsCardIncrementAdditionalAmountsTotalHealthcare struct {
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

// CardPaymentElementsCardIncrementAdditionalAmountsTransit the part of this
// transaction amount that was for transit-related services.
type CardPaymentElementsCardIncrementAdditionalAmountsTransit struct {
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

// CardPaymentElementsCardIncrementAdditionalAmountsUnknown an unknown
// additional amount.
type CardPaymentElementsCardIncrementAdditionalAmountsUnknown struct {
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

// CardPaymentElementsCardIncrementAdditionalAmountsVision the part of this
// transaction amount that was for vision-related services.
type CardPaymentElementsCardIncrementAdditionalAmountsVision struct {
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

// CardPaymentElementsCardIncrementNetworkIdentifiers network-specific
// identifiers for a specific request or transaction.
type CardPaymentElementsCardIncrementNetworkIdentifiers struct {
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

// CardPaymentElementsCardIncrementSchemeFee models an Increase API object.
type CardPaymentElementsCardIncrementSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee
	// was
	// created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardIncrementSchemeFeesCurrency `json:"currency"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardIncrementSchemeFeesFeeType `json:"fee_type"`
	// The fixed component of the fee, if applicable, given in major units of the
	// fee
	// amount.
	FixedComponent *string `json:"fixed_component"`
	// The variable rate component of the fee, if applicable, given as a decimal
	// (e.g.,
	// 0.015 for 1.5%).
	VariableRate *string `json:"variable_rate"`
}

// CardPaymentElementsCardRefund A Card Refund object. This field will be
// present in the JSON response if and
// only if `category` is equal to `card_refund`. Card Refunds move money back
// to
// the cardholder. While they are usually connected to a Card Settlement, an
// acquirer can also refund money directly to a card without relation to a
// transaction.
type CardPaymentElementsCardRefund struct {
	// The Card Refund identifier.
	ID string `json:"id"`
	// The amount in the minor unit of the transaction's settlement currency. For
	// dollars, for example, this is cents.
	Amount int64 `json:"amount"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id"`
	// Cashback debited for this transaction, if eligible. Cashback is paid out in
	// aggregate, monthly.
	Cashback *CardPaymentElementsCardRefundCashback `json:"cashback"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's settlement currency.
	Currency CardPaymentElementsCardRefundCurrency `json:"currency"`
	// Interchange assessed as a part of this transaction.
	Interchange *CardPaymentElementsCardRefundInterchange `json:"interchange"`
	// The merchant identifier (commonly abbreviated as MID) of the merchant the
	// card
	// is transacting with.
	MerchantAcceptorID string `json:"merchant_acceptor_id"`
	// The 4-digit MCC describing the merchant's business.
	MerchantCategoryCode string `json:"merchant_category_code"`
	// The city the merchant resides in.
	MerchantCity string `json:"merchant_city"`
	// The country the merchant resides in.
	MerchantCountry string `json:"merchant_country"`
	// The name of the merchant.
	MerchantName string `json:"merchant_name"`
	// The merchant's postal code. For US merchants this is always a 5-digit ZIP
	// code.
	MerchantPostalCode *string `json:"merchant_postal_code"`
	// The state the merchant resides in.
	MerchantState *string `json:"merchant_state"`
	// Network-specific identifiers for this refund.
	NetworkIdentifiers CardPaymentElementsCardRefundNetworkIdentifiers `json:"network_identifiers"`
	// The amount in the minor unit of the transaction's presentment currency.
	PresentmentAmount int64 `json:"presentment_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's presentment currency.
	PresentmentCurrency string `json:"presentment_currency"`
	// Additional details about the card purchase, such as tax and
	// industry-specific
	// fields.
	PurchaseDetails *CardPaymentElementsCardRefundPurchaseDetails `json:"purchase_details"`
	// The scheme fees associated with this card refund.
	SchemeFees []CardPaymentElementsCardRefundSchemeFee `json:"scheme_fees"`
	// The identifier of the Transaction associated with this Transaction.
	TransactionID string `json:"transaction_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_refund`.
	Type CardPaymentElementsCardRefundType `json:"type"`
}

// CardPaymentElementsCardRefundCashback cashback debited for this transaction,
// if eligible. Cashback is paid out in
// aggregate, monthly.
type CardPaymentElementsCardRefundCashback struct {
	// The cashback amount given as a string containing a decimal number. The
	// amount is
	// a positive number if it will be credited to you (e.g., settlements) and a
	// negative number if it will be debited (e.g., refunds).
	Amount string `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// cashback.
	Currency CardPaymentElementsCardRefundCashbackCurrency `json:"currency"`
}

// CardPaymentElementsCardRefundInterchange interchange assessed as a part of
// this transaction.
type CardPaymentElementsCardRefundInterchange struct {
	// The interchange amount given as a string containing a decimal number in
	// major
	// units (so e.g., "3.14" for $3.14). The amount is a positive number if it is
	// credited to Increase (e.g., settlements) and a negative number if it is
	// debited
	// (e.g., refunds).
	Amount string `json:"amount"`
	// The card network specific interchange code.
	Code *string `json:"code"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// interchange
	// reimbursement.
	Currency CardPaymentElementsCardRefundInterchangeCurrency `json:"currency"`
}

// CardPaymentElementsCardRefundNetworkIdentifiers network-specific identifiers
// for this refund.
type CardPaymentElementsCardRefundNetworkIdentifiers struct {
	// A network assigned business ID that identifies the acquirer that processed
	// this
	// transaction.
	AcquirerBusinessID string `json:"acquirer_business_id"`
	// A globally unique identifier for this settlement.
	AcquirerReferenceNumber string `json:"acquirer_reference_number"`
	// The randomly generated 6-character Authorization Identification Response
	// code
	// sent back to the acquirer in an approved response.
	AuthorizationIdentificationResponse *string `json:"authorization_identification_response"`
	// A globally unique transaction identifier provided by the card network, used
	// across multiple life-cycle requests.
	TransactionID *string `json:"transaction_id"`
}

// CardPaymentElementsCardRefundPurchaseDetails additional details about the
// card purchase, such as tax and industry-specific
// fields.
type CardPaymentElementsCardRefundPurchaseDetails struct {
	// Fields specific to car rentals.
	CarRental *CardPaymentElementsCardRefundPurchaseDetailsCarRental `json:"car_rental"`
	// An identifier from the merchant for the customer or consumer.
	CustomerReferenceIdentifier *string `json:"customer_reference_identifier"`
	// The state or provincial tax amount in minor units.
	LocalTaxAmount *int64 `json:"local_tax_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the local
	// tax
	// assessed.
	LocalTaxCurrency *string `json:"local_tax_currency"`
	// Fields specific to lodging.
	Lodging *CardPaymentElementsCardRefundPurchaseDetailsLodging `json:"lodging"`
	// The national tax amount in minor units.
	NationalTaxAmount *int64 `json:"national_tax_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the local
	// tax
	// assessed.
	NationalTaxCurrency *string `json:"national_tax_currency"`
	// An identifier from the merchant for the purchase to the issuer and
	// cardholder.
	PurchaseIdentifier *string `json:"purchase_identifier"`
	// The format of the purchase identifier.
	PurchaseIdentifierFormat *CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormat `json:"purchase_identifier_format"`
	// Fields specific to travel.
	Travel *CardPaymentElementsCardRefundPurchaseDetailsTravel `json:"travel"`
}

// CardPaymentElementsCardRefundPurchaseDetailsCarRental fields specific to car
// rentals.
type CardPaymentElementsCardRefundPurchaseDetailsCarRental struct {
	// Code indicating the vehicle's class.
	CarClassCode *string `json:"car_class_code"`
	// Date the customer picked up the car or, in the case of a no-show or pre-pay
	// transaction, the scheduled pick up date.
	CheckoutDate *time.Time `json:"checkout_date"`
	// Daily rate being charged for the vehicle.
	DailyRentalRateAmount *int64 `json:"daily_rental_rate_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the daily
	// rental
	// rate.
	DailyRentalRateCurrency *string `json:"daily_rental_rate_currency"`
	// Number of days the vehicle was rented.
	DaysRented *int64 `json:"days_rented"`
	// Additional charges (gas, late fee, etc.) being billed.
	ExtraCharges *CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges `json:"extra_charges"`
	// Fuel charges for the vehicle.
	FuelChargesAmount *int64 `json:"fuel_charges_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fuel
	// charges
	// assessed.
	FuelChargesCurrency *string `json:"fuel_charges_currency"`
	// Any insurance being charged for the vehicle.
	InsuranceChargesAmount *int64 `json:"insurance_charges_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// insurance
	// charges assessed.
	InsuranceChargesCurrency *string `json:"insurance_charges_currency"`
	// An indicator that the cardholder is being billed for a reserved vehicle that
	// was
	// not actually rented (that is, a "no-show" charge).
	NoShowIndicator *CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicator `json:"no_show_indicator"`
	// Charges for returning the vehicle at a different location than where it was
	// picked up.
	OneWayDropOffChargesAmount *int64 `json:"one_way_drop_off_charges_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the one-way
	// drop-off charges assessed.
	OneWayDropOffChargesCurrency *string `json:"one_way_drop_off_charges_currency"`
	// Name of the person renting the vehicle.
	RenterName *string `json:"renter_name"`
	// Weekly rate being charged for the vehicle.
	WeeklyRentalRateAmount *int64 `json:"weekly_rental_rate_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the weekly
	// rental rate.
	WeeklyRentalRateCurrency *string `json:"weekly_rental_rate_currency"`
}

// CardPaymentElementsCardRefundPurchaseDetailsLodging fields specific to
// lodging.
type CardPaymentElementsCardRefundPurchaseDetailsLodging struct {
	// Date the customer checked in.
	CheckInDate *time.Time `json:"check_in_date"`
	// Daily rate being charged for the room.
	DailyRoomRateAmount *int64 `json:"daily_room_rate_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the daily
	// room
	// rate.
	DailyRoomRateCurrency *string `json:"daily_room_rate_currency"`
	// Additional charges (phone, late check-out, etc.) being billed.
	ExtraCharges *CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges `json:"extra_charges"`
	// Folio cash advances for the room.
	FolioCashAdvancesAmount *int64 `json:"folio_cash_advances_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the folio
	// cash
	// advances.
	FolioCashAdvancesCurrency *string `json:"folio_cash_advances_currency"`
	// Food and beverage charges for the room.
	FoodBeverageChargesAmount *int64 `json:"food_beverage_charges_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the food and
	// beverage charges.
	FoodBeverageChargesCurrency *string `json:"food_beverage_charges_currency"`
	// Indicator that the cardholder is being billed for a reserved room that was
	// not
	// actually used.
	NoShowIndicator *CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicator `json:"no_show_indicator"`
	// Prepaid expenses being charged for the room.
	PrepaidExpensesAmount *int64 `json:"prepaid_expenses_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the prepaid
	// expenses.
	PrepaidExpensesCurrency *string `json:"prepaid_expenses_currency"`
	// Number of nights the room was rented.
	RoomNights *int64 `json:"room_nights"`
	// Total room tax being charged.
	TotalRoomTaxAmount *int64 `json:"total_room_tax_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the total
	// room
	// tax.
	TotalRoomTaxCurrency *string `json:"total_room_tax_currency"`
	// Total tax being charged for the room.
	TotalTaxAmount *int64 `json:"total_tax_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the total
	// tax
	// assessed.
	TotalTaxCurrency *string `json:"total_tax_currency"`
}

// CardPaymentElementsCardRefundPurchaseDetailsTravel fields specific to
// travel.
type CardPaymentElementsCardRefundPurchaseDetailsTravel struct {
	// Ancillary purchases in addition to the airfare.
	Ancillary *CardPaymentElementsCardRefundPurchaseDetailsTravelAncillary `json:"ancillary"`
	// Indicates the computerized reservation system used to book the ticket.
	ComputerizedReservationSystem *string `json:"computerized_reservation_system"`
	// Indicates the reason for a credit to the cardholder.
	CreditReasonIndicator *CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator `json:"credit_reason_indicator"`
	// Date of departure.
	DepartureDate *time.Time `json:"departure_date"`
	// Code for the originating city or airport.
	OriginationCityAirportCode *string `json:"origination_city_airport_code"`
	// Name of the passenger.
	PassengerName *string `json:"passenger_name"`
	// Indicates whether this ticket is non-refundable.
	RestrictedTicketIndicator *CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicator `json:"restricted_ticket_indicator"`
	// Indicates why a ticket was changed.
	TicketChangeIndicator *CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicator `json:"ticket_change_indicator"`
	// Ticket number.
	TicketNumber *string `json:"ticket_number"`
	// Code for the travel agency if the ticket was issued by a travel agency.
	TravelAgencyCode *string `json:"travel_agency_code"`
	// Name of the travel agency if the ticket was issued by a travel agency.
	TravelAgencyName *string `json:"travel_agency_name"`
	// Fields specific to each leg of the journey.
	TripLegs []CardPaymentElementsCardRefundPurchaseDetailsTravelTripLeg `json:"trip_legs"`
}

// CardPaymentElementsCardRefundPurchaseDetailsTravelAncillary ancillary
// purchases in addition to the airfare.
type CardPaymentElementsCardRefundPurchaseDetailsTravelAncillary struct {
	// If this purchase has a connection or relationship to another purchase, such
	// as a
	// baggage fee for a passenger transport ticket, this field should contain the
	// ticket document number for the other purchase.
	ConnectedTicketDocumentNumber *string `json:"connected_ticket_document_number"`
	// Indicates the reason for a credit to the cardholder.
	CreditReasonIndicator *CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator `json:"credit_reason_indicator"`
	// Name of the passenger or description of the ancillary purchase.
	PassengerNameOrDescription *string `json:"passenger_name_or_description"`
	// Additional travel charges, such as baggage fees.
	Services []CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryService `json:"services"`
	// Ticket document number.
	TicketDocumentNumber *string `json:"ticket_document_number"`
}

// CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryService models an
// Increase API object.
type CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryService struct {
	// Category of the ancillary service.
	Category *CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory `json:"category"`
	// Sub-category of the ancillary service, free-form.
	SubCategory *string `json:"sub_category"`
}

// CardPaymentElementsCardRefundPurchaseDetailsTravelTripLeg models an Increase
// API object.
type CardPaymentElementsCardRefundPurchaseDetailsTravelTripLeg struct {
	// Carrier code (e.g., United Airlines, Jet Blue, etc.).
	CarrierCode *string `json:"carrier_code"`
	// Code for the destination city or airport.
	DestinationCityAirportCode *string `json:"destination_city_airport_code"`
	// Fare basis code.
	FareBasisCode *string `json:"fare_basis_code"`
	// Flight number.
	FlightNumber *string `json:"flight_number"`
	// Service class (e.g., first class, business class, etc.).
	ServiceClass *string `json:"service_class"`
	// Indicates whether a stopover is allowed on this ticket.
	StopOverCode *CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCode `json:"stop_over_code"`
}

// CardPaymentElementsCardRefundSchemeFee models an Increase API object.
type CardPaymentElementsCardRefundSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee
	// was
	// created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardRefundSchemeFeesCurrency `json:"currency"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardRefundSchemeFeesFeeType `json:"fee_type"`
	// The fixed component of the fee, if applicable, given in major units of the
	// fee
	// amount.
	FixedComponent *string `json:"fixed_component"`
	// The variable rate component of the fee, if applicable, given as a decimal
	// (e.g.,
	// 0.015 for 1.5%).
	VariableRate *string `json:"variable_rate"`
}

// CardPaymentElementsCardReversal A Card Reversal object. This field will be
// present in the JSON response if and
// only if `category` is equal to `card_reversal`. Card Reversals cancel parts
// of
// or the entirety of an existing Card Authorization.
type CardPaymentElementsCardReversal struct {
	// The Card Reversal identifier.
	ID string `json:"id"`
	// The identifier for the Card Authorization this reverses.
	CardAuthorizationID string `json:"card_authorization_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// reversal's
	// currency.
	Currency CardPaymentElementsCardReversalCurrency `json:"currency"`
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
	MerchantCountry *string `json:"merchant_country"`
	// The merchant descriptor of the merchant the card is transacting with.
	MerchantDescriptor string `json:"merchant_descriptor"`
	// The merchant's postal code. For US merchants this is either a 5-digit or
	// 9-digit
	// ZIP code, where the first 5 and last 4 are separated by a dash.
	MerchantPostalCode *string `json:"merchant_postal_code"`
	// The state the merchant resides in.
	MerchantState *string `json:"merchant_state"`
	// The card network used to process this card authorization.
	Network CardPaymentElementsCardReversalNetwork `json:"network"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers CardPaymentElementsCardReversalNetworkIdentifiers `json:"network_identifiers"`
	// The identifier of the Pending Transaction associated with this Card
	// Reversal.
	PendingTransactionID *string `json:"pending_transaction_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// reversal's
	// presentment currency.
	PresentmentCurrency string `json:"presentment_currency"`
	// The amount of this reversal in the minor unit of the transaction's currency.
	// For
	// dollars, for example, this is cents.
	ReversalAmount int64 `json:"reversal_amount"`
	// The amount of this reversal in the minor unit of the transaction's
	// presentment
	// currency. For dollars, for example, this is cents.
	ReversalPresentmentAmount int64 `json:"reversal_presentment_amount"`
	// Why this reversal was initiated.
	ReversalReason *CardPaymentElementsCardReversalReversalReason `json:"reversal_reason"`
	// The scheme fees associated with this card reversal.
	SchemeFees []CardPaymentElementsCardReversalSchemeFee `json:"scheme_fees"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the
	// card
	// is transacting with.
	TerminalID *string `json:"terminal_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_reversal`.
	Type CardPaymentElementsCardReversalType `json:"type"`
	// The amount left pending on the Card Authorization in the minor unit of the
	// transaction's currency. For dollars, for example, this is cents.
	UpdatedAuthorizationAmount int64 `json:"updated_authorization_amount"`
	// The amount left pending on the Card Authorization in the minor unit of the
	// transaction's presentment currency. For dollars, for example, this is cents.
	UpdatedAuthorizationPresentmentAmount int64 `json:"updated_authorization_presentment_amount"`
}

// CardPaymentElementsCardReversalNetworkIdentifiers network-specific
// identifiers for a specific request or transaction.
type CardPaymentElementsCardReversalNetworkIdentifiers struct {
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

// CardPaymentElementsCardReversalSchemeFee models an Increase API object.
type CardPaymentElementsCardReversalSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee
	// was
	// created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardReversalSchemeFeesCurrency `json:"currency"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardReversalSchemeFeesFeeType `json:"fee_type"`
	// The fixed component of the fee, if applicable, given in major units of the
	// fee
	// amount.
	FixedComponent *string `json:"fixed_component"`
	// The variable rate component of the fee, if applicable, given as a decimal
	// (e.g.,
	// 0.015 for 1.5%).
	VariableRate *string `json:"variable_rate"`
}

// CardPaymentElementsCardSettlement A Card Settlement object. This field will
// be present in the JSON response if and
// only if `category` is equal to `card_settlement`. Card Settlements are card
// transactions that have cleared and settled. While a settlement is usually
// preceded by an authorization, an acquirer can also directly clear a
// transaction
// without first authorizing it.
type CardPaymentElementsCardSettlement struct {
	// The Card Settlement identifier.
	ID string `json:"id"`
	// The amount in the minor unit of the transaction's settlement currency. For
	// dollars, for example, this is cents.
	Amount int64 `json:"amount"`
	// The Card Authorization that was created prior to this Card Settlement, if
	// one
	// exists.
	CardAuthorization *string `json:"card_authorization"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id"`
	// Cashback earned on this transaction, if eligible. Cashback is paid out in
	// aggregate, monthly.
	Cashback *CardPaymentElementsCardSettlementCashback `json:"cashback"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's settlement currency.
	Currency CardPaymentElementsCardSettlementCurrency `json:"currency"`
	// Interchange assessed as a part of this transaction.
	Interchange *CardPaymentElementsCardSettlementInterchange `json:"interchange"`
	// The merchant identifier (commonly abbreviated as MID) of the merchant the
	// card
	// is transacting with.
	MerchantAcceptorID string `json:"merchant_acceptor_id"`
	// The 4-digit MCC describing the merchant's business.
	MerchantCategoryCode string `json:"merchant_category_code"`
	// The city the merchant resides in.
	MerchantCity string `json:"merchant_city"`
	// The country the merchant resides in.
	MerchantCountry string `json:"merchant_country"`
	// The name of the merchant.
	MerchantName string `json:"merchant_name"`
	// The merchant's postal code. For US merchants this is always a 5-digit ZIP
	// code.
	MerchantPostalCode *string `json:"merchant_postal_code"`
	// The state the merchant resides in.
	MerchantState *string `json:"merchant_state"`
	// The card network on which this transaction was processed.
	Network CardPaymentElementsCardSettlementNetwork `json:"network"`
	// Network-specific identifiers for this refund.
	NetworkIdentifiers CardPaymentElementsCardSettlementNetworkIdentifiers `json:"network_identifiers"`
	// The identifier of the Pending Transaction associated with this Transaction.
	PendingTransactionID *string `json:"pending_transaction_id"`
	// The amount in the minor unit of the transaction's presentment currency.
	PresentmentAmount int64 `json:"presentment_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's presentment currency.
	PresentmentCurrency string `json:"presentment_currency"`
	// Additional details about the card purchase, such as tax and
	// industry-specific
	// fields.
	PurchaseDetails *CardPaymentElementsCardSettlementPurchaseDetails `json:"purchase_details"`
	// The scheme fees associated with this card settlement.
	SchemeFees []CardPaymentElementsCardSettlementSchemeFee `json:"scheme_fees"`
	// Surcharge amount details, if applicable. The amount is positive if the
	// surcharge
	// is added to the overall transaction amount (surcharge), and negative if the
	// surcharge is deducted from the overall transaction amount (discount).
	Surcharge *CardPaymentElementsCardSettlementSurcharge `json:"surcharge"`
	// The identifier of the Transaction associated with this Transaction.
	TransactionID string `json:"transaction_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_settlement`.
	Type CardPaymentElementsCardSettlementType `json:"type"`
}

// CardPaymentElementsCardSettlementCashback cashback earned on this
// transaction, if eligible. Cashback is paid out in
// aggregate, monthly.
type CardPaymentElementsCardSettlementCashback struct {
	// The cashback amount given as a string containing a decimal number. The
	// amount is
	// a positive number if it will be credited to you (e.g., settlements) and a
	// negative number if it will be debited (e.g., refunds).
	Amount string `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// cashback.
	Currency CardPaymentElementsCardSettlementCashbackCurrency `json:"currency"`
}

// CardPaymentElementsCardSettlementInterchange interchange assessed as a part
// of this transaction.
type CardPaymentElementsCardSettlementInterchange struct {
	// The interchange amount given as a string containing a decimal number in
	// major
	// units (so e.g., "3.14" for $3.14). The amount is a positive number if it is
	// credited to Increase (e.g., settlements) and a negative number if it is
	// debited
	// (e.g., refunds).
	Amount string `json:"amount"`
	// The card network specific interchange code.
	Code *string `json:"code"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// interchange
	// reimbursement.
	Currency CardPaymentElementsCardSettlementInterchangeCurrency `json:"currency"`
}

// CardPaymentElementsCardSettlementNetworkIdentifiers network-specific
// identifiers for this refund.
type CardPaymentElementsCardSettlementNetworkIdentifiers struct {
	// A network assigned business ID that identifies the acquirer that processed
	// this
	// transaction.
	AcquirerBusinessID string `json:"acquirer_business_id"`
	// A globally unique identifier for this settlement.
	AcquirerReferenceNumber string `json:"acquirer_reference_number"`
	// The randomly generated 6-character Authorization Identification Response
	// code
	// sent back to the acquirer in an approved response.
	AuthorizationIdentificationResponse *string `json:"authorization_identification_response"`
	// A globally unique transaction identifier provided by the card network, used
	// across multiple life-cycle requests.
	TransactionID *string `json:"transaction_id"`
}

// CardPaymentElementsCardSettlementPurchaseDetails additional details about
// the card purchase, such as tax and industry-specific
// fields.
type CardPaymentElementsCardSettlementPurchaseDetails struct {
	// Fields specific to car rentals.
	CarRental *CardPaymentElementsCardSettlementPurchaseDetailsCarRental `json:"car_rental"`
	// An identifier from the merchant for the customer or consumer.
	CustomerReferenceIdentifier *string `json:"customer_reference_identifier"`
	// The state or provincial tax amount in minor units.
	LocalTaxAmount *int64 `json:"local_tax_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the local
	// tax
	// assessed.
	LocalTaxCurrency *string `json:"local_tax_currency"`
	// Fields specific to lodging.
	Lodging *CardPaymentElementsCardSettlementPurchaseDetailsLodging `json:"lodging"`
	// The national tax amount in minor units.
	NationalTaxAmount *int64 `json:"national_tax_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the local
	// tax
	// assessed.
	NationalTaxCurrency *string `json:"national_tax_currency"`
	// An identifier from the merchant for the purchase to the issuer and
	// cardholder.
	PurchaseIdentifier *string `json:"purchase_identifier"`
	// The format of the purchase identifier.
	PurchaseIdentifierFormat *CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormat `json:"purchase_identifier_format"`
	// Fields specific to travel.
	Travel *CardPaymentElementsCardSettlementPurchaseDetailsTravel `json:"travel"`
}

// CardPaymentElementsCardSettlementPurchaseDetailsCarRental fields specific to
// car rentals.
type CardPaymentElementsCardSettlementPurchaseDetailsCarRental struct {
	// Code indicating the vehicle's class.
	CarClassCode *string `json:"car_class_code"`
	// Date the customer picked up the car or, in the case of a no-show or pre-pay
	// transaction, the scheduled pick up date.
	CheckoutDate *time.Time `json:"checkout_date"`
	// Daily rate being charged for the vehicle.
	DailyRentalRateAmount *int64 `json:"daily_rental_rate_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the daily
	// rental
	// rate.
	DailyRentalRateCurrency *string `json:"daily_rental_rate_currency"`
	// Number of days the vehicle was rented.
	DaysRented *int64 `json:"days_rented"`
	// Additional charges (gas, late fee, etc.) being billed.
	ExtraCharges *CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges `json:"extra_charges"`
	// Fuel charges for the vehicle.
	FuelChargesAmount *int64 `json:"fuel_charges_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fuel
	// charges
	// assessed.
	FuelChargesCurrency *string `json:"fuel_charges_currency"`
	// Any insurance being charged for the vehicle.
	InsuranceChargesAmount *int64 `json:"insurance_charges_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// insurance
	// charges assessed.
	InsuranceChargesCurrency *string `json:"insurance_charges_currency"`
	// An indicator that the cardholder is being billed for a reserved vehicle that
	// was
	// not actually rented (that is, a "no-show" charge).
	NoShowIndicator *CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicator `json:"no_show_indicator"`
	// Charges for returning the vehicle at a different location than where it was
	// picked up.
	OneWayDropOffChargesAmount *int64 `json:"one_way_drop_off_charges_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the one-way
	// drop-off charges assessed.
	OneWayDropOffChargesCurrency *string `json:"one_way_drop_off_charges_currency"`
	// Name of the person renting the vehicle.
	RenterName *string `json:"renter_name"`
	// Weekly rate being charged for the vehicle.
	WeeklyRentalRateAmount *int64 `json:"weekly_rental_rate_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the weekly
	// rental rate.
	WeeklyRentalRateCurrency *string `json:"weekly_rental_rate_currency"`
}

// CardPaymentElementsCardSettlementPurchaseDetailsLodging fields specific to
// lodging.
type CardPaymentElementsCardSettlementPurchaseDetailsLodging struct {
	// Date the customer checked in.
	CheckInDate *time.Time `json:"check_in_date"`
	// Daily rate being charged for the room.
	DailyRoomRateAmount *int64 `json:"daily_room_rate_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the daily
	// room
	// rate.
	DailyRoomRateCurrency *string `json:"daily_room_rate_currency"`
	// Additional charges (phone, late check-out, etc.) being billed.
	ExtraCharges *CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges `json:"extra_charges"`
	// Folio cash advances for the room.
	FolioCashAdvancesAmount *int64 `json:"folio_cash_advances_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the folio
	// cash
	// advances.
	FolioCashAdvancesCurrency *string `json:"folio_cash_advances_currency"`
	// Food and beverage charges for the room.
	FoodBeverageChargesAmount *int64 `json:"food_beverage_charges_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the food and
	// beverage charges.
	FoodBeverageChargesCurrency *string `json:"food_beverage_charges_currency"`
	// Indicator that the cardholder is being billed for a reserved room that was
	// not
	// actually used.
	NoShowIndicator *CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicator `json:"no_show_indicator"`
	// Prepaid expenses being charged for the room.
	PrepaidExpensesAmount *int64 `json:"prepaid_expenses_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the prepaid
	// expenses.
	PrepaidExpensesCurrency *string `json:"prepaid_expenses_currency"`
	// Number of nights the room was rented.
	RoomNights *int64 `json:"room_nights"`
	// Total room tax being charged.
	TotalRoomTaxAmount *int64 `json:"total_room_tax_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the total
	// room
	// tax.
	TotalRoomTaxCurrency *string `json:"total_room_tax_currency"`
	// Total tax being charged for the room.
	TotalTaxAmount *int64 `json:"total_tax_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the total
	// tax
	// assessed.
	TotalTaxCurrency *string `json:"total_tax_currency"`
}

// CardPaymentElementsCardSettlementPurchaseDetailsTravel fields specific to
// travel.
type CardPaymentElementsCardSettlementPurchaseDetailsTravel struct {
	// Ancillary purchases in addition to the airfare.
	Ancillary *CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillary `json:"ancillary"`
	// Indicates the computerized reservation system used to book the ticket.
	ComputerizedReservationSystem *string `json:"computerized_reservation_system"`
	// Indicates the reason for a credit to the cardholder.
	CreditReasonIndicator *CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator `json:"credit_reason_indicator"`
	// Date of departure.
	DepartureDate *time.Time `json:"departure_date"`
	// Code for the originating city or airport.
	OriginationCityAirportCode *string `json:"origination_city_airport_code"`
	// Name of the passenger.
	PassengerName *string `json:"passenger_name"`
	// Indicates whether this ticket is non-refundable.
	RestrictedTicketIndicator *CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator `json:"restricted_ticket_indicator"`
	// Indicates why a ticket was changed.
	TicketChangeIndicator *CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicator `json:"ticket_change_indicator"`
	// Ticket number.
	TicketNumber *string `json:"ticket_number"`
	// Code for the travel agency if the ticket was issued by a travel agency.
	TravelAgencyCode *string `json:"travel_agency_code"`
	// Name of the travel agency if the ticket was issued by a travel agency.
	TravelAgencyName *string `json:"travel_agency_name"`
	// Fields specific to each leg of the journey.
	TripLegs []CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLeg `json:"trip_legs"`
}

// CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillary ancillary
// purchases in addition to the airfare.
type CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillary struct {
	// If this purchase has a connection or relationship to another purchase, such
	// as a
	// baggage fee for a passenger transport ticket, this field should contain the
	// ticket document number for the other purchase.
	ConnectedTicketDocumentNumber *string `json:"connected_ticket_document_number"`
	// Indicates the reason for a credit to the cardholder.
	CreditReasonIndicator *CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator `json:"credit_reason_indicator"`
	// Name of the passenger or description of the ancillary purchase.
	PassengerNameOrDescription *string `json:"passenger_name_or_description"`
	// Additional travel charges, such as baggage fees.
	Services []CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryService `json:"services"`
	// Ticket document number.
	TicketDocumentNumber *string `json:"ticket_document_number"`
}

// CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryService models
// an Increase API object.
type CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryService struct {
	// Category of the ancillary service.
	Category *CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory `json:"category"`
	// Sub-category of the ancillary service, free-form.
	SubCategory *string `json:"sub_category"`
}

// CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLeg models an
// Increase API object.
type CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLeg struct {
	// Carrier code (e.g., United Airlines, Jet Blue, etc.).
	CarrierCode *string `json:"carrier_code"`
	// Code for the destination city or airport.
	DestinationCityAirportCode *string `json:"destination_city_airport_code"`
	// Fare basis code.
	FareBasisCode *string `json:"fare_basis_code"`
	// Flight number.
	FlightNumber *string `json:"flight_number"`
	// Service class (e.g., first class, business class, etc.).
	ServiceClass *string `json:"service_class"`
	// Indicates whether a stopover is allowed on this ticket.
	StopOverCode *CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCode `json:"stop_over_code"`
}

// CardPaymentElementsCardSettlementSchemeFee models an Increase API object.
type CardPaymentElementsCardSettlementSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee
	// was
	// created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardSettlementSchemeFeesCurrency `json:"currency"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardSettlementSchemeFeesFeeType `json:"fee_type"`
	// The fixed component of the fee, if applicable, given in major units of the
	// fee
	// amount.
	FixedComponent *string `json:"fixed_component"`
	// The variable rate component of the fee, if applicable, given as a decimal
	// (e.g.,
	// 0.015 for 1.5%).
	VariableRate *string `json:"variable_rate"`
}

// CardPaymentElementsCardSettlementSurcharge surcharge amount details, if
// applicable. The amount is positive if the surcharge
// is added to the overall transaction amount (surcharge), and negative if the
// surcharge is deducted from the overall transaction amount (discount).
type CardPaymentElementsCardSettlementSurcharge struct {
	// The surcharge amount in the minor unit of the transaction's settlement
	// currency.
	Amount int64 `json:"amount"`
	// The surcharge amount in the minor unit of the transaction's presentment
	// currency.
	PresentmentAmount int64 `json:"presentment_amount"`
}

// CardPaymentElementsCardValidation an Inbound Card Validation object. This
// field will be present in the JSON
// response if and only if `category` is equal to `card_validation`. Inbound
// Card
// Validations are requests from a merchant to verify that a card number and
// optionally its address and/or Card Verification Value are valid.
type CardPaymentElementsCardValidation struct {
	// The Card Validation identifier.
	ID string `json:"id"`
	// Whether this authorization was approved by Increase, the card network
	// through
	// stand-in processing, or the user through a real-time decision.
	Actioner CardPaymentElementsCardValidationActioner `json:"actioner"`
	// Additional amounts associated with the card authorization, such as ATM
	// surcharges fees. These are usually a subset of the `amount` field and are
	// used
	// to provide more detailed information about the transaction.
	AdditionalAmounts CardPaymentElementsCardValidationAdditionalAmounts `json:"additional_amounts"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's currency.
	Currency CardPaymentElementsCardValidationCurrency `json:"currency"`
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
	NetworkDetails CardPaymentElementsCardValidationNetworkDetails `json:"network_details"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers CardPaymentElementsCardValidationNetworkIdentifiers `json:"network_identifiers"`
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
	// The identifier of the Real-Time Decision sent to approve or decline this
	// transaction.
	RealTimeDecisionID *string `json:"real_time_decision_id"`
	// The scheme fees associated with this card validation.
	SchemeFees []CardPaymentElementsCardValidationSchemeFee `json:"scheme_fees"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the
	// card
	// is transacting with.
	TerminalID *string `json:"terminal_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `inbound_card_validation`.
	Type CardPaymentElementsCardValidationType `json:"type"`
	// Fields related to verification of cardholder-provided values.
	Verification CardPaymentElementsCardValidationVerification `json:"verification"`
}

// CardPaymentElementsCardValidationAdditionalAmounts additional amounts
// associated with the card authorization, such as ATM
// surcharges fees. These are usually a subset of the `amount` field and are
// used
// to provide more detailed information about the transaction.
type CardPaymentElementsCardValidationAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic *CardPaymentElementsCardValidationAdditionalAmountsClinic `json:"clinic"`
	// The part of this transaction amount that was for dental-related services.
	Dental *CardPaymentElementsCardValidationAdditionalAmountsDental `json:"dental"`
	// The original pre-authorized amount.
	Original *CardPaymentElementsCardValidationAdditionalAmountsOriginal `json:"original"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription *CardPaymentElementsCardValidationAdditionalAmountsPrescription `json:"prescription"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge *CardPaymentElementsCardValidationAdditionalAmountsSurcharge `json:"surcharge"`
	// The total amount of a series of incremental authorizations, optionally
	// provided.
	TotalCumulative *CardPaymentElementsCardValidationAdditionalAmountsTotalCumulative `json:"total_cumulative"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare *CardPaymentElementsCardValidationAdditionalAmountsTotalHealthcare `json:"total_healthcare"`
	// The part of this transaction amount that was for transit-related services.
	Transit *CardPaymentElementsCardValidationAdditionalAmountsTransit `json:"transit"`
	// An unknown additional amount.
	Unknown *CardPaymentElementsCardValidationAdditionalAmountsUnknown `json:"unknown"`
	// The part of this transaction amount that was for vision-related services.
	Vision *CardPaymentElementsCardValidationAdditionalAmountsVision `json:"vision"`
}

// CardPaymentElementsCardValidationAdditionalAmountsClinic the part of this
// transaction amount that was for clinic-related services.
type CardPaymentElementsCardValidationAdditionalAmountsClinic struct {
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

// CardPaymentElementsCardValidationAdditionalAmountsDental the part of this
// transaction amount that was for dental-related services.
type CardPaymentElementsCardValidationAdditionalAmountsDental struct {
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

// CardPaymentElementsCardValidationAdditionalAmountsOriginal the original
// pre-authorized amount.
type CardPaymentElementsCardValidationAdditionalAmountsOriginal struct {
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

// CardPaymentElementsCardValidationAdditionalAmountsPrescription the part of
// this transaction amount that was for healthcare prescriptions.
type CardPaymentElementsCardValidationAdditionalAmountsPrescription struct {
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

// CardPaymentElementsCardValidationAdditionalAmountsSurcharge the surcharge
// amount charged for this transaction by the merchant.
type CardPaymentElementsCardValidationAdditionalAmountsSurcharge struct {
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

// CardPaymentElementsCardValidationAdditionalAmountsTotalCumulative the total
// amount of a series of incremental authorizations, optionally provided.
type CardPaymentElementsCardValidationAdditionalAmountsTotalCumulative struct {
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

// CardPaymentElementsCardValidationAdditionalAmountsTotalHealthcare the total
// amount of healthcare-related additional amounts.
type CardPaymentElementsCardValidationAdditionalAmountsTotalHealthcare struct {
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

// CardPaymentElementsCardValidationAdditionalAmountsTransit the part of this
// transaction amount that was for transit-related services.
type CardPaymentElementsCardValidationAdditionalAmountsTransit struct {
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

// CardPaymentElementsCardValidationAdditionalAmountsUnknown an unknown
// additional amount.
type CardPaymentElementsCardValidationAdditionalAmountsUnknown struct {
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

// CardPaymentElementsCardValidationAdditionalAmountsVision the part of this
// transaction amount that was for vision-related services.
type CardPaymentElementsCardValidationAdditionalAmountsVision struct {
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

// CardPaymentElementsCardValidationNetworkDetails fields specific to the
// `network`.
type CardPaymentElementsCardValidationNetworkDetails struct {
	// The payment network used to process this card authorization.
	Category CardPaymentElementsCardValidationNetworkDetailsCategory `json:"category"`
	// Fields specific to the `pulse` network.
	Pulse *CardPaymentElementsCardValidationNetworkDetailsPulse `json:"pulse"`
	// Fields specific to the `visa` network.
	Visa *CardPaymentElementsCardValidationNetworkDetailsVisa `json:"visa"`
}

// CardPaymentElementsCardValidationNetworkDetailsPulse fields specific to the
// `pulse` network.
type CardPaymentElementsCardValidationNetworkDetailsPulse struct {
}

// CardPaymentElementsCardValidationNetworkDetailsVisa fields specific to the
// `visa` network.
type CardPaymentElementsCardValidationNetworkDetailsVisa struct {
	// For electronic commerce transactions, this identifies the level of security
	// used
	// in obtaining the customer's payment credential. For mail or telephone order
	// transactions, identifies the type of mail or telephone order.
	ElectronicCommerceIndicator *CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator `json:"electronic_commerce_indicator"`
	// The method used to enter the cardholder's primary account number and card
	// expiration date.
	PointOfServiceEntryMode *CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode `json:"point_of_service_entry_mode"`
	// Only present when `actioner: network`. Describes why a card authorization
	// was
	// approved or declined by Visa through stand-in processing.
	StandInProcessingReason *CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason `json:"stand_in_processing_reason"`
	// The capability of the terminal being used to read the card. Shows whether a
	// terminal can e.g., accept chip cards or if it only supports magnetic stripe
	// reads. This reflects the highest capability of the terminal — for example, a
	// terminal that supports both chip and magnetic stripe will be identified as
	// chip-capable.
	TerminalEntryCapability *CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability `json:"terminal_entry_capability"`
}

// CardPaymentElementsCardValidationNetworkIdentifiers network-specific
// identifiers for a specific request or transaction.
type CardPaymentElementsCardValidationNetworkIdentifiers struct {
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

// CardPaymentElementsCardValidationSchemeFee models an Increase API object.
type CardPaymentElementsCardValidationSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee
	// was
	// created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency CardPaymentElementsCardValidationSchemeFeesCurrency `json:"currency"`
	// The type of fee being assessed.
	FeeType CardPaymentElementsCardValidationSchemeFeesFeeType `json:"fee_type"`
	// The fixed component of the fee, if applicable, given in major units of the
	// fee
	// amount.
	FixedComponent *string `json:"fixed_component"`
	// The variable rate component of the fee, if applicable, given as a decimal
	// (e.g.,
	// 0.015 for 1.5%).
	VariableRate *string `json:"variable_rate"`
}

// CardPaymentElementsCardValidationVerification fields related to verification
// of cardholder-provided values.
type CardPaymentElementsCardValidationVerification struct {
	// Fields related to verification of the Card Verification Code, a 3-digit code
	// on
	// the back of the card.
	CardVerificationCode CardPaymentElementsCardValidationVerificationCardVerificationCode `json:"card_verification_code"`
	// Cardholder address provided in the authorization request and the address on
	// file
	// we verified it against.
	CardholderAddress CardPaymentElementsCardValidationVerificationCardholderAddress `json:"cardholder_address"`
	// Cardholder name provided in the authorization request.
	CardholderName *CardPaymentElementsCardValidationVerificationCardholderName `json:"cardholder_name"`
}

// CardPaymentElementsCardValidationVerificationCardVerificationCode fields
// related to verification of the Card Verification Code, a 3-digit code on
// the back of the card.
type CardPaymentElementsCardValidationVerificationCardVerificationCode struct {
	// The result of verifying the Card Verification Code.
	Result CardPaymentElementsCardValidationVerificationCardVerificationCodeResult `json:"result"`
}

// CardPaymentElementsCardValidationVerificationCardholderAddress cardholder
// address provided in the authorization request and the address on file
// we verified it against.
type CardPaymentElementsCardValidationVerificationCardholderAddress struct {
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
	Result CardPaymentElementsCardValidationVerificationCardholderAddressResult `json:"result"`
}

// CardPaymentElementsCardValidationVerificationCardholderName cardholder name
// provided in the authorization request.
type CardPaymentElementsCardValidationVerificationCardholderName struct {
	// The first name provided for verification in the authorization request.
	ProvidedFirstName *string `json:"provided_first_name"`
	// The last name provided for verification in the authorization request.
	ProvidedLastName *string `json:"provided_last_name"`
	// The middle name provided for verification in the authorization request.
	ProvidedMiddleName *string `json:"provided_middle_name"`
}

// CardPaymentElementsOther if the category of this Transaction source is equal
// to `other`, this field will
// contain an empty object, otherwise it will contain null.
type CardPaymentElementsOther struct {
}

// CardPaymentState the summarized state of this card payment.
type CardPaymentState struct {
	// The total authorized amount in the minor unit of the transaction's currency.
	// For
	// dollars, for example, this is cents.
	AuthorizedAmount int64 `json:"authorized_amount"`
	// The total amount from fuel confirmations in the minor unit of the
	// transaction's
	// currency. For dollars, for example, this is cents.
	FuelConfirmedAmount int64 `json:"fuel_confirmed_amount"`
	// The total incrementally updated authorized amount in the minor unit of the
	// transaction's currency. For dollars, for example, this is cents.
	IncrementedAmount int64 `json:"incremented_amount"`
	// The total refund authorized amount in the minor unit of the transaction's
	// currency. For dollars, for example, this is cents.
	RefundAuthorizedAmount int64 `json:"refund_authorized_amount"`
	// The total refunded amount in the minor unit of the transaction's currency.
	// For
	// dollars, for example, this is cents.
	RefundedAmount int64 `json:"refunded_amount"`
	// The total reversed amount in the minor unit of the transaction's currency.
	// For
	// dollars, for example, this is cents.
	ReversedAmount int64 `json:"reversed_amount"`
	// The total settled amount in the minor unit of the transaction's currency.
	// For
	// dollars, for example, this is cents.
	SettledAmount int64 `json:"settled_amount"`
}

// CardPaymentListParams models an Increase API object.
type CardPaymentListParams struct {
	// Filter Card Payments to ones belonging to the specified Account.
	AccountID *string `json:"account_id,omitempty"`
	// Filter Card Payments to ones belonging to the specified Card.
	CardID    *string                         `json:"card_id,omitempty"`
	CreatedAt *CardPaymentListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
}

// CardPaymentListParamsCreatedAt models an Increase API object.
type CardPaymentListParamsCreatedAt struct {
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

// CardPaymentElementsCategory the type of the resource. We may add additional
// possible values for this enum
// over time; your application should be able to handle such additions
// gracefully.
type CardPaymentElementsCategory string

const (
	CardPaymentElementsCategoryCardAuthorization           CardPaymentElementsCategory = "card_authorization"
	CardPaymentElementsCategoryCardAuthentication          CardPaymentElementsCategory = "card_authentication"
	CardPaymentElementsCategoryCardBalanceInquiry          CardPaymentElementsCategory = "card_balance_inquiry"
	CardPaymentElementsCategoryCardValidation              CardPaymentElementsCategory = "card_validation"
	CardPaymentElementsCategoryCardDecline                 CardPaymentElementsCategory = "card_decline"
	CardPaymentElementsCategoryCardReversal                CardPaymentElementsCategory = "card_reversal"
	CardPaymentElementsCategoryCardAuthorizationExpiration CardPaymentElementsCategory = "card_authorization_expiration"
	CardPaymentElementsCategoryCardIncrement               CardPaymentElementsCategory = "card_increment"
	CardPaymentElementsCategoryCardSettlement              CardPaymentElementsCategory = "card_settlement"
	CardPaymentElementsCategoryCardRefund                  CardPaymentElementsCategory = "card_refund"
	CardPaymentElementsCategoryCardFuelConfirmation        CardPaymentElementsCategory = "card_fuel_confirmation"
	CardPaymentElementsCategoryCardFinancial               CardPaymentElementsCategory = "card_financial"
	CardPaymentElementsCategoryOther                       CardPaymentElementsCategory = "other"
)

// IsKnown reports whether CardPaymentElementsCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCategoryCardAuthorization, CardPaymentElementsCategoryCardAuthentication, CardPaymentElementsCategoryCardBalanceInquiry, CardPaymentElementsCategoryCardValidation, CardPaymentElementsCategoryCardDecline, CardPaymentElementsCategoryCardReversal, CardPaymentElementsCategoryCardAuthorizationExpiration, CardPaymentElementsCategoryCardIncrement, CardPaymentElementsCategoryCardSettlement, CardPaymentElementsCategoryCardRefund, CardPaymentElementsCategoryCardFuelConfirmation, CardPaymentElementsCategoryCardFinancial, CardPaymentElementsCategoryOther:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthenticationChallengeAttemptsOutcome the outcome of
// the Card Authentication Challenge Attempt.
type CardPaymentElementsCardAuthenticationChallengeAttemptsOutcome string

const (
	CardPaymentElementsCardAuthenticationChallengeAttemptsOutcomeSuccessful CardPaymentElementsCardAuthenticationChallengeAttemptsOutcome = "successful"
	CardPaymentElementsCardAuthenticationChallengeAttemptsOutcomeFailed     CardPaymentElementsCardAuthenticationChallengeAttemptsOutcome = "failed"
)

// IsKnown reports whether CardPaymentElementsCardAuthenticationChallengeAttemptsOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthenticationChallengeAttemptsOutcome) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationChallengeAttemptsOutcomeSuccessful, CardPaymentElementsCardAuthenticationChallengeAttemptsOutcomeFailed:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthenticationChallengeVerificationMethod the method
// used to verify the Card Authentication Challenge.
type CardPaymentElementsCardAuthenticationChallengeVerificationMethod string

const (
	CardPaymentElementsCardAuthenticationChallengeVerificationMethodTextMessage   CardPaymentElementsCardAuthenticationChallengeVerificationMethod = "text_message"
	CardPaymentElementsCardAuthenticationChallengeVerificationMethodEmail         CardPaymentElementsCardAuthenticationChallengeVerificationMethod = "email"
	CardPaymentElementsCardAuthenticationChallengeVerificationMethodNoneAvailable CardPaymentElementsCardAuthenticationChallengeVerificationMethod = "none_available"
)

// IsKnown reports whether CardPaymentElementsCardAuthenticationChallengeVerificationMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthenticationChallengeVerificationMethod) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationChallengeVerificationMethodTextMessage, CardPaymentElementsCardAuthenticationChallengeVerificationMethodEmail, CardPaymentElementsCardAuthenticationChallengeVerificationMethodNoneAvailable:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthenticationDenyReason the reason why this
// authentication attempt was denied, if it was.
type CardPaymentElementsCardAuthenticationDenyReason string

const (
	CardPaymentElementsCardAuthenticationDenyReasonGroupLocked           CardPaymentElementsCardAuthenticationDenyReason = "group_locked"
	CardPaymentElementsCardAuthenticationDenyReasonCardNotActive         CardPaymentElementsCardAuthenticationDenyReason = "card_not_active"
	CardPaymentElementsCardAuthenticationDenyReasonEntityNotActive       CardPaymentElementsCardAuthenticationDenyReason = "entity_not_active"
	CardPaymentElementsCardAuthenticationDenyReasonTransactionNotAllowed CardPaymentElementsCardAuthenticationDenyReason = "transaction_not_allowed"
	CardPaymentElementsCardAuthenticationDenyReasonWebhookDenied         CardPaymentElementsCardAuthenticationDenyReason = "webhook_denied"
	CardPaymentElementsCardAuthenticationDenyReasonWebhookTimedOut       CardPaymentElementsCardAuthenticationDenyReason = "webhook_timed_out"
)

// IsKnown reports whether CardPaymentElementsCardAuthenticationDenyReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthenticationDenyReason) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationDenyReasonGroupLocked, CardPaymentElementsCardAuthenticationDenyReasonCardNotActive, CardPaymentElementsCardAuthenticationDenyReasonEntityNotActive, CardPaymentElementsCardAuthenticationDenyReasonTransactionNotAllowed, CardPaymentElementsCardAuthenticationDenyReasonWebhookDenied, CardPaymentElementsCardAuthenticationDenyReasonWebhookTimedOut:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabled whether
// JavaScript is enabled in the cardholder's browser.
type CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabled string

const (
	CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabledEnabled  CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabled = "enabled"
	CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabledDisabled CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabled = "disabled"
)

// IsKnown reports whether CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabled is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabled) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabledEnabled, CardPaymentElementsCardAuthenticationDeviceChannelBrowserJavascriptEnabledDisabled:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthenticationDeviceChannelCategory the category of
// the device channel.
type CardPaymentElementsCardAuthenticationDeviceChannelCategory string

const (
	CardPaymentElementsCardAuthenticationDeviceChannelCategoryApp                       CardPaymentElementsCardAuthenticationDeviceChannelCategory = "app"
	CardPaymentElementsCardAuthenticationDeviceChannelCategoryBrowser                   CardPaymentElementsCardAuthenticationDeviceChannelCategory = "browser"
	CardPaymentElementsCardAuthenticationDeviceChannelCategoryThreeDSRequestorInitiated CardPaymentElementsCardAuthenticationDeviceChannelCategory = "three_ds_requestor_initiated"
)

// IsKnown reports whether CardPaymentElementsCardAuthenticationDeviceChannelCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthenticationDeviceChannelCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationDeviceChannelCategoryApp, CardPaymentElementsCardAuthenticationDeviceChannelCategoryBrowser, CardPaymentElementsCardAuthenticationDeviceChannelCategoryThreeDSRequestorInitiated:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator the
// merchant initiated indicator for the transaction.
type CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator string

const (
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorRecurringTransaction            CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "recurring_transaction"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorInstallmentTransaction          CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "installment_transaction"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorAddCard                         CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "add_card"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorMaintainCardInformation         CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "maintain_card_information"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorAccountVerification             CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "account_verification"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorSplitDelayedShipment            CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "split_delayed_shipment"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorTopUp                           CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "top_up"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorMailOrder                       CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "mail_order"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorTelephoneOrder                  CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "telephone_order"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorWhitelistStatusCheck            CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "whitelist_status_check"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorOtherPayment                    CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "other_payment"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorBillingAgreement                CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "billing_agreement"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDeviceBindingStatusCheck        CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "device_binding_status_check"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorCardSecurityCodeStatusCheck     CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "card_security_code_status_check"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDelayedShipment                 CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "delayed_shipment"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorSplitPayment                    CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "split_payment"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorFidoCredentialDeletion          CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "fido_credential_deletion"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorFidoCredentialRegistration      CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "fido_credential_registration"
	CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDecoupledAuthenticationFallback CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator = "decoupled_authentication_fallback"
)

// IsKnown reports whether CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorRecurringTransaction, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorInstallmentTransaction, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorAddCard, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorMaintainCardInformation, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorAccountVerification, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorSplitDelayedShipment, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorTopUp, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorMailOrder, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorTelephoneOrder, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorWhitelistStatusCheck, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorOtherPayment, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorBillingAgreement, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDeviceBindingStatusCheck, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorCardSecurityCodeStatusCheck, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDelayedShipment, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorSplitPayment, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorFidoCredentialDeletion, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorFidoCredentialRegistration, CardPaymentElementsCardAuthenticationDeviceChannelMerchantInitiatedIndicatorDecoupledAuthenticationFallback:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthenticationMessageCategoryCategory the category of
// the card authentication attempt.
type CardPaymentElementsCardAuthenticationMessageCategoryCategory string

const (
	CardPaymentElementsCardAuthenticationMessageCategoryCategoryPaymentAuthentication    CardPaymentElementsCardAuthenticationMessageCategoryCategory = "payment_authentication"
	CardPaymentElementsCardAuthenticationMessageCategoryCategoryNonPaymentAuthentication CardPaymentElementsCardAuthenticationMessageCategoryCategory = "non_payment_authentication"
)

// IsKnown reports whether CardPaymentElementsCardAuthenticationMessageCategoryCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthenticationMessageCategoryCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationMessageCategoryCategoryPaymentAuthentication, CardPaymentElementsCardAuthenticationMessageCategoryCategoryNonPaymentAuthentication:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionType the
// type of transaction being authenticated.
type CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionType string

const (
	CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypeGoodsServicePurchase     CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionType = "goods_service_purchase"
	CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypeCheckAcceptance          CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionType = "check_acceptance"
	CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypeAccountFunding           CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionType = "account_funding"
	CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypeQuasiCashTransaction     CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionType = "quasi_cash_transaction"
	CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypePrepaidActivationAndLoad CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionType = "prepaid_activation_and_load"
)

// IsKnown reports whether CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypeGoodsServicePurchase, CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypeCheckAcceptance, CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypeAccountFunding, CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypeQuasiCashTransaction, CardPaymentElementsCardAuthenticationMessageCategoryPaymentTransactionTypePrepaidActivationAndLoad:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator the
// 3DS requestor authentication indicator describes why the authentication
// attempt is performed, such as for a recurring transaction.
type CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator string

const (
	CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorPaymentTransaction             CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator = "payment_transaction"
	CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorRecurringTransaction           CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator = "recurring_transaction"
	CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorInstallmentTransaction         CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator = "installment_transaction"
	CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorAddCard                        CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator = "add_card"
	CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorMaintainCard                   CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator = "maintain_card"
	CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorEmvTokenCardholderVerification CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator = "emv_token_cardholder_verification"
	CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorBillingAgreement               CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator = "billing_agreement"
)

// IsKnown reports whether CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorPaymentTransaction, CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorRecurringTransaction, CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorInstallmentTransaction, CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorAddCard, CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorMaintainCard, CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorEmvTokenCardholderVerification, CardPaymentElementsCardAuthenticationRequestorAuthenticationIndicatorBillingAgreement:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthenticationRequestorChallengeIndicator indicates
// whether a challenge is requested for this transaction.
type CardPaymentElementsCardAuthenticationRequestorChallengeIndicator string

const (
	CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoPreference                                                       CardPaymentElementsCardAuthenticationRequestorChallengeIndicator = "no_preference"
	CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequested                                               CardPaymentElementsCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested"
	CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorChallengeRequested3DSRequestorPreference                           CardPaymentElementsCardAuthenticationRequestorChallengeIndicator = "challenge_requested_3ds_requestor_preference"
	CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorChallengeRequestedMandate                                          CardPaymentElementsCardAuthenticationRequestorChallengeIndicator = "challenge_requested_mandate"
	CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedTransactionalRiskAnalysisAlreadyPerformed      CardPaymentElementsCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested_transactional_risk_analysis_already_performed"
	CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedDataShareOnly                                  CardPaymentElementsCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested_data_share_only"
	CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedStrongConsumerAuthenticationAlreadyPerformed   CardPaymentElementsCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested_strong_consumer_authentication_already_performed"
	CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedUtilizeWhitelistExemptionIfNoChallengeRequired CardPaymentElementsCardAuthenticationRequestorChallengeIndicator = "no_challenge_requested_utilize_whitelist_exemption_if_no_challenge_required"
	CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorChallengeRequestedWhitelistPromptRequestedIfChallengeRequired      CardPaymentElementsCardAuthenticationRequestorChallengeIndicator = "challenge_requested_whitelist_prompt_requested_if_challenge_required"
)

// IsKnown reports whether CardPaymentElementsCardAuthenticationRequestorChallengeIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthenticationRequestorChallengeIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoPreference, CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequested, CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorChallengeRequested3DSRequestorPreference, CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorChallengeRequestedMandate, CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedTransactionalRiskAnalysisAlreadyPerformed, CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedDataShareOnly, CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedStrongConsumerAuthenticationAlreadyPerformed, CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorNoChallengeRequestedUtilizeWhitelistExemptionIfNoChallengeRequired, CardPaymentElementsCardAuthenticationRequestorChallengeIndicatorChallengeRequestedWhitelistPromptRequestedIfChallengeRequired:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthenticationStatus the status of the card
// authentication.
type CardPaymentElementsCardAuthenticationStatus string

const (
	CardPaymentElementsCardAuthenticationStatusDenied                        CardPaymentElementsCardAuthenticationStatus = "denied"
	CardPaymentElementsCardAuthenticationStatusAuthenticatedWithChallenge    CardPaymentElementsCardAuthenticationStatus = "authenticated_with_challenge"
	CardPaymentElementsCardAuthenticationStatusAuthenticatedWithoutChallenge CardPaymentElementsCardAuthenticationStatus = "authenticated_without_challenge"
	CardPaymentElementsCardAuthenticationStatusAwaitingChallenge             CardPaymentElementsCardAuthenticationStatus = "awaiting_challenge"
	CardPaymentElementsCardAuthenticationStatusValidatingChallenge           CardPaymentElementsCardAuthenticationStatus = "validating_challenge"
	CardPaymentElementsCardAuthenticationStatusCanceled                      CardPaymentElementsCardAuthenticationStatus = "canceled"
	CardPaymentElementsCardAuthenticationStatusTimedOutAwaitingChallenge     CardPaymentElementsCardAuthenticationStatus = "timed_out_awaiting_challenge"
	CardPaymentElementsCardAuthenticationStatusErrored                       CardPaymentElementsCardAuthenticationStatus = "errored"
	CardPaymentElementsCardAuthenticationStatusExceededAttemptThreshold      CardPaymentElementsCardAuthenticationStatus = "exceeded_attempt_threshold"
)

// IsKnown reports whether CardPaymentElementsCardAuthenticationStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthenticationStatus) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthenticationStatusDenied, CardPaymentElementsCardAuthenticationStatusAuthenticatedWithChallenge, CardPaymentElementsCardAuthenticationStatusAuthenticatedWithoutChallenge, CardPaymentElementsCardAuthenticationStatusAwaitingChallenge, CardPaymentElementsCardAuthenticationStatusValidatingChallenge, CardPaymentElementsCardAuthenticationStatusCanceled, CardPaymentElementsCardAuthenticationStatusTimedOutAwaitingChallenge, CardPaymentElementsCardAuthenticationStatusErrored, CardPaymentElementsCardAuthenticationStatusExceededAttemptThreshold:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthenticationType A constant representing the
// object's type. For this resource it will always be
// `card_authentication`.
type CardPaymentElementsCardAuthenticationType string

const (
	CardPaymentElementsCardAuthenticationTypeCardAuthentication CardPaymentElementsCardAuthenticationType = "card_authentication"
)

// IsKnown reports whether CardPaymentElementsCardAuthenticationType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthenticationType) IsKnown() bool {
	return r == CardPaymentElementsCardAuthenticationTypeCardAuthentication
}

// CardPaymentElementsCardAuthorizationActioner whether this authorization was
// approved by Increase, the card network through
// stand-in processing, or the user through a real-time decision.
type CardPaymentElementsCardAuthorizationActioner string

const (
	CardPaymentElementsCardAuthorizationActionerUser     CardPaymentElementsCardAuthorizationActioner = "user"
	CardPaymentElementsCardAuthorizationActionerIncrease CardPaymentElementsCardAuthorizationActioner = "increase"
	CardPaymentElementsCardAuthorizationActionerNetwork  CardPaymentElementsCardAuthorizationActioner = "network"
)

// IsKnown reports whether CardPaymentElementsCardAuthorizationActioner is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthorizationActioner) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationActionerUser, CardPaymentElementsCardAuthorizationActionerIncrease, CardPaymentElementsCardAuthorizationActionerNetwork:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthorizationCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's currency.
type CardPaymentElementsCardAuthorizationCurrency string

const (
	CardPaymentElementsCardAuthorizationCurrencyUsd CardPaymentElementsCardAuthorizationCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardAuthorizationCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthorizationCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardAuthorizationCurrencyUsd
}

// CardPaymentElementsCardAuthorizationDirection the direction describes the
// direction the funds will move, either from the
// cardholder to the merchant or from the merchant to the cardholder.
type CardPaymentElementsCardAuthorizationDirection string

const (
	CardPaymentElementsCardAuthorizationDirectionSettlement CardPaymentElementsCardAuthorizationDirection = "settlement"
	CardPaymentElementsCardAuthorizationDirectionRefund     CardPaymentElementsCardAuthorizationDirection = "refund"
)

// IsKnown reports whether CardPaymentElementsCardAuthorizationDirection is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthorizationDirection) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationDirectionSettlement, CardPaymentElementsCardAuthorizationDirectionRefund:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibility the
// merchant's eligibility under the Internal Revenue Service's 90% Rule for
// Flexible Spending Account (FSA) and Health Savings Account (HSA) eligible
// products. The eligibility is determined based on the list of merchants
// maintained by the Special Interest Group for IIAS Standards (SIGIS).
type CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibility string

const (
	CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibilityEligible    CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibility = "eligible"
	CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibilityNotEligible CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibility = "not_eligible"
)

// IsKnown reports whether CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibility is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibility) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibilityEligible, CardPaymentElementsCardAuthorizationHealthcareMerchantNinetyPercentEligibilityNotEligible:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthorizationNetworkDetailsCategory the payment
// network used to process this card authorization.
type CardPaymentElementsCardAuthorizationNetworkDetailsCategory string

const (
	CardPaymentElementsCardAuthorizationNetworkDetailsCategoryVisa  CardPaymentElementsCardAuthorizationNetworkDetailsCategory = "visa"
	CardPaymentElementsCardAuthorizationNetworkDetailsCategoryPulse CardPaymentElementsCardAuthorizationNetworkDetailsCategory = "pulse"
)

// IsKnown reports whether CardPaymentElementsCardAuthorizationNetworkDetailsCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthorizationNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationNetworkDetailsCategoryVisa, CardPaymentElementsCardAuthorizationNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator for
// electronic commerce transactions, this identifies the level of security used
// in obtaining the customer's payment credential. For mail or telephone order
// transactions, identifies the type of mail or telephone order.
type CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator string

const (
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder                                          CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "mail_phone_order"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorRecurring                                               CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "recurring"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorInstallment                                             CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "installment"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder                                   CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "unknown_mail_phone_order"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce                                CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "secure_electronic_commerce"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction_at_3ds_capable_merchant"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction                     CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction                                    CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "non_secure_transaction"
)

// IsKnown reports whether CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder, CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorRecurring, CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorInstallment, CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder, CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce, CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant, CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction, CardPaymentElementsCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode the
// method used to enter the cardholder's primary account number and card
// expiration date.
type CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode string

const (
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeUnknown                    CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "unknown"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeManual                     CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "manual"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv        CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe_no_cvv"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeOpticalCode                CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "optical_code"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard      CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactless                CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "contactless"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile           CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "credential_on_file"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe             CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe  CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "contactless_magnetic_stripe"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card_no_cvv"
)

// IsKnown reports whether CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeUnknown, CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeManual, CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv, CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeOpticalCode, CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard, CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactless, CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile, CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe, CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe, CardPaymentElementsCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason only
// present when `actioner: network`. Describes why a card authorization was
// approved or declined by Visa through stand-in processing.
type CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason string

const (
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonIssuerError                                              CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "issuer_error"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard                                      CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "invalid_physical_card"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram                                        CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "invalid_cryptogram"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue         CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "invalid_cardholder_authentication_verification_value"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInternalVisaError                                        CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "internal_visa_error"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "merchant_transaction_advisory_service_authentication_required"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock                      CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "payment_fraud_disruption_acquirer_block"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonOther                                                    CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "other"
)

// IsKnown reports whether CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReason) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonIssuerError, CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard, CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram, CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue, CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInternalVisaError, CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired, CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock, CardPaymentElementsCardAuthorizationNetworkDetailsVisaStandInProcessingReasonOther:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability the
// capability of the terminal being used to read the card. Shows whether a
// terminal can e.g., accept chip cards or if it only supports magnetic stripe
// reads. This reflects the highest capability of the terminal — for example, a
// terminal that supports both chip and magnetic stripe will be identified as
// chip-capable.
type CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability string

const (
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityUnknown                     CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "unknown"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed             CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "terminal_not_used"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe              CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "magnetic_stripe"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityBarcode                     CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "barcode"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "optical_character_recognition"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless           CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "chip_or_contactless"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly             CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "contactless_only"
	CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityNoCapability                CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "no_capability"
)

// IsKnown reports whether CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapability) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityUnknown, CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed, CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe, CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityBarcode, CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition, CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless, CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly, CardPaymentElementsCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityNoCapability:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthorizationProcessingCategory the processing
// category describes the intent behind the authorization, such as
// whether it was used for bill payments or an automatic fuel dispenser.
type CardPaymentElementsCardAuthorizationProcessingCategory string

const (
	CardPaymentElementsCardAuthorizationProcessingCategoryAccountFunding         CardPaymentElementsCardAuthorizationProcessingCategory = "account_funding"
	CardPaymentElementsCardAuthorizationProcessingCategoryAutomaticFuelDispenser CardPaymentElementsCardAuthorizationProcessingCategory = "automatic_fuel_dispenser"
	CardPaymentElementsCardAuthorizationProcessingCategoryBillPayment            CardPaymentElementsCardAuthorizationProcessingCategory = "bill_payment"
	CardPaymentElementsCardAuthorizationProcessingCategoryOriginalCredit         CardPaymentElementsCardAuthorizationProcessingCategory = "original_credit"
	CardPaymentElementsCardAuthorizationProcessingCategoryPurchase               CardPaymentElementsCardAuthorizationProcessingCategory = "purchase"
	CardPaymentElementsCardAuthorizationProcessingCategoryQuasiCash              CardPaymentElementsCardAuthorizationProcessingCategory = "quasi_cash"
	CardPaymentElementsCardAuthorizationProcessingCategoryRefund                 CardPaymentElementsCardAuthorizationProcessingCategory = "refund"
	CardPaymentElementsCardAuthorizationProcessingCategoryCashDisbursement       CardPaymentElementsCardAuthorizationProcessingCategory = "cash_disbursement"
	CardPaymentElementsCardAuthorizationProcessingCategoryCashDeposit            CardPaymentElementsCardAuthorizationProcessingCategory = "cash_deposit"
	CardPaymentElementsCardAuthorizationProcessingCategoryBalanceInquiry         CardPaymentElementsCardAuthorizationProcessingCategory = "balance_inquiry"
	CardPaymentElementsCardAuthorizationProcessingCategoryUnknown                CardPaymentElementsCardAuthorizationProcessingCategory = "unknown"
)

// IsKnown reports whether CardPaymentElementsCardAuthorizationProcessingCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthorizationProcessingCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationProcessingCategoryAccountFunding, CardPaymentElementsCardAuthorizationProcessingCategoryAutomaticFuelDispenser, CardPaymentElementsCardAuthorizationProcessingCategoryBillPayment, CardPaymentElementsCardAuthorizationProcessingCategoryOriginalCredit, CardPaymentElementsCardAuthorizationProcessingCategoryPurchase, CardPaymentElementsCardAuthorizationProcessingCategoryQuasiCash, CardPaymentElementsCardAuthorizationProcessingCategoryRefund, CardPaymentElementsCardAuthorizationProcessingCategoryCashDisbursement, CardPaymentElementsCardAuthorizationProcessingCategoryCashDeposit, CardPaymentElementsCardAuthorizationProcessingCategoryBalanceInquiry, CardPaymentElementsCardAuthorizationProcessingCategoryUnknown:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthorizationSchemeFeesCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardAuthorizationSchemeFeesCurrency string

const (
	CardPaymentElementsCardAuthorizationSchemeFeesCurrencyUsd CardPaymentElementsCardAuthorizationSchemeFeesCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardAuthorizationSchemeFeesCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthorizationSchemeFeesCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardAuthorizationSchemeFeesCurrencyUsd
}

// CardPaymentElementsCardAuthorizationSchemeFeesFeeType the type of fee being
// assessed.
type CardPaymentElementsCardAuthorizationSchemeFeesFeeType string

const (
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardAuthorizationSchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardAuthorizationSchemeFeesFeeType = "pulse_switch_fee"
)

// IsKnown reports whether CardPaymentElementsCardAuthorizationSchemeFeesFeeType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthorizationSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardAuthorizationSchemeFeesFeeTypePulseSwitchFee:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthorizationType A constant representing the
// object's type. For this resource it will always be
// `card_authorization`.
type CardPaymentElementsCardAuthorizationType string

const (
	CardPaymentElementsCardAuthorizationTypeCardAuthorization CardPaymentElementsCardAuthorizationType = "card_authorization"
)

// IsKnown reports whether CardPaymentElementsCardAuthorizationType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthorizationType) IsKnown() bool {
	return r == CardPaymentElementsCardAuthorizationTypeCardAuthorization
}

// CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResult the
// result of verifying the Card Verification Code.
type CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResult string

const (
	CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResultNotChecked CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResult = "not_checked"
	CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResultMatch      CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResult = "match"
	CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResultNoMatch    CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResult = "no_match"
)

// IsKnown reports whether CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResultNotChecked, CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResultMatch, CardPaymentElementsCardAuthorizationVerificationCardVerificationCodeResultNoMatch:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult the
// address verification result returned to the card network.
type CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult string

const (
	CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultNotChecked                       CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult = "not_checked"
	CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultMatch                            CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult = "match"
	CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultNoMatch                          CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult = "no_match"
	CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

// IsKnown reports whether CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthorizationVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultNotChecked, CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultMatch, CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultNoMatch, CardPaymentElementsCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthorizationExpirationCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the reversal's
// currency.
type CardPaymentElementsCardAuthorizationExpirationCurrency string

const (
	CardPaymentElementsCardAuthorizationExpirationCurrencyUsd CardPaymentElementsCardAuthorizationExpirationCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardAuthorizationExpirationCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthorizationExpirationCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardAuthorizationExpirationCurrencyUsd
}

// CardPaymentElementsCardAuthorizationExpirationNetwork the card network used
// to process this card authorization.
type CardPaymentElementsCardAuthorizationExpirationNetwork string

const (
	CardPaymentElementsCardAuthorizationExpirationNetworkVisa  CardPaymentElementsCardAuthorizationExpirationNetwork = "visa"
	CardPaymentElementsCardAuthorizationExpirationNetworkPulse CardPaymentElementsCardAuthorizationExpirationNetwork = "pulse"
)

// IsKnown reports whether CardPaymentElementsCardAuthorizationExpirationNetwork is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthorizationExpirationNetwork) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardAuthorizationExpirationNetworkVisa, CardPaymentElementsCardAuthorizationExpirationNetworkPulse:
		return true
	}
	return false
}

// CardPaymentElementsCardAuthorizationExpirationType A constant representing
// the object's type. For this resource it will always be
// `card_authorization_expiration`.
type CardPaymentElementsCardAuthorizationExpirationType string

const (
	CardPaymentElementsCardAuthorizationExpirationTypeCardAuthorizationExpiration CardPaymentElementsCardAuthorizationExpirationType = "card_authorization_expiration"
)

// IsKnown reports whether CardPaymentElementsCardAuthorizationExpirationType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardAuthorizationExpirationType) IsKnown() bool {
	return r == CardPaymentElementsCardAuthorizationExpirationTypeCardAuthorizationExpiration
}

// CardPaymentElementsCardBalanceInquiryCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the account's
// currency.
type CardPaymentElementsCardBalanceInquiryCurrency string

const (
	CardPaymentElementsCardBalanceInquiryCurrencyUsd CardPaymentElementsCardBalanceInquiryCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardBalanceInquiryCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardBalanceInquiryCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardBalanceInquiryCurrencyUsd
}

// CardPaymentElementsCardBalanceInquiryNetworkDetailsCategory the payment
// network used to process this card authorization.
type CardPaymentElementsCardBalanceInquiryNetworkDetailsCategory string

const (
	CardPaymentElementsCardBalanceInquiryNetworkDetailsCategoryVisa  CardPaymentElementsCardBalanceInquiryNetworkDetailsCategory = "visa"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsCategoryPulse CardPaymentElementsCardBalanceInquiryNetworkDetailsCategory = "pulse"
)

// IsKnown reports whether CardPaymentElementsCardBalanceInquiryNetworkDetailsCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardBalanceInquiryNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardBalanceInquiryNetworkDetailsCategoryVisa, CardPaymentElementsCardBalanceInquiryNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator for
// electronic commerce transactions, this identifies the level of security used
// in obtaining the customer's payment credential. For mail or telephone order
// transactions, identifies the type of mail or telephone order.
type CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator string

const (
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder                                          CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "mail_phone_order"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorRecurring                                               CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "recurring"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorInstallment                                             CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "installment"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder                                   CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "unknown_mail_phone_order"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce                                CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "secure_electronic_commerce"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction_at_3ds_capable_merchant"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction                     CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction                                    CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator = "non_secure_transaction"
)

// IsKnown reports whether CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorRecurring, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorInstallment, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction:
		return true
	}
	return false
}

// CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode the
// method used to enter the cardholder's primary account number and card
// expiration date.
type CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode string

const (
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeUnknown                    CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "unknown"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeManual                     CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "manual"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv        CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe_no_cvv"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeOpticalCode                CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "optical_code"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard      CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeContactless                CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "contactless"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile           CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "credential_on_file"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe             CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe  CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "contactless_magnetic_stripe"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card_no_cvv"
)

// IsKnown reports whether CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryMode) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeUnknown, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeManual, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeOpticalCode, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeContactless, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv:
		return true
	}
	return false
}

// CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason only
// present when `actioner: network`. Describes why a card authorization was
// approved or declined by Visa through stand-in processing.
type CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason string

const (
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonIssuerError                                              CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "issuer_error"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard                                      CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "invalid_physical_card"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram                                        CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "invalid_cryptogram"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue         CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "invalid_cardholder_authentication_verification_value"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInternalVisaError                                        CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "internal_visa_error"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "merchant_transaction_advisory_service_authentication_required"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock                      CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "payment_fraud_disruption_acquirer_block"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonOther                                                    CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason = "other"
)

// IsKnown reports whether CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReason) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonIssuerError, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonInternalVisaError, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaStandInProcessingReasonOther:
		return true
	}
	return false
}

// CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability the
// capability of the terminal being used to read the card. Shows whether a
// terminal can e.g., accept chip cards or if it only supports magnetic stripe
// reads. This reflects the highest capability of the terminal — for example, a
// terminal that supports both chip and magnetic stripe will be identified as
// chip-capable.
type CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability string

const (
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityUnknown                     CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "unknown"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed             CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "terminal_not_used"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe              CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "magnetic_stripe"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityBarcode                     CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "barcode"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "optical_character_recognition"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless           CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "chip_or_contactless"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly             CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "contactless_only"
	CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityNoCapability                CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability = "no_capability"
)

// IsKnown reports whether CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapability) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityUnknown, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityBarcode, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly, CardPaymentElementsCardBalanceInquiryNetworkDetailsVisaTerminalEntryCapabilityNoCapability:
		return true
	}
	return false
}

// CardPaymentElementsCardBalanceInquirySchemeFeesCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardBalanceInquirySchemeFeesCurrency string

const (
	CardPaymentElementsCardBalanceInquirySchemeFeesCurrencyUsd CardPaymentElementsCardBalanceInquirySchemeFeesCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardBalanceInquirySchemeFeesCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardBalanceInquirySchemeFeesCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardBalanceInquirySchemeFeesCurrencyUsd
}

// CardPaymentElementsCardBalanceInquirySchemeFeesFeeType the type of fee being
// assessed.
type CardPaymentElementsCardBalanceInquirySchemeFeesFeeType string

const (
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardBalanceInquirySchemeFeesFeeType = "pulse_switch_fee"
)

// IsKnown reports whether CardPaymentElementsCardBalanceInquirySchemeFeesFeeType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardBalanceInquirySchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardBalanceInquirySchemeFeesFeeTypePulseSwitchFee:
		return true
	}
	return false
}

// CardPaymentElementsCardBalanceInquiryType A constant representing the
// object's type. For this resource it will always be
// `card_balance_inquiry`.
type CardPaymentElementsCardBalanceInquiryType string

const (
	CardPaymentElementsCardBalanceInquiryTypeCardBalanceInquiry CardPaymentElementsCardBalanceInquiryType = "card_balance_inquiry"
)

// IsKnown reports whether CardPaymentElementsCardBalanceInquiryType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardBalanceInquiryType) IsKnown() bool {
	return r == CardPaymentElementsCardBalanceInquiryTypeCardBalanceInquiry
}

// CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResult the
// result of verifying the Card Verification Code.
type CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResult string

const (
	CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResultNotChecked CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResult = "not_checked"
	CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResultMatch      CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResult = "match"
	CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResultNoMatch    CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResult = "no_match"
)

// IsKnown reports whether CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResultNotChecked, CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResultMatch, CardPaymentElementsCardBalanceInquiryVerificationCardVerificationCodeResultNoMatch:
		return true
	}
	return false
}

// CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult the
// address verification result returned to the card network.
type CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult string

const (
	CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultNotChecked                       CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult = "not_checked"
	CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultMatch                            CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult = "match"
	CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultNoMatch                          CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult = "no_match"
	CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

// IsKnown reports whether CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultNotChecked, CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultMatch, CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultNoMatch, CardPaymentElementsCardBalanceInquiryVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// CardPaymentElementsCardDeclineActioner whether this authorization was
// approved by Increase, the card network through
// stand-in processing, or the user through a real-time decision.
type CardPaymentElementsCardDeclineActioner string

const (
	CardPaymentElementsCardDeclineActionerUser     CardPaymentElementsCardDeclineActioner = "user"
	CardPaymentElementsCardDeclineActionerIncrease CardPaymentElementsCardDeclineActioner = "increase"
	CardPaymentElementsCardDeclineActionerNetwork  CardPaymentElementsCardDeclineActioner = "network"
)

// IsKnown reports whether CardPaymentElementsCardDeclineActioner is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardDeclineActioner) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineActionerUser, CardPaymentElementsCardDeclineActionerIncrease, CardPaymentElementsCardDeclineActionerNetwork:
		return true
	}
	return false
}

// CardPaymentElementsCardDeclineCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the destination
// account currency.
type CardPaymentElementsCardDeclineCurrency string

const (
	CardPaymentElementsCardDeclineCurrencyUsd CardPaymentElementsCardDeclineCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardDeclineCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardDeclineCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardDeclineCurrencyUsd
}

// CardPaymentElementsCardDeclineDirection the direction describes the
// direction the funds will move, either from the
// cardholder to the merchant or from the merchant to the cardholder.
type CardPaymentElementsCardDeclineDirection string

const (
	CardPaymentElementsCardDeclineDirectionSettlement CardPaymentElementsCardDeclineDirection = "settlement"
	CardPaymentElementsCardDeclineDirectionRefund     CardPaymentElementsCardDeclineDirection = "refund"
)

// IsKnown reports whether CardPaymentElementsCardDeclineDirection is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardDeclineDirection) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineDirectionSettlement, CardPaymentElementsCardDeclineDirectionRefund:
		return true
	}
	return false
}

// CardPaymentElementsCardDeclineNetworkDetailsCategory the payment network
// used to process this card authorization.
type CardPaymentElementsCardDeclineNetworkDetailsCategory string

const (
	CardPaymentElementsCardDeclineNetworkDetailsCategoryVisa  CardPaymentElementsCardDeclineNetworkDetailsCategory = "visa"
	CardPaymentElementsCardDeclineNetworkDetailsCategoryPulse CardPaymentElementsCardDeclineNetworkDetailsCategory = "pulse"
)

// IsKnown reports whether CardPaymentElementsCardDeclineNetworkDetailsCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardDeclineNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineNetworkDetailsCategoryVisa, CardPaymentElementsCardDeclineNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator for
// electronic commerce transactions, this identifies the level of security used
// in obtaining the customer's payment credential. For mail or telephone order
// transactions, identifies the type of mail or telephone order.
type CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator string

const (
	CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder                                          CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "mail_phone_order"
	CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorRecurring                                               CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "recurring"
	CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorInstallment                                             CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "installment"
	CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder                                   CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "unknown_mail_phone_order"
	CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce                                CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "secure_electronic_commerce"
	CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction_at_3ds_capable_merchant"
	CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction                     CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction"
	CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction                                    CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "non_secure_transaction"
)

// IsKnown reports whether CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder, CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorRecurring, CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorInstallment, CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder, CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce, CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant, CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction, CardPaymentElementsCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction:
		return true
	}
	return false
}

// CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode the
// method used to enter the cardholder's primary account number and card
// expiration date.
type CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode string

const (
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeUnknown                    CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "unknown"
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeManual                     CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "manual"
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv        CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe_no_cvv"
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeOpticalCode                CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "optical_code"
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard      CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card"
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeContactless                CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "contactless"
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile           CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "credential_on_file"
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe             CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe"
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe  CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "contactless_magnetic_stripe"
	CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card_no_cvv"
)

// IsKnown reports whether CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryMode) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeUnknown, CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeManual, CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv, CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeOpticalCode, CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard, CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeContactless, CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile, CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe, CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe, CardPaymentElementsCardDeclineNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv:
		return true
	}
	return false
}

// CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason only
// present when `actioner: network`. Describes why a card authorization was
// approved or declined by Visa through stand-in processing.
type CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason string

const (
	CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonIssuerError                                              CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason = "issuer_error"
	CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard                                      CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason = "invalid_physical_card"
	CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram                                        CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason = "invalid_cryptogram"
	CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue         CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason = "invalid_cardholder_authentication_verification_value"
	CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonInternalVisaError                                        CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason = "internal_visa_error"
	CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason = "merchant_transaction_advisory_service_authentication_required"
	CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock                      CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason = "payment_fraud_disruption_acquirer_block"
	CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonOther                                                    CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason = "other"
)

// IsKnown reports whether CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReason) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonIssuerError, CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard, CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram, CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue, CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonInternalVisaError, CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired, CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock, CardPaymentElementsCardDeclineNetworkDetailsVisaStandInProcessingReasonOther:
		return true
	}
	return false
}

// CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability the
// capability of the terminal being used to read the card. Shows whether a
// terminal can e.g., accept chip cards or if it only supports magnetic stripe
// reads. This reflects the highest capability of the terminal — for example, a
// terminal that supports both chip and magnetic stripe will be identified as
// chip-capable.
type CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability string

const (
	CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityUnknown                     CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability = "unknown"
	CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed             CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability = "terminal_not_used"
	CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe              CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability = "magnetic_stripe"
	CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityBarcode                     CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability = "barcode"
	CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability = "optical_character_recognition"
	CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless           CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability = "chip_or_contactless"
	CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly             CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability = "contactless_only"
	CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityNoCapability                CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability = "no_capability"
)

// IsKnown reports whether CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapability) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityUnknown, CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed, CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe, CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityBarcode, CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition, CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless, CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly, CardPaymentElementsCardDeclineNetworkDetailsVisaTerminalEntryCapabilityNoCapability:
		return true
	}
	return false
}

// CardPaymentElementsCardDeclineProcessingCategory the processing category
// describes the intent behind the authorization, such as
// whether it was used for bill payments or an automatic fuel dispenser.
type CardPaymentElementsCardDeclineProcessingCategory string

const (
	CardPaymentElementsCardDeclineProcessingCategoryAccountFunding         CardPaymentElementsCardDeclineProcessingCategory = "account_funding"
	CardPaymentElementsCardDeclineProcessingCategoryAutomaticFuelDispenser CardPaymentElementsCardDeclineProcessingCategory = "automatic_fuel_dispenser"
	CardPaymentElementsCardDeclineProcessingCategoryBillPayment            CardPaymentElementsCardDeclineProcessingCategory = "bill_payment"
	CardPaymentElementsCardDeclineProcessingCategoryOriginalCredit         CardPaymentElementsCardDeclineProcessingCategory = "original_credit"
	CardPaymentElementsCardDeclineProcessingCategoryPurchase               CardPaymentElementsCardDeclineProcessingCategory = "purchase"
	CardPaymentElementsCardDeclineProcessingCategoryQuasiCash              CardPaymentElementsCardDeclineProcessingCategory = "quasi_cash"
	CardPaymentElementsCardDeclineProcessingCategoryRefund                 CardPaymentElementsCardDeclineProcessingCategory = "refund"
	CardPaymentElementsCardDeclineProcessingCategoryCashDisbursement       CardPaymentElementsCardDeclineProcessingCategory = "cash_disbursement"
	CardPaymentElementsCardDeclineProcessingCategoryCashDeposit            CardPaymentElementsCardDeclineProcessingCategory = "cash_deposit"
	CardPaymentElementsCardDeclineProcessingCategoryBalanceInquiry         CardPaymentElementsCardDeclineProcessingCategory = "balance_inquiry"
	CardPaymentElementsCardDeclineProcessingCategoryUnknown                CardPaymentElementsCardDeclineProcessingCategory = "unknown"
)

// IsKnown reports whether CardPaymentElementsCardDeclineProcessingCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardDeclineProcessingCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineProcessingCategoryAccountFunding, CardPaymentElementsCardDeclineProcessingCategoryAutomaticFuelDispenser, CardPaymentElementsCardDeclineProcessingCategoryBillPayment, CardPaymentElementsCardDeclineProcessingCategoryOriginalCredit, CardPaymentElementsCardDeclineProcessingCategoryPurchase, CardPaymentElementsCardDeclineProcessingCategoryQuasiCash, CardPaymentElementsCardDeclineProcessingCategoryRefund, CardPaymentElementsCardDeclineProcessingCategoryCashDisbursement, CardPaymentElementsCardDeclineProcessingCategoryCashDeposit, CardPaymentElementsCardDeclineProcessingCategoryBalanceInquiry, CardPaymentElementsCardDeclineProcessingCategoryUnknown:
		return true
	}
	return false
}

// CardPaymentElementsCardDeclineRealTimeDecisionReason this is present if a
// specific decline reason was given in the real-time
// decision.
type CardPaymentElementsCardDeclineRealTimeDecisionReason string

const (
	CardPaymentElementsCardDeclineRealTimeDecisionReasonInsufficientFunds       CardPaymentElementsCardDeclineRealTimeDecisionReason = "insufficient_funds"
	CardPaymentElementsCardDeclineRealTimeDecisionReasonTransactionNeverAllowed CardPaymentElementsCardDeclineRealTimeDecisionReason = "transaction_never_allowed"
	CardPaymentElementsCardDeclineRealTimeDecisionReasonExceedsApprovalLimit    CardPaymentElementsCardDeclineRealTimeDecisionReason = "exceeds_approval_limit"
	CardPaymentElementsCardDeclineRealTimeDecisionReasonCardTemporarilyDisabled CardPaymentElementsCardDeclineRealTimeDecisionReason = "card_temporarily_disabled"
	CardPaymentElementsCardDeclineRealTimeDecisionReasonSuspectedFraud          CardPaymentElementsCardDeclineRealTimeDecisionReason = "suspected_fraud"
	CardPaymentElementsCardDeclineRealTimeDecisionReasonOther                   CardPaymentElementsCardDeclineRealTimeDecisionReason = "other"
)

// IsKnown reports whether CardPaymentElementsCardDeclineRealTimeDecisionReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardDeclineRealTimeDecisionReason) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineRealTimeDecisionReasonInsufficientFunds, CardPaymentElementsCardDeclineRealTimeDecisionReasonTransactionNeverAllowed, CardPaymentElementsCardDeclineRealTimeDecisionReasonExceedsApprovalLimit, CardPaymentElementsCardDeclineRealTimeDecisionReasonCardTemporarilyDisabled, CardPaymentElementsCardDeclineRealTimeDecisionReasonSuspectedFraud, CardPaymentElementsCardDeclineRealTimeDecisionReasonOther:
		return true
	}
	return false
}

// CardPaymentElementsCardDeclineReason why the transaction was declined.
type CardPaymentElementsCardDeclineReason string

const (
	CardPaymentElementsCardDeclineReasonAccountClosed                CardPaymentElementsCardDeclineReason = "account_closed"
	CardPaymentElementsCardDeclineReasonCardNotActive                CardPaymentElementsCardDeclineReason = "card_not_active"
	CardPaymentElementsCardDeclineReasonCardCanceled                 CardPaymentElementsCardDeclineReason = "card_canceled"
	CardPaymentElementsCardDeclineReasonPhysicalCardNotActive        CardPaymentElementsCardDeclineReason = "physical_card_not_active"
	CardPaymentElementsCardDeclineReasonEntityNotActive              CardPaymentElementsCardDeclineReason = "entity_not_active"
	CardPaymentElementsCardDeclineReasonGroupLocked                  CardPaymentElementsCardDeclineReason = "group_locked"
	CardPaymentElementsCardDeclineReasonInsufficientFunds            CardPaymentElementsCardDeclineReason = "insufficient_funds"
	CardPaymentElementsCardDeclineReasonCvv2Mismatch                 CardPaymentElementsCardDeclineReason = "cvv2_mismatch"
	CardPaymentElementsCardDeclineReasonPinMismatch                  CardPaymentElementsCardDeclineReason = "pin_mismatch"
	CardPaymentElementsCardDeclineReasonCardExpirationMismatch       CardPaymentElementsCardDeclineReason = "card_expiration_mismatch"
	CardPaymentElementsCardDeclineReasonTransactionNotAllowed        CardPaymentElementsCardDeclineReason = "transaction_not_allowed"
	CardPaymentElementsCardDeclineReasonBreachesLimit                CardPaymentElementsCardDeclineReason = "breaches_limit"
	CardPaymentElementsCardDeclineReasonWebhookDeclined              CardPaymentElementsCardDeclineReason = "webhook_declined"
	CardPaymentElementsCardDeclineReasonWebhookTimedOut              CardPaymentElementsCardDeclineReason = "webhook_timed_out"
	CardPaymentElementsCardDeclineReasonDeclinedByStandInProcessing  CardPaymentElementsCardDeclineReason = "declined_by_stand_in_processing"
	CardPaymentElementsCardDeclineReasonInvalidPhysicalCard          CardPaymentElementsCardDeclineReason = "invalid_physical_card"
	CardPaymentElementsCardDeclineReasonMissingOriginalAuthorization CardPaymentElementsCardDeclineReason = "missing_original_authorization"
	CardPaymentElementsCardDeclineReasonInvalidCryptogram            CardPaymentElementsCardDeclineReason = "invalid_cryptogram"
	CardPaymentElementsCardDeclineReasonFailed3DSAuthentication      CardPaymentElementsCardDeclineReason = "failed_3ds_authentication"
	CardPaymentElementsCardDeclineReasonSuspectedCardTesting         CardPaymentElementsCardDeclineReason = "suspected_card_testing"
	CardPaymentElementsCardDeclineReasonSuspectedFraud               CardPaymentElementsCardDeclineReason = "suspected_fraud"
)

// IsKnown reports whether CardPaymentElementsCardDeclineReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardDeclineReason) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineReasonAccountClosed, CardPaymentElementsCardDeclineReasonCardNotActive, CardPaymentElementsCardDeclineReasonCardCanceled, CardPaymentElementsCardDeclineReasonPhysicalCardNotActive, CardPaymentElementsCardDeclineReasonEntityNotActive, CardPaymentElementsCardDeclineReasonGroupLocked, CardPaymentElementsCardDeclineReasonInsufficientFunds, CardPaymentElementsCardDeclineReasonCvv2Mismatch, CardPaymentElementsCardDeclineReasonPinMismatch, CardPaymentElementsCardDeclineReasonCardExpirationMismatch, CardPaymentElementsCardDeclineReasonTransactionNotAllowed, CardPaymentElementsCardDeclineReasonBreachesLimit, CardPaymentElementsCardDeclineReasonWebhookDeclined, CardPaymentElementsCardDeclineReasonWebhookTimedOut, CardPaymentElementsCardDeclineReasonDeclinedByStandInProcessing, CardPaymentElementsCardDeclineReasonInvalidPhysicalCard, CardPaymentElementsCardDeclineReasonMissingOriginalAuthorization, CardPaymentElementsCardDeclineReasonInvalidCryptogram, CardPaymentElementsCardDeclineReasonFailed3DSAuthentication, CardPaymentElementsCardDeclineReasonSuspectedCardTesting, CardPaymentElementsCardDeclineReasonSuspectedFraud:
		return true
	}
	return false
}

// CardPaymentElementsCardDeclineSchemeFeesCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardDeclineSchemeFeesCurrency string

const (
	CardPaymentElementsCardDeclineSchemeFeesCurrencyUsd CardPaymentElementsCardDeclineSchemeFeesCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardDeclineSchemeFeesCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardDeclineSchemeFeesCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardDeclineSchemeFeesCurrencyUsd
}

// CardPaymentElementsCardDeclineSchemeFeesFeeType the type of fee being
// assessed.
type CardPaymentElementsCardDeclineSchemeFeesFeeType string

const (
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardDeclineSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardDeclineSchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardDeclineSchemeFeesFeeType = "pulse_switch_fee"
)

// IsKnown reports whether CardPaymentElementsCardDeclineSchemeFeesFeeType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardDeclineSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardDeclineSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardDeclineSchemeFeesFeeTypePulseSwitchFee:
		return true
	}
	return false
}

// CardPaymentElementsCardDeclineVerificationCardVerificationCodeResult the
// result of verifying the Card Verification Code.
type CardPaymentElementsCardDeclineVerificationCardVerificationCodeResult string

const (
	CardPaymentElementsCardDeclineVerificationCardVerificationCodeResultNotChecked CardPaymentElementsCardDeclineVerificationCardVerificationCodeResult = "not_checked"
	CardPaymentElementsCardDeclineVerificationCardVerificationCodeResultMatch      CardPaymentElementsCardDeclineVerificationCardVerificationCodeResult = "match"
	CardPaymentElementsCardDeclineVerificationCardVerificationCodeResultNoMatch    CardPaymentElementsCardDeclineVerificationCardVerificationCodeResult = "no_match"
)

// IsKnown reports whether CardPaymentElementsCardDeclineVerificationCardVerificationCodeResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardDeclineVerificationCardVerificationCodeResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineVerificationCardVerificationCodeResultNotChecked, CardPaymentElementsCardDeclineVerificationCardVerificationCodeResultMatch, CardPaymentElementsCardDeclineVerificationCardVerificationCodeResultNoMatch:
		return true
	}
	return false
}

// CardPaymentElementsCardDeclineVerificationCardholderAddressResult the
// address verification result returned to the card network.
type CardPaymentElementsCardDeclineVerificationCardholderAddressResult string

const (
	CardPaymentElementsCardDeclineVerificationCardholderAddressResultNotChecked                       CardPaymentElementsCardDeclineVerificationCardholderAddressResult = "not_checked"
	CardPaymentElementsCardDeclineVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    CardPaymentElementsCardDeclineVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	CardPaymentElementsCardDeclineVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    CardPaymentElementsCardDeclineVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	CardPaymentElementsCardDeclineVerificationCardholderAddressResultMatch                            CardPaymentElementsCardDeclineVerificationCardholderAddressResult = "match"
	CardPaymentElementsCardDeclineVerificationCardholderAddressResultNoMatch                          CardPaymentElementsCardDeclineVerificationCardholderAddressResult = "no_match"
	CardPaymentElementsCardDeclineVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked CardPaymentElementsCardDeclineVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

// IsKnown reports whether CardPaymentElementsCardDeclineVerificationCardholderAddressResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardDeclineVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardDeclineVerificationCardholderAddressResultNotChecked, CardPaymentElementsCardDeclineVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, CardPaymentElementsCardDeclineVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, CardPaymentElementsCardDeclineVerificationCardholderAddressResultMatch, CardPaymentElementsCardDeclineVerificationCardholderAddressResultNoMatch, CardPaymentElementsCardDeclineVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// CardPaymentElementsCardFinancialActioner whether this financial was approved
// by Increase, the card network through
// stand-in processing, or the user through a real-time decision.
type CardPaymentElementsCardFinancialActioner string

const (
	CardPaymentElementsCardFinancialActionerUser     CardPaymentElementsCardFinancialActioner = "user"
	CardPaymentElementsCardFinancialActionerIncrease CardPaymentElementsCardFinancialActioner = "increase"
	CardPaymentElementsCardFinancialActionerNetwork  CardPaymentElementsCardFinancialActioner = "network"
)

// IsKnown reports whether CardPaymentElementsCardFinancialActioner is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardFinancialActioner) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialActionerUser, CardPaymentElementsCardFinancialActionerIncrease, CardPaymentElementsCardFinancialActionerNetwork:
		return true
	}
	return false
}

// CardPaymentElementsCardFinancialCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's currency.
type CardPaymentElementsCardFinancialCurrency string

const (
	CardPaymentElementsCardFinancialCurrencyUsd CardPaymentElementsCardFinancialCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardFinancialCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardFinancialCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardFinancialCurrencyUsd
}

// CardPaymentElementsCardFinancialDirection the direction describes the
// direction the funds will move, either from the
// cardholder to the merchant or from the merchant to the cardholder.
type CardPaymentElementsCardFinancialDirection string

const (
	CardPaymentElementsCardFinancialDirectionSettlement CardPaymentElementsCardFinancialDirection = "settlement"
	CardPaymentElementsCardFinancialDirectionRefund     CardPaymentElementsCardFinancialDirection = "refund"
)

// IsKnown reports whether CardPaymentElementsCardFinancialDirection is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardFinancialDirection) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialDirectionSettlement, CardPaymentElementsCardFinancialDirectionRefund:
		return true
	}
	return false
}

// CardPaymentElementsCardFinancialNetworkDetailsCategory the payment network
// used to process this card authorization.
type CardPaymentElementsCardFinancialNetworkDetailsCategory string

const (
	CardPaymentElementsCardFinancialNetworkDetailsCategoryVisa  CardPaymentElementsCardFinancialNetworkDetailsCategory = "visa"
	CardPaymentElementsCardFinancialNetworkDetailsCategoryPulse CardPaymentElementsCardFinancialNetworkDetailsCategory = "pulse"
)

// IsKnown reports whether CardPaymentElementsCardFinancialNetworkDetailsCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardFinancialNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialNetworkDetailsCategoryVisa, CardPaymentElementsCardFinancialNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator for
// electronic commerce transactions, this identifies the level of security used
// in obtaining the customer's payment credential. For mail or telephone order
// transactions, identifies the type of mail or telephone order.
type CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator string

const (
	CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder                                          CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "mail_phone_order"
	CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorRecurring                                               CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "recurring"
	CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorInstallment                                             CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "installment"
	CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder                                   CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "unknown_mail_phone_order"
	CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce                                CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "secure_electronic_commerce"
	CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction_at_3ds_capable_merchant"
	CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction                     CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction"
	CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction                                    CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "non_secure_transaction"
)

// IsKnown reports whether CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder, CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorRecurring, CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorInstallment, CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder, CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce, CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant, CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction, CardPaymentElementsCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction:
		return true
	}
	return false
}

// CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode the
// method used to enter the cardholder's primary account number and card
// expiration date.
type CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode string

const (
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeUnknown                    CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "unknown"
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeManual                     CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "manual"
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv        CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe_no_cvv"
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeOpticalCode                CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "optical_code"
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard      CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card"
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeContactless                CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "contactless"
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile           CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "credential_on_file"
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe             CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe"
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe  CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "contactless_magnetic_stripe"
	CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card_no_cvv"
)

// IsKnown reports whether CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryMode) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeUnknown, CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeManual, CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv, CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeOpticalCode, CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard, CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeContactless, CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile, CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe, CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe, CardPaymentElementsCardFinancialNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv:
		return true
	}
	return false
}

// CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason only
// present when `actioner: network`. Describes why a card authorization was
// approved or declined by Visa through stand-in processing.
type CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason string

const (
	CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonIssuerError                                              CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason = "issuer_error"
	CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard                                      CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason = "invalid_physical_card"
	CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram                                        CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason = "invalid_cryptogram"
	CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue         CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason = "invalid_cardholder_authentication_verification_value"
	CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonInternalVisaError                                        CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason = "internal_visa_error"
	CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason = "merchant_transaction_advisory_service_authentication_required"
	CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock                      CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason = "payment_fraud_disruption_acquirer_block"
	CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonOther                                                    CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason = "other"
)

// IsKnown reports whether CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReason) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonIssuerError, CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard, CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram, CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue, CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonInternalVisaError, CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired, CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock, CardPaymentElementsCardFinancialNetworkDetailsVisaStandInProcessingReasonOther:
		return true
	}
	return false
}

// CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability the
// capability of the terminal being used to read the card. Shows whether a
// terminal can e.g., accept chip cards or if it only supports magnetic stripe
// reads. This reflects the highest capability of the terminal — for example, a
// terminal that supports both chip and magnetic stripe will be identified as
// chip-capable.
type CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability string

const (
	CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityUnknown                     CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability = "unknown"
	CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed             CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability = "terminal_not_used"
	CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe              CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability = "magnetic_stripe"
	CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityBarcode                     CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability = "barcode"
	CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability = "optical_character_recognition"
	CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless           CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability = "chip_or_contactless"
	CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly             CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability = "contactless_only"
	CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityNoCapability                CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability = "no_capability"
)

// IsKnown reports whether CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapability) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityUnknown, CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed, CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe, CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityBarcode, CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition, CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless, CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly, CardPaymentElementsCardFinancialNetworkDetailsVisaTerminalEntryCapabilityNoCapability:
		return true
	}
	return false
}

// CardPaymentElementsCardFinancialProcessingCategory the processing category
// describes the intent behind the financial, such as
// whether it was used for bill payments or an automatic fuel dispenser.
type CardPaymentElementsCardFinancialProcessingCategory string

const (
	CardPaymentElementsCardFinancialProcessingCategoryAccountFunding         CardPaymentElementsCardFinancialProcessingCategory = "account_funding"
	CardPaymentElementsCardFinancialProcessingCategoryAutomaticFuelDispenser CardPaymentElementsCardFinancialProcessingCategory = "automatic_fuel_dispenser"
	CardPaymentElementsCardFinancialProcessingCategoryBillPayment            CardPaymentElementsCardFinancialProcessingCategory = "bill_payment"
	CardPaymentElementsCardFinancialProcessingCategoryOriginalCredit         CardPaymentElementsCardFinancialProcessingCategory = "original_credit"
	CardPaymentElementsCardFinancialProcessingCategoryPurchase               CardPaymentElementsCardFinancialProcessingCategory = "purchase"
	CardPaymentElementsCardFinancialProcessingCategoryQuasiCash              CardPaymentElementsCardFinancialProcessingCategory = "quasi_cash"
	CardPaymentElementsCardFinancialProcessingCategoryRefund                 CardPaymentElementsCardFinancialProcessingCategory = "refund"
	CardPaymentElementsCardFinancialProcessingCategoryCashDisbursement       CardPaymentElementsCardFinancialProcessingCategory = "cash_disbursement"
	CardPaymentElementsCardFinancialProcessingCategoryCashDeposit            CardPaymentElementsCardFinancialProcessingCategory = "cash_deposit"
	CardPaymentElementsCardFinancialProcessingCategoryBalanceInquiry         CardPaymentElementsCardFinancialProcessingCategory = "balance_inquiry"
	CardPaymentElementsCardFinancialProcessingCategoryUnknown                CardPaymentElementsCardFinancialProcessingCategory = "unknown"
)

// IsKnown reports whether CardPaymentElementsCardFinancialProcessingCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardFinancialProcessingCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialProcessingCategoryAccountFunding, CardPaymentElementsCardFinancialProcessingCategoryAutomaticFuelDispenser, CardPaymentElementsCardFinancialProcessingCategoryBillPayment, CardPaymentElementsCardFinancialProcessingCategoryOriginalCredit, CardPaymentElementsCardFinancialProcessingCategoryPurchase, CardPaymentElementsCardFinancialProcessingCategoryQuasiCash, CardPaymentElementsCardFinancialProcessingCategoryRefund, CardPaymentElementsCardFinancialProcessingCategoryCashDisbursement, CardPaymentElementsCardFinancialProcessingCategoryCashDeposit, CardPaymentElementsCardFinancialProcessingCategoryBalanceInquiry, CardPaymentElementsCardFinancialProcessingCategoryUnknown:
		return true
	}
	return false
}

// CardPaymentElementsCardFinancialSchemeFeesCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardFinancialSchemeFeesCurrency string

const (
	CardPaymentElementsCardFinancialSchemeFeesCurrencyUsd CardPaymentElementsCardFinancialSchemeFeesCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardFinancialSchemeFeesCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardFinancialSchemeFeesCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardFinancialSchemeFeesCurrencyUsd
}

// CardPaymentElementsCardFinancialSchemeFeesFeeType the type of fee being
// assessed.
type CardPaymentElementsCardFinancialSchemeFeesFeeType string

const (
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardFinancialSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardFinancialSchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardFinancialSchemeFeesFeeType = "pulse_switch_fee"
)

// IsKnown reports whether CardPaymentElementsCardFinancialSchemeFeesFeeType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardFinancialSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardFinancialSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardFinancialSchemeFeesFeeTypePulseSwitchFee:
		return true
	}
	return false
}

// CardPaymentElementsCardFinancialType A constant representing the object's
// type. For this resource it will always be
// `card_financial`.
type CardPaymentElementsCardFinancialType string

const (
	CardPaymentElementsCardFinancialTypeCardFinancial CardPaymentElementsCardFinancialType = "card_financial"
)

// IsKnown reports whether CardPaymentElementsCardFinancialType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardFinancialType) IsKnown() bool {
	return r == CardPaymentElementsCardFinancialTypeCardFinancial
}

// CardPaymentElementsCardFinancialVerificationCardVerificationCodeResult the
// result of verifying the Card Verification Code.
type CardPaymentElementsCardFinancialVerificationCardVerificationCodeResult string

const (
	CardPaymentElementsCardFinancialVerificationCardVerificationCodeResultNotChecked CardPaymentElementsCardFinancialVerificationCardVerificationCodeResult = "not_checked"
	CardPaymentElementsCardFinancialVerificationCardVerificationCodeResultMatch      CardPaymentElementsCardFinancialVerificationCardVerificationCodeResult = "match"
	CardPaymentElementsCardFinancialVerificationCardVerificationCodeResultNoMatch    CardPaymentElementsCardFinancialVerificationCardVerificationCodeResult = "no_match"
)

// IsKnown reports whether CardPaymentElementsCardFinancialVerificationCardVerificationCodeResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardFinancialVerificationCardVerificationCodeResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialVerificationCardVerificationCodeResultNotChecked, CardPaymentElementsCardFinancialVerificationCardVerificationCodeResultMatch, CardPaymentElementsCardFinancialVerificationCardVerificationCodeResultNoMatch:
		return true
	}
	return false
}

// CardPaymentElementsCardFinancialVerificationCardholderAddressResult the
// address verification result returned to the card network.
type CardPaymentElementsCardFinancialVerificationCardholderAddressResult string

const (
	CardPaymentElementsCardFinancialVerificationCardholderAddressResultNotChecked                       CardPaymentElementsCardFinancialVerificationCardholderAddressResult = "not_checked"
	CardPaymentElementsCardFinancialVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    CardPaymentElementsCardFinancialVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	CardPaymentElementsCardFinancialVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    CardPaymentElementsCardFinancialVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	CardPaymentElementsCardFinancialVerificationCardholderAddressResultMatch                            CardPaymentElementsCardFinancialVerificationCardholderAddressResult = "match"
	CardPaymentElementsCardFinancialVerificationCardholderAddressResultNoMatch                          CardPaymentElementsCardFinancialVerificationCardholderAddressResult = "no_match"
	CardPaymentElementsCardFinancialVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked CardPaymentElementsCardFinancialVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

// IsKnown reports whether CardPaymentElementsCardFinancialVerificationCardholderAddressResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardFinancialVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFinancialVerificationCardholderAddressResultNotChecked, CardPaymentElementsCardFinancialVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, CardPaymentElementsCardFinancialVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, CardPaymentElementsCardFinancialVerificationCardholderAddressResultMatch, CardPaymentElementsCardFinancialVerificationCardholderAddressResultNoMatch, CardPaymentElementsCardFinancialVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// CardPaymentElementsCardFuelConfirmationCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the increment's
// currency.
type CardPaymentElementsCardFuelConfirmationCurrency string

const (
	CardPaymentElementsCardFuelConfirmationCurrencyUsd CardPaymentElementsCardFuelConfirmationCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardFuelConfirmationCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardFuelConfirmationCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardFuelConfirmationCurrencyUsd
}

// CardPaymentElementsCardFuelConfirmationNetwork the card network used to
// process this card authorization.
type CardPaymentElementsCardFuelConfirmationNetwork string

const (
	CardPaymentElementsCardFuelConfirmationNetworkVisa  CardPaymentElementsCardFuelConfirmationNetwork = "visa"
	CardPaymentElementsCardFuelConfirmationNetworkPulse CardPaymentElementsCardFuelConfirmationNetwork = "pulse"
)

// IsKnown reports whether CardPaymentElementsCardFuelConfirmationNetwork is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardFuelConfirmationNetwork) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFuelConfirmationNetworkVisa, CardPaymentElementsCardFuelConfirmationNetworkPulse:
		return true
	}
	return false
}

// CardPaymentElementsCardFuelConfirmationSchemeFeesCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardFuelConfirmationSchemeFeesCurrency string

const (
	CardPaymentElementsCardFuelConfirmationSchemeFeesCurrencyUsd CardPaymentElementsCardFuelConfirmationSchemeFeesCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardFuelConfirmationSchemeFeesCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardFuelConfirmationSchemeFeesCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardFuelConfirmationSchemeFeesCurrencyUsd
}

// CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType the type of fee
// being assessed.
type CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType string

const (
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType = "pulse_switch_fee"
)

// IsKnown reports whether CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardFuelConfirmationSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardFuelConfirmationSchemeFeesFeeTypePulseSwitchFee:
		return true
	}
	return false
}

// CardPaymentElementsCardFuelConfirmationType A constant representing the
// object's type. For this resource it will always be
// `card_fuel_confirmation`.
type CardPaymentElementsCardFuelConfirmationType string

const (
	CardPaymentElementsCardFuelConfirmationTypeCardFuelConfirmation CardPaymentElementsCardFuelConfirmationType = "card_fuel_confirmation"
)

// IsKnown reports whether CardPaymentElementsCardFuelConfirmationType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardFuelConfirmationType) IsKnown() bool {
	return r == CardPaymentElementsCardFuelConfirmationTypeCardFuelConfirmation
}

// CardPaymentElementsCardIncrementActioner whether this authorization was
// approved by Increase, the card network through
// stand-in processing, or the user through a real-time decision.
type CardPaymentElementsCardIncrementActioner string

const (
	CardPaymentElementsCardIncrementActionerUser     CardPaymentElementsCardIncrementActioner = "user"
	CardPaymentElementsCardIncrementActionerIncrease CardPaymentElementsCardIncrementActioner = "increase"
	CardPaymentElementsCardIncrementActionerNetwork  CardPaymentElementsCardIncrementActioner = "network"
)

// IsKnown reports whether CardPaymentElementsCardIncrementActioner is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardIncrementActioner) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardIncrementActionerUser, CardPaymentElementsCardIncrementActionerIncrease, CardPaymentElementsCardIncrementActionerNetwork:
		return true
	}
	return false
}

// CardPaymentElementsCardIncrementCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the increment's
// currency.
type CardPaymentElementsCardIncrementCurrency string

const (
	CardPaymentElementsCardIncrementCurrencyUsd CardPaymentElementsCardIncrementCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardIncrementCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardIncrementCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardIncrementCurrencyUsd
}

// CardPaymentElementsCardIncrementNetwork the card network used to process
// this card authorization.
type CardPaymentElementsCardIncrementNetwork string

const (
	CardPaymentElementsCardIncrementNetworkVisa  CardPaymentElementsCardIncrementNetwork = "visa"
	CardPaymentElementsCardIncrementNetworkPulse CardPaymentElementsCardIncrementNetwork = "pulse"
)

// IsKnown reports whether CardPaymentElementsCardIncrementNetwork is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardIncrementNetwork) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardIncrementNetworkVisa, CardPaymentElementsCardIncrementNetworkPulse:
		return true
	}
	return false
}

// CardPaymentElementsCardIncrementSchemeFeesCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardIncrementSchemeFeesCurrency string

const (
	CardPaymentElementsCardIncrementSchemeFeesCurrencyUsd CardPaymentElementsCardIncrementSchemeFeesCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardIncrementSchemeFeesCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardIncrementSchemeFeesCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardIncrementSchemeFeesCurrencyUsd
}

// CardPaymentElementsCardIncrementSchemeFeesFeeType the type of fee being
// assessed.
type CardPaymentElementsCardIncrementSchemeFeesFeeType string

const (
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardIncrementSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardIncrementSchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardIncrementSchemeFeesFeeType = "pulse_switch_fee"
)

// IsKnown reports whether CardPaymentElementsCardIncrementSchemeFeesFeeType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardIncrementSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardIncrementSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardIncrementSchemeFeesFeeTypePulseSwitchFee:
		return true
	}
	return false
}

// CardPaymentElementsCardIncrementType A constant representing the object's
// type. For this resource it will always be
// `card_increment`.
type CardPaymentElementsCardIncrementType string

const (
	CardPaymentElementsCardIncrementTypeCardIncrement CardPaymentElementsCardIncrementType = "card_increment"
)

// IsKnown reports whether CardPaymentElementsCardIncrementType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardIncrementType) IsKnown() bool {
	return r == CardPaymentElementsCardIncrementTypeCardIncrement
}

// CardPaymentElementsCardRefundCashbackCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the cashback.
type CardPaymentElementsCardRefundCashbackCurrency string

const (
	CardPaymentElementsCardRefundCashbackCurrencyUsd CardPaymentElementsCardRefundCashbackCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardRefundCashbackCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardRefundCashbackCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardRefundCashbackCurrencyUsd
}

// CardPaymentElementsCardRefundCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's settlement currency.
type CardPaymentElementsCardRefundCurrency string

const (
	CardPaymentElementsCardRefundCurrencyUsd CardPaymentElementsCardRefundCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardRefundCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardRefundCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardRefundCurrencyUsd
}

// CardPaymentElementsCardRefundInterchangeCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the interchange
// reimbursement.
type CardPaymentElementsCardRefundInterchangeCurrency string

const (
	CardPaymentElementsCardRefundInterchangeCurrencyUsd CardPaymentElementsCardRefundInterchangeCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardRefundInterchangeCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardRefundInterchangeCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardRefundInterchangeCurrencyUsd
}

// CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges additional
// charges (gas, late fee, etc.) being billed.
type CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges string

const (
	CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesNoExtraCharge    CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges = "no_extra_charge"
	CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesGas              CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges = "gas"
	CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesExtraMileage     CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges = "extra_mileage"
	CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesLateReturn       CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges = "late_return"
	CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesOneWayServiceFee CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges = "one_way_service_fee"
	CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesParkingViolation CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges = "parking_violation"
)

// IsKnown reports whether CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraCharges) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesNoExtraCharge, CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesGas, CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesExtraMileage, CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesLateReturn, CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesOneWayServiceFee, CardPaymentElementsCardRefundPurchaseDetailsCarRentalExtraChargesParkingViolation:
		return true
	}
	return false
}

// CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicator an
// indicator that the cardholder is being billed for a reserved vehicle that
// was
// not actually rented (that is, a "no-show" charge).
type CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicator string

const (
	CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicatorNotApplicable               CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicator = "not_applicable"
	CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicatorNoShowForSpecializedVehicle CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicator = "no_show_for_specialized_vehicle"
)

// IsKnown reports whether CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicatorNotApplicable, CardPaymentElementsCardRefundPurchaseDetailsCarRentalNoShowIndicatorNoShowForSpecializedVehicle:
		return true
	}
	return false
}

// CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges additional
// charges (phone, late check-out, etc.) being billed.
type CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges string

const (
	CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesNoExtraCharge CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges = "no_extra_charge"
	CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesRestaurant    CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges = "restaurant"
	CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesGiftShop      CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges = "gift_shop"
	CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesMiniBar       CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges = "mini_bar"
	CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesTelephone     CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges = "telephone"
	CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesOther         CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges = "other"
	CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesLaundry       CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges = "laundry"
)

// IsKnown reports whether CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraCharges) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesNoExtraCharge, CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesRestaurant, CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesGiftShop, CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesMiniBar, CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesTelephone, CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesOther, CardPaymentElementsCardRefundPurchaseDetailsLodgingExtraChargesLaundry:
		return true
	}
	return false
}

// CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicator indicator
// that the cardholder is being billed for a reserved room that was not
// actually used.
type CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicator string

const (
	CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicatorNotApplicable CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicator = "not_applicable"
	CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicatorNoShow        CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicator = "no_show"
)

// IsKnown reports whether CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicatorNotApplicable, CardPaymentElementsCardRefundPurchaseDetailsLodgingNoShowIndicatorNoShow:
		return true
	}
	return false
}

// CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormat the
// format of the purchase identifier.
type CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormat string

const (
	CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatFreeText              CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormat = "free_text"
	CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatOrderNumber           CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormat = "order_number"
	CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatRentalAgreementNumber CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormat = "rental_agreement_number"
	CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatHotelFolioNumber      CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormat = "hotel_folio_number"
	CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatInvoiceNumber         CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormat = "invoice_number"
)

// IsKnown reports whether CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormat is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormat) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatFreeText, CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatOrderNumber, CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatRentalAgreementNumber, CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatHotelFolioNumber, CardPaymentElementsCardRefundPurchaseDetailsPurchaseIdentifierFormatInvoiceNumber:
		return true
	}
	return false
}

// CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator indicates
// the reason for a credit to the cardholder.
type CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator string

const (
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorNoCredit                                                        CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator = "no_credit"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation                 CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator = "passenger_transport_ancillary_purchase_cancellation"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator = "airline_ticket_and_passenger_transport_ancillary_purchase_cancellation"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorOther                                                           CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator = "other"
)

// IsKnown reports whether CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorNoCredit, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorOther:
		return true
	}
	return false
}

// CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory category
// of the ancillary service.
type CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory string

const (
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryNone                  CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "none"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryBundledService        CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "bundled_service"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryBaggageFee            CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "baggage_fee"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryChangeFee             CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "change_fee"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryCargo                 CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "cargo"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryCarbonOffset          CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "carbon_offset"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryFrequentFlyer         CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "frequent_flyer"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryGiftCard              CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "gift_card"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryGroundTransport       CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "ground_transport"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryInFlightEntertainment CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "in_flight_entertainment"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryLounge                CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "lounge"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryMedical               CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "medical"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryMealBeverage          CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "meal_beverage"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryOther                 CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "other"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryPassengerAssistFee    CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "passenger_assist_fee"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryPets                  CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "pets"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategorySeatFees              CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "seat_fees"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryStandby               CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "standby"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryServiceFee            CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "service_fee"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryStore                 CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "store"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryTravelService         CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "travel_service"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryUnaccompaniedTravel   CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "unaccompanied_travel"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryUpgrades              CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "upgrades"
	CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryWifi                  CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "wifi"
)

// IsKnown reports whether CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryNone, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryBundledService, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryBaggageFee, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryChangeFee, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryCargo, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryCarbonOffset, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryFrequentFlyer, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryGiftCard, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryGroundTransport, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryInFlightEntertainment, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryLounge, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryMedical, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryMealBeverage, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryOther, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryPassengerAssistFee, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryPets, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategorySeatFees, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryStandby, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryServiceFee, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryStore, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryTravelService, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryUnaccompaniedTravel, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryUpgrades, CardPaymentElementsCardRefundPurchaseDetailsTravelAncillaryServicesCategoryWifi:
		return true
	}
	return false
}

// CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator indicates
// the reason for a credit to the cardholder.
type CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator string

const (
	CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorNoCredit                                                        CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator = "no_credit"
	CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation                 CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator = "passenger_transport_ancillary_purchase_cancellation"
	CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator = "airline_ticket_and_passenger_transport_ancillary_purchase_cancellation"
	CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketCancellation                                       CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator = "airline_ticket_cancellation"
	CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorOther                                                           CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator = "other"
	CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorPartialRefundOfAirlineTicket                                    CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator = "partial_refund_of_airline_ticket"
)

// IsKnown reports whether CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorNoCredit, CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation, CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation, CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketCancellation, CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorOther, CardPaymentElementsCardRefundPurchaseDetailsTravelCreditReasonIndicatorPartialRefundOfAirlineTicket:
		return true
	}
	return false
}

// CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicator indicates
// whether this ticket is non-refundable.
type CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicator string

const (
	CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicatorNoRestrictions                CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicator = "no_restrictions"
	CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicatorRestrictedNonRefundableTicket CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicator = "restricted_non_refundable_ticket"
)

// IsKnown reports whether CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicatorNoRestrictions, CardPaymentElementsCardRefundPurchaseDetailsTravelRestrictedTicketIndicatorRestrictedNonRefundableTicket:
		return true
	}
	return false
}

// CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicator indicates
// why a ticket was changed.
type CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicator string

const (
	CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicatorNone                   CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicator = "none"
	CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicatorChangeToExistingTicket CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicator = "change_to_existing_ticket"
	CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicatorNewTicket              CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicator = "new_ticket"
)

// IsKnown reports whether CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicatorNone, CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicatorChangeToExistingTicket, CardPaymentElementsCardRefundPurchaseDetailsTravelTicketChangeIndicatorNewTicket:
		return true
	}
	return false
}

// CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCode indicates
// whether a stopover is allowed on this ticket.
type CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCode string

const (
	CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCodeNone               CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCode = "none"
	CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCodeStopOverAllowed    CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCode = "stop_over_allowed"
	CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCodeStopOverNotAllowed CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCode = "stop_over_not_allowed"
)

// IsKnown reports whether CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCode) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCodeNone, CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCodeStopOverAllowed, CardPaymentElementsCardRefundPurchaseDetailsTravelTripLegsStopOverCodeStopOverNotAllowed:
		return true
	}
	return false
}

// CardPaymentElementsCardRefundSchemeFeesCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardRefundSchemeFeesCurrency string

const (
	CardPaymentElementsCardRefundSchemeFeesCurrencyUsd CardPaymentElementsCardRefundSchemeFeesCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardRefundSchemeFeesCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardRefundSchemeFeesCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardRefundSchemeFeesCurrencyUsd
}

// CardPaymentElementsCardRefundSchemeFeesFeeType the type of fee being
// assessed.
type CardPaymentElementsCardRefundSchemeFeesFeeType string

const (
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardRefundSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardRefundSchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardRefundSchemeFeesFeeType = "pulse_switch_fee"
)

// IsKnown reports whether CardPaymentElementsCardRefundSchemeFeesFeeType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardRefundSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardRefundSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardRefundSchemeFeesFeeTypePulseSwitchFee:
		return true
	}
	return false
}

// CardPaymentElementsCardRefundType A constant representing the object's type.
// For this resource it will always be
// `card_refund`.
type CardPaymentElementsCardRefundType string

const (
	CardPaymentElementsCardRefundTypeCardRefund CardPaymentElementsCardRefundType = "card_refund"
)

// IsKnown reports whether CardPaymentElementsCardRefundType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardRefundType) IsKnown() bool {
	return r == CardPaymentElementsCardRefundTypeCardRefund
}

// CardPaymentElementsCardReversalCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the reversal's
// currency.
type CardPaymentElementsCardReversalCurrency string

const (
	CardPaymentElementsCardReversalCurrencyUsd CardPaymentElementsCardReversalCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardReversalCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardReversalCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardReversalCurrencyUsd
}

// CardPaymentElementsCardReversalNetwork the card network used to process this
// card authorization.
type CardPaymentElementsCardReversalNetwork string

const (
	CardPaymentElementsCardReversalNetworkVisa  CardPaymentElementsCardReversalNetwork = "visa"
	CardPaymentElementsCardReversalNetworkPulse CardPaymentElementsCardReversalNetwork = "pulse"
)

// IsKnown reports whether CardPaymentElementsCardReversalNetwork is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardReversalNetwork) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardReversalNetworkVisa, CardPaymentElementsCardReversalNetworkPulse:
		return true
	}
	return false
}

// CardPaymentElementsCardReversalReversalReason why this reversal was
// initiated.
type CardPaymentElementsCardReversalReversalReason string

const (
	CardPaymentElementsCardReversalReversalReasonReversedByCustomer          CardPaymentElementsCardReversalReversalReason = "reversed_by_customer"
	CardPaymentElementsCardReversalReversalReasonReversedByNetworkOrAcquirer CardPaymentElementsCardReversalReversalReason = "reversed_by_network_or_acquirer"
	CardPaymentElementsCardReversalReversalReasonReversedByPointOfSale       CardPaymentElementsCardReversalReversalReason = "reversed_by_point_of_sale"
	CardPaymentElementsCardReversalReversalReasonPartialReversal             CardPaymentElementsCardReversalReversalReason = "partial_reversal"
)

// IsKnown reports whether CardPaymentElementsCardReversalReversalReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardReversalReversalReason) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardReversalReversalReasonReversedByCustomer, CardPaymentElementsCardReversalReversalReasonReversedByNetworkOrAcquirer, CardPaymentElementsCardReversalReversalReasonReversedByPointOfSale, CardPaymentElementsCardReversalReversalReasonPartialReversal:
		return true
	}
	return false
}

// CardPaymentElementsCardReversalSchemeFeesCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardReversalSchemeFeesCurrency string

const (
	CardPaymentElementsCardReversalSchemeFeesCurrencyUsd CardPaymentElementsCardReversalSchemeFeesCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardReversalSchemeFeesCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardReversalSchemeFeesCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardReversalSchemeFeesCurrencyUsd
}

// CardPaymentElementsCardReversalSchemeFeesFeeType the type of fee being
// assessed.
type CardPaymentElementsCardReversalSchemeFeesFeeType string

const (
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardReversalSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardReversalSchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardReversalSchemeFeesFeeType = "pulse_switch_fee"
)

// IsKnown reports whether CardPaymentElementsCardReversalSchemeFeesFeeType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardReversalSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardReversalSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardReversalSchemeFeesFeeTypePulseSwitchFee:
		return true
	}
	return false
}

// CardPaymentElementsCardReversalType A constant representing the object's
// type. For this resource it will always be
// `card_reversal`.
type CardPaymentElementsCardReversalType string

const (
	CardPaymentElementsCardReversalTypeCardReversal CardPaymentElementsCardReversalType = "card_reversal"
)

// IsKnown reports whether CardPaymentElementsCardReversalType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardReversalType) IsKnown() bool {
	return r == CardPaymentElementsCardReversalTypeCardReversal
}

// CardPaymentElementsCardSettlementCashbackCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the cashback.
type CardPaymentElementsCardSettlementCashbackCurrency string

const (
	CardPaymentElementsCardSettlementCashbackCurrencyUsd CardPaymentElementsCardSettlementCashbackCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardSettlementCashbackCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardSettlementCashbackCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardSettlementCashbackCurrencyUsd
}

// CardPaymentElementsCardSettlementCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's settlement currency.
type CardPaymentElementsCardSettlementCurrency string

const (
	CardPaymentElementsCardSettlementCurrencyUsd CardPaymentElementsCardSettlementCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardSettlementCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardSettlementCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardSettlementCurrencyUsd
}

// CardPaymentElementsCardSettlementInterchangeCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the interchange
// reimbursement.
type CardPaymentElementsCardSettlementInterchangeCurrency string

const (
	CardPaymentElementsCardSettlementInterchangeCurrencyUsd CardPaymentElementsCardSettlementInterchangeCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardSettlementInterchangeCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardSettlementInterchangeCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardSettlementInterchangeCurrencyUsd
}

// CardPaymentElementsCardSettlementNetwork the card network on which this
// transaction was processed.
type CardPaymentElementsCardSettlementNetwork string

const (
	CardPaymentElementsCardSettlementNetworkVisa  CardPaymentElementsCardSettlementNetwork = "visa"
	CardPaymentElementsCardSettlementNetworkPulse CardPaymentElementsCardSettlementNetwork = "pulse"
)

// IsKnown reports whether CardPaymentElementsCardSettlementNetwork is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardSettlementNetwork) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementNetworkVisa, CardPaymentElementsCardSettlementNetworkPulse:
		return true
	}
	return false
}

// CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges additional
// charges (gas, late fee, etc.) being billed.
type CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesNoExtraCharge    CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges = "no_extra_charge"
	CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesGas              CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges = "gas"
	CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesExtraMileage     CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges = "extra_mileage"
	CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesLateReturn       CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges = "late_return"
	CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesOneWayServiceFee CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges = "one_way_service_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesParkingViolation CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges = "parking_violation"
)

// IsKnown reports whether CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraCharges) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesNoExtraCharge, CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesGas, CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesExtraMileage, CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesLateReturn, CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesOneWayServiceFee, CardPaymentElementsCardSettlementPurchaseDetailsCarRentalExtraChargesParkingViolation:
		return true
	}
	return false
}

// CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicator an
// indicator that the cardholder is being billed for a reserved vehicle that
// was
// not actually rented (that is, a "no-show" charge).
type CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicator string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicatorNotApplicable               CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicator = "not_applicable"
	CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicatorNoShowForSpecializedVehicle CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicator = "no_show_for_specialized_vehicle"
)

// IsKnown reports whether CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicatorNotApplicable, CardPaymentElementsCardSettlementPurchaseDetailsCarRentalNoShowIndicatorNoShowForSpecializedVehicle:
		return true
	}
	return false
}

// CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges additional
// charges (phone, late check-out, etc.) being billed.
type CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesNoExtraCharge CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges = "no_extra_charge"
	CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesRestaurant    CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges = "restaurant"
	CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesGiftShop      CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges = "gift_shop"
	CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesMiniBar       CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges = "mini_bar"
	CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesTelephone     CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges = "telephone"
	CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesOther         CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges = "other"
	CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesLaundry       CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges = "laundry"
)

// IsKnown reports whether CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraCharges) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesNoExtraCharge, CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesRestaurant, CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesGiftShop, CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesMiniBar, CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesTelephone, CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesOther, CardPaymentElementsCardSettlementPurchaseDetailsLodgingExtraChargesLaundry:
		return true
	}
	return false
}

// CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicator indicator
// that the cardholder is being billed for a reserved room that was not
// actually used.
type CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicator string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicatorNotApplicable CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicator = "not_applicable"
	CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicatorNoShow        CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicator = "no_show"
)

// IsKnown reports whether CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicatorNotApplicable, CardPaymentElementsCardSettlementPurchaseDetailsLodgingNoShowIndicatorNoShow:
		return true
	}
	return false
}

// CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormat the
// format of the purchase identifier.
type CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormat string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatFreeText              CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "free_text"
	CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatOrderNumber           CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "order_number"
	CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatRentalAgreementNumber CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "rental_agreement_number"
	CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatHotelFolioNumber      CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "hotel_folio_number"
	CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatInvoiceNumber         CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "invoice_number"
)

// IsKnown reports whether CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormat is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormat) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatFreeText, CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatOrderNumber, CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatRentalAgreementNumber, CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatHotelFolioNumber, CardPaymentElementsCardSettlementPurchaseDetailsPurchaseIdentifierFormatInvoiceNumber:
		return true
	}
	return false
}

// CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator indicates
// the reason for a credit to the cardholder.
type CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorNoCredit                                                        CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator = "no_credit"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation                 CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator = "passenger_transport_ancillary_purchase_cancellation"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator = "airline_ticket_and_passenger_transport_ancillary_purchase_cancellation"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorOther                                                           CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator = "other"
)

// IsKnown reports whether CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorNoCredit, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorOther:
		return true
	}
	return false
}

// CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory category
// of the ancillary service.
type CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryNone                  CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "none"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryBundledService        CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "bundled_service"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryBaggageFee            CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "baggage_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryChangeFee             CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "change_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryCargo                 CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "cargo"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryCarbonOffset          CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "carbon_offset"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryFrequentFlyer         CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "frequent_flyer"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryGiftCard              CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "gift_card"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryGroundTransport       CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "ground_transport"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryInFlightEntertainment CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "in_flight_entertainment"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryLounge                CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "lounge"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryMedical               CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "medical"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryMealBeverage          CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "meal_beverage"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryOther                 CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "other"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryPassengerAssistFee    CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "passenger_assist_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryPets                  CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "pets"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategorySeatFees              CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "seat_fees"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryStandby               CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "standby"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryServiceFee            CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "service_fee"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryStore                 CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "store"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryTravelService         CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "travel_service"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryUnaccompaniedTravel   CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "unaccompanied_travel"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryUpgrades              CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "upgrades"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryWifi                  CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "wifi"
)

// IsKnown reports whether CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryNone, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryBundledService, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryBaggageFee, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryChangeFee, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryCargo, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryCarbonOffset, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryFrequentFlyer, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryGiftCard, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryGroundTransport, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryInFlightEntertainment, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryLounge, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryMedical, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryMealBeverage, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryOther, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryPassengerAssistFee, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryPets, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategorySeatFees, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryStandby, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryServiceFee, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryStore, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryTravelService, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryUnaccompaniedTravel, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryUpgrades, CardPaymentElementsCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryWifi:
		return true
	}
	return false
}

// CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator indicates
// the reason for a credit to the cardholder.
type CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorNoCredit                                                        CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "no_credit"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation                 CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "passenger_transport_ancillary_purchase_cancellation"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "airline_ticket_and_passenger_transport_ancillary_purchase_cancellation"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketCancellation                                       CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "airline_ticket_cancellation"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorOther                                                           CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "other"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorPartialRefundOfAirlineTicket                                    CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "partial_refund_of_airline_ticket"
)

// IsKnown reports whether CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorNoCredit, CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation, CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation, CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketCancellation, CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorOther, CardPaymentElementsCardSettlementPurchaseDetailsTravelCreditReasonIndicatorPartialRefundOfAirlineTicket:
		return true
	}
	return false
}

// CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator indicates
// whether this ticket is non-refundable.
type CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicatorNoRestrictions                CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator = "no_restrictions"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicatorRestrictedNonRefundableTicket CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator = "restricted_non_refundable_ticket"
)

// IsKnown reports whether CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicatorNoRestrictions, CardPaymentElementsCardSettlementPurchaseDetailsTravelRestrictedTicketIndicatorRestrictedNonRefundableTicket:
		return true
	}
	return false
}

// CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicator indicates
// why a ticket was changed.
type CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicator string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicatorNone                   CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicator = "none"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicatorChangeToExistingTicket CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicator = "change_to_existing_ticket"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicatorNewTicket              CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicator = "new_ticket"
)

// IsKnown reports whether CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicatorNone, CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicatorChangeToExistingTicket, CardPaymentElementsCardSettlementPurchaseDetailsTravelTicketChangeIndicatorNewTicket:
		return true
	}
	return false
}

// CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCode indicates
// whether a stopover is allowed on this ticket.
type CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCode string

const (
	CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeNone               CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCode = "none"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeStopOverAllowed    CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCode = "stop_over_allowed"
	CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeStopOverNotAllowed CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCode = "stop_over_not_allowed"
)

// IsKnown reports whether CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCode) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeNone, CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeStopOverAllowed, CardPaymentElementsCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeStopOverNotAllowed:
		return true
	}
	return false
}

// CardPaymentElementsCardSettlementSchemeFeesCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardSettlementSchemeFeesCurrency string

const (
	CardPaymentElementsCardSettlementSchemeFeesCurrencyUsd CardPaymentElementsCardSettlementSchemeFeesCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardSettlementSchemeFeesCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardSettlementSchemeFeesCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardSettlementSchemeFeesCurrencyUsd
}

// CardPaymentElementsCardSettlementSchemeFeesFeeType the type of fee being
// assessed.
type CardPaymentElementsCardSettlementSchemeFeesFeeType string

const (
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardSettlementSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardSettlementSchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardSettlementSchemeFeesFeeType = "pulse_switch_fee"
)

// IsKnown reports whether CardPaymentElementsCardSettlementSchemeFeesFeeType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardSettlementSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardSettlementSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardSettlementSchemeFeesFeeTypePulseSwitchFee:
		return true
	}
	return false
}

// CardPaymentElementsCardSettlementType A constant representing the object's
// type. For this resource it will always be
// `card_settlement`.
type CardPaymentElementsCardSettlementType string

const (
	CardPaymentElementsCardSettlementTypeCardSettlement CardPaymentElementsCardSettlementType = "card_settlement"
)

// IsKnown reports whether CardPaymentElementsCardSettlementType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardSettlementType) IsKnown() bool {
	return r == CardPaymentElementsCardSettlementTypeCardSettlement
}

// CardPaymentElementsCardValidationActioner whether this authorization was
// approved by Increase, the card network through
// stand-in processing, or the user through a real-time decision.
type CardPaymentElementsCardValidationActioner string

const (
	CardPaymentElementsCardValidationActionerUser     CardPaymentElementsCardValidationActioner = "user"
	CardPaymentElementsCardValidationActionerIncrease CardPaymentElementsCardValidationActioner = "increase"
	CardPaymentElementsCardValidationActionerNetwork  CardPaymentElementsCardValidationActioner = "network"
)

// IsKnown reports whether CardPaymentElementsCardValidationActioner is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardValidationActioner) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationActionerUser, CardPaymentElementsCardValidationActionerIncrease, CardPaymentElementsCardValidationActionerNetwork:
		return true
	}
	return false
}

// CardPaymentElementsCardValidationCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's currency.
type CardPaymentElementsCardValidationCurrency string

const (
	CardPaymentElementsCardValidationCurrencyUsd CardPaymentElementsCardValidationCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardValidationCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardValidationCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardValidationCurrencyUsd
}

// CardPaymentElementsCardValidationNetworkDetailsCategory the payment network
// used to process this card authorization.
type CardPaymentElementsCardValidationNetworkDetailsCategory string

const (
	CardPaymentElementsCardValidationNetworkDetailsCategoryVisa  CardPaymentElementsCardValidationNetworkDetailsCategory = "visa"
	CardPaymentElementsCardValidationNetworkDetailsCategoryPulse CardPaymentElementsCardValidationNetworkDetailsCategory = "pulse"
)

// IsKnown reports whether CardPaymentElementsCardValidationNetworkDetailsCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardValidationNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationNetworkDetailsCategoryVisa, CardPaymentElementsCardValidationNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator for
// electronic commerce transactions, this identifies the level of security used
// in obtaining the customer's payment credential. For mail or telephone order
// transactions, identifies the type of mail or telephone order.
type CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator string

const (
	CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder                                          CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator = "mail_phone_order"
	CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorRecurring                                               CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator = "recurring"
	CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorInstallment                                             CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator = "installment"
	CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder                                   CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator = "unknown_mail_phone_order"
	CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce                                CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator = "secure_electronic_commerce"
	CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction_at_3ds_capable_merchant"
	CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction                     CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction"
	CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction                                    CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator = "non_secure_transaction"
)

// IsKnown reports whether CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicator) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder, CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorRecurring, CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorInstallment, CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder, CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce, CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant, CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction, CardPaymentElementsCardValidationNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction:
		return true
	}
	return false
}

// CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode the
// method used to enter the cardholder's primary account number and card
// expiration date.
type CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode string

const (
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeUnknown                    CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "unknown"
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeManual                     CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "manual"
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv        CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe_no_cvv"
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeOpticalCode                CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "optical_code"
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard      CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card"
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeContactless                CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "contactless"
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile           CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "credential_on_file"
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe             CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe"
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe  CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "contactless_magnetic_stripe"
	CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card_no_cvv"
)

// IsKnown reports whether CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryMode) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeUnknown, CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeManual, CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv, CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeOpticalCode, CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard, CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeContactless, CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile, CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe, CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe, CardPaymentElementsCardValidationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv:
		return true
	}
	return false
}

// CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason only
// present when `actioner: network`. Describes why a card authorization was
// approved or declined by Visa through stand-in processing.
type CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason string

const (
	CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonIssuerError                                              CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason = "issuer_error"
	CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard                                      CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason = "invalid_physical_card"
	CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram                                        CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason = "invalid_cryptogram"
	CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue         CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason = "invalid_cardholder_authentication_verification_value"
	CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonInternalVisaError                                        CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason = "internal_visa_error"
	CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason = "merchant_transaction_advisory_service_authentication_required"
	CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock                      CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason = "payment_fraud_disruption_acquirer_block"
	CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonOther                                                    CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason = "other"
)

// IsKnown reports whether CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReason) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonIssuerError, CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard, CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram, CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue, CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonInternalVisaError, CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired, CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock, CardPaymentElementsCardValidationNetworkDetailsVisaStandInProcessingReasonOther:
		return true
	}
	return false
}

// CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability the
// capability of the terminal being used to read the card. Shows whether a
// terminal can e.g., accept chip cards or if it only supports magnetic stripe
// reads. This reflects the highest capability of the terminal — for example, a
// terminal that supports both chip and magnetic stripe will be identified as
// chip-capable.
type CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability string

const (
	CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityUnknown                     CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability = "unknown"
	CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed             CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability = "terminal_not_used"
	CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe              CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability = "magnetic_stripe"
	CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityBarcode                     CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability = "barcode"
	CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability = "optical_character_recognition"
	CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless           CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability = "chip_or_contactless"
	CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly             CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability = "contactless_only"
	CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityNoCapability                CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability = "no_capability"
)

// IsKnown reports whether CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapability) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityUnknown, CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed, CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe, CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityBarcode, CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition, CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless, CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly, CardPaymentElementsCardValidationNetworkDetailsVisaTerminalEntryCapabilityNoCapability:
		return true
	}
	return false
}

// CardPaymentElementsCardValidationSchemeFeesCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type CardPaymentElementsCardValidationSchemeFeesCurrency string

const (
	CardPaymentElementsCardValidationSchemeFeesCurrencyUsd CardPaymentElementsCardValidationSchemeFeesCurrency = "USD"
)

// IsKnown reports whether CardPaymentElementsCardValidationSchemeFeesCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardValidationSchemeFeesCurrency) IsKnown() bool {
	return r == CardPaymentElementsCardValidationSchemeFeesCurrencyUsd
}

// CardPaymentElementsCardValidationSchemeFeesFeeType the type of fee being
// assessed.
type CardPaymentElementsCardValidationSchemeFeesFeeType string

const (
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_authorization_address_verification_service"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAdvancedAuthorization                         CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_advanced_authorization"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaMessageTransmission                           CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_message_transmission"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAccountVerificationDomestic                   CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_account_verification_domestic"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAccountVerificationInternational              CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_account_verification_international"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAccountVerificationCanada                     CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_account_verification_canada"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaPurchaseDomestic                              CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_purchase_domestic"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaPurchaseInternational                         CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_purchase_international"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaCreditPurchaseToken                           CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_credit_purchase_token"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaDebitPurchaseToken                            CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_debit_purchase_token"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaClearingTransmission                          CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_clearing_transmission"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaDirectAuthorization                           CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_direct_authorization"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaDirectTransactionDomestic                     CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_direct_transaction_domestic"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaServiceCommercialCredit                       CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_service_commercial_credit"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           CardPaymentElementsCardValidationSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	CardPaymentElementsCardValidationSchemeFeesFeeTypePulseSwitchFee                                    CardPaymentElementsCardValidationSchemeFeesFeeType = "pulse_switch_fee"
)

// IsKnown reports whether CardPaymentElementsCardValidationSchemeFeesFeeType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardValidationSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAdvancedAuthorization, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaMessageTransmission, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAccountVerificationDomestic, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAccountVerificationInternational, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAccountVerificationCanada, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaCorporateAcceptanceFee, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaPurchaseDomestic, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaPurchaseInternational, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaCreditPurchaseToken, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaDebitPurchaseToken, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaClearingTransmission, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaDirectAuthorization, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaDirectTransactionDomestic, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaServiceCommercialCredit, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, CardPaymentElementsCardValidationSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, CardPaymentElementsCardValidationSchemeFeesFeeTypePulseSwitchFee:
		return true
	}
	return false
}

// CardPaymentElementsCardValidationType A constant representing the object's
// type. For this resource it will always be
// `inbound_card_validation`.
type CardPaymentElementsCardValidationType string

const (
	CardPaymentElementsCardValidationTypeInboundCardValidation CardPaymentElementsCardValidationType = "inbound_card_validation"
)

// IsKnown reports whether CardPaymentElementsCardValidationType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardValidationType) IsKnown() bool {
	return r == CardPaymentElementsCardValidationTypeInboundCardValidation
}

// CardPaymentElementsCardValidationVerificationCardVerificationCodeResult the
// result of verifying the Card Verification Code.
type CardPaymentElementsCardValidationVerificationCardVerificationCodeResult string

const (
	CardPaymentElementsCardValidationVerificationCardVerificationCodeResultNotChecked CardPaymentElementsCardValidationVerificationCardVerificationCodeResult = "not_checked"
	CardPaymentElementsCardValidationVerificationCardVerificationCodeResultMatch      CardPaymentElementsCardValidationVerificationCardVerificationCodeResult = "match"
	CardPaymentElementsCardValidationVerificationCardVerificationCodeResultNoMatch    CardPaymentElementsCardValidationVerificationCardVerificationCodeResult = "no_match"
)

// IsKnown reports whether CardPaymentElementsCardValidationVerificationCardVerificationCodeResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardValidationVerificationCardVerificationCodeResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationVerificationCardVerificationCodeResultNotChecked, CardPaymentElementsCardValidationVerificationCardVerificationCodeResultMatch, CardPaymentElementsCardValidationVerificationCardVerificationCodeResultNoMatch:
		return true
	}
	return false
}

// CardPaymentElementsCardValidationVerificationCardholderAddressResult the
// address verification result returned to the card network.
type CardPaymentElementsCardValidationVerificationCardholderAddressResult string

const (
	CardPaymentElementsCardValidationVerificationCardholderAddressResultNotChecked                       CardPaymentElementsCardValidationVerificationCardholderAddressResult = "not_checked"
	CardPaymentElementsCardValidationVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    CardPaymentElementsCardValidationVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	CardPaymentElementsCardValidationVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    CardPaymentElementsCardValidationVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	CardPaymentElementsCardValidationVerificationCardholderAddressResultMatch                            CardPaymentElementsCardValidationVerificationCardholderAddressResult = "match"
	CardPaymentElementsCardValidationVerificationCardholderAddressResultNoMatch                          CardPaymentElementsCardValidationVerificationCardholderAddressResult = "no_match"
	CardPaymentElementsCardValidationVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked CardPaymentElementsCardValidationVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

// IsKnown reports whether CardPaymentElementsCardValidationVerificationCardholderAddressResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentElementsCardValidationVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case CardPaymentElementsCardValidationVerificationCardholderAddressResultNotChecked, CardPaymentElementsCardValidationVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, CardPaymentElementsCardValidationVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, CardPaymentElementsCardValidationVerificationCardholderAddressResultMatch, CardPaymentElementsCardValidationVerificationCardholderAddressResultNoMatch, CardPaymentElementsCardValidationVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// CardPaymentType A constant representing the object's type. For this resource
// it will always be
// `card_payment`.
type CardPaymentType string

const (
	CardPaymentTypeCardPayment CardPaymentType = "card_payment"
)

// IsKnown reports whether CardPaymentType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardPaymentType) IsKnown() bool {
	return r == CardPaymentTypeCardPayment
}
