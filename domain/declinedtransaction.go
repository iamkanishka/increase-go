// This file models Increase API resources and requests for the
// DeclinedTransactionService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// DeclinedTransaction declined Transactions are refused additions and removals
// of money from your bank
// account. For example, Declined Transactions are caused when your Account has
// an
// insufficient balance or your Limits are triggered.
type DeclinedTransaction struct {
	// The Declined Transaction identifier.
	ID string `json:"id"`
	// The identifier for the Account the Declined Transaction belongs to.
	AccountID string `json:"account_id"`
	// The Declined Transaction amount in the minor unit of its currency. For
	// dollars,
	// for example, this is cents.
	Amount int64 `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date on which the
	// Transaction occurred.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the Declined
	// Transaction's currency. This will match the currency on the Declined
	// Transaction's Account.
	Currency DeclinedTransactionCurrency `json:"currency"`
	// This is the description the vendor provides.
	Description string `json:"description"`
	// The identifier for the route this Declined Transaction came through. Routes
	// are
	// things like cards and ACH details.
	RouteID *string `json:"route_id"`
	// The type of the route this Declined Transaction came through.
	RouteType *DeclinedTransactionRouteType `json:"route_type"`
	// This is an object giving more details on the network-level event that caused
	// the
	// Declined Transaction. For example, for a card transaction this lists the
	// merchant's industry and location. Note that for backwards compatibility
	// reasons,
	// additional undocumented keys may appear in this object. These should be
	// treated
	// as deprecated and will be removed in the future.
	Source DeclinedTransactionSource `json:"source"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `declined_transaction`.
	Type DeclinedTransactionType `json:"type"`
}

// DeclinedTransactionSource this is an object giving more details on the
// network-level event that caused the
// Declined Transaction. For example, for a card transaction this lists the
// merchant's industry and location. Note that for backwards compatibility
// reasons,
// additional undocumented keys may appear in this object. These should be
// treated
// as deprecated and will be removed in the future.
type DeclinedTransactionSource struct {
	// The type of the resource. We may add additional possible values for this
	// enum
	// over time; your application should be able to handle such additions
	// gracefully.
	Category DeclinedTransactionSourceCategory `json:"category"`
	// An ACH Decline object. This field will be present in the JSON response if
	// and
	// only if `category` is equal to `ach_decline`.
	ACHDecline *DeclinedTransactionSourceACHDecline `json:"ach_decline"`
	// A Card Decline object. This field will be present in the JSON response if
	// and
	// only if `category` is equal to `card_decline`.
	CardDecline *DeclinedTransactionSourceCardDecline `json:"card_decline"`
	// A Check Decline object. This field will be present in the JSON response if
	// and
	// only if `category` is equal to `check_decline`.
	CheckDecline *DeclinedTransactionSourceCheckDecline `json:"check_decline"`
	// A Check Deposit Rejection object. This field will be present in the JSON
	// response if and only if `category` is equal to `check_deposit_rejection`.
	CheckDepositRejection *DeclinedTransactionSourceCheckDepositRejection `json:"check_deposit_rejection"`
	// An Inbound FedNow Transfer Decline object. This field will be present in the
	// JSON response if and only if `category` is equal to
	// `inbound_fednow_transfer_decline`.
	InboundFednowTransferDecline *DeclinedTransactionSourceInboundFednowTransferDecline `json:"inbound_fednow_transfer_decline"`
	// An Inbound Real-Time Payments Transfer Decline object. This field will be
	// present in the JSON response if and only if `category` is equal to
	// `inbound_real_time_payments_transfer_decline`.
	InboundRealTimePaymentsTransferDecline *DeclinedTransactionSourceInboundRealTimePaymentsTransferDecline `json:"inbound_real_time_payments_transfer_decline"`
	// If the category of this Transaction source is equal to `other`, this field
	// will
	// contain an empty object, otherwise it will contain null.
	Other *DeclinedTransactionSourceOther `json:"other"`
	// A Wire Decline object. This field will be present in the JSON response if
	// and
	// only if `category` is equal to `wire_decline`.
	WireDecline *DeclinedTransactionSourceWireDecline `json:"wire_decline"`
}

// DeclinedTransactionSourceACHDecline an ACH Decline object. This field will
// be present in the JSON response if and
// only if `category` is equal to `ach_decline`.
type DeclinedTransactionSourceACHDecline struct {
	// The ACH Decline's identifier.
	ID string `json:"id"`
	// The declined amount in USD cents.
	Amount int64 `json:"amount"`
	// The identifier of the Inbound ACH Transfer object associated with this
	// decline.
	InboundACHTransferID string `json:"inbound_ach_transfer_id"`
	// The descriptive date of the transfer.
	OriginatorCompanyDescriptiveDate *string `json:"originator_company_descriptive_date"`
	// The additional information included with the transfer.
	OriginatorCompanyDiscretionaryData *string `json:"originator_company_discretionary_data"`
	// The identifier of the company that initiated the transfer.
	OriginatorCompanyID string `json:"originator_company_id"`
	// The name of the company that initiated the transfer.
	OriginatorCompanyName string `json:"originator_company_name"`
	// Why the ACH transfer was declined.
	Reason DeclinedTransactionSourceACHDeclineReason `json:"reason"`
	// The id of the receiver of the transfer.
	ReceiverIDNumber *string `json:"receiver_id_number"`
	// The name of the receiver of the transfer.
	ReceiverName *string `json:"receiver_name"`
	// The trace number of the transfer.
	TraceNumber string `json:"trace_number"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `ach_decline`.
	Type DeclinedTransactionSourceACHDeclineType `json:"type"`
}

// DeclinedTransactionSourceCardDecline A Card Decline object. This field will
// be present in the JSON response if and
// only if `category` is equal to `card_decline`.
type DeclinedTransactionSourceCardDecline struct {
	// The Card Decline identifier.
	ID string `json:"id"`
	// Whether this authorization was approved by Increase, the card network
	// through
	// stand-in processing, or the user through a real-time decision.
	Actioner DeclinedTransactionSourceCardDeclineActioner `json:"actioner"`
	// Additional amounts associated with the card authorization, such as ATM
	// surcharges fees. These are usually a subset of the `amount` field and are
	// used
	// to provide more detailed information about the transaction.
	AdditionalAmounts DeclinedTransactionSourceCardDeclineAdditionalAmounts `json:"additional_amounts"`
	// The declined amount in the minor unit of the destination account currency.
	// For
	// dollars, for example, this is cents.
	Amount int64 `json:"amount"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// destination
	// account currency.
	Currency DeclinedTransactionSourceCardDeclineCurrency `json:"currency"`
	// The identifier of the declined transaction created for this Card Decline.
	DeclinedTransactionID string `json:"declined_transaction_id"`
	// If the authorization was made via a Digital Wallet Token (such as an Apple
	// Pay
	// purchase), the identifier of the token that was used.
	DigitalWalletTokenID *string `json:"digital_wallet_token_id"`
	// The direction describes the direction the funds will move, either from the
	// cardholder to the merchant or from the merchant to the cardholder.
	Direction DeclinedTransactionSourceCardDeclineDirection `json:"direction"`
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
	NetworkDetails DeclinedTransactionSourceCardDeclineNetworkDetails `json:"network_details"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers DeclinedTransactionSourceCardDeclineNetworkIdentifiers `json:"network_identifiers"`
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
	ProcessingCategory DeclinedTransactionSourceCardDeclineProcessingCategory `json:"processing_category"`
	// The identifier of the Real-Time Decision sent to approve or decline this
	// transaction.
	RealTimeDecisionID *string `json:"real_time_decision_id"`
	// This is present if a specific decline reason was given in the real-time
	// decision.
	RealTimeDecisionReason *DeclinedTransactionSourceCardDeclineRealTimeDecisionReason `json:"real_time_decision_reason"`
	// Why the transaction was declined.
	Reason DeclinedTransactionSourceCardDeclineReason `json:"reason"`
	// The scheme fees associated with this card decline.
	SchemeFees []DeclinedTransactionSourceCardDeclineSchemeFee `json:"scheme_fees"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the
	// card
	// is transacting with.
	TerminalID *string `json:"terminal_id"`
	// Fields related to verification of cardholder-provided values.
	Verification DeclinedTransactionSourceCardDeclineVerification `json:"verification"`
}

