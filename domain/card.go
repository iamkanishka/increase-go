// This file models Increase API resources and requests for the
// CardService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// Card cards may operate on credit, debit, or prepaid BINs. They’ll
// immediately work
// for online purchases after you create them. All cards work on a good funds
// model, and maintain a maximum limit of 100% of the Account’s available
// balance
// at the time of transaction. Funds are deducted from the Account upon
// transaction
// settlement.
type Card struct {
	// The card identifier.
	ID string `json:"id"`
	// The identifier for the account this card belongs to.
	AccountID string `json:"account_id"`
	// Controls that restrict how this card can be used.
	AuthorizationControls *CardAuthorizationControls `json:"authorization_controls"`
	// The Card's billing address.
	BillingAddress CardBillingAddress `json:"billing_address"`
	// The Bank Identification Number (BIN) of the Card.
	Bin string `json:"bin"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Card was created.
	CreatedAt time.Time `json:"created_at"`
	// The card's description for display purposes.
	Description *string `json:"description"`
	// The contact information used in the two-factor steps for digital wallet card
	// creation. At least one field must be present to complete the digital wallet
	// steps.
	DigitalWallet *CardDigitalWallet `json:"digital_wallet"`
	// The identifier for the entity associated with this card.
	EntityID *string `json:"entity_id"`
	// The month the card expires in M format (e.g., August is 8).
	ExpirationMonth int64 `json:"expiration_month"`
	// The year the card expires in YYYY format (e.g., 2025).
	ExpirationYear int64 `json:"expiration_year"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// The last 4 digits of the Card's Primary Account Number.
	Last4 string `json:"last4"`
	// This indicates if payments can be made with the card.
	Status CardStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card`.
	Type CardType `json:"type"`
}

// CardAuthorizationControls controls that restrict how this card can be used.
type CardAuthorizationControls struct {
	// Restricts which Merchant Acceptor IDs are allowed or blocked for
	// authorizations
	// on this card.
	MerchantAcceptorIdentifier *CardAuthorizationControlsMerchantAcceptorIdentifier `json:"merchant_acceptor_identifier"`
	// Restricts which Merchant Category Codes are allowed or blocked for
	// authorizations on this card.
	MerchantCategoryCode *CardAuthorizationControlsMerchantCategoryCode `json:"merchant_category_code"`
	// Restricts which merchant countries are allowed or blocked for authorizations
	// on
	// this card.
	MerchantCountry *CardAuthorizationControlsMerchantCountry `json:"merchant_country"`
	// Controls how many times this card can be used.
	Usage *CardAuthorizationControlsUsage `json:"usage"`
}

// CardAuthorizationControlsMerchantAcceptorIdentifier restricts which Merchant
// Acceptor IDs are allowed or blocked for authorizations
// on this card.
type CardAuthorizationControlsMerchantAcceptorIdentifier struct {
	// The Merchant Acceptor IDs that are allowed for authorizations on this card.
	Allowed []CardAuthorizationControlsMerchantAcceptorIdentifierAllowed `json:"allowed"`
	// The Merchant Acceptor IDs that are blocked for authorizations on this card.
	Blocked []CardAuthorizationControlsMerchantAcceptorIdentifierBlocked `json:"blocked"`
}

// CardAuthorizationControlsMerchantAcceptorIdentifierAllowed models an
// Increase API object.
type CardAuthorizationControlsMerchantAcceptorIdentifierAllowed struct {
	// The Merchant Acceptor ID.
	Identifier string `json:"identifier"`
}

// CardAuthorizationControlsMerchantAcceptorIdentifierBlocked models an
// Increase API object.
type CardAuthorizationControlsMerchantAcceptorIdentifierBlocked struct {
	// The Merchant Acceptor ID.
	Identifier string `json:"identifier"`
}

// CardAuthorizationControlsMerchantCategoryCode restricts which Merchant
// Category Codes are allowed or blocked for
// authorizations on this card.
type CardAuthorizationControlsMerchantCategoryCode struct {
	// The Merchant Category Codes that are allowed for authorizations on this
	// card.
	Allowed []CardAuthorizationControlsMerchantCategoryCodeAllowed `json:"allowed"`
	// The Merchant Category Codes that are blocked for authorizations on this
	// card.
	Blocked []CardAuthorizationControlsMerchantCategoryCodeBlocked `json:"blocked"`
}

// CardAuthorizationControlsMerchantCategoryCodeAllowed models an Increase API
// object.
type CardAuthorizationControlsMerchantCategoryCodeAllowed struct {
	// The Merchant Category Code (MCC).
	Code string `json:"code"`
}

// CardAuthorizationControlsMerchantCategoryCodeBlocked models an Increase API
// object.
type CardAuthorizationControlsMerchantCategoryCodeBlocked struct {
	// The Merchant Category Code (MCC).
	Code string `json:"code"`
}

// CardAuthorizationControlsMerchantCountry restricts which merchant countries
// are allowed or blocked for authorizations on
// this card.
type CardAuthorizationControlsMerchantCountry struct {
	// The merchant countries that are allowed for authorizations on this card.
	Allowed []CardAuthorizationControlsMerchantCountryAllowed `json:"allowed"`
	// The merchant countries that are blocked for authorizations on this card.
	Blocked []CardAuthorizationControlsMerchantCountryBlocked `json:"blocked"`
}

// CardAuthorizationControlsMerchantCountryAllowed models an Increase API
// object.
type CardAuthorizationControlsMerchantCountryAllowed struct {
	// The ISO 3166-1 alpha-2 country code.
	Country string `json:"country"`
}

// CardAuthorizationControlsMerchantCountryBlocked models an Increase API
// object.
type CardAuthorizationControlsMerchantCountryBlocked struct {
	// The ISO 3166-1 alpha-2 country code.
	Country string `json:"country"`
}

// CardAuthorizationControlsUsage controls how many times this card can be
// used.
type CardAuthorizationControlsUsage struct {
	// Whether the card is for a single use or multiple uses.
	Category CardAuthorizationControlsUsageCategory `json:"category"`
	// Controls for multi-use cards. Required if and only if `category` is
	// `multi_use`.
	MultiUse *CardAuthorizationControlsUsageMultiUse `json:"multi_use"`
	// Controls for single-use cards. Required if and only if `category` is
	// `single_use`.
	SingleUse *CardAuthorizationControlsUsageSingleUse `json:"single_use"`
}

// CardAuthorizationControlsUsageMultiUse controls for multi-use cards.
// Required if and only if `category` is `multi_use`.
type CardAuthorizationControlsUsageMultiUse struct {
	// Spending limits for this card. The most restrictive limit applies if
	// multiple
	// limits match.
	SpendingLimits []CardAuthorizationControlsUsageMultiUseSpendingLimit `json:"spending_limits"`
}

// CardAuthorizationControlsUsageMultiUseSpendingLimit models an Increase API
// object.
type CardAuthorizationControlsUsageMultiUseSpendingLimit struct {
	// The interval at which the spending limit is enforced.
	Interval CardAuthorizationControlsUsageMultiUseSpendingLimitsInterval `json:"interval"`
	// The Merchant Category Codes (MCCs) this spending limit applies to. If not
	// set,
	// the limit applies to all transactions.
	MerchantCategoryCodes []CardAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCode `json:"merchant_category_codes"`
	// The maximum settlement amount permitted in the given interval.
	SettlementAmount int64 `json:"settlement_amount"`
}

// CardAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCode models
// an Increase API object.
type CardAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCode struct {
	// The Merchant Category Code (MCC).
	Code string `json:"code"`
}

// CardAuthorizationControlsUsageSingleUse controls for single-use cards.
// Required if and only if `category` is
// `single_use`.
type CardAuthorizationControlsUsageSingleUse struct {
	// The settlement amount constraint for this single-use card.
	SettlementAmount CardAuthorizationControlsUsageSingleUseSettlementAmount `json:"settlement_amount"`
}

// CardAuthorizationControlsUsageSingleUseSettlementAmount the settlement
// amount constraint for this single-use card.
type CardAuthorizationControlsUsageSingleUseSettlementAmount struct {
	// The operator used to compare the settlement amount.
	Comparison CardAuthorizationControlsUsageSingleUseSettlementAmountComparison `json:"comparison"`
	// The settlement amount value.
	Value int64 `json:"value"`
}

// CardBillingAddress the Card's billing address.
type CardBillingAddress struct {
	// The city of the billing address.
	City *string `json:"city"`
	// The first line of the billing address.
	Line1 *string `json:"line1"`
	// The second line of the billing address.
	Line2 *string `json:"line2"`
	// The postal code of the billing address.
	PostalCode *string `json:"postal_code"`
	// The US state of the billing address.
	State *string `json:"state"`
}

// CardDigitalWallet the contact information used in the two-factor steps for
// digital wallet card
// creation. At least one field must be present to complete the digital wallet
// steps.
type CardDigitalWallet struct {
	// The digital card profile assigned to this digital card. Card profiles may
	// also
	// be assigned at the program level.
	DigitalCardProfileID *string `json:"digital_card_profile_id"`
	// An email address that can be used to verify the cardholder via one-time
	// passcode
	// over email.
	Email *string `json:"email"`
	// A phone number that can be used to verify the cardholder via one-time
	// passcode
	// over SMS.
	Phone *string `json:"phone"`
}

// CardDetails an object containing the sensitive details (card number, CVC,
// PIN, etc) for a
// Card. These details are not included in the Card object. If you'd prefer to
// never access these details directly, you can use the
// [embedded iframe](/documentation/embedded-card-component) to display the
// information to your users.
type CardDetails struct {
	// The identifier for the Card for which sensitive details have been returned.
	CardID string `json:"card_id"`
	// The month the card expires in M format (e.g., August is 8).
	ExpirationMonth int64 `json:"expiration_month"`
	// The year the card expires in YYYY format (e.g., 2025).
	ExpirationYear int64 `json:"expiration_year"`
	// The 4-digit PIN for the card, for use with ATMs.
	Pin string `json:"pin"`
	// The card number.
	PrimaryAccountNumber string `json:"primary_account_number"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_details`.
	Type CardDetailsType `json:"type"`
	// The three-digit verification code for the card. It's also known as the Card
	// Verification Code (CVC), the Card Verification Value (CVV), or the Card
	// Identification (CID).
	VerificationCode string `json:"verification_code"`
}

// CardIframeURL an object containing the iframe URL for a Card.
type CardIframeURL struct {
	// The time the iframe URL will expire.
	ExpiresAt time.Time `json:"expires_at"`
	// The iframe URL for the Card. Treat this as an opaque URL.
	IframeURL string `json:"iframe_url"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_iframe_url`.
	Type CardIframeURLType `json:"type"`
}

// CardCreateParams models an Increase API object.
type CardCreateParams struct {
	// The Account the card should belong to.
	AccountID string `json:"account_id"`
	// Controls that restrict how this card can be used.
	AuthorizationControls *CardCreateParamsAuthorizationControls `json:"authorization_controls,omitempty"`
	// The card's billing address.
	BillingAddress *CardCreateParamsBillingAddress `json:"billing_address,omitempty"`
	// The description you choose to give the card.
	Description *string `json:"description,omitempty"`
	// The contact information used in the two-factor steps for digital wallet card
	// creation. To add the card to a digital wallet, you may supply an email or
	// phone
	// number with this request. Otherwise, subscribe and then action a Real Time
	// Decision with the category `digital_wallet_token_requested` or
	// `digital_wallet_authentication_requested`.
	DigitalWallet *CardCreateParamsDigitalWallet `json:"digital_wallet,omitempty"`
	// The Entity the card belongs to. You only need to supply this in rare
	// situations
	// when the card is not for the Account holder.
	EntityID *string `json:"entity_id,omitempty"`
}

// CardCreateParamsAuthorizationControls controls that restrict how this card
// can be used.
type CardCreateParamsAuthorizationControls struct {
	// Restricts which Merchant Acceptor IDs are allowed or blocked for
	// authorizations
	// on this card.
	MerchantAcceptorIdentifier *CardCreateParamsAuthorizationControlsMerchantAcceptorIdentifier `json:"merchant_acceptor_identifier,omitempty"`
	// Restricts which Merchant Category Codes are allowed or blocked for
	// authorizations on this card.
	MerchantCategoryCode *CardCreateParamsAuthorizationControlsMerchantCategoryCode `json:"merchant_category_code,omitempty"`
	// Restricts which merchant countries are allowed or blocked for authorizations
	// on
	// this card.
	MerchantCountry *CardCreateParamsAuthorizationControlsMerchantCountry `json:"merchant_country,omitempty"`
	// Controls how many times this card can be used.
	Usage *CardCreateParamsAuthorizationControlsUsage `json:"usage,omitempty"`
}

// CardCreateParamsAuthorizationControlsMerchantAcceptorIdentifier restricts
// which Merchant Acceptor IDs are allowed or blocked for authorizations
// on this card.
type CardCreateParamsAuthorizationControlsMerchantAcceptorIdentifier struct {
	// The Merchant Acceptor IDs that are allowed for authorizations on this card.
	// Authorizations with Merchant Acceptor IDs not in this list will be declined.
	Allowed []CardCreateParamsAuthorizationControlsMerchantAcceptorIdentifierAllowed `json:"allowed,omitempty"`
	// The Merchant Acceptor IDs that are blocked for authorizations on this card.
	// Authorizations with Merchant Acceptor IDs in this list will be declined.
	Blocked []CardCreateParamsAuthorizationControlsMerchantAcceptorIdentifierBlocked `json:"blocked,omitempty"`
}

// CardCreateParamsAuthorizationControlsMerchantAcceptorIdentifierAllowed models
// an Increase API object.
type CardCreateParamsAuthorizationControlsMerchantAcceptorIdentifierAllowed struct {
	// The Merchant Acceptor ID.
	Identifier string `json:"identifier"`
}

// CardCreateParamsAuthorizationControlsMerchantAcceptorIdentifierBlocked models
// an Increase API object.
type CardCreateParamsAuthorizationControlsMerchantAcceptorIdentifierBlocked struct {
	// The Merchant Acceptor ID.
	Identifier string `json:"identifier"`
}

// CardCreateParamsAuthorizationControlsMerchantCategoryCode restricts which
// Merchant Category Codes are allowed or blocked for
// authorizations on this card.
type CardCreateParamsAuthorizationControlsMerchantCategoryCode struct {
	// The Merchant Category Codes that are allowed for authorizations on this
	// card.
	// Authorizations with Merchant Category Codes not in this list will be
	// declined.
	Allowed []CardCreateParamsAuthorizationControlsMerchantCategoryCodeAllowed `json:"allowed,omitempty"`
	// The Merchant Category Codes that are blocked for authorizations on this
	// card.
	// Authorizations with Merchant Category Codes in this list will be declined.
	Blocked []CardCreateParamsAuthorizationControlsMerchantCategoryCodeBlocked `json:"blocked,omitempty"`
}

// CardCreateParamsAuthorizationControlsMerchantCategoryCodeAllowed models an
// Increase API object.
type CardCreateParamsAuthorizationControlsMerchantCategoryCodeAllowed struct {
	// The Merchant Category Code.
	Code string `json:"code"`
}

// CardCreateParamsAuthorizationControlsMerchantCategoryCodeBlocked models an
// Increase API object.
type CardCreateParamsAuthorizationControlsMerchantCategoryCodeBlocked struct {
	// The Merchant Category Code.
	Code string `json:"code"`
}

// CardCreateParamsAuthorizationControlsMerchantCountry restricts which
// merchant countries are allowed or blocked for authorizations on
// this card.
type CardCreateParamsAuthorizationControlsMerchantCountry struct {
	// The merchant countries that are allowed for authorizations on this card.
	// Authorizations with merchant countries not in this list will be declined.
	Allowed []CardCreateParamsAuthorizationControlsMerchantCountryAllowed `json:"allowed,omitempty"`
	// The merchant countries that are blocked for authorizations on this card.
	// Authorizations with merchant countries in this list will be declined.
	Blocked []CardCreateParamsAuthorizationControlsMerchantCountryBlocked `json:"blocked,omitempty"`
}

// CardCreateParamsAuthorizationControlsMerchantCountryAllowed models an
// Increase API object.
type CardCreateParamsAuthorizationControlsMerchantCountryAllowed struct {
	// The ISO 3166-1 alpha-2 country code.
	Country string `json:"country"`
}

// CardCreateParamsAuthorizationControlsMerchantCountryBlocked models an
// Increase API object.
type CardCreateParamsAuthorizationControlsMerchantCountryBlocked struct {
	// The ISO 3166-1 alpha-2 country code.
	Country string `json:"country"`
}

// CardCreateParamsAuthorizationControlsUsage controls how many times this card
// can be used.
type CardCreateParamsAuthorizationControlsUsage struct {
	// Whether the card is for a single use or multiple uses.
	Category CardCreateParamsAuthorizationControlsUsageCategory `json:"category"`
	// Controls for multi-use cards. Required if and only if `category` is
	// `multi_use`.
	MultiUse *CardCreateParamsAuthorizationControlsUsageMultiUse `json:"multi_use,omitempty"`
	// Controls for single-use cards. Required if and only if `category` is
	// `single_use`.
	SingleUse *CardCreateParamsAuthorizationControlsUsageSingleUse `json:"single_use,omitempty"`
}

// CardCreateParamsAuthorizationControlsUsageMultiUse controls for multi-use
// cards. Required if and only if `category` is `multi_use`.
type CardCreateParamsAuthorizationControlsUsageMultiUse struct {
	// Spending limits for this card. The most restrictive limit applies if
	// multiple
	// limits match.
	SpendingLimits []CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimit `json:"spending_limits,omitempty"`
}

// CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimit models an
// Increase API object.
type CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimit struct {
	// The interval at which the spending limit is enforced.
	Interval CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval `json:"interval"`
	// The maximum settlement amount permitted in the given interval.
	SettlementAmount int64 `json:"settlement_amount"`
	// The Merchant Category Codes this spending limit applies to. If not set, the
	// limit applies to all transactions.
	MerchantCategoryCodes []CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCode `json:"merchant_category_codes,omitempty"`
}

// CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCode models
// an Increase API object.
type CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCode struct {
	// The Merchant Category Code.
	Code string `json:"code"`
}

// CardCreateParamsAuthorizationControlsUsageSingleUse controls for single-use
// cards. Required if and only if `category` is
// `single_use`.
type CardCreateParamsAuthorizationControlsUsageSingleUse struct {
	// The settlement amount constraint for this single-use card.
	SettlementAmount CardCreateParamsAuthorizationControlsUsageSingleUseSettlementAmount `json:"settlement_amount"`
}

// CardCreateParamsAuthorizationControlsUsageSingleUseSettlementAmount the
// settlement amount constraint for this single-use card.
type CardCreateParamsAuthorizationControlsUsageSingleUseSettlementAmount struct {
	// The operator used to compare the settlement amount.
	Comparison CardCreateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison `json:"comparison"`
	// The settlement amount value.
	Value int64 `json:"value"`
}

// CardCreateParamsBillingAddress the card's billing address.
type CardCreateParamsBillingAddress struct {
	// The city of the billing address.
	City string `json:"city"`
	// The first line of the billing address.
	Line1 string `json:"line1"`
	// The postal code of the billing address.
	PostalCode string `json:"postal_code"`
	// The US state of the billing address.
	State string `json:"state"`
	// The second line of the billing address.
	Line2 *string `json:"line2,omitempty"`
}

// CardCreateParamsDigitalWallet the contact information used in the two-factor
// steps for digital wallet card
// creation. To add the card to a digital wallet, you may supply an email or
// phone
// number with this request. Otherwise, subscribe and then action a Real Time
// Decision with the category `digital_wallet_token_requested` or
// `digital_wallet_authentication_requested`.
type CardCreateParamsDigitalWallet struct {
	// The digital card profile assigned to this digital card.
	DigitalCardProfileID *string `json:"digital_card_profile_id,omitempty"`
	// An email address that can be used to contact and verify the cardholder via
	// one-time passcode over email.
	Email *string `json:"email,omitempty"`
	// A phone number that can be used to contact and verify the cardholder via
	// one-time passcode over SMS.
	Phone *string `json:"phone,omitempty"`
}

// CardUpdateParams models an Increase API object.
type CardUpdateParams struct {
	// Controls that restrict how this card can be used.
	AuthorizationControls *CardUpdateParamsAuthorizationControls `json:"authorization_controls,omitempty"`
	// The card's updated billing address.
	BillingAddress *CardUpdateParamsBillingAddress `json:"billing_address,omitempty"`
	// The description you choose to give the card.
	Description *string `json:"description,omitempty"`
	// The contact information used in the two-factor steps for digital wallet card
	// creation. At least one field must be present to complete the digital wallet
	// steps.
	DigitalWallet *CardUpdateParamsDigitalWallet `json:"digital_wallet,omitempty"`
	// The Entity the card belongs to. You only need to supply this in rare
	// situations
	// when the card is not for the Account holder.
	EntityID *string `json:"entity_id,omitempty"`
	// The status to update the Card with.
	Status *CardUpdateParamsStatus `json:"status,omitempty"`
}

// CardUpdateParamsAuthorizationControls controls that restrict how this card
// can be used.
type CardUpdateParamsAuthorizationControls struct {
	// Restricts which Merchant Acceptor IDs are allowed or blocked for
	// authorizations
	// on this card.
	MerchantAcceptorIdentifier *CardUpdateParamsAuthorizationControlsMerchantAcceptorIdentifier `json:"merchant_acceptor_identifier,omitempty"`
	// Restricts which Merchant Category Codes are allowed or blocked for
	// authorizations on this card.
	MerchantCategoryCode *CardUpdateParamsAuthorizationControlsMerchantCategoryCode `json:"merchant_category_code,omitempty"`
	// Restricts which merchant countries are allowed or blocked for authorizations
	// on
	// this card.
	MerchantCountry *CardUpdateParamsAuthorizationControlsMerchantCountry `json:"merchant_country,omitempty"`
	// Controls how many times this card can be used.
	Usage *CardUpdateParamsAuthorizationControlsUsage `json:"usage,omitempty"`
}

// CardUpdateParamsAuthorizationControlsMerchantAcceptorIdentifier restricts
// which Merchant Acceptor IDs are allowed or blocked for authorizations
// on this card.
type CardUpdateParamsAuthorizationControlsMerchantAcceptorIdentifier struct {
	// The Merchant Acceptor IDs that are allowed for authorizations on this card.
	// Authorizations with Merchant Acceptor IDs not in this list will be declined.
	Allowed []CardUpdateParamsAuthorizationControlsMerchantAcceptorIdentifierAllowed `json:"allowed,omitempty"`
	// The Merchant Acceptor IDs that are blocked for authorizations on this card.
	// Authorizations with Merchant Acceptor IDs in this list will be declined.
	Blocked []CardUpdateParamsAuthorizationControlsMerchantAcceptorIdentifierBlocked `json:"blocked,omitempty"`
}

// CardUpdateParamsAuthorizationControlsMerchantAcceptorIdentifierAllowed models
// an Increase API object.
type CardUpdateParamsAuthorizationControlsMerchantAcceptorIdentifierAllowed struct {
	// The Merchant Acceptor ID.
	Identifier string `json:"identifier"`
}

// CardUpdateParamsAuthorizationControlsMerchantAcceptorIdentifierBlocked models
// an Increase API object.
type CardUpdateParamsAuthorizationControlsMerchantAcceptorIdentifierBlocked struct {
	// The Merchant Acceptor ID.
	Identifier string `json:"identifier"`
}

// CardUpdateParamsAuthorizationControlsMerchantCategoryCode restricts which
// Merchant Category Codes are allowed or blocked for
// authorizations on this card.
type CardUpdateParamsAuthorizationControlsMerchantCategoryCode struct {
	// The Merchant Category Codes that are allowed for authorizations on this
	// card.
	// Authorizations with Merchant Category Codes not in this list will be
	// declined.
	Allowed []CardUpdateParamsAuthorizationControlsMerchantCategoryCodeAllowed `json:"allowed,omitempty"`
	// The Merchant Category Codes that are blocked for authorizations on this
	// card.
	// Authorizations with Merchant Category Codes in this list will be declined.
	Blocked []CardUpdateParamsAuthorizationControlsMerchantCategoryCodeBlocked `json:"blocked,omitempty"`
}

// CardUpdateParamsAuthorizationControlsMerchantCategoryCodeAllowed models an
// Increase API object.
type CardUpdateParamsAuthorizationControlsMerchantCategoryCodeAllowed struct {
	// The Merchant Category Code.
	Code string `json:"code"`
}

// CardUpdateParamsAuthorizationControlsMerchantCategoryCodeBlocked models an
// Increase API object.
type CardUpdateParamsAuthorizationControlsMerchantCategoryCodeBlocked struct {
	// The Merchant Category Code.
	Code string `json:"code"`
}

// CardUpdateParamsAuthorizationControlsMerchantCountry restricts which
// merchant countries are allowed or blocked for authorizations on
// this card.
type CardUpdateParamsAuthorizationControlsMerchantCountry struct {
	// The merchant countries that are allowed for authorizations on this card.
	// Authorizations with merchant countries not in this list will be declined.
	Allowed []CardUpdateParamsAuthorizationControlsMerchantCountryAllowed `json:"allowed,omitempty"`
	// The merchant countries that are blocked for authorizations on this card.
	// Authorizations with merchant countries in this list will be declined.
	Blocked []CardUpdateParamsAuthorizationControlsMerchantCountryBlocked `json:"blocked,omitempty"`
}

// CardUpdateParamsAuthorizationControlsMerchantCountryAllowed models an
// Increase API object.
type CardUpdateParamsAuthorizationControlsMerchantCountryAllowed struct {
	// The ISO 3166-1 alpha-2 country code.
	Country string `json:"country"`
}

// CardUpdateParamsAuthorizationControlsMerchantCountryBlocked models an
// Increase API object.
type CardUpdateParamsAuthorizationControlsMerchantCountryBlocked struct {
	// The ISO 3166-1 alpha-2 country code.
	Country string `json:"country"`
}

// CardUpdateParamsAuthorizationControlsUsage controls how many times this card
// can be used.
type CardUpdateParamsAuthorizationControlsUsage struct {
	// Whether the card is for a single use or multiple uses.
	Category CardUpdateParamsAuthorizationControlsUsageCategory `json:"category"`
	// Controls for multi-use cards. Required if and only if `category` is
	// `multi_use`.
	MultiUse *CardUpdateParamsAuthorizationControlsUsageMultiUse `json:"multi_use,omitempty"`
	// Controls for single-use cards. Required if and only if `category` is
	// `single_use`.
	SingleUse *CardUpdateParamsAuthorizationControlsUsageSingleUse `json:"single_use,omitempty"`
}

// CardUpdateParamsAuthorizationControlsUsageMultiUse controls for multi-use
// cards. Required if and only if `category` is `multi_use`.
type CardUpdateParamsAuthorizationControlsUsageMultiUse struct {
	// Spending limits for this card. The most restrictive limit applies if
	// multiple
	// limits match.
	SpendingLimits []CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimit `json:"spending_limits,omitempty"`
}

// CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimit models an
// Increase API object.
type CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimit struct {
	// The interval at which the spending limit is enforced.
	Interval CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval `json:"interval"`
	// The maximum settlement amount permitted in the given interval.
	SettlementAmount int64 `json:"settlement_amount"`
	// The Merchant Category Codes this spending limit applies to. If not set, the
	// limit applies to all transactions.
	MerchantCategoryCodes []CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCode `json:"merchant_category_codes,omitempty"`
}

// CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCode models
// an Increase API object.
type CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsMerchantCategoryCode struct {
	// The Merchant Category Code.
	Code string `json:"code"`
}

// CardUpdateParamsAuthorizationControlsUsageSingleUse controls for single-use
// cards. Required if and only if `category` is
// `single_use`.
type CardUpdateParamsAuthorizationControlsUsageSingleUse struct {
	// The settlement amount constraint for this single-use card.
	SettlementAmount CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmount `json:"settlement_amount"`
}

// CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmount the
// settlement amount constraint for this single-use card.
type CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmount struct {
	// The operator used to compare the settlement amount.
	Comparison CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison `json:"comparison"`
	// The settlement amount value.
	Value int64 `json:"value"`
}

// CardUpdateParamsBillingAddress the card's updated billing address.
type CardUpdateParamsBillingAddress struct {
	// The city of the billing address.
	City string `json:"city"`
	// The first line of the billing address.
	Line1 string `json:"line1"`
	// The postal code of the billing address.
	PostalCode string `json:"postal_code"`
	// The US state of the billing address.
	State string `json:"state"`
	// The second line of the billing address.
	Line2 *string `json:"line2,omitempty"`
}

// CardUpdateParamsDigitalWallet the contact information used in the two-factor
// steps for digital wallet card
// creation. At least one field must be present to complete the digital wallet
// steps.
type CardUpdateParamsDigitalWallet struct {
	// The digital card profile assigned to this digital card.
	DigitalCardProfileID *string `json:"digital_card_profile_id,omitempty"`
	// An email address that can be used to verify the cardholder via one-time
	// passcode
	// over email.
	Email *string `json:"email,omitempty"`
	// A phone number that can be used to verify the cardholder via one-time
	// passcode
	// over SMS.
	Phone *string `json:"phone,omitempty"`
}

// CardListParams models an Increase API object.
type CardListParams struct {
	// Filter Cards to ones belonging to the specified Account.
	AccountID *string                  `json:"account_id,omitempty"`
	CreatedAt *CardListParamsCreatedAt `json:"created_at,omitempty"`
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
	Limit  *int64                `json:"limit,omitempty"`
	Status *CardListParamsStatus `json:"status,omitempty"`
}

// CardListParamsCreatedAt models an Increase API object.
type CardListParamsCreatedAt struct {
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

// CardListParamsStatus models an Increase API object.
type CardListParamsStatus struct {
	// Filter Cards by status. For GET requests, this should be encoded as a
	// comma-delimited string, such as `?in=one,two,three`.
	In []CardListParamsStatusIn `json:"in,omitempty"`
}

// CardNewDetailsIframeParams models an Increase API object.
type CardNewDetailsIframeParams struct {
	// The identifier of the Physical Card to create an iframe for. This will
	// inform
	// the appearance of the card rendered in the iframe.
	PhysicalCardID *string `json:"physical_card_id,omitempty"`
}

// CardUpdatePinParams models an Increase API object.
type CardUpdatePinParams struct {
	// The 4-digit PIN for the card, for use with ATMs.
	Pin string `json:"pin"`
}

// CardAuthorizationControlsUsageCategory whether the card is for a single use
// or multiple uses.
type CardAuthorizationControlsUsageCategory string

const (
	CardAuthorizationControlsUsageCategorySingleUse CardAuthorizationControlsUsageCategory = "single_use"
	CardAuthorizationControlsUsageCategoryMultiUse  CardAuthorizationControlsUsageCategory = "multi_use"
)

// IsKnown reports whether CardAuthorizationControlsUsageCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardAuthorizationControlsUsageCategory) IsKnown() bool {
	switch r {
	case CardAuthorizationControlsUsageCategorySingleUse, CardAuthorizationControlsUsageCategoryMultiUse:
		return true
	}
	return false
}

// CardAuthorizationControlsUsageMultiUseSpendingLimitsInterval the interval at
// which the spending limit is enforced.
type CardAuthorizationControlsUsageMultiUseSpendingLimitsInterval string

const (
	CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalAllTime        CardAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "all_time"
	CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerTransaction CardAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_transaction"
	CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerDay         CardAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_day"
	CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerWeek        CardAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_week"
	CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerMonth       CardAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_month"
)

// IsKnown reports whether CardAuthorizationControlsUsageMultiUseSpendingLimitsInterval is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardAuthorizationControlsUsageMultiUseSpendingLimitsInterval) IsKnown() bool {
	switch r {
	case CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalAllTime, CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerTransaction, CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerDay, CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerWeek, CardAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerMonth:
		return true
	}
	return false
}

// CardAuthorizationControlsUsageSingleUseSettlementAmountComparison the
// operator used to compare the settlement amount.
type CardAuthorizationControlsUsageSingleUseSettlementAmountComparison string

const (
	CardAuthorizationControlsUsageSingleUseSettlementAmountComparisonEquals           CardAuthorizationControlsUsageSingleUseSettlementAmountComparison = "equals"
	CardAuthorizationControlsUsageSingleUseSettlementAmountComparisonLessThanOrEquals CardAuthorizationControlsUsageSingleUseSettlementAmountComparison = "less_than_or_equals"
)

// IsKnown reports whether CardAuthorizationControlsUsageSingleUseSettlementAmountComparison is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardAuthorizationControlsUsageSingleUseSettlementAmountComparison) IsKnown() bool {
	switch r {
	case CardAuthorizationControlsUsageSingleUseSettlementAmountComparisonEquals, CardAuthorizationControlsUsageSingleUseSettlementAmountComparisonLessThanOrEquals:
		return true
	}
	return false
}

// CardStatus this indicates if payments can be made with the card.
type CardStatus string

const (
	CardStatusActive   CardStatus = "active"
	CardStatusDisabled CardStatus = "disabled"
	CardStatusCanceled CardStatus = "canceled"
)

// IsKnown reports whether CardStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardStatus) IsKnown() bool {
	switch r {
	case CardStatusActive, CardStatusDisabled, CardStatusCanceled:
		return true
	}
	return false
}

// CardType A constant representing the object's type. For this resource it
// will always be
// `card`.
type CardType string

const (
	CardTypeCard CardType = "card"
)

// IsKnown reports whether CardType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardType) IsKnown() bool {
	return r == CardTypeCard
}

// CardDetailsType A constant representing the object's type. For this resource
// it will always be
// `card_details`.
type CardDetailsType string

const (
	CardDetailsTypeCardDetails CardDetailsType = "card_details"
)

// IsKnown reports whether CardDetailsType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDetailsType) IsKnown() bool {
	return r == CardDetailsTypeCardDetails
}

// CardIframeURLType A constant representing the object's type. For this
// resource it will always be
// `card_iframe_url`.
type CardIframeURLType string

const (
	CardIframeURLTypeCardIframeURL CardIframeURLType = "card_iframe_url"
)

// IsKnown reports whether CardIframeURLType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardIframeURLType) IsKnown() bool {
	return r == CardIframeURLTypeCardIframeURL
}

// CardCreateParamsAuthorizationControlsUsageCategory whether the card is for a
// single use or multiple uses.
type CardCreateParamsAuthorizationControlsUsageCategory string

const (
	CardCreateParamsAuthorizationControlsUsageCategorySingleUse CardCreateParamsAuthorizationControlsUsageCategory = "single_use"
	CardCreateParamsAuthorizationControlsUsageCategoryMultiUse  CardCreateParamsAuthorizationControlsUsageCategory = "multi_use"
)

// IsKnown reports whether CardCreateParamsAuthorizationControlsUsageCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardCreateParamsAuthorizationControlsUsageCategory) IsKnown() bool {
	switch r {
	case CardCreateParamsAuthorizationControlsUsageCategorySingleUse, CardCreateParamsAuthorizationControlsUsageCategoryMultiUse:
		return true
	}
	return false
}

// CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval the
// interval at which the spending limit is enforced.
type CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval string

const (
	CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalAllTime        CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "all_time"
	CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerTransaction CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_transaction"
	CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerDay         CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_day"
	CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerWeek        CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_week"
	CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerMonth       CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_month"
)

// IsKnown reports whether CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval) IsKnown() bool {
	switch r {
	case CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalAllTime, CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerTransaction, CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerDay, CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerWeek, CardCreateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerMonth:
		return true
	}
	return false
}

// CardCreateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison the
// operator used to compare the settlement amount.
type CardCreateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison string

const (
	CardCreateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparisonEquals           CardCreateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison = "equals"
	CardCreateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparisonLessThanOrEquals CardCreateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison = "less_than_or_equals"
)

// IsKnown reports whether CardCreateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardCreateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison) IsKnown() bool {
	switch r {
	case CardCreateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparisonEquals, CardCreateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparisonLessThanOrEquals:
		return true
	}
	return false
}

// CardUpdateParamsAuthorizationControlsUsageCategory whether the card is for a
// single use or multiple uses.
type CardUpdateParamsAuthorizationControlsUsageCategory string

const (
	CardUpdateParamsAuthorizationControlsUsageCategorySingleUse CardUpdateParamsAuthorizationControlsUsageCategory = "single_use"
	CardUpdateParamsAuthorizationControlsUsageCategoryMultiUse  CardUpdateParamsAuthorizationControlsUsageCategory = "multi_use"
)

// IsKnown reports whether CardUpdateParamsAuthorizationControlsUsageCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardUpdateParamsAuthorizationControlsUsageCategory) IsKnown() bool {
	switch r {
	case CardUpdateParamsAuthorizationControlsUsageCategorySingleUse, CardUpdateParamsAuthorizationControlsUsageCategoryMultiUse:
		return true
	}
	return false
}

// CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval the
// interval at which the spending limit is enforced.
type CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval string

const (
	CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalAllTime        CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "all_time"
	CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerTransaction CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_transaction"
	CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerDay         CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_day"
	CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerWeek        CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_week"
	CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerMonth       CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval = "per_month"
)

// IsKnown reports whether CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsInterval) IsKnown() bool {
	switch r {
	case CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalAllTime, CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerTransaction, CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerDay, CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerWeek, CardUpdateParamsAuthorizationControlsUsageMultiUseSpendingLimitsIntervalPerMonth:
		return true
	}
	return false
}

// CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison the
// operator used to compare the settlement amount.
type CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison string

const (
	CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparisonEquals           CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison = "equals"
	CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparisonLessThanOrEquals CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison = "less_than_or_equals"
)

// IsKnown reports whether CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparison) IsKnown() bool {
	switch r {
	case CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparisonEquals, CardUpdateParamsAuthorizationControlsUsageSingleUseSettlementAmountComparisonLessThanOrEquals:
		return true
	}
	return false
}

// CardUpdateParamsStatus the status to update the Card with.
type CardUpdateParamsStatus string

const (
	CardUpdateParamsStatusActive   CardUpdateParamsStatus = "active"
	CardUpdateParamsStatusDisabled CardUpdateParamsStatus = "disabled"
	CardUpdateParamsStatusCanceled CardUpdateParamsStatus = "canceled"
)

// IsKnown reports whether CardUpdateParamsStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardUpdateParamsStatus) IsKnown() bool {
	switch r {
	case CardUpdateParamsStatusActive, CardUpdateParamsStatusDisabled, CardUpdateParamsStatusCanceled:
		return true
	}
	return false
}

// CardListParamsStatusIn models an Increase API object.
type CardListParamsStatusIn string

const (
	CardListParamsStatusInActive   CardListParamsStatusIn = "active"
	CardListParamsStatusInDisabled CardListParamsStatusIn = "disabled"
	CardListParamsStatusInCanceled CardListParamsStatusIn = "canceled"
)

// IsKnown reports whether CardListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardListParamsStatusIn) IsKnown() bool {
	switch r {
	case CardListParamsStatusInActive, CardListParamsStatusInDisabled, CardListParamsStatusInCanceled:
		return true
	}
	return false
}
