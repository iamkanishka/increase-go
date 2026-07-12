// This file models Increase API resources and requests for the
// PendingTransactionService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// PendingTransaction pending Transactions are potential future additions and
// removals of money from
// your bank account. They impact your available balance, but not your current
// balance. To learn more, see
// [Transactions and Transfers](/documentation/transactions-transfers).
type PendingTransaction struct {
	// The Pending Transaction identifier.
	ID string `json:"id"`
	// The identifier for the account this Pending Transaction belongs to.
	AccountID string `json:"account_id"`
	// The Pending Transaction amount in the minor unit of its currency. For
	// dollars,
	// for example, this is cents. This amount does not change after the Pending
	// Transaction is created. If a card authorization settles for a different
	// amount,
	// the settled amount is available on the resulting Transaction and on the Card
	// Payment's `state.settled_amount`.
	Amount int64 `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date on which the
	// Pending
	// Transaction was completed.
	CompletedAt *time.Time `json:"completed_at"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date on which the
	// Pending
	// Transaction occurred.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the Pending
	// Transaction's currency. This will match the currency on the Pending
	// Transaction's Account.
	Currency PendingTransactionCurrency `json:"currency"`
	// For a Pending Transaction related to a transfer, this is the description you
	// provide. For a Pending Transaction related to a payment, this is the
	// description
	// the vendor provides.
	Description string `json:"description"`
	// The amount that this Pending Transaction decrements the available balance of
	// its
	// Account. This is usually the same as `amount`, but will differ if the amount
	// is
	// positive.
	HeldAmount int64 `json:"held_amount"`
	// The identifier for the route this Pending Transaction came through. Routes
	// are
	// things like cards and ACH details.
	RouteID *string `json:"route_id"`
	// The type of the route this Pending Transaction came through.
	RouteType *PendingTransactionRouteType `json:"route_type"`
	// This is an object giving more details on the network-level event that caused
	// the
	// Pending Transaction. For example, for a card transaction this lists the
	// merchant's industry and location.
	Source PendingTransactionSource `json:"source"`
	// Whether the Pending Transaction has been confirmed and has an associated
	// Transaction.
	Status PendingTransactionStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `pending_transaction`.
	Type PendingTransactionType `json:"type"`
}

// PendingTransactionSource this is an object giving more details on the
// network-level event that caused the
// Pending Transaction. For example, for a card transaction this lists the
// merchant's industry and location.
type PendingTransactionSource struct {
	// The type of the resource. We may add additional possible values for this
	// enum
	// over time; your application should be able to handle such additions
	// gracefully.
	Category PendingTransactionSourceCategory `json:"category"`
	// An Account Transfer Instruction object. This field will be present in the
	// JSON
	// response if and only if `category` is equal to
	// `account_transfer_instruction`.
	AccountTransferInstruction *PendingTransactionSourceAccountTransferInstruction `json:"account_transfer_instruction"`
	// An ACH Transfer Instruction object. This field will be present in the JSON
	// response if and only if `category` is equal to `ach_transfer_instruction`.
	ACHTransferInstruction *PendingTransactionSourceACHTransferInstruction `json:"ach_transfer_instruction"`
	// A Blockchain Off-Ramp Transfer object. This field will be present in the
	// JSON
	// response if and only if `category` is equal to
	// `blockchain_offramp_transfer`.
	// Blockchain Off-Ramp Transfers move funds from a Blockchain Address to an
	// Account. They're automatically created when funds land in a Blockchain
	// Address.
	BlockchainOfframpTransfer *PendingTransactionSourceBlockchainOfframpTransfer `json:"blockchain_offramp_transfer"`
	// A Blockchain On-Ramp Transfer Instruction object. This field will be present
	// in
	// the JSON response if and only if `category` is equal to
	// `blockchain_onramp_transfer_instruction`.
	BlockchainOnrampTransferInstruction *PendingTransactionSourceBlockchainOnrampTransferInstruction `json:"blockchain_onramp_transfer_instruction"`
	// A Card Authorization object. This field will be present in the JSON response
	// if
	// and only if `category` is equal to `card_authorization`. Card Authorizations
	// are
	// temporary holds placed on a customer's funds with the intent to later clear
	// a
	// transaction.
	CardAuthorization *PendingTransactionSourceCardAuthorization `json:"card_authorization"`
	// A Card Push Transfer Instruction object. This field will be present in the
	// JSON
	// response if and only if `category` is equal to
	// `card_push_transfer_instruction`.
	CardPushTransferInstruction *PendingTransactionSourceCardPushTransferInstruction `json:"card_push_transfer_instruction"`
	// A Check Deposit Instruction object. This field will be present in the JSON
	// response if and only if `category` is equal to `check_deposit_instruction`.
	CheckDepositInstruction *PendingTransactionSourceCheckDepositInstruction `json:"check_deposit_instruction"`
	// A Check Transfer Instruction object. This field will be present in the JSON
	// response if and only if `category` is equal to `check_transfer_instruction`.
	CheckTransferInstruction *PendingTransactionSourceCheckTransferInstruction `json:"check_transfer_instruction"`
	// A FedNow Transfer Instruction object. This field will be present in the JSON
	// response if and only if `category` is equal to
	// `fednow_transfer_instruction`.
	FednowTransferInstruction *PendingTransactionSourceFednowTransferInstruction `json:"fednow_transfer_instruction"`
	// An Inbound Funds Hold object. This field will be present in the JSON
	// response if
	// and only if `category` is equal to `inbound_funds_hold`. We hold funds for
	// certain transaction types to account for return windows where funds might
	// still
	// be clawed back by the sending institution.
	InboundFundsHold *PendingTransactionSourceInboundFundsHold `json:"inbound_funds_hold"`
	// An Inbound Wire Transfer Reversal object. This field will be present in the
	// JSON
	// response if and only if `category` is equal to
	// `inbound_wire_transfer_reversal`.
	// An Inbound Wire Transfer Reversal is created when Increase has received a
	// wire
	// and the User requests that it be reversed.
	InboundWireTransferReversal *PendingTransactionSourceInboundWireTransferReversal `json:"inbound_wire_transfer_reversal"`
	// If the category of this Transaction source is equal to `other`, this field
	// will
	// contain an empty object, otherwise it will contain null.
	Other *PendingTransactionSourceOther `json:"other"`
	// A Real-Time Payments Transfer Instruction object. This field will be present
	// in
	// the JSON response if and only if `category` is equal to
	// `real_time_payments_transfer_instruction`.
	RealTimePaymentsTransferInstruction *PendingTransactionSourceRealTimePaymentsTransferInstruction `json:"real_time_payments_transfer_instruction"`
	// A Swift Transfer Instruction object. This field will be present in the JSON
	// response if and only if `category` is equal to `swift_transfer_instruction`.
	SwiftTransferInstruction *PendingTransactionSourceSwiftTransferInstruction `json:"swift_transfer_instruction"`
	// An User Initiated Hold object. This field will be present in the JSON
	// response
	// if and only if `category` is equal to `user_initiated_hold`. Created when a
	// user
	// initiates a hold on funds in their account.
	UserInitiatedHold map[string]interface{} `json:"user_initiated_hold"`
	// A Wire Transfer Instruction object. This field will be present in the JSON
	// response if and only if `category` is equal to `wire_transfer_instruction`.
	WireTransferInstruction *PendingTransactionSourceWireTransferInstruction `json:"wire_transfer_instruction"`
}