// DeclinedTransactionSourceCardDeclineAdditionalAmounts additional amounts
// associated with the card authorization, such as ATM
// surcharges fees. These are usually a subset of the `amount` field and are
// used
// to provide more detailed information about the transaction.
type DeclinedTransactionSourceCardDeclineAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic *DeclinedTransactionSourceCardDeclineAdditionalAmountsClinic `json:"clinic"`
	// The part of this transaction amount that was for dental-related services.
	Dental *DeclinedTransactionSourceCardDeclineAdditionalAmountsDental `json:"dental"`
	// The original pre-authorized amount.
	Original *DeclinedTransactionSourceCardDeclineAdditionalAmountsOriginal `json:"original"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription *DeclinedTransactionSourceCardDeclineAdditionalAmountsPrescription `json:"prescription"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge *DeclinedTransactionSourceCardDeclineAdditionalAmountsSurcharge `json:"surcharge"`
	// The total amount of a series of incremental authorizations, optionally
	// provided.
	TotalCumulative *DeclinedTransactionSourceCardDeclineAdditionalAmountsTotalCumulative `json:"total_cumulative"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare *DeclinedTransactionSourceCardDeclineAdditionalAmountsTotalHealthcare `json:"total_healthcare"`
	// The part of this transaction amount that was for transit-related services.
	Transit *DeclinedTransactionSourceCardDeclineAdditionalAmountsTransit `json:"transit"`
	// An unknown additional amount.
	Unknown *DeclinedTransactionSourceCardDeclineAdditionalAmountsUnknown `json:"unknown"`
	// The part of this transaction amount that was for vision-related services.
	Vision *DeclinedTransactionSourceCardDeclineAdditionalAmountsVision `json:"vision"`
}

// DeclinedTransactionSourceCardDeclineAdditionalAmountsClinic the part of this
// transaction amount that was for clinic-related services.
type DeclinedTransactionSourceCardDeclineAdditionalAmountsClinic struct {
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

// DeclinedTransactionSourceCardDeclineAdditionalAmountsDental the part of this
// transaction amount that was for dental-related services.
type DeclinedTransactionSourceCardDeclineAdditionalAmountsDental struct {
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

// DeclinedTransactionSourceCardDeclineAdditionalAmountsOriginal the original
// pre-authorized amount.
type DeclinedTransactionSourceCardDeclineAdditionalAmountsOriginal struct {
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

// DeclinedTransactionSourceCardDeclineAdditionalAmountsPrescription the part
// of this transaction amount that was for healthcare prescriptions.
type DeclinedTransactionSourceCardDeclineAdditionalAmountsPrescription struct {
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

// DeclinedTransactionSourceCardDeclineAdditionalAmountsSurcharge the surcharge
// amount charged for this transaction by the merchant.
type DeclinedTransactionSourceCardDeclineAdditionalAmountsSurcharge struct {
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

// DeclinedTransactionSourceCardDeclineAdditionalAmountsTotalCumulative the
// total amount of a series of incremental authorizations, optionally provided.
type DeclinedTransactionSourceCardDeclineAdditionalAmountsTotalCumulative struct {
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

// DeclinedTransactionSourceCardDeclineAdditionalAmountsTotalHealthcare the
// total amount of healthcare-related additional amounts.
type DeclinedTransactionSourceCardDeclineAdditionalAmountsTotalHealthcare struct {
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

// DeclinedTransactionSourceCardDeclineAdditionalAmountsTransit the part of
// this transaction amount that was for transit-related services.
type DeclinedTransactionSourceCardDeclineAdditionalAmountsTransit struct {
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

// DeclinedTransactionSourceCardDeclineAdditionalAmountsUnknown an unknown
// additional amount.
type DeclinedTransactionSourceCardDeclineAdditionalAmountsUnknown struct {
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

// DeclinedTransactionSourceCardDeclineAdditionalAmountsVision the part of this
// transaction amount that was for vision-related services.
type DeclinedTransactionSourceCardDeclineAdditionalAmountsVision struct {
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

// DeclinedTransactionSourceCardDeclineNetworkDetails fields specific to the
// `network`.
type DeclinedTransactionSourceCardDeclineNetworkDetails struct {
	// The payment network used to process this card authorization.
	Category DeclinedTransactionSourceCardDeclineNetworkDetailsCategory `json:"category"`
	// Fields specific to the `pulse` network.
	Pulse *DeclinedTransactionSourceCardDeclineNetworkDetailsPulse `json:"pulse"`
	// Fields specific to the `visa` network.
	Visa *DeclinedTransactionSourceCardDeclineNetworkDetailsVisa `json:"visa"`
}

// DeclinedTransactionSourceCardDeclineNetworkDetailsPulse fields specific to
// the `pulse` network.
type DeclinedTransactionSourceCardDeclineNetworkDetailsPulse struct {
}

// DeclinedTransactionSourceCardDeclineNetworkDetailsVisa fields specific to
// the `visa` network.
type DeclinedTransactionSourceCardDeclineNetworkDetailsVisa struct {
	// For electronic commerce transactions, this identifies the level of security
	// used
	// in obtaining the customer's payment credential. For mail or telephone order
	// transactions, identifies the type of mail or telephone order.
	ElectronicCommerceIndicator *DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicator `json:"electronic_commerce_indicator"`
	// The method used to enter the cardholder's primary account number and card
	// expiration date.
	PointOfServiceEntryMode *DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryMode `json:"point_of_service_entry_mode"`
	// Only present when `actioner: network`. Describes why a card authorization
	// was
	// approved or declined by Visa through stand-in processing.
	StandInProcessingReason *DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReason `json:"stand_in_processing_reason"`
	// The capability of the terminal being used to read the card. Shows whether a
	// terminal can e.g., accept chip cards or if it only supports magnetic stripe
	// reads. This reflects the highest capability of the terminal — for example, a
	// terminal that supports both chip and magnetic stripe will be identified as
	// chip-capable.
	TerminalEntryCapability *DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapability `json:"terminal_entry_capability"`
}

// DeclinedTransactionSourceCardDeclineNetworkIdentifiers network-specific
// identifiers for a specific request or transaction.
type DeclinedTransactionSourceCardDeclineNetworkIdentifiers struct {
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

// DeclinedTransactionSourceCardDeclineSchemeFee models an Increase API object.
type DeclinedTransactionSourceCardDeclineSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee
	// was
	// created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency DeclinedTransactionSourceCardDeclineSchemeFeesCurrency `json:"currency"`
	// The type of fee being assessed.
	FeeType DeclinedTransactionSourceCardDeclineSchemeFeesFeeType `json:"fee_type"`
	// The fixed component of the fee, if applicable, given in major units of the
	// fee
	// amount.
	FixedComponent *string `json:"fixed_component"`
	// The variable rate component of the fee, if applicable, given as a decimal
	// (e.g.,
	// 0.015 for 1.5%).
	VariableRate *string `json:"variable_rate"`
}

// DeclinedTransactionSourceCardDeclineVerification fields related to
// verification of cardholder-provided values.
type DeclinedTransactionSourceCardDeclineVerification struct {
	// Fields related to verification of the Card Verification Code, a 3-digit code
	// on
	// the back of the card.
	CardVerificationCode DeclinedTransactionSourceCardDeclineVerificationCardVerificationCode `json:"card_verification_code"`
	// Cardholder address provided in the authorization request and the address on
	// file
	// we verified it against.
	CardholderAddress DeclinedTransactionSourceCardDeclineVerificationCardholderAddress `json:"cardholder_address"`
	// Cardholder name provided in the authorization request.
	CardholderName *DeclinedTransactionSourceCardDeclineVerificationCardholderName `json:"cardholder_name"`
}

// DeclinedTransactionSourceCardDeclineVerificationCardVerificationCode fields
// related to verification of the Card Verification Code, a 3-digit code on
// the back of the card.
type DeclinedTransactionSourceCardDeclineVerificationCardVerificationCode struct {
	// The result of verifying the Card Verification Code.
	Result DeclinedTransactionSourceCardDeclineVerificationCardVerificationCodeResult `json:"result"`
}

// DeclinedTransactionSourceCardDeclineVerificationCardholderAddress cardholder
// address provided in the authorization request and the address on file
// we verified it against.
type DeclinedTransactionSourceCardDeclineVerificationCardholderAddress struct {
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
	Result DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResult `json:"result"`
}

// DeclinedTransactionSourceCardDeclineVerificationCardholderName cardholder
// name provided in the authorization request.
type DeclinedTransactionSourceCardDeclineVerificationCardholderName struct {
	// The first name provided for verification in the authorization request.
	ProvidedFirstName *string `json:"provided_first_name"`
	// The last name provided for verification in the authorization request.
	ProvidedLastName *string `json:"provided_last_name"`
	// The middle name provided for verification in the authorization request.
	ProvidedMiddleName *string `json:"provided_middle_name"`
}

// DeclinedTransactionSourceCheckDecline A Check Decline object. This field
// will be present in the JSON response if and
// only if `category` is equal to `check_decline`.
type DeclinedTransactionSourceCheckDecline struct {
	// The declined amount in USD cents.
	Amount int64 `json:"amount"`
	// A computer-readable number printed on the MICR line of business checks,
	// usually
	// the check number. This is useful for positive pay checks, but can be
	// unreliably
	// transmitted by the bank of first deposit.
	AuxiliaryOnUs *string `json:"auxiliary_on_us"`
	// The identifier of the API File object containing an image of the back of the
	// declined check.
	BackImageFileID *string `json:"back_image_file_id"`
	// The identifier of the Check Transfer object associated with this decline.
	CheckTransferID *string `json:"check_transfer_id"`
	// The identifier of the API File object containing an image of the front of
	// the
	// declined check.
	FrontImageFileID *string `json:"front_image_file_id"`
	// The identifier of the Inbound Check Deposit object associated with this
	// decline.
	InboundCheckDepositID *string `json:"inbound_check_deposit_id"`
	// Why the check was declined.
	Reason DeclinedTransactionSourceCheckDeclineReason `json:"reason"`
}

// DeclinedTransactionSourceCheckDepositRejection A Check Deposit Rejection
// object. This field will be present in the JSON
// response if and only if `category` is equal to `check_deposit_rejection`.
type DeclinedTransactionSourceCheckDepositRejection struct {
	// The rejected amount in the minor unit of check's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount"`
	// The identifier of the Check Deposit that was rejected.
	CheckDepositID string `json:"check_deposit_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the check's
	// currency.
	Currency DeclinedTransactionSourceCheckDepositRejectionCurrency `json:"currency"`
	// The identifier of the associated declined transaction.
	DeclinedTransactionID string `json:"declined_transaction_id"`
	// Why the check deposit was rejected.
	Reason DeclinedTransactionSourceCheckDepositRejectionReason `json:"reason"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the check deposit was rejected.
	RejectedAt time.Time `json:"rejected_at"`
}

// DeclinedTransactionSourceInboundFednowTransferDecline an Inbound FedNow
// Transfer Decline object. This field will be present in the
// JSON response if and only if `category` is equal to
// `inbound_fednow_transfer_decline`.
type DeclinedTransactionSourceInboundFednowTransferDecline struct {
	// Why the transfer was declined.
	Reason DeclinedTransactionSourceInboundFednowTransferDeclineReason `json:"reason"`
	// The identifier of the FedNow Transfer that led to this declined transaction.
	TransferID string `json:"transfer_id"`
}

// DeclinedTransactionSourceInboundRealTimePaymentsTransferDecline an Inbound
// Real-Time Payments Transfer Decline object. This field will be
// present in the JSON response if and only if `category` is equal to
// `inbound_real_time_payments_transfer_decline`.
type DeclinedTransactionSourceInboundRealTimePaymentsTransferDecline struct {
	// The declined amount in the minor unit of the destination account currency.
	// For
	// dollars, for example, this is cents.
	Amount int64 `json:"amount"`
	// The name the sender of the transfer specified as the recipient of the
	// transfer.
	CreditorName string `json:"creditor_name"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code of the declined
	// transfer's currency. This will always be "USD" for a Real-Time Payments
	// transfer.
	Currency DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineCurrency `json:"currency"`
	// The account number of the account that sent the transfer.
	DebtorAccountNumber string `json:"debtor_account_number"`
	// The name provided by the sender of the transfer.
	DebtorName string `json:"debtor_name"`
	// The routing number of the account that sent the transfer.
	DebtorRoutingNumber string `json:"debtor_routing_number"`
	// Why the transfer was declined.
	Reason DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReason `json:"reason"`
	// The Real-Time Payments network identification of the declined transfer.
	TransactionIdentification string `json:"transaction_identification"`
	// The identifier of the Real-Time Payments Transfer that led to this
	// Transaction.
	TransferID string `json:"transfer_id"`
	// Additional information included with the transfer.
	UnstructuredRemittanceInformation *string `json:"unstructured_remittance_information"`
}

// DeclinedTransactionSourceOther if the category of this Transaction source is
// equal to `other`, this field will
// contain an empty object, otherwise it will contain null.
type DeclinedTransactionSourceOther struct {
}

// DeclinedTransactionSourceWireDecline A Wire Decline object. This field will
// be present in the JSON response if and
// only if `category` is equal to `wire_decline`.
type DeclinedTransactionSourceWireDecline struct {
	// The identifier of the Inbound Wire Transfer that was declined.
	InboundWireTransferID string `json:"inbound_wire_transfer_id"`
	// Why the wire transfer was declined.
	Reason DeclinedTransactionSourceWireDeclineReason `json:"reason"`
}

// DeclinedTransactionListParams models an Increase API object.
type DeclinedTransactionListParams struct {
	// Filter Declined Transactions to ones belonging to the specified Account.
	AccountID *string                                 `json:"account_id,omitempty"`
	Category  *DeclinedTransactionListParamsCategory  `json:"category,omitempty"`
	CreatedAt *DeclinedTransactionListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
	// Filter Declined Transactions to those belonging to the specified route.
	RouteID *string `json:"route_id,omitempty"`
}

// DeclinedTransactionListParamsCategory models an Increase API object.
type DeclinedTransactionListParamsCategory struct {
	// Return results whose value is in the provided list. For GET requests, this
	// should be encoded as a comma-delimited string, such as `?in=one,two,three`.
	In []DeclinedTransactionListParamsCategoryIn `json:"in,omitempty"`
}

// DeclinedTransactionListParamsCreatedAt models an Increase API object.
type DeclinedTransactionListParamsCreatedAt struct {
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

// DeclinedTransactionCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the Declined
// Transaction's currency. This will match the currency on the Declined
// Transaction's Account.
type DeclinedTransactionCurrency string

const (
	DeclinedTransactionCurrencyUsd DeclinedTransactionCurrency = "USD"
)

// IsKnown reports whether DeclinedTransactionCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionCurrency) IsKnown() bool {
	return r == DeclinedTransactionCurrencyUsd
}

// DeclinedTransactionRouteType the type of the route this Declined Transaction
// came through.
type DeclinedTransactionRouteType string

const (
	DeclinedTransactionRouteTypeAccountNumber DeclinedTransactionRouteType = "account_number"
	DeclinedTransactionRouteTypeCard          DeclinedTransactionRouteType = "card"
	DeclinedTransactionRouteTypeLockbox       DeclinedTransactionRouteType = "lockbox"
)

// IsKnown reports whether DeclinedTransactionRouteType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionRouteType) IsKnown() bool {
	switch r {
	case DeclinedTransactionRouteTypeAccountNumber, DeclinedTransactionRouteTypeCard, DeclinedTransactionRouteTypeLockbox:
		return true
	}
	return false
}

// DeclinedTransactionSourceCategory the type of the resource. We may add
// additional possible values for this enum
// over time; your application should be able to handle such additions
// gracefully.
type DeclinedTransactionSourceCategory string

const (
	DeclinedTransactionSourceCategoryACHDecline                             DeclinedTransactionSourceCategory = "ach_decline"
	DeclinedTransactionSourceCategoryCardDecline                            DeclinedTransactionSourceCategory = "card_decline"
	DeclinedTransactionSourceCategoryCheckDecline                           DeclinedTransactionSourceCategory = "check_decline"
	DeclinedTransactionSourceCategoryInboundRealTimePaymentsTransferDecline DeclinedTransactionSourceCategory = "inbound_real_time_payments_transfer_decline"
	DeclinedTransactionSourceCategoryInboundFednowTransferDecline           DeclinedTransactionSourceCategory = "inbound_fednow_transfer_decline"
	DeclinedTransactionSourceCategoryWireDecline                            DeclinedTransactionSourceCategory = "wire_decline"
	DeclinedTransactionSourceCategoryCheckDepositRejection                  DeclinedTransactionSourceCategory = "check_deposit_rejection"
	DeclinedTransactionSourceCategoryOther                                  DeclinedTransactionSourceCategory = "other"
)

// IsKnown reports whether DeclinedTransactionSourceCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceCategory) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceCategoryACHDecline, DeclinedTransactionSourceCategoryCardDecline, DeclinedTransactionSourceCategoryCheckDecline, DeclinedTransactionSourceCategoryInboundRealTimePaymentsTransferDecline, DeclinedTransactionSourceCategoryInboundFednowTransferDecline, DeclinedTransactionSourceCategoryWireDecline, DeclinedTransactionSourceCategoryCheckDepositRejection, DeclinedTransactionSourceCategoryOther:
		return true
	}
	return false
}

// DeclinedTransactionSourceACHDeclineReason why the ACH transfer was declined.
type DeclinedTransactionSourceACHDeclineReason string

const (
	DeclinedTransactionSourceACHDeclineReasonACHRouteCanceled                                            DeclinedTransactionSourceACHDeclineReason = "ach_route_canceled"
	DeclinedTransactionSourceACHDeclineReasonACHRouteDisabled                                            DeclinedTransactionSourceACHDeclineReason = "ach_route_disabled"
	DeclinedTransactionSourceACHDeclineReasonBreachesLimit                                               DeclinedTransactionSourceACHDeclineReason = "breaches_limit"
	DeclinedTransactionSourceACHDeclineReasonEntityNotActive                                             DeclinedTransactionSourceACHDeclineReason = "entity_not_active"
	DeclinedTransactionSourceACHDeclineReasonGroupLocked                                                 DeclinedTransactionSourceACHDeclineReason = "group_locked"
	DeclinedTransactionSourceACHDeclineReasonTransactionNotAllowed                                       DeclinedTransactionSourceACHDeclineReason = "transaction_not_allowed"
	DeclinedTransactionSourceACHDeclineReasonReturnedPerOdfiRequest                                      DeclinedTransactionSourceACHDeclineReason = "returned_per_odfi_request"
	DeclinedTransactionSourceACHDeclineReasonUserInitiated                                               DeclinedTransactionSourceACHDeclineReason = "user_initiated"
	DeclinedTransactionSourceACHDeclineReasonInsufficientFunds                                           DeclinedTransactionSourceACHDeclineReason = "insufficient_funds"
	DeclinedTransactionSourceACHDeclineReasonAuthorizationRevokedByCustomer                              DeclinedTransactionSourceACHDeclineReason = "authorization_revoked_by_customer"
	DeclinedTransactionSourceACHDeclineReasonPaymentStopped                                              DeclinedTransactionSourceACHDeclineReason = "payment_stopped"
	DeclinedTransactionSourceACHDeclineReasonCustomerAdvisedUnauthorizedImproperIneligibleOrIncomplete   DeclinedTransactionSourceACHDeclineReason = "customer_advised_unauthorized_improper_ineligible_or_incomplete"
	DeclinedTransactionSourceACHDeclineReasonRepresentativePayeeDeceasedOrUnableToContinueInThatCapacity DeclinedTransactionSourceACHDeclineReason = "representative_payee_deceased_or_unable_to_continue_in_that_capacity"
	DeclinedTransactionSourceACHDeclineReasonBeneficiaryOrAccountHolderDeceased                          DeclinedTransactionSourceACHDeclineReason = "beneficiary_or_account_holder_deceased"
	DeclinedTransactionSourceACHDeclineReasonCreditEntryRefusedByReceiver                                DeclinedTransactionSourceACHDeclineReason = "credit_entry_refused_by_receiver"
	DeclinedTransactionSourceACHDeclineReasonDuplicateEntry                                              DeclinedTransactionSourceACHDeclineReason = "duplicate_entry"
	DeclinedTransactionSourceACHDeclineReasonCorporateCustomerAdvisedNotAuthorized                       DeclinedTransactionSourceACHDeclineReason = "corporate_customer_advised_not_authorized"
)

// IsKnown reports whether DeclinedTransactionSourceACHDeclineReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceACHDeclineReason) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceACHDeclineReasonACHRouteCanceled, DeclinedTransactionSourceACHDeclineReasonACHRouteDisabled, DeclinedTransactionSourceACHDeclineReasonBreachesLimit, DeclinedTransactionSourceACHDeclineReasonEntityNotActive, DeclinedTransactionSourceACHDeclineReasonGroupLocked, DeclinedTransactionSourceACHDeclineReasonTransactionNotAllowed, DeclinedTransactionSourceACHDeclineReasonReturnedPerOdfiRequest, DeclinedTransactionSourceACHDeclineReasonUserInitiated, DeclinedTransactionSourceACHDeclineReasonInsufficientFunds, DeclinedTransactionSourceACHDeclineReasonAuthorizationRevokedByCustomer, DeclinedTransactionSourceACHDeclineReasonPaymentStopped, DeclinedTransactionSourceACHDeclineReasonCustomerAdvisedUnauthorizedImproperIneligibleOrIncomplete, DeclinedTransactionSourceACHDeclineReasonRepresentativePayeeDeceasedOrUnableToContinueInThatCapacity, DeclinedTransactionSourceACHDeclineReasonBeneficiaryOrAccountHolderDeceased, DeclinedTransactionSourceACHDeclineReasonCreditEntryRefusedByReceiver, DeclinedTransactionSourceACHDeclineReasonDuplicateEntry, DeclinedTransactionSourceACHDeclineReasonCorporateCustomerAdvisedNotAuthorized:
		return true
	}
	return false
}

// DeclinedTransactionSourceACHDeclineType A constant representing the object's
// type. For this resource it will always be
// `ach_decline`.
type DeclinedTransactionSourceACHDeclineType string

const (
	DeclinedTransactionSourceACHDeclineTypeACHDecline DeclinedTransactionSourceACHDeclineType = "ach_decline"
)

// IsKnown reports whether DeclinedTransactionSourceACHDeclineType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceACHDeclineType) IsKnown() bool {
	return r == DeclinedTransactionSourceACHDeclineTypeACHDecline
}

// DeclinedTransactionSourceCardDeclineActioner whether this authorization was
// approved by Increase, the card network through
// stand-in processing, or the user through a real-time decision.
type DeclinedTransactionSourceCardDeclineActioner string

const (
	DeclinedTransactionSourceCardDeclineActionerUser     DeclinedTransactionSourceCardDeclineActioner = "user"
	DeclinedTransactionSourceCardDeclineActionerIncrease DeclinedTransactionSourceCardDeclineActioner = "increase"
	DeclinedTransactionSourceCardDeclineActionerNetwork  DeclinedTransactionSourceCardDeclineActioner = "network"
)

// IsKnown reports whether DeclinedTransactionSourceCardDeclineActioner is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceCardDeclineActioner) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceCardDeclineActionerUser, DeclinedTransactionSourceCardDeclineActionerIncrease, DeclinedTransactionSourceCardDeclineActionerNetwork:
		return true
	}
	return false
}

// DeclinedTransactionSourceCardDeclineCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the destination
// account currency.
type DeclinedTransactionSourceCardDeclineCurrency string

const (
	DeclinedTransactionSourceCardDeclineCurrencyUsd DeclinedTransactionSourceCardDeclineCurrency = "USD"
)

// IsKnown reports whether DeclinedTransactionSourceCardDeclineCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceCardDeclineCurrency) IsKnown() bool {
	return r == DeclinedTransactionSourceCardDeclineCurrencyUsd
}

// DeclinedTransactionSourceCardDeclineDirection the direction describes the
// direction the funds will move, either from the
// cardholder to the merchant or from the merchant to the cardholder.
type DeclinedTransactionSourceCardDeclineDirection string

const (
	DeclinedTransactionSourceCardDeclineDirectionSettlement DeclinedTransactionSourceCardDeclineDirection = "settlement"
	DeclinedTransactionSourceCardDeclineDirectionRefund     DeclinedTransactionSourceCardDeclineDirection = "refund"
)

// IsKnown reports whether DeclinedTransactionSourceCardDeclineDirection is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceCardDeclineDirection) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceCardDeclineDirectionSettlement, DeclinedTransactionSourceCardDeclineDirectionRefund:
		return true
	}
	return false
}

// DeclinedTransactionSourceCardDeclineNetworkDetailsCategory the payment
// network used to process this card authorization.
type DeclinedTransactionSourceCardDeclineNetworkDetailsCategory string

const (
	DeclinedTransactionSourceCardDeclineNetworkDetailsCategoryVisa  DeclinedTransactionSourceCardDeclineNetworkDetailsCategory = "visa"
	DeclinedTransactionSourceCardDeclineNetworkDetailsCategoryPulse DeclinedTransactionSourceCardDeclineNetworkDetailsCategory = "pulse"
)

// IsKnown reports whether DeclinedTransactionSourceCardDeclineNetworkDetailsCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceCardDeclineNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceCardDeclineNetworkDetailsCategoryVisa, DeclinedTransactionSourceCardDeclineNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicator for
// electronic commerce transactions, this identifies the level of security used
// in obtaining the customer's payment credential. For mail or telephone order
// transactions, identifies the type of mail or telephone order.
type DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicator string

const (
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder                                          DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "mail_phone_order"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorRecurring                                               DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "recurring"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorInstallment                                             DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "installment"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder                                   DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "unknown_mail_phone_order"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce                                DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "secure_electronic_commerce"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction_at_3ds_capable_merchant"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction                     DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction                                    DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicator = "non_secure_transaction"
)

// IsKnown reports whether DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicator) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorRecurring, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorInstallment, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction:
		return true
	}
	return false
}

// DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryMode the
// method used to enter the cardholder's primary account number and card
// expiration date.
type DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryMode string

const (
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeUnknown                    DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "unknown"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeManual                     DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "manual"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv        DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe_no_cvv"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeOpticalCode                DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "optical_code"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard      DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeContactless                DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "contactless"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile           DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "credential_on_file"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe             DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe  DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "contactless_magnetic_stripe"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card_no_cvv"
)

// IsKnown reports whether DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryMode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryMode) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeUnknown, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeManual, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeOpticalCode, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeContactless, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv:
		return true
	}
	return false
}

// DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReason only
// present when `actioner: network`. Describes why a card authorization was
// approved or declined by Visa through stand-in processing.
type DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReason string

const (
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReasonIssuerError                                              DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReason = "issuer_error"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard                                      DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReason = "invalid_physical_card"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram                                        DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReason = "invalid_cryptogram"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue         DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReason = "invalid_cardholder_authentication_verification_value"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReasonInternalVisaError                                        DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReason = "internal_visa_error"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReason = "merchant_transaction_advisory_service_authentication_required"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock                      DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReason = "payment_fraud_disruption_acquirer_block"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReasonOther                                                    DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReason = "other"
)

// IsKnown reports whether DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReason) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReasonIssuerError, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReasonInternalVisaError, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaStandInProcessingReasonOther:
		return true
	}
	return false
}

// DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapability the
// capability of the terminal being used to read the card. Shows whether a
// terminal can e.g., accept chip cards or if it only supports magnetic stripe
// reads. This reflects the highest capability of the terminal — for example, a
// terminal that supports both chip and magnetic stripe will be identified as
// chip-capable.
type DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapability string

const (
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapabilityUnknown                     DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapability = "unknown"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed             DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapability = "terminal_not_used"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe              DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapability = "magnetic_stripe"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapabilityBarcode                     DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapability = "barcode"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapability = "optical_character_recognition"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless           DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapability = "chip_or_contactless"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly             DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapability = "contactless_only"
	DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapabilityNoCapability                DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapability = "no_capability"
)

// IsKnown reports whether DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapability is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapability) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapabilityUnknown, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapabilityBarcode, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly, DeclinedTransactionSourceCardDeclineNetworkDetailsVisaTerminalEntryCapabilityNoCapability:
		return true
	}
	return false
}

// DeclinedTransactionSourceCardDeclineProcessingCategory the processing
// category describes the intent behind the authorization, such as
// whether it was used for bill payments or an automatic fuel dispenser.
type DeclinedTransactionSourceCardDeclineProcessingCategory string

const (
	DeclinedTransactionSourceCardDeclineProcessingCategoryAccountFunding         DeclinedTransactionSourceCardDeclineProcessingCategory = "account_funding"
	DeclinedTransactionSourceCardDeclineProcessingCategoryAutomaticFuelDispenser DeclinedTransactionSourceCardDeclineProcessingCategory = "automatic_fuel_dispenser"
	DeclinedTransactionSourceCardDeclineProcessingCategoryBillPayment            DeclinedTransactionSourceCardDeclineProcessingCategory = "bill_payment"
	DeclinedTransactionSourceCardDeclineProcessingCategoryOriginalCredit         DeclinedTransactionSourceCardDeclineProcessingCategory = "original_credit"
	DeclinedTransactionSourceCardDeclineProcessingCategoryPurchase               DeclinedTransactionSourceCardDeclineProcessingCategory = "purchase"
	DeclinedTransactionSourceCardDeclineProcessingCategoryQuasiCash              DeclinedTransactionSourceCardDeclineProcessingCategory = "quasi_cash"
	DeclinedTransactionSourceCardDeclineProcessingCategoryRefund                 DeclinedTransactionSourceCardDeclineProcessingCategory = "refund"
	DeclinedTransactionSourceCardDeclineProcessingCategoryCashDisbursement       DeclinedTransactionSourceCardDeclineProcessingCategory = "cash_disbursement"
	DeclinedTransactionSourceCardDeclineProcessingCategoryCashDeposit            DeclinedTransactionSourceCardDeclineProcessingCategory = "cash_deposit"
	DeclinedTransactionSourceCardDeclineProcessingCategoryBalanceInquiry         DeclinedTransactionSourceCardDeclineProcessingCategory = "balance_inquiry"
	DeclinedTransactionSourceCardDeclineProcessingCategoryUnknown                DeclinedTransactionSourceCardDeclineProcessingCategory = "unknown"
)

// IsKnown reports whether DeclinedTransactionSourceCardDeclineProcessingCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceCardDeclineProcessingCategory) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceCardDeclineProcessingCategoryAccountFunding, DeclinedTransactionSourceCardDeclineProcessingCategoryAutomaticFuelDispenser, DeclinedTransactionSourceCardDeclineProcessingCategoryBillPayment, DeclinedTransactionSourceCardDeclineProcessingCategoryOriginalCredit, DeclinedTransactionSourceCardDeclineProcessingCategoryPurchase, DeclinedTransactionSourceCardDeclineProcessingCategoryQuasiCash, DeclinedTransactionSourceCardDeclineProcessingCategoryRefund, DeclinedTransactionSourceCardDeclineProcessingCategoryCashDisbursement, DeclinedTransactionSourceCardDeclineProcessingCategoryCashDeposit, DeclinedTransactionSourceCardDeclineProcessingCategoryBalanceInquiry, DeclinedTransactionSourceCardDeclineProcessingCategoryUnknown:
		return true
	}
	return false
}

// DeclinedTransactionSourceCardDeclineRealTimeDecisionReason this is present
// if a specific decline reason was given in the real-time
// decision.
type DeclinedTransactionSourceCardDeclineRealTimeDecisionReason string

const (
	DeclinedTransactionSourceCardDeclineRealTimeDecisionReasonInsufficientFunds       DeclinedTransactionSourceCardDeclineRealTimeDecisionReason = "insufficient_funds"
	DeclinedTransactionSourceCardDeclineRealTimeDecisionReasonTransactionNeverAllowed DeclinedTransactionSourceCardDeclineRealTimeDecisionReason = "transaction_never_allowed"
	DeclinedTransactionSourceCardDeclineRealTimeDecisionReasonExceedsApprovalLimit    DeclinedTransactionSourceCardDeclineRealTimeDecisionReason = "exceeds_approval_limit"
	DeclinedTransactionSourceCardDeclineRealTimeDecisionReasonCardTemporarilyDisabled DeclinedTransactionSourceCardDeclineRealTimeDecisionReason = "card_temporarily_disabled"
	DeclinedTransactionSourceCardDeclineRealTimeDecisionReasonSuspectedFraud          DeclinedTransactionSourceCardDeclineRealTimeDecisionReason = "suspected_fraud"
	DeclinedTransactionSourceCardDeclineRealTimeDecisionReasonOther                   DeclinedTransactionSourceCardDeclineRealTimeDecisionReason = "other"
)

// IsKnown reports whether DeclinedTransactionSourceCardDeclineRealTimeDecisionReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceCardDeclineRealTimeDecisionReason) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceCardDeclineRealTimeDecisionReasonInsufficientFunds, DeclinedTransactionSourceCardDeclineRealTimeDecisionReasonTransactionNeverAllowed, DeclinedTransactionSourceCardDeclineRealTimeDecisionReasonExceedsApprovalLimit, DeclinedTransactionSourceCardDeclineRealTimeDecisionReasonCardTemporarilyDisabled, DeclinedTransactionSourceCardDeclineRealTimeDecisionReasonSuspectedFraud, DeclinedTransactionSourceCardDeclineRealTimeDecisionReasonOther:
		return true
	}
	return false
}

// DeclinedTransactionSourceCardDeclineReason why the transaction was declined.
type DeclinedTransactionSourceCardDeclineReason string

const (
	DeclinedTransactionSourceCardDeclineReasonAccountClosed                DeclinedTransactionSourceCardDeclineReason = "account_closed"
	DeclinedTransactionSourceCardDeclineReasonCardNotActive                DeclinedTransactionSourceCardDeclineReason = "card_not_active"
	DeclinedTransactionSourceCardDeclineReasonCardCanceled                 DeclinedTransactionSourceCardDeclineReason = "card_canceled"
	DeclinedTransactionSourceCardDeclineReasonPhysicalCardNotActive        DeclinedTransactionSourceCardDeclineReason = "physical_card_not_active"
	DeclinedTransactionSourceCardDeclineReasonEntityNotActive              DeclinedTransactionSourceCardDeclineReason = "entity_not_active"
	DeclinedTransactionSourceCardDeclineReasonGroupLocked                  DeclinedTransactionSourceCardDeclineReason = "group_locked"
	DeclinedTransactionSourceCardDeclineReasonInsufficientFunds            DeclinedTransactionSourceCardDeclineReason = "insufficient_funds"
	DeclinedTransactionSourceCardDeclineReasonCvv2Mismatch                 DeclinedTransactionSourceCardDeclineReason = "cvv2_mismatch"
	DeclinedTransactionSourceCardDeclineReasonPinMismatch                  DeclinedTransactionSourceCardDeclineReason = "pin_mismatch"
	DeclinedTransactionSourceCardDeclineReasonCardExpirationMismatch       DeclinedTransactionSourceCardDeclineReason = "card_expiration_mismatch"
	DeclinedTransactionSourceCardDeclineReasonTransactionNotAllowed        DeclinedTransactionSourceCardDeclineReason = "transaction_not_allowed"
	DeclinedTransactionSourceCardDeclineReasonBreachesLimit                DeclinedTransactionSourceCardDeclineReason = "breaches_limit"
	DeclinedTransactionSourceCardDeclineReasonWebhookDeclined              DeclinedTransactionSourceCardDeclineReason = "webhook_declined"
	DeclinedTransactionSourceCardDeclineReasonWebhookTimedOut              DeclinedTransactionSourceCardDeclineReason = "webhook_timed_out"
	DeclinedTransactionSourceCardDeclineReasonDeclinedByStandInProcessing  DeclinedTransactionSourceCardDeclineReason = "declined_by_stand_in_processing"
	DeclinedTransactionSourceCardDeclineReasonInvalidPhysicalCard          DeclinedTransactionSourceCardDeclineReason = "invalid_physical_card"
	DeclinedTransactionSourceCardDeclineReasonMissingOriginalAuthorization DeclinedTransactionSourceCardDeclineReason = "missing_original_authorization"
	DeclinedTransactionSourceCardDeclineReasonInvalidCryptogram            DeclinedTransactionSourceCardDeclineReason = "invalid_cryptogram"
	DeclinedTransactionSourceCardDeclineReasonFailed3DSAuthentication      DeclinedTransactionSourceCardDeclineReason = "failed_3ds_authentication"
	DeclinedTransactionSourceCardDeclineReasonSuspectedCardTesting         DeclinedTransactionSourceCardDeclineReason = "suspected_card_testing"
	DeclinedTransactionSourceCardDeclineReasonSuspectedFraud               DeclinedTransactionSourceCardDeclineReason = "suspected_fraud"
)

// IsKnown reports whether DeclinedTransactionSourceCardDeclineReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceCardDeclineReason) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceCardDeclineReasonAccountClosed, DeclinedTransactionSourceCardDeclineReasonCardNotActive, DeclinedTransactionSourceCardDeclineReasonCardCanceled, DeclinedTransactionSourceCardDeclineReasonPhysicalCardNotActive, DeclinedTransactionSourceCardDeclineReasonEntityNotActive, DeclinedTransactionSourceCardDeclineReasonGroupLocked, DeclinedTransactionSourceCardDeclineReasonInsufficientFunds, DeclinedTransactionSourceCardDeclineReasonCvv2Mismatch, DeclinedTransactionSourceCardDeclineReasonPinMismatch, DeclinedTransactionSourceCardDeclineReasonCardExpirationMismatch, DeclinedTransactionSourceCardDeclineReasonTransactionNotAllowed, DeclinedTransactionSourceCardDeclineReasonBreachesLimit, DeclinedTransactionSourceCardDeclineReasonWebhookDeclined, DeclinedTransactionSourceCardDeclineReasonWebhookTimedOut, DeclinedTransactionSourceCardDeclineReasonDeclinedByStandInProcessing, DeclinedTransactionSourceCardDeclineReasonInvalidPhysicalCard, DeclinedTransactionSourceCardDeclineReasonMissingOriginalAuthorization, DeclinedTransactionSourceCardDeclineReasonInvalidCryptogram, DeclinedTransactionSourceCardDeclineReasonFailed3DSAuthentication, DeclinedTransactionSourceCardDeclineReasonSuspectedCardTesting, DeclinedTransactionSourceCardDeclineReasonSuspectedFraud:
		return true
	}
	return false
}

// DeclinedTransactionSourceCardDeclineSchemeFeesCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type DeclinedTransactionSourceCardDeclineSchemeFeesCurrency string

const (
	DeclinedTransactionSourceCardDeclineSchemeFeesCurrencyUsd DeclinedTransactionSourceCardDeclineSchemeFeesCurrency = "USD"
)

// IsKnown reports whether DeclinedTransactionSourceCardDeclineSchemeFeesCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceCardDeclineSchemeFeesCurrency) IsKnown() bool {
	return r == DeclinedTransactionSourceCardDeclineSchemeFeesCurrencyUsd
}

// DeclinedTransactionSourceCardDeclineSchemeFeesFeeType the type of fee being
// assessed.
type DeclinedTransactionSourceCardDeclineSchemeFeesFeeType string

const (
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_authorization_address_verification_service"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAdvancedAuthorization                         DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_advanced_authorization"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaMessageTransmission                           DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_message_transmission"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAccountVerificationDomestic                   DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_account_verification_domestic"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAccountVerificationInternational              DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_account_verification_international"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAccountVerificationCanada                     DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_account_verification_canada"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaPurchaseDomestic                              DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_purchase_domestic"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaPurchaseInternational                         DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_purchase_international"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaCreditPurchaseToken                           DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_credit_purchase_token"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaDebitPurchaseToken                            DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_debit_purchase_token"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaClearingTransmission                          DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_clearing_transmission"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaDirectAuthorization                           DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_direct_authorization"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaDirectTransactionDomestic                     DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_direct_transaction_domestic"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaServiceCommercialCredit                       DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_service_commercial_credit"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypePulseSwitchFee                                    DeclinedTransactionSourceCardDeclineSchemeFeesFeeType = "pulse_switch_fee"
)

// IsKnown reports whether DeclinedTransactionSourceCardDeclineSchemeFeesFeeType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceCardDeclineSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAdvancedAuthorization, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaMessageTransmission, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAccountVerificationDomestic, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAccountVerificationInternational, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAccountVerificationCanada, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaCorporateAcceptanceFee, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaPurchaseDomestic, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaPurchaseInternational, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaCreditPurchaseToken, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaDebitPurchaseToken, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaClearingTransmission, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaDirectAuthorization, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaDirectTransactionDomestic, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaServiceCommercialCredit, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, DeclinedTransactionSourceCardDeclineSchemeFeesFeeTypePulseSwitchFee:
		return true
	}
	return false
}

// DeclinedTransactionSourceCardDeclineVerificationCardVerificationCodeResult the
// result of verifying the Card Verification Code.
type DeclinedTransactionSourceCardDeclineVerificationCardVerificationCodeResult string

const (
	DeclinedTransactionSourceCardDeclineVerificationCardVerificationCodeResultNotChecked DeclinedTransactionSourceCardDeclineVerificationCardVerificationCodeResult = "not_checked"
	DeclinedTransactionSourceCardDeclineVerificationCardVerificationCodeResultMatch      DeclinedTransactionSourceCardDeclineVerificationCardVerificationCodeResult = "match"
	DeclinedTransactionSourceCardDeclineVerificationCardVerificationCodeResultNoMatch    DeclinedTransactionSourceCardDeclineVerificationCardVerificationCodeResult = "no_match"
)

// IsKnown reports whether DeclinedTransactionSourceCardDeclineVerificationCardVerificationCodeResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceCardDeclineVerificationCardVerificationCodeResult) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceCardDeclineVerificationCardVerificationCodeResultNotChecked, DeclinedTransactionSourceCardDeclineVerificationCardVerificationCodeResultMatch, DeclinedTransactionSourceCardDeclineVerificationCardVerificationCodeResultNoMatch:
		return true
	}
	return false
}

// DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResult the
// address verification result returned to the card network.
type DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResult string

const (
	DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResultNotChecked                       DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResult = "not_checked"
	DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResultMatch                            DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResult = "match"
	DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResultNoMatch                          DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResult = "no_match"
	DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

// IsKnown reports whether DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResultNotChecked, DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResultMatch, DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResultNoMatch, DeclinedTransactionSourceCardDeclineVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// DeclinedTransactionSourceCheckDeclineReason why the check was declined.
type DeclinedTransactionSourceCheckDeclineReason string

const (
	DeclinedTransactionSourceCheckDeclineReasonACHRouteDisabled     DeclinedTransactionSourceCheckDeclineReason = "ach_route_disabled"
	DeclinedTransactionSourceCheckDeclineReasonACHRouteCanceled     DeclinedTransactionSourceCheckDeclineReason = "ach_route_canceled"
	DeclinedTransactionSourceCheckDeclineReasonAlteredOrFictitious  DeclinedTransactionSourceCheckDeclineReason = "altered_or_fictitious"
	DeclinedTransactionSourceCheckDeclineReasonBreachesLimit        DeclinedTransactionSourceCheckDeclineReason = "breaches_limit"
	DeclinedTransactionSourceCheckDeclineReasonEndorsementIrregular DeclinedTransactionSourceCheckDeclineReason = "endorsement_irregular"
	DeclinedTransactionSourceCheckDeclineReasonEntityNotActive      DeclinedTransactionSourceCheckDeclineReason = "entity_not_active"
	DeclinedTransactionSourceCheckDeclineReasonGroupLocked          DeclinedTransactionSourceCheckDeclineReason = "group_locked"
	DeclinedTransactionSourceCheckDeclineReasonInsufficientFunds    DeclinedTransactionSourceCheckDeclineReason = "insufficient_funds"
	DeclinedTransactionSourceCheckDeclineReasonStopPaymentRequested DeclinedTransactionSourceCheckDeclineReason = "stop_payment_requested"
	DeclinedTransactionSourceCheckDeclineReasonDuplicatePresentment DeclinedTransactionSourceCheckDeclineReason = "duplicate_presentment"
	DeclinedTransactionSourceCheckDeclineReasonNotAuthorized        DeclinedTransactionSourceCheckDeclineReason = "not_authorized"
	DeclinedTransactionSourceCheckDeclineReasonAmountMismatch       DeclinedTransactionSourceCheckDeclineReason = "amount_mismatch"
	DeclinedTransactionSourceCheckDeclineReasonNotOurItem           DeclinedTransactionSourceCheckDeclineReason = "not_our_item"
	DeclinedTransactionSourceCheckDeclineReasonNoAccountNumberFound DeclinedTransactionSourceCheckDeclineReason = "no_account_number_found"
	DeclinedTransactionSourceCheckDeclineReasonReferToImage         DeclinedTransactionSourceCheckDeclineReason = "refer_to_image"
	DeclinedTransactionSourceCheckDeclineReasonUnableToProcess      DeclinedTransactionSourceCheckDeclineReason = "unable_to_process"
	DeclinedTransactionSourceCheckDeclineReasonUnusableImage        DeclinedTransactionSourceCheckDeclineReason = "unusable_image"
	DeclinedTransactionSourceCheckDeclineReasonUserInitiated        DeclinedTransactionSourceCheckDeclineReason = "user_initiated"
)

// IsKnown reports whether DeclinedTransactionSourceCheckDeclineReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceCheckDeclineReason) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceCheckDeclineReasonACHRouteDisabled, DeclinedTransactionSourceCheckDeclineReasonACHRouteCanceled, DeclinedTransactionSourceCheckDeclineReasonAlteredOrFictitious, DeclinedTransactionSourceCheckDeclineReasonBreachesLimit, DeclinedTransactionSourceCheckDeclineReasonEndorsementIrregular, DeclinedTransactionSourceCheckDeclineReasonEntityNotActive, DeclinedTransactionSourceCheckDeclineReasonGroupLocked, DeclinedTransactionSourceCheckDeclineReasonInsufficientFunds, DeclinedTransactionSourceCheckDeclineReasonStopPaymentRequested, DeclinedTransactionSourceCheckDeclineReasonDuplicatePresentment, DeclinedTransactionSourceCheckDeclineReasonNotAuthorized, DeclinedTransactionSourceCheckDeclineReasonAmountMismatch, DeclinedTransactionSourceCheckDeclineReasonNotOurItem, DeclinedTransactionSourceCheckDeclineReasonNoAccountNumberFound, DeclinedTransactionSourceCheckDeclineReasonReferToImage, DeclinedTransactionSourceCheckDeclineReasonUnableToProcess, DeclinedTransactionSourceCheckDeclineReasonUnusableImage, DeclinedTransactionSourceCheckDeclineReasonUserInitiated:
		return true
	}
	return false
}

// DeclinedTransactionSourceCheckDepositRejectionCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the check's
// currency.
type DeclinedTransactionSourceCheckDepositRejectionCurrency string

const (
	DeclinedTransactionSourceCheckDepositRejectionCurrencyUsd DeclinedTransactionSourceCheckDepositRejectionCurrency = "USD"
)

// IsKnown reports whether DeclinedTransactionSourceCheckDepositRejectionCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceCheckDepositRejectionCurrency) IsKnown() bool {
	return r == DeclinedTransactionSourceCheckDepositRejectionCurrencyUsd
}

// DeclinedTransactionSourceCheckDepositRejectionReason why the check deposit
// was rejected.
type DeclinedTransactionSourceCheckDepositRejectionReason string

const (
	DeclinedTransactionSourceCheckDepositRejectionReasonIncompleteImage             DeclinedTransactionSourceCheckDepositRejectionReason = "incomplete_image"
	DeclinedTransactionSourceCheckDepositRejectionReasonDuplicate                   DeclinedTransactionSourceCheckDepositRejectionReason = "duplicate"
	DeclinedTransactionSourceCheckDepositRejectionReasonPoorImageQuality            DeclinedTransactionSourceCheckDepositRejectionReason = "poor_image_quality"
	DeclinedTransactionSourceCheckDepositRejectionReasonIncorrectAmount             DeclinedTransactionSourceCheckDepositRejectionReason = "incorrect_amount"
	DeclinedTransactionSourceCheckDepositRejectionReasonIncorrectRecipient          DeclinedTransactionSourceCheckDepositRejectionReason = "incorrect_recipient"
	DeclinedTransactionSourceCheckDepositRejectionReasonNotEligibleForMobileDeposit DeclinedTransactionSourceCheckDepositRejectionReason = "not_eligible_for_mobile_deposit"
	DeclinedTransactionSourceCheckDepositRejectionReasonMissingRequiredDataElements DeclinedTransactionSourceCheckDepositRejectionReason = "missing_required_data_elements"
	DeclinedTransactionSourceCheckDepositRejectionReasonSuspectedFraud              DeclinedTransactionSourceCheckDepositRejectionReason = "suspected_fraud"
	DeclinedTransactionSourceCheckDepositRejectionReasonDepositWindowExpired        DeclinedTransactionSourceCheckDepositRejectionReason = "deposit_window_expired"
	DeclinedTransactionSourceCheckDepositRejectionReasonRequestedByUser             DeclinedTransactionSourceCheckDepositRejectionReason = "requested_by_user"
	DeclinedTransactionSourceCheckDepositRejectionReasonInternational               DeclinedTransactionSourceCheckDepositRejectionReason = "international"
	DeclinedTransactionSourceCheckDepositRejectionReasonUnknown                     DeclinedTransactionSourceCheckDepositRejectionReason = "unknown"
)

// IsKnown reports whether DeclinedTransactionSourceCheckDepositRejectionReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceCheckDepositRejectionReason) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceCheckDepositRejectionReasonIncompleteImage, DeclinedTransactionSourceCheckDepositRejectionReasonDuplicate, DeclinedTransactionSourceCheckDepositRejectionReasonPoorImageQuality, DeclinedTransactionSourceCheckDepositRejectionReasonIncorrectAmount, DeclinedTransactionSourceCheckDepositRejectionReasonIncorrectRecipient, DeclinedTransactionSourceCheckDepositRejectionReasonNotEligibleForMobileDeposit, DeclinedTransactionSourceCheckDepositRejectionReasonMissingRequiredDataElements, DeclinedTransactionSourceCheckDepositRejectionReasonSuspectedFraud, DeclinedTransactionSourceCheckDepositRejectionReasonDepositWindowExpired, DeclinedTransactionSourceCheckDepositRejectionReasonRequestedByUser, DeclinedTransactionSourceCheckDepositRejectionReasonInternational, DeclinedTransactionSourceCheckDepositRejectionReasonUnknown:
		return true
	}
	return false
}

// DeclinedTransactionSourceInboundFednowTransferDeclineReason why the transfer
// was declined.
type DeclinedTransactionSourceInboundFednowTransferDeclineReason string

const (
	DeclinedTransactionSourceInboundFednowTransferDeclineReasonAccountNumberCanceled DeclinedTransactionSourceInboundFednowTransferDeclineReason = "account_number_canceled"
	DeclinedTransactionSourceInboundFednowTransferDeclineReasonAccountNumberDisabled DeclinedTransactionSourceInboundFednowTransferDeclineReason = "account_number_disabled"
	DeclinedTransactionSourceInboundFednowTransferDeclineReasonAccountRestricted     DeclinedTransactionSourceInboundFednowTransferDeclineReason = "account_restricted"
	DeclinedTransactionSourceInboundFednowTransferDeclineReasonGroupLocked           DeclinedTransactionSourceInboundFednowTransferDeclineReason = "group_locked"
	DeclinedTransactionSourceInboundFednowTransferDeclineReasonEntityNotActive       DeclinedTransactionSourceInboundFednowTransferDeclineReason = "entity_not_active"
	DeclinedTransactionSourceInboundFednowTransferDeclineReasonFednowNotEnabled      DeclinedTransactionSourceInboundFednowTransferDeclineReason = "fednow_not_enabled"
)

// IsKnown reports whether DeclinedTransactionSourceInboundFednowTransferDeclineReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceInboundFednowTransferDeclineReason) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceInboundFednowTransferDeclineReasonAccountNumberCanceled, DeclinedTransactionSourceInboundFednowTransferDeclineReasonAccountNumberDisabled, DeclinedTransactionSourceInboundFednowTransferDeclineReasonAccountRestricted, DeclinedTransactionSourceInboundFednowTransferDeclineReasonGroupLocked, DeclinedTransactionSourceInboundFednowTransferDeclineReasonEntityNotActive, DeclinedTransactionSourceInboundFednowTransferDeclineReasonFednowNotEnabled:
		return true
	}
	return false
}

// DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineCurrency the
// [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code of the declined
// transfer's currency. This will always be "USD" for a Real-Time Payments
// transfer.
type DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineCurrency string

const (
	DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineCurrencyUsd DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineCurrency = "USD"
)

// IsKnown reports whether DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineCurrency) IsKnown() bool {
	return r == DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineCurrencyUsd
}

// DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReason why
// the transfer was declined.
type DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReason string

const (
	DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReasonAccountNumberCanceled      DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReason = "account_number_canceled"
	DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReasonAccountNumberDisabled      DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReason = "account_number_disabled"
	DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReasonAccountRestricted          DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReason = "account_restricted"
	DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReasonGroupLocked                DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReason = "group_locked"
	DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReasonEntityNotActive            DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReason = "entity_not_active"
	DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReasonRealTimePaymentsNotEnabled DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReason = "real_time_payments_not_enabled"
)

// IsKnown reports whether DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReason) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReasonAccountNumberCanceled, DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReasonAccountNumberDisabled, DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReasonAccountRestricted, DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReasonGroupLocked, DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReasonEntityNotActive, DeclinedTransactionSourceInboundRealTimePaymentsTransferDeclineReasonRealTimePaymentsNotEnabled:
		return true
	}
	return false
}

// DeclinedTransactionSourceWireDeclineReason why the wire transfer was
// declined.
type DeclinedTransactionSourceWireDeclineReason string

const (
	DeclinedTransactionSourceWireDeclineReasonAccountNumberCanceled DeclinedTransactionSourceWireDeclineReason = "account_number_canceled"
	DeclinedTransactionSourceWireDeclineReasonAccountNumberDisabled DeclinedTransactionSourceWireDeclineReason = "account_number_disabled"
	DeclinedTransactionSourceWireDeclineReasonEntityNotActive       DeclinedTransactionSourceWireDeclineReason = "entity_not_active"
	DeclinedTransactionSourceWireDeclineReasonGroupLocked           DeclinedTransactionSourceWireDeclineReason = "group_locked"
	DeclinedTransactionSourceWireDeclineReasonNoAccountNumber       DeclinedTransactionSourceWireDeclineReason = "no_account_number"
	DeclinedTransactionSourceWireDeclineReasonTransactionNotAllowed DeclinedTransactionSourceWireDeclineReason = "transaction_not_allowed"
)

// IsKnown reports whether DeclinedTransactionSourceWireDeclineReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionSourceWireDeclineReason) IsKnown() bool {
	switch r {
	case DeclinedTransactionSourceWireDeclineReasonAccountNumberCanceled, DeclinedTransactionSourceWireDeclineReasonAccountNumberDisabled, DeclinedTransactionSourceWireDeclineReasonEntityNotActive, DeclinedTransactionSourceWireDeclineReasonGroupLocked, DeclinedTransactionSourceWireDeclineReasonNoAccountNumber, DeclinedTransactionSourceWireDeclineReasonTransactionNotAllowed:
		return true
	}
	return false
}

// DeclinedTransactionType A constant representing the object's type. For this
// resource it will always be
// `declined_transaction`.
type DeclinedTransactionType string

const (
	DeclinedTransactionTypeDeclinedTransaction DeclinedTransactionType = "declined_transaction"
)

// IsKnown reports whether DeclinedTransactionType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionType) IsKnown() bool {
	return r == DeclinedTransactionTypeDeclinedTransaction
}

// DeclinedTransactionListParamsCategoryIn models an Increase API object.
type DeclinedTransactionListParamsCategoryIn string

const (
	DeclinedTransactionListParamsCategoryInACHDecline                             DeclinedTransactionListParamsCategoryIn = "ach_decline"
	DeclinedTransactionListParamsCategoryInCardDecline                            DeclinedTransactionListParamsCategoryIn = "card_decline"
	DeclinedTransactionListParamsCategoryInCheckDecline                           DeclinedTransactionListParamsCategoryIn = "check_decline"
	DeclinedTransactionListParamsCategoryInInboundRealTimePaymentsTransferDecline DeclinedTransactionListParamsCategoryIn = "inbound_real_time_payments_transfer_decline"
	DeclinedTransactionListParamsCategoryInInboundFednowTransferDecline           DeclinedTransactionListParamsCategoryIn = "inbound_fednow_transfer_decline"
	DeclinedTransactionListParamsCategoryInWireDecline                            DeclinedTransactionListParamsCategoryIn = "wire_decline"
	DeclinedTransactionListParamsCategoryInCheckDepositRejection                  DeclinedTransactionListParamsCategoryIn = "check_deposit_rejection"
	DeclinedTransactionListParamsCategoryInOther                                  DeclinedTransactionListParamsCategoryIn = "other"
)

// IsKnown reports whether DeclinedTransactionListParamsCategoryIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r DeclinedTransactionListParamsCategoryIn) IsKnown() bool {
	switch r {
	case DeclinedTransactionListParamsCategoryInACHDecline, DeclinedTransactionListParamsCategoryInCardDecline, DeclinedTransactionListParamsCategoryInCheckDecline, DeclinedTransactionListParamsCategoryInInboundRealTimePaymentsTransferDecline, DeclinedTransactionListParamsCategoryInInboundFednowTransferDecline, DeclinedTransactionListParamsCategoryInWireDecline, DeclinedTransactionListParamsCategoryInCheckDepositRejection, DeclinedTransactionListParamsCategoryInOther:
		return true
	}
	return false
}