// PendingTransactionSourceAccountTransferInstruction an Account Transfer
// Instruction object. This field will be present in the JSON
// response if and only if `category` is equal to
// `account_transfer_instruction`.
type PendingTransactionSourceAccountTransferInstruction struct {
	// The pending amount in the minor unit of the transaction's currency. For
	// dollars,
	// for example, this is cents.
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// destination
	// account currency.
	Currency PendingTransactionSourceAccountTransferInstructionCurrency `json:"currency"`
	// The identifier of the Account Transfer that led to this Pending Transaction.
	TransferID string `json:"transfer_id"`
}

// PendingTransactionSourceACHTransferInstruction an ACH Transfer Instruction
// object. This field will be present in the JSON
// response if and only if `category` is equal to `ach_transfer_instruction`.
type PendingTransactionSourceACHTransferInstruction struct {
	// The pending amount in USD cents.
	Amount int64 `json:"amount"`
	// The identifier of the ACH Transfer that led to this Pending Transaction.
	TransferID string `json:"transfer_id"`
}

// PendingTransactionSourceBlockchainOfframpTransfer A Blockchain Off-Ramp
// Transfer object. This field will be present in the JSON
// response if and only if `category` is equal to
// `blockchain_offramp_transfer`.
// Blockchain Off-Ramp Transfers move funds from a Blockchain Address to an
// Account. They're automatically created when funds land in a Blockchain
// Address.
type PendingTransactionSourceBlockchainOfframpTransfer struct {
	// The Blockchain Off-Ramp Transfer's identifier.
	ID string `json:"id"`
	// The token that was received.
	Token PendingTransactionSourceBlockchainOfframpTransferToken `json:"token"`
	// The transfer amount in USD cents.
	Amount int64 `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was created.
	CreatedAt time.Time `json:"created_at"`
	// The Account the funds were transferred into.
	DestinationAccountID string `json:"destination_account_id"`
	// The transaction hash of the blockchain transaction that initiated this
	// transfer.
	InitiatingTransactionHash string `json:"initiating_transaction_hash"`
	// The Blockchain Address from which the transfer originated.
	SourceBlockchainAddressID string `json:"source_blockchain_address_id"`
	// The lifecycle status of the transfer.
	Status PendingTransactionSourceBlockchainOfframpTransferStatus `json:"status"`
	// The Transaction crediting the Account once the transfer is settled.
	TransactionID *string `json:"transaction_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `blockchain_offramp_transfer`.
	Type PendingTransactionSourceBlockchainOfframpTransferType `json:"type"`
}

// PendingTransactionSourceBlockchainOnrampTransferInstruction A Blockchain
// On-Ramp Transfer Instruction object. This field will be present in
// the JSON response if and only if `category` is equal to
// `blockchain_onramp_transfer_instruction`.
type PendingTransactionSourceBlockchainOnrampTransferInstruction struct {
	// The transfer amount in USD cents.
	Amount int64 `json:"amount"`
	// The blockchain address the funds are being sent to.
	DestinationBlockchainAddress string `json:"destination_blockchain_address"`
	// The identifier of the Blockchain On-Ramp Transfer that led to this Pending
	// Transaction.
	TransferID string `json:"transfer_id"`
}

// PendingTransactionSourceCardAuthorization A Card Authorization object. This
// field will be present in the JSON response if
// and only if `category` is equal to `card_authorization`. Card Authorizations
// are
// temporary holds placed on a customer's funds with the intent to later clear
// a
// transaction.
type PendingTransactionSourceCardAuthorization struct {
	// The Card Authorization identifier.
	ID string `json:"id"`
	// Whether this authorization was approved by Increase, the card network
	// through
	// stand-in processing, or the user through a real-time decision.
	Actioner PendingTransactionSourceCardAuthorizationActioner `json:"actioner"`
	// Additional amounts associated with the card authorization, such as ATM
	// surcharges fees. These are usually a subset of the `amount` field and are
	// used
	// to provide more detailed information about the transaction.
	AdditionalAmounts PendingTransactionSourceCardAuthorizationAdditionalAmounts `json:"additional_amounts"`
	// The pending amount in the minor unit of the transaction's currency. For
	// dollars,
	// for example, this is cents.
	Amount int64 `json:"amount"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's currency.
	Currency PendingTransactionSourceCardAuthorizationCurrency `json:"currency"`
	// If the authorization was made via a Digital Wallet Token (such as an Apple
	// Pay
	// purchase), the identifier of the token that was used.
	DigitalWalletTokenID *string `json:"digital_wallet_token_id"`
	// The direction describes the direction the funds will move, either from the
	// cardholder to the merchant or from the merchant to the cardholder.
	Direction PendingTransactionSourceCardAuthorizationDirection `json:"direction"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) when this
	// authorization
	// will expire and the pending transaction will be released.
	ExpiresAt time.Time `json:"expires_at"`
	// The healthcare-related fields for this authorization. Only present for
	// specific
	// programs.
	Healthcare *PendingTransactionSourceCardAuthorizationHealthcare `json:"healthcare"`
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
	NetworkDetails PendingTransactionSourceCardAuthorizationNetworkDetails `json:"network_details"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers PendingTransactionSourceCardAuthorizationNetworkIdentifiers `json:"network_identifiers"`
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
	ProcessingCategory PendingTransactionSourceCardAuthorizationProcessingCategory `json:"processing_category"`
	// The identifier of the Real-Time Decision sent to approve or decline this
	// transaction.
	RealTimeDecisionID *string `json:"real_time_decision_id"`
	// The scheme fees associated with this card authorization.
	SchemeFees []PendingTransactionSourceCardAuthorizationSchemeFee `json:"scheme_fees"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the
	// card
	// is transacting with.
	TerminalID *string `json:"terminal_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_authorization`.
	Type PendingTransactionSourceCardAuthorizationType `json:"type"`
	// Fields related to verification of cardholder-provided values.
	Verification PendingTransactionSourceCardAuthorizationVerification `json:"verification"`
}

// PendingTransactionSourceCardAuthorizationAdditionalAmounts additional
// amounts associated with the card authorization, such as ATM
// surcharges fees. These are usually a subset of the `amount` field and are
// used
// to provide more detailed information about the transaction.
type PendingTransactionSourceCardAuthorizationAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic *PendingTransactionSourceCardAuthorizationAdditionalAmountsClinic `json:"clinic"`
	// The part of this transaction amount that was for dental-related services.
	Dental *PendingTransactionSourceCardAuthorizationAdditionalAmountsDental `json:"dental"`
	// The original pre-authorized amount.
	Original *PendingTransactionSourceCardAuthorizationAdditionalAmountsOriginal `json:"original"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription *PendingTransactionSourceCardAuthorizationAdditionalAmountsPrescription `json:"prescription"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge *PendingTransactionSourceCardAuthorizationAdditionalAmountsSurcharge `json:"surcharge"`
	// The total amount of a series of incremental authorizations, optionally
	// provided.
	TotalCumulative *PendingTransactionSourceCardAuthorizationAdditionalAmountsTotalCumulative `json:"total_cumulative"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare *PendingTransactionSourceCardAuthorizationAdditionalAmountsTotalHealthcare `json:"total_healthcare"`
	// The part of this transaction amount that was for transit-related services.
	Transit *PendingTransactionSourceCardAuthorizationAdditionalAmountsTransit `json:"transit"`
	// An unknown additional amount.
	Unknown *PendingTransactionSourceCardAuthorizationAdditionalAmountsUnknown `json:"unknown"`
	// The part of this transaction amount that was for vision-related services.
	Vision *PendingTransactionSourceCardAuthorizationAdditionalAmountsVision `json:"vision"`
}

// PendingTransactionSourceCardAuthorizationAdditionalAmountsClinic the part of
// this transaction amount that was for clinic-related services.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsClinic struct {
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

// PendingTransactionSourceCardAuthorizationAdditionalAmountsDental the part of
// this transaction amount that was for dental-related services.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsDental struct {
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

// PendingTransactionSourceCardAuthorizationAdditionalAmountsOriginal the
// original pre-authorized amount.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsOriginal struct {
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

// PendingTransactionSourceCardAuthorizationAdditionalAmountsPrescription the
// part of this transaction amount that was for healthcare prescriptions.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsPrescription struct {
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

// PendingTransactionSourceCardAuthorizationAdditionalAmountsSurcharge the
// surcharge amount charged for this transaction by the merchant.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsSurcharge struct {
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

// PendingTransactionSourceCardAuthorizationAdditionalAmountsTotalCumulative the
// total amount of a series of incremental authorizations, optionally provided.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsTotalCumulative struct {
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

// PendingTransactionSourceCardAuthorizationAdditionalAmountsTotalHealthcare the
// total amount of healthcare-related additional amounts.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsTotalHealthcare struct {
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

// PendingTransactionSourceCardAuthorizationAdditionalAmountsTransit the part
// of this transaction amount that was for transit-related services.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsTransit struct {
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

// PendingTransactionSourceCardAuthorizationAdditionalAmountsUnknown an unknown
// additional amount.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsUnknown struct {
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

// PendingTransactionSourceCardAuthorizationAdditionalAmountsVision the part of
// this transaction amount that was for vision-related services.
type PendingTransactionSourceCardAuthorizationAdditionalAmountsVision struct {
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

// PendingTransactionSourceCardAuthorizationHealthcare the healthcare-related
// fields for this authorization. Only present for specific
// programs.
type PendingTransactionSourceCardAuthorizationHealthcare struct {
	// The merchant's eligibility under the Internal Revenue Service's 90% Rule for
	// Flexible Spending Account (FSA) and Health Savings Account (HSA) eligible
	// products. The eligibility is determined based on the list of merchants
	// maintained by the Special Interest Group for IIAS Standards (SIGIS).
	MerchantNinetyPercentEligibility PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibility `json:"merchant_ninety_percent_eligibility"`
}

// PendingTransactionSourceCardAuthorizationNetworkDetails fields specific to
// the `network`.
type PendingTransactionSourceCardAuthorizationNetworkDetails struct {
	// The payment network used to process this card authorization.
	Category PendingTransactionSourceCardAuthorizationNetworkDetailsCategory `json:"category"`
	// Fields specific to the `pulse` network.
	Pulse *PendingTransactionSourceCardAuthorizationNetworkDetailsPulse `json:"pulse"`
	// Fields specific to the `visa` network.
	Visa *PendingTransactionSourceCardAuthorizationNetworkDetailsVisa `json:"visa"`
}

// PendingTransactionSourceCardAuthorizationNetworkDetailsPulse fields specific
// to the `pulse` network.
type PendingTransactionSourceCardAuthorizationNetworkDetailsPulse struct {
}

// PendingTransactionSourceCardAuthorizationNetworkDetailsVisa fields specific
// to the `visa` network.
type PendingTransactionSourceCardAuthorizationNetworkDetailsVisa struct {
	// For electronic commerce transactions, this identifies the level of security
	// used
	// in obtaining the customer's payment credential. For mail or telephone order
	// transactions, identifies the type of mail or telephone order.
	ElectronicCommerceIndicator *PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator `json:"electronic_commerce_indicator"`
	// The method used to enter the cardholder's primary account number and card
	// expiration date.
	PointOfServiceEntryMode *PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode `json:"point_of_service_entry_mode"`
	// Only present when `actioner: network`. Describes why a card authorization
	// was
	// approved or declined by Visa through stand-in processing.
	StandInProcessingReason *PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason `json:"stand_in_processing_reason"`
	// The capability of the terminal being used to read the card. Shows whether a
	// terminal can e.g., accept chip cards or if it only supports magnetic stripe
	// reads. This reflects the highest capability of the terminal — for example, a
	// terminal that supports both chip and magnetic stripe will be identified as
	// chip-capable.
	TerminalEntryCapability *PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability `json:"terminal_entry_capability"`
}

// PendingTransactionSourceCardAuthorizationNetworkIdentifiers network-specific
// identifiers for a specific request or transaction.
type PendingTransactionSourceCardAuthorizationNetworkIdentifiers struct {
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

// PendingTransactionSourceCardAuthorizationSchemeFee models an Increase API
// object.
type PendingTransactionSourceCardAuthorizationSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee
	// was
	// created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency PendingTransactionSourceCardAuthorizationSchemeFeesCurrency `json:"currency"`
	// The type of fee being assessed.
	FeeType PendingTransactionSourceCardAuthorizationSchemeFeesFeeType `json:"fee_type"`
	// The fixed component of the fee, if applicable, given in major units of the
	// fee
	// amount.
	FixedComponent *string `json:"fixed_component"`
	// The variable rate component of the fee, if applicable, given as a decimal
	// (e.g.,
	// 0.015 for 1.5%).
	VariableRate *string `json:"variable_rate"`
}

// PendingTransactionSourceCardAuthorizationVerification fields related to
// verification of cardholder-provided values.
type PendingTransactionSourceCardAuthorizationVerification struct {
	// Fields related to verification of the Card Verification Code, a 3-digit code
	// on
	// the back of the card.
	CardVerificationCode PendingTransactionSourceCardAuthorizationVerificationCardVerificationCode `json:"card_verification_code"`
	// Cardholder address provided in the authorization request and the address on
	// file
	// we verified it against.
	CardholderAddress PendingTransactionSourceCardAuthorizationVerificationCardholderAddress `json:"cardholder_address"`
	// Cardholder name provided in the authorization request.
	CardholderName *PendingTransactionSourceCardAuthorizationVerificationCardholderName `json:"cardholder_name"`
}

// PendingTransactionSourceCardAuthorizationVerificationCardVerificationCode fields
// related to verification of the Card Verification Code, a 3-digit code on
// the back of the card.
type PendingTransactionSourceCardAuthorizationVerificationCardVerificationCode struct {
	// The result of verifying the Card Verification Code.
	Result PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResult `json:"result"`
}

// PendingTransactionSourceCardAuthorizationVerificationCardholderAddress cardholder
// address provided in the authorization request and the address on file
// we verified it against.
type PendingTransactionSourceCardAuthorizationVerificationCardholderAddress struct {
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
	Result PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult `json:"result"`
}

// PendingTransactionSourceCardAuthorizationVerificationCardholderName cardholder
// name provided in the authorization request.
type PendingTransactionSourceCardAuthorizationVerificationCardholderName struct {
	// The first name provided for verification in the authorization request.
	ProvidedFirstName *string `json:"provided_first_name"`
	// The last name provided for verification in the authorization request.
	ProvidedLastName *string `json:"provided_last_name"`
	// The middle name provided for verification in the authorization request.
	ProvidedMiddleName *string `json:"provided_middle_name"`
}

// PendingTransactionSourceCardPushTransferInstruction A Card Push Transfer
// Instruction object. This field will be present in the JSON
// response if and only if `category` is equal to
// `card_push_transfer_instruction`.
type PendingTransactionSourceCardPushTransferInstruction struct {
	// The transfer amount in USD cents.
	Amount int64 `json:"amount"`
	// The identifier of the Card Push Transfer that led to this Pending
	// Transaction.
	TransferID string `json:"transfer_id"`
}

// PendingTransactionSourceCheckDepositInstruction A Check Deposit Instruction
// object. This field will be present in the JSON
// response if and only if `category` is equal to `check_deposit_instruction`.
type PendingTransactionSourceCheckDepositInstruction struct {
	// The pending amount in USD cents.
	Amount int64 `json:"amount"`
	// The identifier of the File containing the image of the back of the check
	// that
	// was deposited.
	BackImageFileID *string `json:"back_image_file_id"`
	// The identifier of the Check Deposit.
	CheckDepositID *string `json:"check_deposit_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's currency.
	Currency PendingTransactionSourceCheckDepositInstructionCurrency `json:"currency"`
	// The identifier of the File containing the image of the front of the check
	// that
	// was deposited.
	FrontImageFileID string `json:"front_image_file_id"`
}

// PendingTransactionSourceCheckTransferInstruction A Check Transfer
// Instruction object. This field will be present in the JSON
// response if and only if `category` is equal to `check_transfer_instruction`.
type PendingTransactionSourceCheckTransferInstruction struct {
	// The transfer amount in USD cents.
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the check's
	// currency.
	Currency PendingTransactionSourceCheckTransferInstructionCurrency `json:"currency"`
	// The identifier of the Check Transfer that led to this Pending Transaction.
	TransferID string `json:"transfer_id"`
}

// PendingTransactionSourceFednowTransferInstruction A FedNow Transfer
// Instruction object. This field will be present in the JSON
// response if and only if `category` is equal to
// `fednow_transfer_instruction`.
type PendingTransactionSourceFednowTransferInstruction struct {
	// The identifier of the FedNow Transfer that led to this Pending Transaction.
	TransferID string `json:"transfer_id"`
}

// PendingTransactionSourceInboundFundsHold an Inbound Funds Hold object. This
// field will be present in the JSON response if
// and only if `category` is equal to `inbound_funds_hold`. We hold funds for
// certain transaction types to account for return windows where funds might
// still
// be clawed back by the sending institution.
type PendingTransactionSourceInboundFundsHold struct {
	// The held amount in the minor unit of the account's currency. For dollars,
	// for
	// example, this is cents.
	Amount int64 `json:"amount"`
	// When the hold will be released automatically. Certain conditions may cause
	// it to
	// be released before this time.
	AutomaticallyReleasesAt time.Time `json:"automatically_releases_at"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the
	// hold
	// was created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the hold's
	// currency.
	Currency PendingTransactionSourceInboundFundsHoldCurrency `json:"currency"`
	// The ID of the Transaction for which funds were held.
	HeldTransactionID *string `json:"held_transaction_id"`
	// The ID of the Pending Transaction representing the held funds.
	PendingTransactionID *string `json:"pending_transaction_id"`
	// When the hold was released (if it has been released).
	ReleasedAt *time.Time `json:"released_at"`
	// The status of the hold.
	Status PendingTransactionSourceInboundFundsHoldStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `inbound_funds_hold`.
	Type PendingTransactionSourceInboundFundsHoldType `json:"type"`
}

// PendingTransactionSourceInboundWireTransferReversal an Inbound Wire Transfer
// Reversal object. This field will be present in the JSON
// response if and only if `category` is equal to
// `inbound_wire_transfer_reversal`.
// An Inbound Wire Transfer Reversal is created when Increase has received a
// wire
// and the User requests that it be reversed.
type PendingTransactionSourceInboundWireTransferReversal struct {
	// The ID of the Inbound Wire Transfer that is being reversed.
	InboundWireTransferID string `json:"inbound_wire_transfer_id"`
}

// PendingTransactionSourceOther if the category of this Transaction source is
// equal to `other`, this field will
// contain an empty object, otherwise it will contain null.
type PendingTransactionSourceOther struct {
}

// PendingTransactionSourceRealTimePaymentsTransferInstruction A Real-Time
// Payments Transfer Instruction object. This field will be present in
// the JSON response if and only if `category` is equal to
// `real_time_payments_transfer_instruction`.
type PendingTransactionSourceRealTimePaymentsTransferInstruction struct {
	// The transfer amount in USD cents.
	Amount int64 `json:"amount"`
	// The identifier of the Real-Time Payments Transfer that led to this Pending
	// Transaction.
	TransferID string `json:"transfer_id"`
}

// PendingTransactionSourceSwiftTransferInstruction A Swift Transfer
// Instruction object. This field will be present in the JSON
// response if and only if `category` is equal to `swift_transfer_instruction`.
type PendingTransactionSourceSwiftTransferInstruction struct {
	// The identifier of the Swift Transfer that led to this Pending Transaction.
	TransferID string `json:"transfer_id"`
}

// PendingTransactionSourceWireTransferInstruction A Wire Transfer Instruction
// object. This field will be present in the JSON
// response if and only if `category` is equal to `wire_transfer_instruction`.
type PendingTransactionSourceWireTransferInstruction struct {
	// The account number for the destination account.
	AccountNumber string `json:"account_number"`
	// The transfer amount in USD cents.
	Amount int64 `json:"amount"`
	// The message that will show on the recipient's bank statement.
	MessageToRecipient string `json:"message_to_recipient"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN) for the
	// destination account.
	RoutingNumber string `json:"routing_number"`
	// The identifier of the Wire Transfer that led to this Pending Transaction.
	TransferID string `json:"transfer_id"`
}

// PendingTransactionCreateParams models an Increase API object.
type PendingTransactionCreateParams struct {
	// The Account to place the hold on.
	AccountID string `json:"account_id"`
	// The amount to hold in the minor unit of the account's currency. For dollars,
	// for
	// example, this is cents. This should be a negative amount: To hold $1.00 from
	// the
	// account, pass -100 as `amount`.
	Amount int64 `json:"amount"`
	// The description you choose to give the hold.
	Description *string `json:"description,omitempty"`
}

// PendingTransactionListParams models an Increase API object.
type PendingTransactionListParams struct {
	// Filter pending transactions to those belonging to the specified Account.
	AccountID *string                                `json:"account_id,omitempty"`
	Category  *PendingTransactionListParamsCategory  `json:"category,omitempty"`
	CreatedAt *PendingTransactionListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
	// Filter pending transactions to those belonging to the specified Route.
	RouteID *string                             `json:"route_id,omitempty"`
	Status  *PendingTransactionListParamsStatus `json:"status,omitempty"`
}

// PendingTransactionListParamsCategory models an Increase API object.
type PendingTransactionListParamsCategory struct {
	// Return results whose value is in the provided list. For GET requests, this
	// should be encoded as a comma-delimited string, such as `?in=one,two,three`.
	In []PendingTransactionListParamsCategoryIn `json:"in,omitempty"`
}

// PendingTransactionListParamsCreatedAt models an Increase API object.
type PendingTransactionListParamsCreatedAt struct {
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

// PendingTransactionListParamsStatus models an Increase API object.
type PendingTransactionListParamsStatus struct {
	// Filter Pending Transactions for those with the specified status. By default
	// only
	// Pending Transactions in with status `pending` will be returned. For GET
	// requests, this should be encoded as a comma-delimited string, such as
	// `?in=one,two,three`.
	In []PendingTransactionListParamsStatusIn `json:"in,omitempty"`
}

// PendingTransactionCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the Pending
// Transaction's currency. This will match the currency on the Pending
// Transaction's Account.
type PendingTransactionCurrency string

const (
	PendingTransactionCurrencyUsd PendingTransactionCurrency = "USD"
)

// IsKnown reports whether PendingTransactionCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionCurrency) IsKnown() bool {
	return r == PendingTransactionCurrencyUsd
}

// PendingTransactionRouteType the type of the route this Pending Transaction
// came through.
type PendingTransactionRouteType string

const (
	PendingTransactionRouteTypeAccountNumber PendingTransactionRouteType = "account_number"
	PendingTransactionRouteTypeCard          PendingTransactionRouteType = "card"
	PendingTransactionRouteTypeLockbox       PendingTransactionRouteType = "lockbox"
)

// IsKnown reports whether PendingTransactionRouteType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionRouteType) IsKnown() bool {
	switch r {
	case PendingTransactionRouteTypeAccountNumber, PendingTransactionRouteTypeCard, PendingTransactionRouteTypeLockbox:
		return true
	}
	return false
}

// PendingTransactionSourceCategory the type of the resource. We may add
// additional possible values for this enum
// over time; your application should be able to handle such additions
// gracefully.
type PendingTransactionSourceCategory string

const (
	PendingTransactionSourceCategoryAccountTransferInstruction          PendingTransactionSourceCategory = "account_transfer_instruction"
	PendingTransactionSourceCategoryACHTransferInstruction              PendingTransactionSourceCategory = "ach_transfer_instruction"
	PendingTransactionSourceCategoryCardAuthorization                   PendingTransactionSourceCategory = "card_authorization"
	PendingTransactionSourceCategoryCheckDepositInstruction             PendingTransactionSourceCategory = "check_deposit_instruction"
	PendingTransactionSourceCategoryCheckTransferInstruction            PendingTransactionSourceCategory = "check_transfer_instruction"
	PendingTransactionSourceCategoryFednowTransferInstruction           PendingTransactionSourceCategory = "fednow_transfer_instruction"
	PendingTransactionSourceCategoryInboundFundsHold                    PendingTransactionSourceCategory = "inbound_funds_hold"
	PendingTransactionSourceCategoryUserInitiatedHold                   PendingTransactionSourceCategory = "user_initiated_hold"
	PendingTransactionSourceCategoryRealTimePaymentsTransferInstruction PendingTransactionSourceCategory = "real_time_payments_transfer_instruction"
	PendingTransactionSourceCategoryWireTransferInstruction             PendingTransactionSourceCategory = "wire_transfer_instruction"
	PendingTransactionSourceCategoryInboundWireTransferReversal         PendingTransactionSourceCategory = "inbound_wire_transfer_reversal"
	PendingTransactionSourceCategorySwiftTransferInstruction            PendingTransactionSourceCategory = "swift_transfer_instruction"
	PendingTransactionSourceCategoryCardPushTransferInstruction         PendingTransactionSourceCategory = "card_push_transfer_instruction"
	PendingTransactionSourceCategoryBlockchainOnrampTransferInstruction PendingTransactionSourceCategory = "blockchain_onramp_transfer_instruction"
	PendingTransactionSourceCategoryBlockchainOfframpTransfer           PendingTransactionSourceCategory = "blockchain_offramp_transfer"
	PendingTransactionSourceCategoryOther                               PendingTransactionSourceCategory = "other"
)

// IsKnown reports whether PendingTransactionSourceCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceCategory) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCategoryAccountTransferInstruction, PendingTransactionSourceCategoryACHTransferInstruction, PendingTransactionSourceCategoryCardAuthorization, PendingTransactionSourceCategoryCheckDepositInstruction, PendingTransactionSourceCategoryCheckTransferInstruction, PendingTransactionSourceCategoryFednowTransferInstruction, PendingTransactionSourceCategoryInboundFundsHold, PendingTransactionSourceCategoryUserInitiatedHold, PendingTransactionSourceCategoryRealTimePaymentsTransferInstruction, PendingTransactionSourceCategoryWireTransferInstruction, PendingTransactionSourceCategoryInboundWireTransferReversal, PendingTransactionSourceCategorySwiftTransferInstruction, PendingTransactionSourceCategoryCardPushTransferInstruction, PendingTransactionSourceCategoryBlockchainOnrampTransferInstruction, PendingTransactionSourceCategoryBlockchainOfframpTransfer, PendingTransactionSourceCategoryOther:
		return true
	}
	return false
}

// PendingTransactionSourceAccountTransferInstructionCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the destination
// account currency.
type PendingTransactionSourceAccountTransferInstructionCurrency string

const (
	PendingTransactionSourceAccountTransferInstructionCurrencyUsd PendingTransactionSourceAccountTransferInstructionCurrency = "USD"
)

// IsKnown reports whether PendingTransactionSourceAccountTransferInstructionCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceAccountTransferInstructionCurrency) IsKnown() bool {
	return r == PendingTransactionSourceAccountTransferInstructionCurrencyUsd
}

// PendingTransactionSourceBlockchainOfframpTransferToken the token that was
// received.
type PendingTransactionSourceBlockchainOfframpTransferToken string

const (
	PendingTransactionSourceBlockchainOfframpTransferTokenUsdc PendingTransactionSourceBlockchainOfframpTransferToken = "usdc"
)

// IsKnown reports whether PendingTransactionSourceBlockchainOfframpTransferToken is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceBlockchainOfframpTransferToken) IsKnown() bool {
	return r == PendingTransactionSourceBlockchainOfframpTransferTokenUsdc
}

// PendingTransactionSourceBlockchainOfframpTransferStatus the lifecycle status
// of the transfer.
type PendingTransactionSourceBlockchainOfframpTransferStatus string

const (
	PendingTransactionSourceBlockchainOfframpTransferStatusPendingSettlement PendingTransactionSourceBlockchainOfframpTransferStatus = "pending_settlement"
	PendingTransactionSourceBlockchainOfframpTransferStatusSettled           PendingTransactionSourceBlockchainOfframpTransferStatus = "settled"
)

// IsKnown reports whether PendingTransactionSourceBlockchainOfframpTransferStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceBlockchainOfframpTransferStatus) IsKnown() bool {
	switch r {
	case PendingTransactionSourceBlockchainOfframpTransferStatusPendingSettlement, PendingTransactionSourceBlockchainOfframpTransferStatusSettled:
		return true
	}
	return false
}

// PendingTransactionSourceBlockchainOfframpTransferType A constant
// representing the object's type. For this resource it will always be
// `blockchain_offramp_transfer`.
type PendingTransactionSourceBlockchainOfframpTransferType string

const (
	PendingTransactionSourceBlockchainOfframpTransferTypeBlockchainOfframpTransfer PendingTransactionSourceBlockchainOfframpTransferType = "blockchain_offramp_transfer"
)

// IsKnown reports whether PendingTransactionSourceBlockchainOfframpTransferType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceBlockchainOfframpTransferType) IsKnown() bool {
	return r == PendingTransactionSourceBlockchainOfframpTransferTypeBlockchainOfframpTransfer
}

// PendingTransactionSourceCardAuthorizationActioner whether this authorization
// was approved by Increase, the card network through
// stand-in processing, or the user through a real-time decision.
type PendingTransactionSourceCardAuthorizationActioner string

const (
	PendingTransactionSourceCardAuthorizationActionerUser     PendingTransactionSourceCardAuthorizationActioner = "user"
	PendingTransactionSourceCardAuthorizationActionerIncrease PendingTransactionSourceCardAuthorizationActioner = "increase"
	PendingTransactionSourceCardAuthorizationActionerNetwork  PendingTransactionSourceCardAuthorizationActioner = "network"
)

// IsKnown reports whether PendingTransactionSourceCardAuthorizationActioner is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceCardAuthorizationActioner) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationActionerUser, PendingTransactionSourceCardAuthorizationActionerIncrease, PendingTransactionSourceCardAuthorizationActionerNetwork:
		return true
	}
	return false
}

// PendingTransactionSourceCardAuthorizationCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's currency.
type PendingTransactionSourceCardAuthorizationCurrency string

const (
	PendingTransactionSourceCardAuthorizationCurrencyUsd PendingTransactionSourceCardAuthorizationCurrency = "USD"
)

// IsKnown reports whether PendingTransactionSourceCardAuthorizationCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceCardAuthorizationCurrency) IsKnown() bool {
	return r == PendingTransactionSourceCardAuthorizationCurrencyUsd
}

// PendingTransactionSourceCardAuthorizationDirection the direction describes
// the direction the funds will move, either from the
// cardholder to the merchant or from the merchant to the cardholder.
type PendingTransactionSourceCardAuthorizationDirection string

const (
	PendingTransactionSourceCardAuthorizationDirectionSettlement PendingTransactionSourceCardAuthorizationDirection = "settlement"
	PendingTransactionSourceCardAuthorizationDirectionRefund     PendingTransactionSourceCardAuthorizationDirection = "refund"
)

// IsKnown reports whether PendingTransactionSourceCardAuthorizationDirection is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceCardAuthorizationDirection) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationDirectionSettlement, PendingTransactionSourceCardAuthorizationDirectionRefund:
		return true
	}
	return false
}

// PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibility the
// merchant's eligibility under the Internal Revenue Service's 90% Rule for
// Flexible Spending Account (FSA) and Health Savings Account (HSA) eligible
// products. The eligibility is determined based on the list of merchants
// maintained by the Special Interest Group for IIAS Standards (SIGIS).
type PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibility string

const (
	PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibilityEligible    PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibility = "eligible"
	PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibilityNotEligible PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibility = "not_eligible"
)

// IsKnown reports whether PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibility is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibility) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibilityEligible, PendingTransactionSourceCardAuthorizationHealthcareMerchantNinetyPercentEligibilityNotEligible:
		return true
	}
	return false
}

// PendingTransactionSourceCardAuthorizationNetworkDetailsCategory the payment
// network used to process this card authorization.
type PendingTransactionSourceCardAuthorizationNetworkDetailsCategory string

const (
	PendingTransactionSourceCardAuthorizationNetworkDetailsCategoryVisa  PendingTransactionSourceCardAuthorizationNetworkDetailsCategory = "visa"
	PendingTransactionSourceCardAuthorizationNetworkDetailsCategoryPulse PendingTransactionSourceCardAuthorizationNetworkDetailsCategory = "pulse"
)

// IsKnown reports whether PendingTransactionSourceCardAuthorizationNetworkDetailsCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceCardAuthorizationNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationNetworkDetailsCategoryVisa, PendingTransactionSourceCardAuthorizationNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator for
// electronic commerce transactions, this identifies the level of security used
// in obtaining the customer's payment credential. For mail or telephone order
// transactions, identifies the type of mail or telephone order.
type PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator string

const (
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder                                          PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "mail_phone_order"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorRecurring                                               PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "recurring"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorInstallment                                             PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "installment"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder                                   PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "unknown_mail_phone_order"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce                                PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "secure_electronic_commerce"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction_at_3ds_capable_merchant"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction                                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator = "non_secure_transaction"
)

// IsKnown reports whether PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicator) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorRecurring, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorInstallment, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction:
		return true
	}
	return false
}

// PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode the
// method used to enter the cardholder's primary account number and card
// expiration date.
type PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode string

const (
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeUnknown                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "unknown"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeManual                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "manual"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe_no_cvv"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeOpticalCode                PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "optical_code"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactless                PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "contactless"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile           PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "credential_on_file"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe             PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe  PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "contactless_magnetic_stripe"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card_no_cvv"
)

// IsKnown reports whether PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryMode) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeUnknown, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeManual, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeOpticalCode, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactless, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv:
		return true
	}
	return false
}

// PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason only
// present when `actioner: network`. Describes why a card authorization was
// approved or declined by Visa through stand-in processing.
type PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason string

const (
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonIssuerError                                              PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "issuer_error"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard                                      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "invalid_physical_card"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "invalid_cryptogram"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue         PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "invalid_cardholder_authentication_verification_value"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInternalVisaError                                        PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "internal_visa_error"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "merchant_transaction_advisory_service_authentication_required"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock                      PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "payment_fraud_disruption_acquirer_block"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonOther                                                    PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason = "other"
)

// IsKnown reports whether PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReason) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonIssuerError, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonInternalVisaError, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaStandInProcessingReasonOther:
		return true
	}
	return false
}

// PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability the
// capability of the terminal being used to read the card. Shows whether a
// terminal can e.g., accept chip cards or if it only supports magnetic stripe
// reads. This reflects the highest capability of the terminal — for example, a
// terminal that supports both chip and magnetic stripe will be identified as
// chip-capable.
type PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability string

const (
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityUnknown                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "unknown"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed             PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "terminal_not_used"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe              PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "magnetic_stripe"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityBarcode                     PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "barcode"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "optical_character_recognition"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless           PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "chip_or_contactless"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly             PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "contactless_only"
	PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityNoCapability                PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability = "no_capability"
)

// IsKnown reports whether PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapability) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityUnknown, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityBarcode, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly, PendingTransactionSourceCardAuthorizationNetworkDetailsVisaTerminalEntryCapabilityNoCapability:
		return true
	}
	return false
}

// PendingTransactionSourceCardAuthorizationProcessingCategory the processing
// category describes the intent behind the authorization, such as
// whether it was used for bill payments or an automatic fuel dispenser.
type PendingTransactionSourceCardAuthorizationProcessingCategory string

const (
	PendingTransactionSourceCardAuthorizationProcessingCategoryAccountFunding         PendingTransactionSourceCardAuthorizationProcessingCategory = "account_funding"
	PendingTransactionSourceCardAuthorizationProcessingCategoryAutomaticFuelDispenser PendingTransactionSourceCardAuthorizationProcessingCategory = "automatic_fuel_dispenser"
	PendingTransactionSourceCardAuthorizationProcessingCategoryBillPayment            PendingTransactionSourceCardAuthorizationProcessingCategory = "bill_payment"
	PendingTransactionSourceCardAuthorizationProcessingCategoryOriginalCredit         PendingTransactionSourceCardAuthorizationProcessingCategory = "original_credit"
	PendingTransactionSourceCardAuthorizationProcessingCategoryPurchase               PendingTransactionSourceCardAuthorizationProcessingCategory = "purchase"
	PendingTransactionSourceCardAuthorizationProcessingCategoryQuasiCash              PendingTransactionSourceCardAuthorizationProcessingCategory = "quasi_cash"
	PendingTransactionSourceCardAuthorizationProcessingCategoryRefund                 PendingTransactionSourceCardAuthorizationProcessingCategory = "refund"
	PendingTransactionSourceCardAuthorizationProcessingCategoryCashDisbursement       PendingTransactionSourceCardAuthorizationProcessingCategory = "cash_disbursement"
	PendingTransactionSourceCardAuthorizationProcessingCategoryCashDeposit            PendingTransactionSourceCardAuthorizationProcessingCategory = "cash_deposit"
	PendingTransactionSourceCardAuthorizationProcessingCategoryBalanceInquiry         PendingTransactionSourceCardAuthorizationProcessingCategory = "balance_inquiry"
	PendingTransactionSourceCardAuthorizationProcessingCategoryUnknown                PendingTransactionSourceCardAuthorizationProcessingCategory = "unknown"
)

// IsKnown reports whether PendingTransactionSourceCardAuthorizationProcessingCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceCardAuthorizationProcessingCategory) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationProcessingCategoryAccountFunding, PendingTransactionSourceCardAuthorizationProcessingCategoryAutomaticFuelDispenser, PendingTransactionSourceCardAuthorizationProcessingCategoryBillPayment, PendingTransactionSourceCardAuthorizationProcessingCategoryOriginalCredit, PendingTransactionSourceCardAuthorizationProcessingCategoryPurchase, PendingTransactionSourceCardAuthorizationProcessingCategoryQuasiCash, PendingTransactionSourceCardAuthorizationProcessingCategoryRefund, PendingTransactionSourceCardAuthorizationProcessingCategoryCashDisbursement, PendingTransactionSourceCardAuthorizationProcessingCategoryCashDeposit, PendingTransactionSourceCardAuthorizationProcessingCategoryBalanceInquiry, PendingTransactionSourceCardAuthorizationProcessingCategoryUnknown:
		return true
	}
	return false
}

// PendingTransactionSourceCardAuthorizationSchemeFeesCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type PendingTransactionSourceCardAuthorizationSchemeFeesCurrency string

const (
	PendingTransactionSourceCardAuthorizationSchemeFeesCurrencyUsd PendingTransactionSourceCardAuthorizationSchemeFeesCurrency = "USD"
)

// IsKnown reports whether PendingTransactionSourceCardAuthorizationSchemeFeesCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceCardAuthorizationSchemeFeesCurrency) IsKnown() bool {
	return r == PendingTransactionSourceCardAuthorizationSchemeFeesCurrencyUsd
}

// PendingTransactionSourceCardAuthorizationSchemeFeesFeeType the type of fee
// being assessed.
type PendingTransactionSourceCardAuthorizationSchemeFeesFeeType string

const (
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_authorization_address_verification_service"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAdvancedAuthorization                         PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_advanced_authorization"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaMessageTransmission                           PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_message_transmission"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationDomestic                   PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_account_verification_domestic"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationInternational              PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_account_verification_international"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationCanada                     PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_account_verification_canada"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaPurchaseDomestic                              PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_purchase_domestic"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaPurchaseInternational                         PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_purchase_international"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaCreditPurchaseToken                           PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_credit_purchase_token"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaDebitPurchaseToken                            PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_debit_purchase_token"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaClearingTransmission                          PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_clearing_transmission"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaDirectAuthorization                           PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_direct_authorization"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaDirectTransactionDomestic                     PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_direct_transaction_domestic"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaServiceCommercialCredit                       PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_service_commercial_credit"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypePulseSwitchFee                                    PendingTransactionSourceCardAuthorizationSchemeFeesFeeType = "pulse_switch_fee"
)

// IsKnown reports whether PendingTransactionSourceCardAuthorizationSchemeFeesFeeType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceCardAuthorizationSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAdvancedAuthorization, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaMessageTransmission, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationDomestic, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationInternational, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAccountVerificationCanada, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaCorporateAcceptanceFee, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaPurchaseDomestic, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaPurchaseInternational, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaCreditPurchaseToken, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaDebitPurchaseToken, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaClearingTransmission, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaDirectAuthorization, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaDirectTransactionDomestic, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaServiceCommercialCredit, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, PendingTransactionSourceCardAuthorizationSchemeFeesFeeTypePulseSwitchFee:
		return true
	}
	return false
}

// PendingTransactionSourceCardAuthorizationType A constant representing the
// object's type. For this resource it will always be
// `card_authorization`.
type PendingTransactionSourceCardAuthorizationType string

const (
	PendingTransactionSourceCardAuthorizationTypeCardAuthorization PendingTransactionSourceCardAuthorizationType = "card_authorization"
)

// IsKnown reports whether PendingTransactionSourceCardAuthorizationType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceCardAuthorizationType) IsKnown() bool {
	return r == PendingTransactionSourceCardAuthorizationTypeCardAuthorization
}

// PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResult the
// result of verifying the Card Verification Code.
type PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResult string

const (
	PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResultNotChecked PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResult = "not_checked"
	PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResultMatch      PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResult = "match"
	PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResultNoMatch    PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResult = "no_match"
)

// IsKnown reports whether PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResult) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResultNotChecked, PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResultMatch, PendingTransactionSourceCardAuthorizationVerificationCardVerificationCodeResultNoMatch:
		return true
	}
	return false
}

// PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult the
// address verification result returned to the card network.
type PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult string

const (
	PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultNotChecked                       PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult = "not_checked"
	PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultMatch                            PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult = "match"
	PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultNoMatch                          PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult = "no_match"
	PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

// IsKnown reports whether PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultNotChecked, PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultMatch, PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultNoMatch, PendingTransactionSourceCardAuthorizationVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// PendingTransactionSourceCheckDepositInstructionCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's currency.
type PendingTransactionSourceCheckDepositInstructionCurrency string

const (
	PendingTransactionSourceCheckDepositInstructionCurrencyUsd PendingTransactionSourceCheckDepositInstructionCurrency = "USD"
)

// IsKnown reports whether PendingTransactionSourceCheckDepositInstructionCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceCheckDepositInstructionCurrency) IsKnown() bool {
	return r == PendingTransactionSourceCheckDepositInstructionCurrencyUsd
}

// PendingTransactionSourceCheckTransferInstructionCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the check's
// currency.
type PendingTransactionSourceCheckTransferInstructionCurrency string

const (
	PendingTransactionSourceCheckTransferInstructionCurrencyUsd PendingTransactionSourceCheckTransferInstructionCurrency = "USD"
)

// IsKnown reports whether PendingTransactionSourceCheckTransferInstructionCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceCheckTransferInstructionCurrency) IsKnown() bool {
	return r == PendingTransactionSourceCheckTransferInstructionCurrencyUsd
}

// PendingTransactionSourceInboundFundsHoldCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the hold's
// currency.
type PendingTransactionSourceInboundFundsHoldCurrency string

const (
	PendingTransactionSourceInboundFundsHoldCurrencyUsd PendingTransactionSourceInboundFundsHoldCurrency = "USD"
)

// IsKnown reports whether PendingTransactionSourceInboundFundsHoldCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceInboundFundsHoldCurrency) IsKnown() bool {
	return r == PendingTransactionSourceInboundFundsHoldCurrencyUsd
}

// PendingTransactionSourceInboundFundsHoldStatus the status of the hold.
type PendingTransactionSourceInboundFundsHoldStatus string

const (
	PendingTransactionSourceInboundFundsHoldStatusHeld     PendingTransactionSourceInboundFundsHoldStatus = "held"
	PendingTransactionSourceInboundFundsHoldStatusComplete PendingTransactionSourceInboundFundsHoldStatus = "complete"
)

// IsKnown reports whether PendingTransactionSourceInboundFundsHoldStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceInboundFundsHoldStatus) IsKnown() bool {
	switch r {
	case PendingTransactionSourceInboundFundsHoldStatusHeld, PendingTransactionSourceInboundFundsHoldStatusComplete:
		return true
	}
	return false
}

// PendingTransactionSourceInboundFundsHoldType A constant representing the
// object's type. For this resource it will always be
// `inbound_funds_hold`.
type PendingTransactionSourceInboundFundsHoldType string

const (
	PendingTransactionSourceInboundFundsHoldTypeInboundFundsHold PendingTransactionSourceInboundFundsHoldType = "inbound_funds_hold"
)

// IsKnown reports whether PendingTransactionSourceInboundFundsHoldType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionSourceInboundFundsHoldType) IsKnown() bool {
	return r == PendingTransactionSourceInboundFundsHoldTypeInboundFundsHold
}

// PendingTransactionStatus whether the Pending Transaction has been confirmed
// and has an associated
// Transaction.
type PendingTransactionStatus string

const (
	PendingTransactionStatusPending  PendingTransactionStatus = "pending"
	PendingTransactionStatusComplete PendingTransactionStatus = "complete"
)

// IsKnown reports whether PendingTransactionStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionStatus) IsKnown() bool {
	switch r {
	case PendingTransactionStatusPending, PendingTransactionStatusComplete:
		return true
	}
	return false
}

// PendingTransactionType A constant representing the object's type. For this
// resource it will always be
// `pending_transaction`.
type PendingTransactionType string

const (
	PendingTransactionTypePendingTransaction PendingTransactionType = "pending_transaction"
)

// IsKnown reports whether PendingTransactionType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionType) IsKnown() bool {
	return r == PendingTransactionTypePendingTransaction
}

// PendingTransactionListParamsCategoryIn models an Increase API object.
type PendingTransactionListParamsCategoryIn string

const (
	PendingTransactionListParamsCategoryInAccountTransferInstruction          PendingTransactionListParamsCategoryIn = "account_transfer_instruction"
	PendingTransactionListParamsCategoryInACHTransferInstruction              PendingTransactionListParamsCategoryIn = "ach_transfer_instruction"
	PendingTransactionListParamsCategoryInCardAuthorization                   PendingTransactionListParamsCategoryIn = "card_authorization"
	PendingTransactionListParamsCategoryInCheckDepositInstruction             PendingTransactionListParamsCategoryIn = "check_deposit_instruction"
	PendingTransactionListParamsCategoryInCheckTransferInstruction            PendingTransactionListParamsCategoryIn = "check_transfer_instruction"
	PendingTransactionListParamsCategoryInFednowTransferInstruction           PendingTransactionListParamsCategoryIn = "fednow_transfer_instruction"
	PendingTransactionListParamsCategoryInInboundFundsHold                    PendingTransactionListParamsCategoryIn = "inbound_funds_hold"
	PendingTransactionListParamsCategoryInUserInitiatedHold                   PendingTransactionListParamsCategoryIn = "user_initiated_hold"
	PendingTransactionListParamsCategoryInRealTimePaymentsTransferInstruction PendingTransactionListParamsCategoryIn = "real_time_payments_transfer_instruction"
	PendingTransactionListParamsCategoryInWireTransferInstruction             PendingTransactionListParamsCategoryIn = "wire_transfer_instruction"
	PendingTransactionListParamsCategoryInInboundWireTransferReversal         PendingTransactionListParamsCategoryIn = "inbound_wire_transfer_reversal"
	PendingTransactionListParamsCategoryInSwiftTransferInstruction            PendingTransactionListParamsCategoryIn = "swift_transfer_instruction"
	PendingTransactionListParamsCategoryInCardPushTransferInstruction         PendingTransactionListParamsCategoryIn = "card_push_transfer_instruction"
	PendingTransactionListParamsCategoryInBlockchainOnrampTransferInstruction PendingTransactionListParamsCategoryIn = "blockchain_onramp_transfer_instruction"
	PendingTransactionListParamsCategoryInBlockchainOfframpTransfer           PendingTransactionListParamsCategoryIn = "blockchain_offramp_transfer"
	PendingTransactionListParamsCategoryInOther                               PendingTransactionListParamsCategoryIn = "other"
)

// IsKnown reports whether PendingTransactionListParamsCategoryIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionListParamsCategoryIn) IsKnown() bool {
	switch r {
	case PendingTransactionListParamsCategoryInAccountTransferInstruction, PendingTransactionListParamsCategoryInACHTransferInstruction, PendingTransactionListParamsCategoryInCardAuthorization, PendingTransactionListParamsCategoryInCheckDepositInstruction, PendingTransactionListParamsCategoryInCheckTransferInstruction, PendingTransactionListParamsCategoryInFednowTransferInstruction, PendingTransactionListParamsCategoryInInboundFundsHold, PendingTransactionListParamsCategoryInUserInitiatedHold, PendingTransactionListParamsCategoryInRealTimePaymentsTransferInstruction, PendingTransactionListParamsCategoryInWireTransferInstruction, PendingTransactionListParamsCategoryInInboundWireTransferReversal, PendingTransactionListParamsCategoryInSwiftTransferInstruction, PendingTransactionListParamsCategoryInCardPushTransferInstruction, PendingTransactionListParamsCategoryInBlockchainOnrampTransferInstruction, PendingTransactionListParamsCategoryInBlockchainOfframpTransfer, PendingTransactionListParamsCategoryInOther:
		return true
	}
	return false
}

// PendingTransactionListParamsStatusIn models an Increase API object.
type PendingTransactionListParamsStatusIn string

const (
	PendingTransactionListParamsStatusInPending  PendingTransactionListParamsStatusIn = "pending"
	PendingTransactionListParamsStatusInComplete PendingTransactionListParamsStatusIn = "complete"
)

// IsKnown reports whether PendingTransactionListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r PendingTransactionListParamsStatusIn) IsKnown() bool {
	switch r {
	case PendingTransactionListParamsStatusInPending, PendingTransactionListParamsStatusInComplete:
		return true
	}
	return false
}
