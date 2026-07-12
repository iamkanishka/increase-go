// This file models Increase API resources and requests for the
// TransactionService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// Transaction transactions are the immutable additions and removals of money
// from your bank
// account. They're the equivalent of line items on your bank statement. To
// learn
// more, see [Transactions and
// Transfers](/documentation/transactions-transfers).
type Transaction struct {
	// The Transaction identifier.
	ID string `json:"id"`
	// The identifier for the Account the Transaction belongs to.
	AccountID string `json:"account_id"`
	// The Transaction amount in the minor unit of its currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Transaction occurred.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// Transaction's currency. This will match the currency on the Transaction's
	// Account.
	Currency TransactionCurrency `json:"currency"`
	// An informational message describing this transaction. Use the fields in
	// `source`
	// to get more detailed information. This field appears as the line-item on the
	// statement.
	Description string `json:"description"`
	// The identifier for the route this Transaction came through. Routes are
	// things
	// like cards and ACH details.
	RouteID *string `json:"route_id"`
	// The type of the route this Transaction came through.
	RouteType *TransactionRouteType `json:"route_type"`
	// This is an object giving more details on the network-level event that caused
	// the
	// Transaction. Note that for backwards compatibility reasons, additional
	// undocumented keys may appear in this object. These should be treated as
	// deprecated and will be removed in the future.
	Source TransactionSource `json:"source"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `transaction`.
	Type TransactionType `json:"type"`
}

// TransactionSource this is an object giving more details on the network-level
// event that caused the
// Transaction. Note that for backwards compatibility reasons, additional
// undocumented keys may appear in this object. These should be treated as
// deprecated and will be removed in the future.
type TransactionSource struct {
	// The type of the resource. We may add additional possible values for this
	// enum
	// over time; your application should be able to handle such additions
	// gracefully.
	Category TransactionSourceCategory `json:"category"`
	// An Account Revenue Payment object. This field will be present in the JSON
	// response if and only if `category` is equal to `account_revenue_payment`. An
	// Account Revenue Payment represents a payment made to an account from the
	// bank.
	// Account revenue is a type of non-interest income.
	AccountRevenuePayment *TransactionSourceAccountRevenuePayment `json:"account_revenue_payment"`
	// An Account Transfer Intention object. This field will be present in the JSON
	// response if and only if `category` is equal to `account_transfer_intention`.
	// Two
	// Account Transfer Intentions are created from each Account Transfer. One
	// decrements the source account, and the other increments the destination
	// account.
	AccountTransferIntention *TransactionSourceAccountTransferIntention `json:"account_transfer_intention"`
	// An ACH Transfer Intention object. This field will be present in the JSON
	// response if and only if `category` is equal to `ach_transfer_intention`. An
	// ACH
	// Transfer Intention is created from an ACH Transfer. It reflects the
	// intention to
	// move money into or out of an Increase account via the ACH network.
	ACHTransferIntention *TransactionSourceACHTransferIntention `json:"ach_transfer_intention"`
	// An ACH Transfer Rejection object. This field will be present in the JSON
	// response if and only if `category` is equal to `ach_transfer_rejection`. An
	// ACH
	// Transfer Rejection is created when an ACH Transfer is rejected by Increase.
	// It
	// offsets the ACH Transfer Intention. These rejections are rare.
	ACHTransferRejection *TransactionSourceACHTransferRejection `json:"ach_transfer_rejection"`
	// An ACH Transfer Return object. This field will be present in the JSON
	// response
	// if and only if `category` is equal to `ach_transfer_return`. An ACH Transfer
	// Return is created when an ACH Transfer is returned by the receiving bank. It
	// offsets the ACH Transfer Intention. ACH Transfer Returns usually occur
	// within
	// the first two business days after the transfer is initiated, but can occur
	// much
	// later. The return appears as a new posted Transaction; no Pending
	// Transaction is
	// created.
	ACHTransferReturn *TransactionSourceACHTransferReturn `json:"ach_transfer_return"`
	// A Blockchain Off-Ramp Transfer Settlement object. This field will be present
	// in
	// the JSON response if and only if `category` is equal to
	// `blockchain_offramp_transfer_settlement`.
	BlockchainOfframpTransferSettlement *TransactionSourceBlockchainOfframpTransferSettlement `json:"blockchain_offramp_transfer_settlement"`
	// A Blockchain On-Ramp Transfer Intention object. This field will be present
	// in
	// the JSON response if and only if `category` is equal to
	// `blockchain_onramp_transfer_intention`.
	BlockchainOnrampTransferIntention *TransactionSourceBlockchainOnrampTransferIntention `json:"blockchain_onramp_transfer_intention"`
	// A Legacy Card Dispute Acceptance object. This field will be present in the
	// JSON
	// response if and only if `category` is equal to `card_dispute_acceptance`.
	// Contains the details of a successful Card Dispute.
	CardDisputeAcceptance *TransactionSourceCardDisputeAcceptance `json:"card_dispute_acceptance"`
	// A Card Dispute Financial object. This field will be present in the JSON
	// response
	// if and only if `category` is equal to `card_dispute_financial`. Financial
	// event
	// related to a Card Dispute.
	CardDisputeFinancial *TransactionSourceCardDisputeFinancial `json:"card_dispute_financial"`
	// A Legacy Card Dispute Loss object. This field will be present in the JSON
	// response if and only if `category` is equal to `card_dispute_loss`. Contains
	// the
	// details of a lost Card Dispute.
	CardDisputeLoss *TransactionSourceCardDisputeLoss `json:"card_dispute_loss"`
	// A Card Financial object. This field will be present in the JSON response if
	// and
	// only if `category` is equal to `card_financial`. Card Financials are card
	// transactions that have cleared and settled. Unlike a Card Settlement, which
	// clears a previous authorization, a Card Financial is authorized and cleared
	// in a
	// single message.
	CardFinancial *TransactionSourceCardFinancial `json:"card_financial"`
	// A Card Push Transfer Acceptance object. This field will be present in the
	// JSON
	// response if and only if `category` is equal to
	// `card_push_transfer_acceptance`.
	// A Card Push Transfer Acceptance is created when an Outbound Card Push
	// Transfer
	// sent from Increase is accepted by the receiving bank.
	CardPushTransferAcceptance *TransactionSourceCardPushTransferAcceptance `json:"card_push_transfer_acceptance"`
	// A Card Refund object. This field will be present in the JSON response if and
	// only if `category` is equal to `card_refund`. Card Refunds move money back
	// to
	// the cardholder. While they are usually connected to a Card Settlement, an
	// acquirer can also refund money directly to a card without relation to a
	// transaction.
	CardRefund *TransactionSourceCardRefund `json:"card_refund"`
	// A Card Revenue Payment object. This field will be present in the JSON
	// response
	// if and only if `category` is equal to `card_revenue_payment`. Card Revenue
	// Payments reflect earnings from fees on card transactions.
	CardRevenuePayment *TransactionSourceCardRevenuePayment `json:"card_revenue_payment"`
	// A Card Settlement object. This field will be present in the JSON response if
	// and
	// only if `category` is equal to `card_settlement`. Card Settlements are card
	// transactions that have cleared and settled. While a settlement is usually
	// preceded by an authorization, an acquirer can also directly clear a
	// transaction
	// without first authorizing it.
	CardSettlement *TransactionSourceCardSettlement `json:"card_settlement"`
	// A Cashback Payment object. This field will be present in the JSON response
	// if
	// and only if `category` is equal to `cashback_payment`. A Cashback Payment
	// represents the cashback paid to a cardholder for a given period. Cashback is
	// usually paid monthly for the prior month's transactions.
	CashbackPayment *TransactionSourceCashbackPayment `json:"cashback_payment"`
	// A Check Deposit Acceptance object. This field will be present in the JSON
	// response if and only if `category` is equal to `check_deposit_acceptance`. A
	// Check Deposit Acceptance is created when a Check Deposit is processed and
	// its
	// details confirmed. Check Deposits may be returned by the receiving bank,
	// which
	// will appear as a Check Deposit Return.
	CheckDepositAcceptance *TransactionSourceCheckDepositAcceptance `json:"check_deposit_acceptance"`
	// A Check Deposit Return object. This field will be present in the JSON
	// response
	// if and only if `category` is equal to `check_deposit_return`. A Check
	// Deposit
	// Return is created when a Check Deposit is returned by the bank holding the
	// account it was drawn against. Check Deposits may be returned for a variety
	// of
	// reasons, including insufficient funds or a mismatched account number.
	// Usually,
	// checks are returned within the first 7 days after the deposit is made.
	CheckDepositReturn *TransactionSourceCheckDepositReturn `json:"check_deposit_return"`
	// A Check Transfer Deposit object. This field will be present in the JSON
	// response
	// if and only if `category` is equal to `check_transfer_deposit`. An Inbound
	// Check
	// is a check drawn on an Increase account that has been deposited by an
	// external
	// bank account. These types of checks are not pre-registered.
	CheckTransferDeposit *TransactionSourceCheckTransferDeposit `json:"check_transfer_deposit"`
	// A FedNow Transfer Acknowledgement object. This field will be present in the
	// JSON
	// response if and only if `category` is equal to
	// `fednow_transfer_acknowledgement`. A FedNow Transfer Acknowledgement is
	// created
	// when a FedNow Transfer sent from Increase is acknowledged by the receiving
	// bank.
	FednowTransferAcknowledgement *TransactionSourceFednowTransferAcknowledgement `json:"fednow_transfer_acknowledgement"`
	// A Fee Payment object. This field will be present in the JSON response if and
	// only if `category` is equal to `fee_payment`. A Fee Payment represents a
	// payment
	// made to Increase.
	FeePayment *TransactionSourceFeePayment `json:"fee_payment"`
	// An Inbound ACH Transfer Intention object. This field will be present in the
	// JSON
	// response if and only if `category` is equal to `inbound_ach_transfer`. An
	// Inbound ACH Transfer Intention is created when an ACH transfer is initiated
	// at
	// another bank and received by Increase.
	InboundACHTransfer *TransactionSourceInboundACHTransfer `json:"inbound_ach_transfer"`
	// An Inbound ACH Transfer Return Intention object. This field will be present
	// in
	// the JSON response if and only if `category` is equal to
	// `inbound_ach_transfer_return_intention`. An Inbound ACH Transfer Return
	// Intention is created when an ACH transfer is initiated at another bank and
	// returned by Increase.
	InboundACHTransferReturnIntention *TransactionSourceInboundACHTransferReturnIntention `json:"inbound_ach_transfer_return_intention"`
	// An Inbound Check Adjustment object. This field will be present in the JSON
	// response if and only if `category` is equal to `inbound_check_adjustment`.
	// An
	// Inbound Check Adjustment is created when Increase receives an adjustment for
	// a
	// check or return deposited through Check21.
	InboundCheckAdjustment *TransactionSourceInboundCheckAdjustment `json:"inbound_check_adjustment"`
	// An Inbound Check Deposit Return Intention object. This field will be present
	// in
	// the JSON response if and only if `category` is equal to
	// `inbound_check_deposit_return_intention`. An Inbound Check Deposit Return
	// Intention is created when Increase receives an Inbound Check and the User
	// requests that it be returned.
	InboundCheckDepositReturnIntention *TransactionSourceInboundCheckDepositReturnIntention `json:"inbound_check_deposit_return_intention"`
	// An Inbound FedNow Transfer Confirmation object. This field will be present
	// in
	// the JSON response if and only if `category` is equal to
	// `inbound_fednow_transfer_confirmation`. An Inbound FedNow Transfer
	// Confirmation
	// is created when a FedNow transfer is initiated at another bank and received
	// by
	// Increase.
	InboundFednowTransferConfirmation *TransactionSourceInboundFednowTransferConfirmation `json:"inbound_fednow_transfer_confirmation"`
	// An Inbound Real-Time Payments Transfer Confirmation object. This field will
	// be
	// present in the JSON response if and only if `category` is equal to
	// `inbound_real_time_payments_transfer_confirmation`. An Inbound Real-Time
	// Payments Transfer Confirmation is created when a Real-Time Payments transfer
	// is
	// initiated at another bank and received by Increase.
	InboundRealTimePaymentsTransferConfirmation *TransactionSourceInboundRealTimePaymentsTransferConfirmation `json:"inbound_real_time_payments_transfer_confirmation"`
	// An Inbound Wire Reversal object. This field will be present in the JSON
	// response
	// if and only if `category` is equal to `inbound_wire_reversal`. An Inbound
	// Wire
	// Reversal represents a reversal of a wire transfer that was initiated via
	// Increase. The other bank is sending the money back. This most often happens
	// when
	// the original destination account details were incorrect.
	InboundWireReversal *TransactionSourceInboundWireReversal `json:"inbound_wire_reversal"`
	// An Inbound Wire Transfer Intention object. This field will be present in the
	// JSON response if and only if `category` is equal to `inbound_wire_transfer`.
	// An
	// Inbound Wire Transfer Intention is created when a wire transfer is initiated
	// at
	// another bank and received by Increase.
	InboundWireTransfer *TransactionSourceInboundWireTransfer `json:"inbound_wire_transfer"`
	// An Inbound Wire Transfer Reversal Intention object. This field will be
	// present
	// in the JSON response if and only if `category` is equal to
	// `inbound_wire_transfer_reversal`. An Inbound Wire Transfer Reversal
	// Intention is
	// created when Increase has received a wire and the User requests that it be
	// reversed.
	InboundWireTransferReversal *TransactionSourceInboundWireTransferReversal `json:"inbound_wire_transfer_reversal"`
	// An Interest Payment object. This field will be present in the JSON response
	// if
	// and only if `category` is equal to `interest_payment`. An Interest Payment
	// represents a payment of interest on an account. Interest is usually paid
	// monthly.
	InterestPayment *TransactionSourceInterestPayment `json:"interest_payment"`
	// An Internal Source object. This field will be present in the JSON response
	// if
	// and only if `category` is equal to `internal_source`. A transaction between
	// the
	// user and Increase. See the `reason` attribute for more information.
	InternalSource *TransactionSourceInternalSource `json:"internal_source"`
	// If the category of this Transaction source is equal to `other`, this field
	// will
	// contain an empty object, otherwise it will contain null.
	Other *TransactionSourceOther `json:"other"`
	// A Real-Time Payments Transfer Acknowledgement object. This field will be
	// present
	// in the JSON response if and only if `category` is equal to
	// `real_time_payments_transfer_acknowledgement`. A Real-Time Payments Transfer
	// Acknowledgement is created when a Real-Time Payments Transfer sent from
	// Increase
	// is acknowledged by the receiving bank.
	RealTimePaymentsTransferAcknowledgement *TransactionSourceRealTimePaymentsTransferAcknowledgement `json:"real_time_payments_transfer_acknowledgement"`
	// A Sample Funds object. This field will be present in the JSON response if
	// and
	// only if `category` is equal to `sample_funds`. Sample funds for testing
	// purposes.
	SampleFunds *TransactionSourceSampleFunds `json:"sample_funds"`
	// A Swift Transfer Intention object. This field will be present in the JSON
	// response if and only if `category` is equal to `swift_transfer_intention`. A
	// Swift Transfer initiated via Increase.
	SwiftTransferIntention *TransactionSourceSwiftTransferIntention `json:"swift_transfer_intention"`
	// A Swift Transfer Return object. This field will be present in the JSON
	// response
	// if and only if `category` is equal to `swift_transfer_return`. A Swift
	// Transfer
	// Return is created when a Swift Transfer is returned by the receiving bank.
	SwiftTransferReturn *TransactionSourceSwiftTransferReturn `json:"swift_transfer_return"`
	// A Wire Transfer Intention object. This field will be present in the JSON
	// response if and only if `category` is equal to `wire_transfer_intention`. A
	// Wire
	// Transfer initiated via Increase and sent to a different bank.
	WireTransferIntention *TransactionSourceWireTransferIntention `json:"wire_transfer_intention"`
}

// TransactionSourceAccountRevenuePayment an Account Revenue Payment object.
// This field will be present in the JSON
// response if and only if `category` is equal to `account_revenue_payment`. An
// Account Revenue Payment represents a payment made to an account from the
// bank.
// Account revenue is a type of non-interest income.
type TransactionSourceAccountRevenuePayment struct {
	// The account on which the account revenue was accrued.
	AccruedOnAccountID string `json:"accrued_on_account_id"`
	// The end of the period for which this transaction paid account revenue.
	PeriodEnd time.Time `json:"period_end"`
	// The start of the period for which this transaction paid account revenue.
	PeriodStart time.Time `json:"period_start"`
}

// TransactionSourceAccountTransferIntention an Account Transfer Intention
// object. This field will be present in the JSON
// response if and only if `category` is equal to `account_transfer_intention`.
// Two
// Account Transfer Intentions are created from each Account Transfer. One
// decrements the source account, and the other increments the destination
// account.
type TransactionSourceAccountTransferIntention struct {
	// The pending amount in the minor unit of the transaction's currency. For
	// dollars,
	// for example, this is cents.
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// destination
	// account currency.
	Currency TransactionSourceAccountTransferIntentionCurrency `json:"currency"`
	// The description you chose to give the transfer.
	Description string `json:"description"`
	// The identifier of the Account to where the Account Transfer was sent.
	DestinationAccountID string `json:"destination_account_id"`
	// The identifier of the Account from where the Account Transfer was sent.
	SourceAccountID string `json:"source_account_id"`
	// The identifier of the Account Transfer that led to this Pending Transaction.
	TransferID string `json:"transfer_id"`
}

// TransactionSourceACHTransferIntention an ACH Transfer Intention object. This
// field will be present in the JSON
// response if and only if `category` is equal to `ach_transfer_intention`. An
// ACH
// Transfer Intention is created from an ACH Transfer. It reflects the
// intention to
// move money into or out of an Increase account via the ACH network.
type TransactionSourceACHTransferIntention struct {
	// The account number for the destination account.
	AccountNumber string `json:"account_number"`
	// The amount in the minor unit of the transaction's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN) for the
	// destination account.
	RoutingNumber string `json:"routing_number"`
	// A description set when the ACH Transfer was created.
	StatementDescriptor string `json:"statement_descriptor"`
	// The identifier of the ACH Transfer that led to this Transaction.
	TransferID string `json:"transfer_id"`
}

// TransactionSourceACHTransferRejection an ACH Transfer Rejection object. This
// field will be present in the JSON
// response if and only if `category` is equal to `ach_transfer_rejection`. An
// ACH
// Transfer Rejection is created when an ACH Transfer is rejected by Increase.
// It
// offsets the ACH Transfer Intention. These rejections are rare.
type TransactionSourceACHTransferRejection struct {
	// The identifier of the ACH Transfer that led to this Transaction.
	TransferID string `json:"transfer_id"`
}

// TransactionSourceACHTransferReturn an ACH Transfer Return object. This field
// will be present in the JSON response
// if and only if `category` is equal to `ach_transfer_return`. An ACH Transfer
// Return is created when an ACH Transfer is returned by the receiving bank. It
// offsets the ACH Transfer Intention. ACH Transfer Returns usually occur
// within
// the first two business days after the transfer is initiated, but can occur
// much
// later. The return appears as a new posted Transaction; no Pending
// Transaction is
// created.
type TransactionSourceACHTransferReturn struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was created.
	CreatedAt time.Time `json:"created_at"`
	// The three character ACH return code, in the range R01 to R85.
	RawReturnReasonCode string `json:"raw_return_reason_code"`
	// Why the ACH Transfer was returned. This reason code is sent by the receiving
	// bank back to Increase.
	ReturnReasonCode TransactionSourceACHTransferReturnReturnReasonCode `json:"return_reason_code"`
	// A 15 digit number that was generated by the bank that initiated the return.
	// The
	// trace number of the return is different than that of the original transfer.
	// ACH
	// trace numbers are not unique, but along with the amount and date this number
	// can
	// be used to identify the ACH return at the bank that initiated it.
	TraceNumber string `json:"trace_number"`
	// The identifier of the Transaction associated with this return.
	TransactionID string `json:"transaction_id"`
	// The identifier of the ACH Transfer associated with this return. This matches
	// the
	// original Transaction's `source.ach_transfer_intention.transfer_id`.
	TransferID string `json:"transfer_id"`
}

// TransactionSourceBlockchainOfframpTransferSettlement A Blockchain Off-Ramp
// Transfer Settlement object. This field will be present in
// the JSON response if and only if `category` is equal to
// `blockchain_offramp_transfer_settlement`.
type TransactionSourceBlockchainOfframpTransferSettlement struct {
	// The identifier of the Blockchain Address the funds were received at.
	SourceBlockchainAddressID string `json:"source_blockchain_address_id"`
	// The identifier of the Blockchain Off-Ramp Transfer that led to this
	// Transaction.
	TransferID string `json:"transfer_id"`
}

// TransactionSourceBlockchainOnrampTransferIntention A Blockchain On-Ramp
// Transfer Intention object. This field will be present in
// the JSON response if and only if `category` is equal to
// `blockchain_onramp_transfer_intention`.
type TransactionSourceBlockchainOnrampTransferIntention struct {
	// The blockchain address the funds were sent to.
	DestinationBlockchainAddress string `json:"destination_blockchain_address"`
	// The identifier of the Blockchain On-Ramp Transfer that led to this
	// Transaction.
	TransferID string `json:"transfer_id"`
}

// TransactionSourceCardDisputeAcceptance A Legacy Card Dispute Acceptance
// object. This field will be present in the JSON
// response if and only if `category` is equal to `card_dispute_acceptance`.
// Contains the details of a successful Card Dispute.
type TransactionSourceCardDisputeAcceptance struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Card Dispute was accepted.
	AcceptedAt time.Time `json:"accepted_at"`
	// The identifier of the Transaction that was created to return the disputed
	// funds
	// to your account.
	TransactionID string `json:"transaction_id"`
}

// TransactionSourceCardDisputeFinancial A Card Dispute Financial object. This
// field will be present in the JSON response
// if and only if `category` is equal to `card_dispute_financial`. Financial
// event
// related to a Card Dispute.
type TransactionSourceCardDisputeFinancial struct {
	// The amount of the financial event.
	Amount int64 `json:"amount"`
	// The network that the Card Dispute is associated with.
	Network TransactionSourceCardDisputeFinancialNetwork `json:"network"`
	// The identifier of the Transaction that was created to credit or debit the
	// disputed funds to or from your account.
	TransactionID string `json:"transaction_id"`
	// Information for events related to card dispute for card payments processed
	// over
	// Visa's network. This field will be present in the JSON response if and only
	// if
	// `network` is equal to `visa`.
	Visa *TransactionSourceCardDisputeFinancialVisa `json:"visa"`
}

// TransactionSourceCardDisputeFinancialVisa information for events related to
// card dispute for card payments processed over
// Visa's network. This field will be present in the JSON response if and only
// if
// `network` is equal to `visa`.
type TransactionSourceCardDisputeFinancialVisa struct {
	// The type of card dispute financial event.
	EventType TransactionSourceCardDisputeFinancialVisaEventType `json:"event_type"`
}

// TransactionSourceCardDisputeLoss A Legacy Card Dispute Loss object. This
// field will be present in the JSON
// response if and only if `category` is equal to `card_dispute_loss`. Contains
// the
// details of a lost Card Dispute.
type TransactionSourceCardDisputeLoss struct {
	// Why the Card Dispute was lost.
	Explanation string `json:"explanation"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Card Dispute was lost.
	LostAt time.Time `json:"lost_at"`
	// The identifier of the Transaction that was created to debit the disputed
	// funds
	// from your account.
	TransactionID string `json:"transaction_id"`
}

// TransactionSourceCardFinancial A Card Financial object. This field will be
// present in the JSON response if and
// only if `category` is equal to `card_financial`. Card Financials are card
// transactions that have cleared and settled. Unlike a Card Settlement, which
// clears a previous authorization, a Card Financial is authorized and cleared
// in a
// single message.
type TransactionSourceCardFinancial struct {
	// The Card Financial identifier.
	ID string `json:"id"`
	// Whether this financial was approved by Increase, the card network through
	// stand-in processing, or the user through a real-time decision.
	Actioner TransactionSourceCardFinancialActioner `json:"actioner"`
	// Additional amounts associated with the card authorization, such as ATM
	// surcharges fees. These are usually a subset of the `amount` field and are
	// used
	// to provide more detailed information about the transaction.
	AdditionalAmounts TransactionSourceCardFinancialAdditionalAmounts `json:"additional_amounts"`
	// The pending amount in the minor unit of the transaction's currency. For
	// dollars,
	// for example, this is cents.
	Amount int64 `json:"amount"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's currency.
	Currency TransactionSourceCardFinancialCurrency `json:"currency"`
	// If the authorization was made via a Digital Wallet Token (such as an Apple
	// Pay
	// purchase), the identifier of the token that was used.
	DigitalWalletTokenID *string `json:"digital_wallet_token_id"`
	// The direction describes the direction the funds will move, either from the
	// cardholder to the merchant or from the merchant to the cardholder.
	Direction TransactionSourceCardFinancialDirection `json:"direction"`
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
	NetworkDetails TransactionSourceCardFinancialNetworkDetails `json:"network_details"`
	// Network-specific identifiers for a specific request or transaction.
	NetworkIdentifiers TransactionSourceCardFinancialNetworkIdentifiers `json:"network_identifiers"`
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
	ProcessingCategory TransactionSourceCardFinancialProcessingCategory `json:"processing_category"`
	// The identifier of the Real-Time Decision sent to approve or decline this
	// transaction.
	RealTimeDecisionID *string `json:"real_time_decision_id"`
	// The scheme fees associated with this card financial.
	SchemeFees []TransactionSourceCardFinancialSchemeFee `json:"scheme_fees"`
	// The terminal identifier (commonly abbreviated as TID) of the terminal the
	// card
	// is transacting with.
	TerminalID *string `json:"terminal_id"`
	// The identifier of the Transaction associated with this Transaction.
	TransactionID string `json:"transaction_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_financial`.
	Type TransactionSourceCardFinancialType `json:"type"`
	// Fields related to verification of cardholder-provided values.
	Verification TransactionSourceCardFinancialVerification `json:"verification"`
}

// TransactionSourceCardFinancialAdditionalAmounts additional amounts
// associated with the card authorization, such as ATM
// surcharges fees. These are usually a subset of the `amount` field and are
// used
// to provide more detailed information about the transaction.
type TransactionSourceCardFinancialAdditionalAmounts struct {
	// The part of this transaction amount that was for clinic-related services.
	Clinic *TransactionSourceCardFinancialAdditionalAmountsClinic `json:"clinic"`
	// The part of this transaction amount that was for dental-related services.
	Dental *TransactionSourceCardFinancialAdditionalAmountsDental `json:"dental"`
	// The original pre-authorized amount.
	Original *TransactionSourceCardFinancialAdditionalAmountsOriginal `json:"original"`
	// The part of this transaction amount that was for healthcare prescriptions.
	Prescription *TransactionSourceCardFinancialAdditionalAmountsPrescription `json:"prescription"`
	// The surcharge amount charged for this transaction by the merchant.
	Surcharge *TransactionSourceCardFinancialAdditionalAmountsSurcharge `json:"surcharge"`
	// The total amount of a series of incremental authorizations, optionally
	// provided.
	TotalCumulative *TransactionSourceCardFinancialAdditionalAmountsTotalCumulative `json:"total_cumulative"`
	// The total amount of healthcare-related additional amounts.
	TotalHealthcare *TransactionSourceCardFinancialAdditionalAmountsTotalHealthcare `json:"total_healthcare"`
	// The part of this transaction amount that was for transit-related services.
	Transit *TransactionSourceCardFinancialAdditionalAmountsTransit `json:"transit"`
	// An unknown additional amount.
	Unknown *TransactionSourceCardFinancialAdditionalAmountsUnknown `json:"unknown"`
	// The part of this transaction amount that was for vision-related services.
	Vision *TransactionSourceCardFinancialAdditionalAmountsVision `json:"vision"`
}

// TransactionSourceCardFinancialAdditionalAmountsClinic the part of this
// transaction amount that was for clinic-related services.
type TransactionSourceCardFinancialAdditionalAmountsClinic struct {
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

// TransactionSourceCardFinancialAdditionalAmountsDental the part of this
// transaction amount that was for dental-related services.
type TransactionSourceCardFinancialAdditionalAmountsDental struct {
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

// TransactionSourceCardFinancialAdditionalAmountsOriginal the original
// pre-authorized amount.
type TransactionSourceCardFinancialAdditionalAmountsOriginal struct {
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

// TransactionSourceCardFinancialAdditionalAmountsPrescription the part of this
// transaction amount that was for healthcare prescriptions.
type TransactionSourceCardFinancialAdditionalAmountsPrescription struct {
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

// TransactionSourceCardFinancialAdditionalAmountsSurcharge the surcharge
// amount charged for this transaction by the merchant.
type TransactionSourceCardFinancialAdditionalAmountsSurcharge struct {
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

// TransactionSourceCardFinancialAdditionalAmountsTotalCumulative the total
// amount of a series of incremental authorizations, optionally provided.
type TransactionSourceCardFinancialAdditionalAmountsTotalCumulative struct {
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

// TransactionSourceCardFinancialAdditionalAmountsTotalHealthcare the total
// amount of healthcare-related additional amounts.
type TransactionSourceCardFinancialAdditionalAmountsTotalHealthcare struct {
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

// TransactionSourceCardFinancialAdditionalAmountsTransit the part of this
// transaction amount that was for transit-related services.
type TransactionSourceCardFinancialAdditionalAmountsTransit struct {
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

// TransactionSourceCardFinancialAdditionalAmountsUnknown an unknown additional
// amount.
type TransactionSourceCardFinancialAdditionalAmountsUnknown struct {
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

// TransactionSourceCardFinancialAdditionalAmountsVision the part of this
// transaction amount that was for vision-related services.
type TransactionSourceCardFinancialAdditionalAmountsVision struct {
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

// TransactionSourceCardFinancialNetworkDetails fields specific to the
// `network`.
type TransactionSourceCardFinancialNetworkDetails struct {
	// The payment network used to process this card authorization.
	Category TransactionSourceCardFinancialNetworkDetailsCategory `json:"category"`
	// Fields specific to the `pulse` network.
	Pulse *TransactionSourceCardFinancialNetworkDetailsPulse `json:"pulse"`
	// Fields specific to the `visa` network.
	Visa *TransactionSourceCardFinancialNetworkDetailsVisa `json:"visa"`
}

// TransactionSourceCardFinancialNetworkDetailsPulse fields specific to the
// `pulse` network.
type TransactionSourceCardFinancialNetworkDetailsPulse struct {
}

// TransactionSourceCardFinancialNetworkDetailsVisa fields specific to the
// `visa` network.
type TransactionSourceCardFinancialNetworkDetailsVisa struct {
	// For electronic commerce transactions, this identifies the level of security
	// used
	// in obtaining the customer's payment credential. For mail or telephone order
	// transactions, identifies the type of mail or telephone order.
	ElectronicCommerceIndicator *TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator `json:"electronic_commerce_indicator"`
	// The method used to enter the cardholder's primary account number and card
	// expiration date.
	PointOfServiceEntryMode *TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode `json:"point_of_service_entry_mode"`
	// Only present when `actioner: network`. Describes why a card authorization
	// was
	// approved or declined by Visa through stand-in processing.
	StandInProcessingReason *TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason `json:"stand_in_processing_reason"`
	// The capability of the terminal being used to read the card. Shows whether a
	// terminal can e.g., accept chip cards or if it only supports magnetic stripe
	// reads. This reflects the highest capability of the terminal — for example, a
	// terminal that supports both chip and magnetic stripe will be identified as
	// chip-capable.
	TerminalEntryCapability *TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability `json:"terminal_entry_capability"`
}

// TransactionSourceCardFinancialNetworkIdentifiers network-specific
// identifiers for a specific request or transaction.
type TransactionSourceCardFinancialNetworkIdentifiers struct {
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

// TransactionSourceCardFinancialSchemeFee models an Increase API object.
type TransactionSourceCardFinancialSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee
	// was
	// created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency TransactionSourceCardFinancialSchemeFeesCurrency `json:"currency"`
	// The type of fee being assessed.
	FeeType TransactionSourceCardFinancialSchemeFeesFeeType `json:"fee_type"`
	// The fixed component of the fee, if applicable, given in major units of the
	// fee
	// amount.
	FixedComponent *string `json:"fixed_component"`
	// The variable rate component of the fee, if applicable, given as a decimal
	// (e.g.,
	// 0.015 for 1.5%).
	VariableRate *string `json:"variable_rate"`
}

// TransactionSourceCardFinancialVerification fields related to verification of
// cardholder-provided values.
type TransactionSourceCardFinancialVerification struct {
	// Fields related to verification of the Card Verification Code, a 3-digit code
	// on
	// the back of the card.
	CardVerificationCode TransactionSourceCardFinancialVerificationCardVerificationCode `json:"card_verification_code"`
	// Cardholder address provided in the authorization request and the address on
	// file
	// we verified it against.
	CardholderAddress TransactionSourceCardFinancialVerificationCardholderAddress `json:"cardholder_address"`
	// Cardholder name provided in the authorization request.
	CardholderName *TransactionSourceCardFinancialVerificationCardholderName `json:"cardholder_name"`
}

// TransactionSourceCardFinancialVerificationCardVerificationCode fields
// related to verification of the Card Verification Code, a 3-digit code on
// the back of the card.
type TransactionSourceCardFinancialVerificationCardVerificationCode struct {
	// The result of verifying the Card Verification Code.
	Result TransactionSourceCardFinancialVerificationCardVerificationCodeResult `json:"result"`
}

// TransactionSourceCardFinancialVerificationCardholderAddress cardholder
// address provided in the authorization request and the address on file
// we verified it against.
type TransactionSourceCardFinancialVerificationCardholderAddress struct {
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
	Result TransactionSourceCardFinancialVerificationCardholderAddressResult `json:"result"`
}

// TransactionSourceCardFinancialVerificationCardholderName cardholder name
// provided in the authorization request.
type TransactionSourceCardFinancialVerificationCardholderName struct {
	// The first name provided for verification in the authorization request.
	ProvidedFirstName *string `json:"provided_first_name"`
	// The last name provided for verification in the authorization request.
	ProvidedLastName *string `json:"provided_last_name"`
	// The middle name provided for verification in the authorization request.
	ProvidedMiddleName *string `json:"provided_middle_name"`
}

// TransactionSourceCardPushTransferAcceptance A Card Push Transfer Acceptance
// object. This field will be present in the JSON
// response if and only if `category` is equal to
// `card_push_transfer_acceptance`.
// A Card Push Transfer Acceptance is created when an Outbound Card Push
// Transfer
// sent from Increase is accepted by the receiving bank.
type TransactionSourceCardPushTransferAcceptance struct {
	// The transfer amount in USD cents.
	SettlementAmount int64 `json:"settlement_amount"`
	// The identifier of the Card Push Transfer that led to this Transaction.
	TransferID string `json:"transfer_id"`
}

// TransactionSourceCardRefund A Card Refund object. This field will be present
// in the JSON response if and
// only if `category` is equal to `card_refund`. Card Refunds move money back
// to
// the cardholder. While they are usually connected to a Card Settlement, an
// acquirer can also refund money directly to a card without relation to a
// transaction.
type TransactionSourceCardRefund struct {
	// The Card Refund identifier.
	ID string `json:"id"`
	// The amount in the minor unit of the transaction's settlement currency. For
	// dollars, for example, this is cents.
	Amount int64 `json:"amount"`
	// The ID of the Card Payment this transaction belongs to.
	CardPaymentID string `json:"card_payment_id"`
	// Cashback debited for this transaction, if eligible. Cashback is paid out in
	// aggregate, monthly.
	Cashback *TransactionSourceCardRefundCashback `json:"cashback"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's settlement currency.
	Currency TransactionSourceCardRefundCurrency `json:"currency"`
	// Interchange assessed as a part of this transaction.
	Interchange *TransactionSourceCardRefundInterchange `json:"interchange"`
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
	NetworkIdentifiers TransactionSourceCardRefundNetworkIdentifiers `json:"network_identifiers"`
	// The amount in the minor unit of the transaction's presentment currency.
	PresentmentAmount int64 `json:"presentment_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's presentment currency.
	PresentmentCurrency string `json:"presentment_currency"`
	// Additional details about the card purchase, such as tax and
	// industry-specific
	// fields.
	PurchaseDetails *TransactionSourceCardRefundPurchaseDetails `json:"purchase_details"`
	// The scheme fees associated with this card refund.
	SchemeFees []TransactionSourceCardRefundSchemeFee `json:"scheme_fees"`
	// The identifier of the Transaction associated with this Transaction.
	TransactionID string `json:"transaction_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_refund`.
	Type TransactionSourceCardRefundType `json:"type"`
}

// TransactionSourceCardRefundCashback cashback debited for this transaction,
// if eligible. Cashback is paid out in
// aggregate, monthly.
type TransactionSourceCardRefundCashback struct {
	// The cashback amount given as a string containing a decimal number. The
	// amount is
	// a positive number if it will be credited to you (e.g., settlements) and a
	// negative number if it will be debited (e.g., refunds).
	Amount string `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// cashback.
	Currency TransactionSourceCardRefundCashbackCurrency `json:"currency"`
}

// TransactionSourceCardRefundInterchange interchange assessed as a part of
// this transaction.
type TransactionSourceCardRefundInterchange struct {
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
	Currency TransactionSourceCardRefundInterchangeCurrency `json:"currency"`
}

// TransactionSourceCardRefundNetworkIdentifiers network-specific identifiers
// for this refund.
type TransactionSourceCardRefundNetworkIdentifiers struct {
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

// TransactionSourceCardRefundPurchaseDetails additional details about the card
// purchase, such as tax and industry-specific
// fields.
type TransactionSourceCardRefundPurchaseDetails struct {
	// Fields specific to car rentals.
	CarRental *TransactionSourceCardRefundPurchaseDetailsCarRental `json:"car_rental"`
	// An identifier from the merchant for the customer or consumer.
	CustomerReferenceIdentifier *string `json:"customer_reference_identifier"`
	// The state or provincial tax amount in minor units.
	LocalTaxAmount *int64 `json:"local_tax_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the local
	// tax
	// assessed.
	LocalTaxCurrency *string `json:"local_tax_currency"`
	// Fields specific to lodging.
	Lodging *TransactionSourceCardRefundPurchaseDetailsLodging `json:"lodging"`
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
	PurchaseIdentifierFormat *TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormat `json:"purchase_identifier_format"`
	// Fields specific to travel.
	Travel *TransactionSourceCardRefundPurchaseDetailsTravel `json:"travel"`
}

// TransactionSourceCardRefundPurchaseDetailsCarRental fields specific to car
// rentals.
type TransactionSourceCardRefundPurchaseDetailsCarRental struct {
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
	ExtraCharges *TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges `json:"extra_charges"`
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
	NoShowIndicator *TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicator `json:"no_show_indicator"`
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

// TransactionSourceCardRefundPurchaseDetailsLodging fields specific to
// lodging.
type TransactionSourceCardRefundPurchaseDetailsLodging struct {
	// Date the customer checked in.
	CheckInDate *time.Time `json:"check_in_date"`
	// Daily rate being charged for the room.
	DailyRoomRateAmount *int64 `json:"daily_room_rate_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the daily
	// room
	// rate.
	DailyRoomRateCurrency *string `json:"daily_room_rate_currency"`
	// Additional charges (phone, late check-out, etc.) being billed.
	ExtraCharges *TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges `json:"extra_charges"`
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
	NoShowIndicator *TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicator `json:"no_show_indicator"`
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

// TransactionSourceCardRefundPurchaseDetailsTravel fields specific to travel.
type TransactionSourceCardRefundPurchaseDetailsTravel struct {
	// Ancillary purchases in addition to the airfare.
	Ancillary *TransactionSourceCardRefundPurchaseDetailsTravelAncillary `json:"ancillary"`
	// Indicates the computerized reservation system used to book the ticket.
	ComputerizedReservationSystem *string `json:"computerized_reservation_system"`
	// Indicates the reason for a credit to the cardholder.
	CreditReasonIndicator *TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator `json:"credit_reason_indicator"`
	// Date of departure.
	DepartureDate *time.Time `json:"departure_date"`
	// Code for the originating city or airport.
	OriginationCityAirportCode *string `json:"origination_city_airport_code"`
	// Name of the passenger.
	PassengerName *string `json:"passenger_name"`
	// Indicates whether this ticket is non-refundable.
	RestrictedTicketIndicator *TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicator `json:"restricted_ticket_indicator"`
	// Indicates why a ticket was changed.
	TicketChangeIndicator *TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicator `json:"ticket_change_indicator"`
	// Ticket number.
	TicketNumber *string `json:"ticket_number"`
	// Code for the travel agency if the ticket was issued by a travel agency.
	TravelAgencyCode *string `json:"travel_agency_code"`
	// Name of the travel agency if the ticket was issued by a travel agency.
	TravelAgencyName *string `json:"travel_agency_name"`
	// Fields specific to each leg of the journey.
	TripLegs []TransactionSourceCardRefundPurchaseDetailsTravelTripLeg `json:"trip_legs"`
}

// TransactionSourceCardRefundPurchaseDetailsTravelAncillary ancillary
// purchases in addition to the airfare.
type TransactionSourceCardRefundPurchaseDetailsTravelAncillary struct {
	// If this purchase has a connection or relationship to another purchase, such
	// as a
	// baggage fee for a passenger transport ticket, this field should contain the
	// ticket document number for the other purchase.
	ConnectedTicketDocumentNumber *string `json:"connected_ticket_document_number"`
	// Indicates the reason for a credit to the cardholder.
	CreditReasonIndicator *TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator `json:"credit_reason_indicator"`
	// Name of the passenger or description of the ancillary purchase.
	PassengerNameOrDescription *string `json:"passenger_name_or_description"`
	// Additional travel charges, such as baggage fees.
	Services []TransactionSourceCardRefundPurchaseDetailsTravelAncillaryService `json:"services"`
	// Ticket document number.
	TicketDocumentNumber *string `json:"ticket_document_number"`
}

// TransactionSourceCardRefundPurchaseDetailsTravelAncillaryService models an
// Increase API object.
type TransactionSourceCardRefundPurchaseDetailsTravelAncillaryService struct {
	// Category of the ancillary service.
	Category *TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory `json:"category"`
	// Sub-category of the ancillary service, free-form.
	SubCategory *string `json:"sub_category"`
}

// TransactionSourceCardRefundPurchaseDetailsTravelTripLeg models an Increase
// API object.
type TransactionSourceCardRefundPurchaseDetailsTravelTripLeg struct {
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
	StopOverCode *TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCode `json:"stop_over_code"`
}

// TransactionSourceCardRefundSchemeFee models an Increase API object.
type TransactionSourceCardRefundSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee
	// was
	// created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency TransactionSourceCardRefundSchemeFeesCurrency `json:"currency"`
	// The type of fee being assessed.
	FeeType TransactionSourceCardRefundSchemeFeesFeeType `json:"fee_type"`
	// The fixed component of the fee, if applicable, given in major units of the
	// fee
	// amount.
	FixedComponent *string `json:"fixed_component"`
	// The variable rate component of the fee, if applicable, given as a decimal
	// (e.g.,
	// 0.015 for 1.5%).
	VariableRate *string `json:"variable_rate"`
}

// TransactionSourceCardRevenuePayment A Card Revenue Payment object. This
// field will be present in the JSON response
// if and only if `category` is equal to `card_revenue_payment`. Card Revenue
// Payments reflect earnings from fees on card transactions.
type TransactionSourceCardRevenuePayment struct {
	// The amount in the minor unit of the transaction's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction
	// currency.
	Currency TransactionSourceCardRevenuePaymentCurrency `json:"currency"`
	// The end of the period for which this transaction paid interest.
	PeriodEnd time.Time `json:"period_end"`
	// The start of the period for which this transaction paid interest.
	PeriodStart time.Time `json:"period_start"`
	// The account the card belonged to.
	TransactedOnAccountID *string `json:"transacted_on_account_id"`
}

// TransactionSourceCardSettlement A Card Settlement object. This field will be
// present in the JSON response if and
// only if `category` is equal to `card_settlement`. Card Settlements are card
// transactions that have cleared and settled. While a settlement is usually
// preceded by an authorization, an acquirer can also directly clear a
// transaction
// without first authorizing it.
type TransactionSourceCardSettlement struct {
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
	Cashback *TransactionSourceCardSettlementCashback `json:"cashback"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's settlement currency.
	Currency TransactionSourceCardSettlementCurrency `json:"currency"`
	// Interchange assessed as a part of this transaction.
	Interchange *TransactionSourceCardSettlementInterchange `json:"interchange"`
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
	Network TransactionSourceCardSettlementNetwork `json:"network"`
	// Network-specific identifiers for this refund.
	NetworkIdentifiers TransactionSourceCardSettlementNetworkIdentifiers `json:"network_identifiers"`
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
	PurchaseDetails *TransactionSourceCardSettlementPurchaseDetails `json:"purchase_details"`
	// The scheme fees associated with this card settlement.
	SchemeFees []TransactionSourceCardSettlementSchemeFee `json:"scheme_fees"`
	// Surcharge amount details, if applicable. The amount is positive if the
	// surcharge
	// is added to the overall transaction amount (surcharge), and negative if the
	// surcharge is deducted from the overall transaction amount (discount).
	Surcharge *TransactionSourceCardSettlementSurcharge `json:"surcharge"`
	// The identifier of the Transaction associated with this Transaction.
	TransactionID string `json:"transaction_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_settlement`.
	Type TransactionSourceCardSettlementType `json:"type"`
}

// TransactionSourceCardSettlementCashback cashback earned on this transaction,
// if eligible. Cashback is paid out in
// aggregate, monthly.
type TransactionSourceCardSettlementCashback struct {
	// The cashback amount given as a string containing a decimal number. The
	// amount is
	// a positive number if it will be credited to you (e.g., settlements) and a
	// negative number if it will be debited (e.g., refunds).
	Amount string `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// cashback.
	Currency TransactionSourceCardSettlementCashbackCurrency `json:"currency"`
}

// TransactionSourceCardSettlementInterchange interchange assessed as a part of
// this transaction.
type TransactionSourceCardSettlementInterchange struct {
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
	Currency TransactionSourceCardSettlementInterchangeCurrency `json:"currency"`
}

// TransactionSourceCardSettlementNetworkIdentifiers network-specific
// identifiers for this refund.
type TransactionSourceCardSettlementNetworkIdentifiers struct {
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

// TransactionSourceCardSettlementPurchaseDetails additional details about the
// card purchase, such as tax and industry-specific
// fields.
type TransactionSourceCardSettlementPurchaseDetails struct {
	// Fields specific to car rentals.
	CarRental *TransactionSourceCardSettlementPurchaseDetailsCarRental `json:"car_rental"`
	// An identifier from the merchant for the customer or consumer.
	CustomerReferenceIdentifier *string `json:"customer_reference_identifier"`
	// The state or provincial tax amount in minor units.
	LocalTaxAmount *int64 `json:"local_tax_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the local
	// tax
	// assessed.
	LocalTaxCurrency *string `json:"local_tax_currency"`
	// Fields specific to lodging.
	Lodging *TransactionSourceCardSettlementPurchaseDetailsLodging `json:"lodging"`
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
	PurchaseIdentifierFormat *TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormat `json:"purchase_identifier_format"`
	// Fields specific to travel.
	Travel *TransactionSourceCardSettlementPurchaseDetailsTravel `json:"travel"`
}

// TransactionSourceCardSettlementPurchaseDetailsCarRental fields specific to
// car rentals.
type TransactionSourceCardSettlementPurchaseDetailsCarRental struct {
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
	ExtraCharges *TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges `json:"extra_charges"`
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
	NoShowIndicator *TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicator `json:"no_show_indicator"`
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

// TransactionSourceCardSettlementPurchaseDetailsLodging fields specific to
// lodging.
type TransactionSourceCardSettlementPurchaseDetailsLodging struct {
	// Date the customer checked in.
	CheckInDate *time.Time `json:"check_in_date"`
	// Daily rate being charged for the room.
	DailyRoomRateAmount *int64 `json:"daily_room_rate_amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the daily
	// room
	// rate.
	DailyRoomRateCurrency *string `json:"daily_room_rate_currency"`
	// Additional charges (phone, late check-out, etc.) being billed.
	ExtraCharges *TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges `json:"extra_charges"`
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
	NoShowIndicator *TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicator `json:"no_show_indicator"`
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

// TransactionSourceCardSettlementPurchaseDetailsTravel fields specific to
// travel.
type TransactionSourceCardSettlementPurchaseDetailsTravel struct {
	// Ancillary purchases in addition to the airfare.
	Ancillary *TransactionSourceCardSettlementPurchaseDetailsTravelAncillary `json:"ancillary"`
	// Indicates the computerized reservation system used to book the ticket.
	ComputerizedReservationSystem *string `json:"computerized_reservation_system"`
	// Indicates the reason for a credit to the cardholder.
	CreditReasonIndicator *TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator `json:"credit_reason_indicator"`
	// Date of departure.
	DepartureDate *time.Time `json:"departure_date"`
	// Code for the originating city or airport.
	OriginationCityAirportCode *string `json:"origination_city_airport_code"`
	// Name of the passenger.
	PassengerName *string `json:"passenger_name"`
	// Indicates whether this ticket is non-refundable.
	RestrictedTicketIndicator *TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator `json:"restricted_ticket_indicator"`
	// Indicates why a ticket was changed.
	TicketChangeIndicator *TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicator `json:"ticket_change_indicator"`
	// Ticket number.
	TicketNumber *string `json:"ticket_number"`
	// Code for the travel agency if the ticket was issued by a travel agency.
	TravelAgencyCode *string `json:"travel_agency_code"`
	// Name of the travel agency if the ticket was issued by a travel agency.
	TravelAgencyName *string `json:"travel_agency_name"`
	// Fields specific to each leg of the journey.
	TripLegs []TransactionSourceCardSettlementPurchaseDetailsTravelTripLeg `json:"trip_legs"`
}

// TransactionSourceCardSettlementPurchaseDetailsTravelAncillary ancillary
// purchases in addition to the airfare.
type TransactionSourceCardSettlementPurchaseDetailsTravelAncillary struct {
	// If this purchase has a connection or relationship to another purchase, such
	// as a
	// baggage fee for a passenger transport ticket, this field should contain the
	// ticket document number for the other purchase.
	ConnectedTicketDocumentNumber *string `json:"connected_ticket_document_number"`
	// Indicates the reason for a credit to the cardholder.
	CreditReasonIndicator *TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator `json:"credit_reason_indicator"`
	// Name of the passenger or description of the ancillary purchase.
	PassengerNameOrDescription *string `json:"passenger_name_or_description"`
	// Additional travel charges, such as baggage fees.
	Services []TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryService `json:"services"`
	// Ticket document number.
	TicketDocumentNumber *string `json:"ticket_document_number"`
}

// TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryService models
// an Increase API object.
type TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryService struct {
	// Category of the ancillary service.
	Category *TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory `json:"category"`
	// Sub-category of the ancillary service, free-form.
	SubCategory *string `json:"sub_category"`
}

// TransactionSourceCardSettlementPurchaseDetailsTravelTripLeg models an
// Increase API object.
type TransactionSourceCardSettlementPurchaseDetailsTravelTripLeg struct {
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
	StopOverCode *TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCode `json:"stop_over_code"`
}

// TransactionSourceCardSettlementSchemeFee models an Increase API object.
type TransactionSourceCardSettlementSchemeFee struct {
	// The fee amount given as a string containing a decimal number.
	Amount string `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) time at which the fee
	// was
	// created.
	CreatedAt time.Time `json:"created_at"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
	// reimbursement.
	Currency TransactionSourceCardSettlementSchemeFeesCurrency `json:"currency"`
	// The type of fee being assessed.
	FeeType TransactionSourceCardSettlementSchemeFeesFeeType `json:"fee_type"`
	// The fixed component of the fee, if applicable, given in major units of the
	// fee
	// amount.
	FixedComponent *string `json:"fixed_component"`
	// The variable rate component of the fee, if applicable, given as a decimal
	// (e.g.,
	// 0.015 for 1.5%).
	VariableRate *string `json:"variable_rate"`
}

// TransactionSourceCardSettlementSurcharge surcharge amount details, if
// applicable. The amount is positive if the surcharge
// is added to the overall transaction amount (surcharge), and negative if the
// surcharge is deducted from the overall transaction amount (discount).
type TransactionSourceCardSettlementSurcharge struct {
	// The surcharge amount in the minor unit of the transaction's settlement
	// currency.
	Amount int64 `json:"amount"`
	// The surcharge amount in the minor unit of the transaction's presentment
	// currency.
	PresentmentAmount int64 `json:"presentment_amount"`
}

// TransactionSourceCashbackPayment A Cashback Payment object. This field will
// be present in the JSON response if
// and only if `category` is equal to `cashback_payment`. A Cashback Payment
// represents the cashback paid to a cardholder for a given period. Cashback is
// usually paid monthly for the prior month's transactions.
type TransactionSourceCashbackPayment struct {
	// The card on which the cashback was accrued.
	AccruedOnCardID *string `json:"accrued_on_card_id"`
	// The amount in the minor unit of the transaction's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction
	// currency.
	Currency TransactionSourceCashbackPaymentCurrency `json:"currency"`
	// The end of the period for which this transaction paid cashback.
	PeriodEnd time.Time `json:"period_end"`
	// The start of the period for which this transaction paid cashback.
	PeriodStart time.Time `json:"period_start"`
}

// TransactionSourceCheckDepositAcceptance A Check Deposit Acceptance object.
// This field will be present in the JSON
// response if and only if `category` is equal to `check_deposit_acceptance`. A
// Check Deposit Acceptance is created when a Check Deposit is processed and
// its
// details confirmed. Check Deposits may be returned by the receiving bank,
// which
// will appear as a Check Deposit Return.
type TransactionSourceCheckDepositAcceptance struct {
	// The account number printed on the check. This is an account at the bank that
	// issued the check.
	AccountNumber string `json:"account_number"`
	// The amount to be deposited in the minor unit of the transaction's currency.
	// For
	// dollars, for example, this is cents.
	Amount int64 `json:"amount"`
	// An additional line of metadata printed on the check. This typically includes
	// the
	// check number for business checks.
	AuxiliaryOnUs *string `json:"auxiliary_on_us"`
	// The ID of the Check Deposit that was accepted.
	CheckDepositID string `json:"check_deposit_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's currency.
	Currency TransactionSourceCheckDepositAcceptanceCurrency `json:"currency"`
	// The routing number printed on the check. This is a routing number for the
	// bank
	// that issued the check.
	RoutingNumber string `json:"routing_number"`
	// The check serial number, if present, for consumer checks. For business
	// checks,
	// the serial number is usually in the `auxiliary_on_us` field.
	SerialNumber *string `json:"serial_number"`
}

// TransactionSourceCheckDepositReturn A Check Deposit Return object. This
// field will be present in the JSON response
// if and only if `category` is equal to `check_deposit_return`. A Check
// Deposit
// Return is created when a Check Deposit is returned by the bank holding the
// account it was drawn against. Check Deposits may be returned for a variety
// of
// reasons, including insufficient funds or a mismatched account number.
// Usually,
// checks are returned within the first 7 days after the deposit is made.
type TransactionSourceCheckDepositReturn struct {
	// The returned amount in USD cents.
	Amount int64 `json:"amount"`
	// The identifier of the Check Deposit that was returned.
	CheckDepositID string `json:"check_deposit_id"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction's currency.
	Currency TransactionSourceCheckDepositReturnCurrency `json:"currency"`
	// Why this check was returned by the bank holding the account it was drawn
	// against.
	ReturnReason TransactionSourceCheckDepositReturnReturnReason `json:"return_reason"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the check deposit was returned.
	ReturnedAt time.Time `json:"returned_at"`
	// The identifier of the transaction that reversed the original check deposit
	// transaction.
	TransactionID string `json:"transaction_id"`
}

// TransactionSourceCheckTransferDeposit A Check Transfer Deposit object. This
// field will be present in the JSON response
// if and only if `category` is equal to `check_transfer_deposit`. An Inbound
// Check
// is a check drawn on an Increase account that has been deposited by an
// external
// bank account. These types of checks are not pre-registered.
type TransactionSourceCheckTransferDeposit struct {
	// The identifier of the API File object containing an image of the back of the
	// deposited check.
	BackImageFileID *string `json:"back_image_file_id"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN) for the
	// bank depositing this check. In some rare cases, this is not transmitted via
	// Check21 and the value will be null.
	BankOfFirstDepositRoutingNumber *string `json:"bank_of_first_deposit_routing_number"`
	// When the check was deposited.
	DepositedAt time.Time `json:"deposited_at"`
	// The identifier of the API File object containing an image of the front of
	// the
	// deposited check.
	FrontImageFileID *string `json:"front_image_file_id"`
	// The identifier of the Inbound Check Deposit object associated with this
	// transaction.
	InboundCheckDepositID *string `json:"inbound_check_deposit_id"`
	// The identifier of the Transaction object created when the check was
	// deposited.
	TransactionID *string `json:"transaction_id"`
	// The identifier of the Check Transfer object that was deposited.
	TransferID *string `json:"transfer_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `check_transfer_deposit`.
	Type TransactionSourceCheckTransferDepositType `json:"type"`
}

// TransactionSourceFednowTransferAcknowledgement A FedNow Transfer
// Acknowledgement object. This field will be present in the JSON
// response if and only if `category` is equal to
// `fednow_transfer_acknowledgement`. A FedNow Transfer Acknowledgement is
// created
// when a FedNow Transfer sent from Increase is acknowledged by the receiving
// bank.
type TransactionSourceFednowTransferAcknowledgement struct {
	// The identifier of the FedNow Transfer that led to this Transaction.
	TransferID string `json:"transfer_id"`
}

// TransactionSourceFeePayment A Fee Payment object. This field will be present
// in the JSON response if and
// only if `category` is equal to `fee_payment`. A Fee Payment represents a
// payment
// made to Increase.
type TransactionSourceFeePayment struct {
	// The amount in the minor unit of the transaction's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction
	// currency.
	Currency TransactionSourceFeePaymentCurrency `json:"currency"`
	// The start of this payment's fee period, usually the first day of a month.
	FeePeriodStart time.Time `json:"fee_period_start"`
	// The Program for which this fee was incurred.
	ProgramID *string `json:"program_id"`
}

// TransactionSourceInboundACHTransfer an Inbound ACH Transfer Intention
// object. This field will be present in the JSON
// response if and only if `category` is equal to `inbound_ach_transfer`. An
// Inbound ACH Transfer Intention is created when an ACH transfer is initiated
// at
// another bank and received by Increase.
type TransactionSourceInboundACHTransfer struct {
	// Additional information sent from the originator.
	Addenda *TransactionSourceInboundACHTransferAddenda `json:"addenda"`
	// The transfer amount in USD cents.
	Amount int64 `json:"amount"`
	// The description of the date of the transfer, usually in the format `YYMMDD`.
	OriginatorCompanyDescriptiveDate *string `json:"originator_company_descriptive_date"`
	// Data set by the originator.
	OriginatorCompanyDiscretionaryData *string `json:"originator_company_discretionary_data"`
	// An informational description of the transfer.
	OriginatorCompanyEntryDescription string `json:"originator_company_entry_description"`
	// An identifier for the originating company. This is generally, but not
	// always, a
	// stable identifier across multiple transfers.
	OriginatorCompanyID string `json:"originator_company_id"`
	// A name set by the originator to identify themselves.
	OriginatorCompanyName string `json:"originator_company_name"`
	// The originator's identifier for the transfer recipient.
	ReceiverIDNumber *string `json:"receiver_id_number"`
	// The name of the transfer recipient. This value is informational and not
	// verified
	// by Increase.
	ReceiverName *string `json:"receiver_name"`
	// A 15 digit number recorded in the Nacha file and available to both the
	// originating and receiving bank. Along with the amount, date, and originating
	// routing number, this can be used to identify the ACH transfer at either
	// bank.
	// ACH trace numbers are not unique, but are
	// [used to correlate
	// returns](https://increase.com/documentation/ach-returns#ach-returns).
	TraceNumber string `json:"trace_number"`
	// The Inbound ACH Transfer's identifier.
	TransferID string `json:"transfer_id"`
}

// TransactionSourceInboundACHTransferAddenda additional information sent from
// the originator.
type TransactionSourceInboundACHTransferAddenda struct {
	// The type of addendum.
	Category TransactionSourceInboundACHTransferAddendaCategory `json:"category"`
	// Unstructured `payment_related_information` passed through by the originator.
	Freeform *TransactionSourceInboundACHTransferAddendaFreeform `json:"freeform"`
}

// TransactionSourceInboundACHTransferAddendaFreeform unstructured
// `payment_related_information` passed through by the originator.
type TransactionSourceInboundACHTransferAddendaFreeform struct {
	// Each entry represents an addendum received from the originator.
	Entries []TransactionSourceInboundACHTransferAddendaFreeformEntry `json:"entries"`
}

// TransactionSourceInboundACHTransferAddendaFreeformEntry models an Increase
// API object.
type TransactionSourceInboundACHTransferAddendaFreeformEntry struct {
	// The payment related information passed in the addendum.
	PaymentRelatedInformation string `json:"payment_related_information"`
}

// TransactionSourceInboundACHTransferReturnIntention an Inbound ACH Transfer
// Return Intention object. This field will be present in
// the JSON response if and only if `category` is equal to
// `inbound_ach_transfer_return_intention`. An Inbound ACH Transfer Return
// Intention is created when an ACH transfer is initiated at another bank and
// returned by Increase.
type TransactionSourceInboundACHTransferReturnIntention struct {
	// The ID of the Inbound ACH Transfer that is being returned.
	InboundACHTransferID string `json:"inbound_ach_transfer_id"`
}

// TransactionSourceInboundCheckAdjustment an Inbound Check Adjustment object.
// This field will be present in the JSON
// response if and only if `category` is equal to `inbound_check_adjustment`.
// An
// Inbound Check Adjustment is created when Increase receives an adjustment for
// a
// check or return deposited through Check21.
type TransactionSourceInboundCheckAdjustment struct {
	// The ID of the transaction that was adjusted.
	AdjustedTransactionID string `json:"adjusted_transaction_id"`
	// The amount of the check adjustment.
	Amount int64 `json:"amount"`
	// The reason for the adjustment.
	Reason TransactionSourceInboundCheckAdjustmentReason `json:"reason"`
}

// TransactionSourceInboundCheckDepositReturnIntention an Inbound Check Deposit
// Return Intention object. This field will be present in
// the JSON response if and only if `category` is equal to
// `inbound_check_deposit_return_intention`. An Inbound Check Deposit Return
// Intention is created when Increase receives an Inbound Check and the User
// requests that it be returned.
type TransactionSourceInboundCheckDepositReturnIntention struct {
	// The ID of the Inbound Check Deposit that is being returned.
	InboundCheckDepositID string `json:"inbound_check_deposit_id"`
	// The identifier of the Check Transfer object that was deposited.
	TransferID *string `json:"transfer_id"`
}

// TransactionSourceInboundFednowTransferConfirmation an Inbound FedNow
// Transfer Confirmation object. This field will be present in
// the JSON response if and only if `category` is equal to
// `inbound_fednow_transfer_confirmation`. An Inbound FedNow Transfer
// Confirmation
// is created when a FedNow transfer is initiated at another bank and received
// by
// Increase.
type TransactionSourceInboundFednowTransferConfirmation struct {
	// The identifier of the FedNow Transfer that led to this Transaction.
	TransferID string `json:"transfer_id"`
}

// TransactionSourceInboundRealTimePaymentsTransferConfirmation an Inbound
// Real-Time Payments Transfer Confirmation object. This field will be
// present in the JSON response if and only if `category` is equal to
// `inbound_real_time_payments_transfer_confirmation`. An Inbound Real-Time
// Payments Transfer Confirmation is created when a Real-Time Payments transfer
// is
// initiated at another bank and received by Increase.
type TransactionSourceInboundRealTimePaymentsTransferConfirmation struct {
	// The amount in the minor unit of the transfer's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount"`
	// The name the sender of the transfer specified as the recipient of the
	// transfer.
	CreditorName string `json:"creditor_name"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code of the
	// transfer's
	// currency. This will always be "USD" for a Real-Time Payments transfer.
	Currency TransactionSourceInboundRealTimePaymentsTransferConfirmationCurrency `json:"currency"`
	// The account number of the account that sent the transfer.
	DebtorAccountNumber string `json:"debtor_account_number"`
	// The name provided by the sender of the transfer.
	DebtorName string `json:"debtor_name"`
	// The routing number of the account that sent the transfer.
	DebtorRoutingNumber string `json:"debtor_routing_number"`
	// The Real-Time Payments network identification of the transfer.
	TransactionIdentification string `json:"transaction_identification"`
	// The identifier of the Real-Time Payments Transfer that led to this
	// Transaction.
	TransferID string `json:"transfer_id"`
	// Additional information included with the transfer.
	UnstructuredRemittanceInformation *string `json:"unstructured_remittance_information"`
}

// TransactionSourceInboundWireReversal an Inbound Wire Reversal object. This
// field will be present in the JSON response
// if and only if `category` is equal to `inbound_wire_reversal`. An Inbound
// Wire
// Reversal represents a reversal of a wire transfer that was initiated via
// Increase. The other bank is sending the money back. This most often happens
// when
// the original destination account details were incorrect.
type TransactionSourceInboundWireReversal struct {
	// The amount that was reversed in USD cents.
	Amount int64 `json:"amount"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the reversal was created.
	CreatedAt time.Time `json:"created_at"`
	// The debtor's routing number.
	DebtorRoutingNumber *string `json:"debtor_routing_number"`
	// The description on the reversal message from Fedwire, set by the reversing
	// bank.
	Description string `json:"description"`
	// The Fedwire cycle date for the wire reversal. The "Fedwire day" begins at
	// 9:00
	// PM Eastern Time on the evening before the `cycle date`.
	InputCycleDate time.Time `json:"input_cycle_date"`
	// The Fedwire transaction identifier.
	InputMessageAccountabilityData string `json:"input_message_accountability_data"`
	// The Fedwire sequence number.
	InputSequenceNumber string `json:"input_sequence_number"`
	// The Fedwire input source identifier.
	InputSource string `json:"input_source"`
	// The sending bank's identifier for the reversal.
	InstructionIdentification *string `json:"instruction_identification"`
	// Additional information about the reason for the reversal.
	ReturnReasonAdditionalInformation *string `json:"return_reason_additional_information"`
	// A code provided by the sending bank giving a reason for the reversal. The
	// common
	// return reason codes are
	// [documented here](/documentation/wire-reversals#reversal-reason-codes).
	ReturnReasonCode *string `json:"return_reason_code"`
	// An Increase-generated description of the `return_reason_code`.
	ReturnReasonCodeDescription *string `json:"return_reason_code_description"`
	// The ID for the Transaction associated with the transfer reversal.
	TransactionID string `json:"transaction_id"`
	// The ID for the Wire Transfer that is being reversed.
	WireTransferID string `json:"wire_transfer_id"`
}

// TransactionSourceInboundWireTransfer an Inbound Wire Transfer Intention
// object. This field will be present in the
// JSON response if and only if `category` is equal to `inbound_wire_transfer`.
// An
// Inbound Wire Transfer Intention is created when a wire transfer is initiated
// at
// another bank and received by Increase.
type TransactionSourceInboundWireTransfer struct {
	// The amount in USD cents.
	Amount int64 `json:"amount"`
	// A free-form address field set by the sender.
	CreditorAddressLine1 *string `json:"creditor_address_line1"`
	// A free-form address field set by the sender.
	CreditorAddressLine2 *string `json:"creditor_address_line2"`
	// A free-form address field set by the sender.
	CreditorAddressLine3 *string `json:"creditor_address_line3"`
	// A name set by the sender.
	CreditorName *string `json:"creditor_name"`
	// A free-form address field set by the sender.
	DebtorAddressLine1 *string `json:"debtor_address_line1"`
	// A free-form address field set by the sender.
	DebtorAddressLine2 *string `json:"debtor_address_line2"`
	// A free-form address field set by the sender.
	DebtorAddressLine3 *string `json:"debtor_address_line3"`
	// A name set by the sender.
	DebtorName *string `json:"debtor_name"`
	// An Increase-constructed description of the transfer.
	Description string `json:"description"`
	// A free-form reference string set by the sender, to help identify the
	// transfer.
	EndToEndIdentification *string `json:"end_to_end_identification"`
	// A unique identifier available to the originating and receiving banks,
	// commonly
	// abbreviated as IMAD. It is created when the wire is submitted to the Fedwire
	// service and is helpful when debugging wires with the originating bank.
	InputMessageAccountabilityData *string `json:"input_message_accountability_data"`
	// The American Banking Association (ABA) routing number of the bank that sent
	// the
	// wire.
	InstructingAgentRoutingNumber *string `json:"instructing_agent_routing_number"`
	// The sending bank's identifier for the wire transfer.
	InstructionIdentification *string `json:"instruction_identification"`
	// The reason for the wire transfer, as set by the sender.
	Purpose *string `json:"purpose"`
	// The ID of the Inbound Wire Transfer object that resulted in this
	// Transaction.
	TransferID string `json:"transfer_id"`
	// The Unique End-to-end Transaction Reference
	// ([UETR](https://www.swift.com/payments/what-unique-end-end-transaction-reference-uetr))
	// of the transfer.
	UniqueEndToEndTransactionReference *string `json:"unique_end_to_end_transaction_reference"`
	// A free-form message set by the sender.
	UnstructuredRemittanceInformation *string `json:"unstructured_remittance_information"`
}

// TransactionSourceInboundWireTransferReversal an Inbound Wire Transfer
// Reversal Intention object. This field will be present
// in the JSON response if and only if `category` is equal to
// `inbound_wire_transfer_reversal`. An Inbound Wire Transfer Reversal
// Intention is
// created when Increase has received a wire and the User requests that it be
// reversed.
type TransactionSourceInboundWireTransferReversal struct {
	// The ID of the Inbound Wire Transfer that is being reversed.
	InboundWireTransferID string `json:"inbound_wire_transfer_id"`
}

// TransactionSourceInterestPayment an Interest Payment object. This field will
// be present in the JSON response if
// and only if `category` is equal to `interest_payment`. An Interest Payment
// represents a payment of interest on an account. Interest is usually paid
// monthly.
type TransactionSourceInterestPayment struct {
	// The account on which the interest was accrued.
	AccruedOnAccountID string `json:"accrued_on_account_id"`
	// The amount in the minor unit of the transaction's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction
	// currency.
	Currency TransactionSourceInterestPaymentCurrency `json:"currency"`
	// The end of the period for which this transaction paid interest.
	PeriodEnd time.Time `json:"period_end"`
	// The start of the period for which this transaction paid interest.
	PeriodStart time.Time `json:"period_start"`
}

// TransactionSourceInternalSource an Internal Source object. This field will
// be present in the JSON response if
// and only if `category` is equal to `internal_source`. A transaction between
// the
// user and Increase. See the `reason` attribute for more information.
type TransactionSourceInternalSource struct {
	// The amount in the minor unit of the transaction's currency. For dollars, for
	// example, this is cents.
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transaction
	// currency.
	Currency TransactionSourceInternalSourceCurrency `json:"currency"`
	// An Internal Source is a transaction between you and Increase. This describes
	// the
	// reason for the transaction.
	Reason TransactionSourceInternalSourceReason `json:"reason"`
}

// TransactionSourceOther if the category of this Transaction source is equal
// to `other`, this field will
// contain an empty object, otherwise it will contain null.
type TransactionSourceOther struct {
}

// TransactionSourceRealTimePaymentsTransferAcknowledgement A Real-Time
// Payments Transfer Acknowledgement object. This field will be present
// in the JSON response if and only if `category` is equal to
// `real_time_payments_transfer_acknowledgement`. A Real-Time Payments Transfer
// Acknowledgement is created when a Real-Time Payments Transfer sent from
// Increase
// is acknowledged by the receiving bank.
type TransactionSourceRealTimePaymentsTransferAcknowledgement struct {
	// The destination account number.
	AccountNumber string `json:"account_number"`
	// The transfer amount in USD cents.
	Amount int64 `json:"amount"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN).
	RoutingNumber string `json:"routing_number"`
	// The identifier of the Real-Time Payments Transfer that led to this
	// Transaction.
	TransferID string `json:"transfer_id"`
	// Unstructured information that will show on the recipient's bank statement.
	UnstructuredRemittanceInformation string `json:"unstructured_remittance_information"`
}

// TransactionSourceSampleFunds A Sample Funds object. This field will be
// present in the JSON response if and
// only if `category` is equal to `sample_funds`. Sample funds for testing
// purposes.
type TransactionSourceSampleFunds struct {
	// Where the sample funds came from.
	Originator string `json:"originator"`
}

// TransactionSourceSwiftTransferIntention A Swift Transfer Intention object.
// This field will be present in the JSON
// response if and only if `category` is equal to `swift_transfer_intention`. A
// Swift Transfer initiated via Increase.
type TransactionSourceSwiftTransferIntention struct {
	// The identifier of the Swift Transfer that led to this Transaction.
	TransferID string `json:"transfer_id"`
}

// TransactionSourceSwiftTransferReturn A Swift Transfer Return object. This
// field will be present in the JSON response
// if and only if `category` is equal to `swift_transfer_return`. A Swift
// Transfer
// Return is created when a Swift Transfer is returned by the receiving bank.
type TransactionSourceSwiftTransferReturn struct {
	// The identifier of the Swift Transfer that led to this Transaction.
	TransferID string `json:"transfer_id"`
}

// TransactionSourceWireTransferIntention A Wire Transfer Intention object.
// This field will be present in the JSON
// response if and only if `category` is equal to `wire_transfer_intention`. A
// Wire
// Transfer initiated via Increase and sent to a different bank.
type TransactionSourceWireTransferIntention struct {
	// The destination account number.
	AccountNumber string `json:"account_number"`
	// The transfer amount in USD cents.
	Amount int64 `json:"amount"`
	// The message that will show on the recipient's bank statement.
	MessageToRecipient string `json:"message_to_recipient"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN).
	RoutingNumber string `json:"routing_number"`
	// The identifier of the Wire Transfer that led to this Transaction.
	TransferID string `json:"transfer_id"`
}

// TransactionListParams models an Increase API object.
type TransactionListParams struct {
	// Filter Transactions for those belonging to the specified Account.
	AccountID *string                         `json:"account_id,omitempty"`
	Category  *TransactionListParamsCategory  `json:"category,omitempty"`
	CreatedAt *TransactionListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit *int64 `json:"limit,omitempty"`
	// Filter Transactions for those belonging to the specified route. This could
	// be a
	// Card ID or an Account Number ID.
	RouteID *string `json:"route_id,omitempty"`
}

// TransactionListParamsCategory models an Increase API object.
type TransactionListParamsCategory struct {
	// Return results whose value is in the provided list. For GET requests, this
	// should be encoded as a comma-delimited string, such as `?in=one,two,three`.
	In []TransactionListParamsCategoryIn `json:"in,omitempty"`
}

// TransactionListParamsCreatedAt models an Increase API object.
type TransactionListParamsCreatedAt struct {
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

// TransactionCurrency the [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217)
// code for the
// Transaction's currency. This will match the currency on the Transaction's
// Account.
type TransactionCurrency string

const (
	TransactionCurrencyUsd TransactionCurrency = "USD"
)

// IsKnown reports whether TransactionCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionCurrency) IsKnown() bool {
	return r == TransactionCurrencyUsd
}

// TransactionRouteType the type of the route this Transaction came through.
type TransactionRouteType string

const (
	TransactionRouteTypeAccountNumber TransactionRouteType = "account_number"
	TransactionRouteTypeCard          TransactionRouteType = "card"
	TransactionRouteTypeLockbox       TransactionRouteType = "lockbox"
)

// IsKnown reports whether TransactionRouteType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionRouteType) IsKnown() bool {
	switch r {
	case TransactionRouteTypeAccountNumber, TransactionRouteTypeCard, TransactionRouteTypeLockbox:
		return true
	}
	return false
}

// TransactionSourceCategory the type of the resource. We may add additional
// possible values for this enum
// over time; your application should be able to handle such additions
// gracefully.
type TransactionSourceCategory string

const (
	TransactionSourceCategoryAccountTransferIntention                    TransactionSourceCategory = "account_transfer_intention"
	TransactionSourceCategoryACHTransferIntention                        TransactionSourceCategory = "ach_transfer_intention"
	TransactionSourceCategoryACHTransferRejection                        TransactionSourceCategory = "ach_transfer_rejection"
	TransactionSourceCategoryACHTransferReturn                           TransactionSourceCategory = "ach_transfer_return"
	TransactionSourceCategoryCashbackPayment                             TransactionSourceCategory = "cashback_payment"
	TransactionSourceCategoryCardDisputeAcceptance                       TransactionSourceCategory = "card_dispute_acceptance"
	TransactionSourceCategoryCardDisputeFinancial                        TransactionSourceCategory = "card_dispute_financial"
	TransactionSourceCategoryCardDisputeLoss                             TransactionSourceCategory = "card_dispute_loss"
	TransactionSourceCategoryCardRefund                                  TransactionSourceCategory = "card_refund"
	TransactionSourceCategoryCardSettlement                              TransactionSourceCategory = "card_settlement"
	TransactionSourceCategoryCardFinancial                               TransactionSourceCategory = "card_financial"
	TransactionSourceCategoryCardRevenuePayment                          TransactionSourceCategory = "card_revenue_payment"
	TransactionSourceCategoryCheckDepositAcceptance                      TransactionSourceCategory = "check_deposit_acceptance"
	TransactionSourceCategoryCheckDepositReturn                          TransactionSourceCategory = "check_deposit_return"
	TransactionSourceCategoryFednowTransferAcknowledgement               TransactionSourceCategory = "fednow_transfer_acknowledgement"
	TransactionSourceCategoryCheckTransferDeposit                        TransactionSourceCategory = "check_transfer_deposit"
	TransactionSourceCategoryFeePayment                                  TransactionSourceCategory = "fee_payment"
	TransactionSourceCategoryInboundACHTransfer                          TransactionSourceCategory = "inbound_ach_transfer"
	TransactionSourceCategoryInboundACHTransferReturnIntention           TransactionSourceCategory = "inbound_ach_transfer_return_intention"
	TransactionSourceCategoryInboundCheckDepositReturnIntention          TransactionSourceCategory = "inbound_check_deposit_return_intention"
	TransactionSourceCategoryInboundCheckAdjustment                      TransactionSourceCategory = "inbound_check_adjustment"
	TransactionSourceCategoryInboundFednowTransferConfirmation           TransactionSourceCategory = "inbound_fednow_transfer_confirmation"
	TransactionSourceCategoryInboundRealTimePaymentsTransferConfirmation TransactionSourceCategory = "inbound_real_time_payments_transfer_confirmation"
	TransactionSourceCategoryInboundWireReversal                         TransactionSourceCategory = "inbound_wire_reversal"
	TransactionSourceCategoryInboundWireTransfer                         TransactionSourceCategory = "inbound_wire_transfer"
	TransactionSourceCategoryInboundWireTransferReversal                 TransactionSourceCategory = "inbound_wire_transfer_reversal"
	TransactionSourceCategoryInterestPayment                             TransactionSourceCategory = "interest_payment"
	TransactionSourceCategoryInternalSource                              TransactionSourceCategory = "internal_source"
	TransactionSourceCategoryRealTimePaymentsTransferAcknowledgement     TransactionSourceCategory = "real_time_payments_transfer_acknowledgement"
	TransactionSourceCategorySampleFunds                                 TransactionSourceCategory = "sample_funds"
	TransactionSourceCategoryWireTransferIntention                       TransactionSourceCategory = "wire_transfer_intention"
	TransactionSourceCategorySwiftTransferIntention                      TransactionSourceCategory = "swift_transfer_intention"
	TransactionSourceCategorySwiftTransferReturn                         TransactionSourceCategory = "swift_transfer_return"
	TransactionSourceCategoryCardPushTransferAcceptance                  TransactionSourceCategory = "card_push_transfer_acceptance"
	TransactionSourceCategoryAccountRevenuePayment                       TransactionSourceCategory = "account_revenue_payment"
	TransactionSourceCategoryBlockchainOnrampTransferIntention           TransactionSourceCategory = "blockchain_onramp_transfer_intention"
	TransactionSourceCategoryBlockchainOfframpTransferSettlement         TransactionSourceCategory = "blockchain_offramp_transfer_settlement"
	TransactionSourceCategoryOther                                       TransactionSourceCategory = "other"
)

// IsKnown reports whether TransactionSourceCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCategory) IsKnown() bool {
	switch r {
	case TransactionSourceCategoryAccountTransferIntention, TransactionSourceCategoryACHTransferIntention, TransactionSourceCategoryACHTransferRejection, TransactionSourceCategoryACHTransferReturn, TransactionSourceCategoryCashbackPayment, TransactionSourceCategoryCardDisputeAcceptance, TransactionSourceCategoryCardDisputeFinancial, TransactionSourceCategoryCardDisputeLoss, TransactionSourceCategoryCardRefund, TransactionSourceCategoryCardSettlement, TransactionSourceCategoryCardFinancial, TransactionSourceCategoryCardRevenuePayment, TransactionSourceCategoryCheckDepositAcceptance, TransactionSourceCategoryCheckDepositReturn, TransactionSourceCategoryFednowTransferAcknowledgement, TransactionSourceCategoryCheckTransferDeposit, TransactionSourceCategoryFeePayment, TransactionSourceCategoryInboundACHTransfer, TransactionSourceCategoryInboundACHTransferReturnIntention, TransactionSourceCategoryInboundCheckDepositReturnIntention, TransactionSourceCategoryInboundCheckAdjustment, TransactionSourceCategoryInboundFednowTransferConfirmation, TransactionSourceCategoryInboundRealTimePaymentsTransferConfirmation, TransactionSourceCategoryInboundWireReversal, TransactionSourceCategoryInboundWireTransfer, TransactionSourceCategoryInboundWireTransferReversal, TransactionSourceCategoryInterestPayment, TransactionSourceCategoryInternalSource, TransactionSourceCategoryRealTimePaymentsTransferAcknowledgement, TransactionSourceCategorySampleFunds, TransactionSourceCategoryWireTransferIntention, TransactionSourceCategorySwiftTransferIntention, TransactionSourceCategorySwiftTransferReturn, TransactionSourceCategoryCardPushTransferAcceptance, TransactionSourceCategoryAccountRevenuePayment, TransactionSourceCategoryBlockchainOnrampTransferIntention, TransactionSourceCategoryBlockchainOfframpTransferSettlement, TransactionSourceCategoryOther:
		return true
	}
	return false
}

// TransactionSourceAccountTransferIntentionCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the destination
// account currency.
type TransactionSourceAccountTransferIntentionCurrency string

const (
	TransactionSourceAccountTransferIntentionCurrencyUsd TransactionSourceAccountTransferIntentionCurrency = "USD"
)

// IsKnown reports whether TransactionSourceAccountTransferIntentionCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceAccountTransferIntentionCurrency) IsKnown() bool {
	return r == TransactionSourceAccountTransferIntentionCurrencyUsd
}

// TransactionSourceACHTransferReturnReturnReasonCode why the ACH Transfer was
// returned. This reason code is sent by the receiving
// bank back to Increase.
type TransactionSourceACHTransferReturnReturnReasonCode string

const (
	TransactionSourceACHTransferReturnReturnReasonCodeInsufficientFund                                            TransactionSourceACHTransferReturnReturnReasonCode = "insufficient_fund"
	TransactionSourceACHTransferReturnReturnReasonCodeNoAccount                                                   TransactionSourceACHTransferReturnReturnReasonCode = "no_account"
	TransactionSourceACHTransferReturnReturnReasonCodeAccountClosed                                               TransactionSourceACHTransferReturnReturnReasonCode = "account_closed"
	TransactionSourceACHTransferReturnReturnReasonCodeInvalidAccountNumberStructure                               TransactionSourceACHTransferReturnReturnReasonCode = "invalid_account_number_structure"
	TransactionSourceACHTransferReturnReturnReasonCodeAccountFrozenEntryReturnedPerOfacInstruction                TransactionSourceACHTransferReturnReturnReasonCode = "account_frozen_entry_returned_per_ofac_instruction"
	TransactionSourceACHTransferReturnReturnReasonCodeCreditEntryRefusedByReceiver                                TransactionSourceACHTransferReturnReturnReasonCode = "credit_entry_refused_by_receiver"
	TransactionSourceACHTransferReturnReturnReasonCodeUnauthorizedDebitToConsumerAccountUsingCorporateSecCode     TransactionSourceACHTransferReturnReturnReasonCode = "unauthorized_debit_to_consumer_account_using_corporate_sec_code"
	TransactionSourceACHTransferReturnReturnReasonCodeCorporateCustomerAdvisedNotAuthorized                       TransactionSourceACHTransferReturnReturnReasonCode = "corporate_customer_advised_not_authorized"
	TransactionSourceACHTransferReturnReturnReasonCodePaymentStopped                                              TransactionSourceACHTransferReturnReturnReasonCode = "payment_stopped"
	TransactionSourceACHTransferReturnReturnReasonCodeNonTransactionAccount                                       TransactionSourceACHTransferReturnReturnReasonCode = "non_transaction_account"
	TransactionSourceACHTransferReturnReturnReasonCodeUncollectedFunds                                            TransactionSourceACHTransferReturnReturnReasonCode = "uncollected_funds"
	TransactionSourceACHTransferReturnReturnReasonCodeRoutingNumberCheckDigitError                                TransactionSourceACHTransferReturnReturnReasonCode = "routing_number_check_digit_error"
	TransactionSourceACHTransferReturnReturnReasonCodeCustomerAdvisedUnauthorizedImproperIneligibleOrIncomplete   TransactionSourceACHTransferReturnReturnReasonCode = "customer_advised_unauthorized_improper_ineligible_or_incomplete"
	TransactionSourceACHTransferReturnReturnReasonCodeAmountFieldError                                            TransactionSourceACHTransferReturnReturnReasonCode = "amount_field_error"
	TransactionSourceACHTransferReturnReturnReasonCodeAuthorizationRevokedByCustomer                              TransactionSourceACHTransferReturnReturnReasonCode = "authorization_revoked_by_customer"
	TransactionSourceACHTransferReturnReturnReasonCodeInvalidACHRoutingNumber                                     TransactionSourceACHTransferReturnReturnReasonCode = "invalid_ach_routing_number"
	TransactionSourceACHTransferReturnReturnReasonCodeFileRecordEditCriteria                                      TransactionSourceACHTransferReturnReturnReasonCode = "file_record_edit_criteria"
	TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidIndividualName                                    TransactionSourceACHTransferReturnReturnReasonCode = "enr_invalid_individual_name"
	TransactionSourceACHTransferReturnReturnReasonCodeReturnedPerOdfiRequest                                      TransactionSourceACHTransferReturnReturnReasonCode = "returned_per_odfi_request"
	TransactionSourceACHTransferReturnReturnReasonCodeLimitedParticipationDfi                                     TransactionSourceACHTransferReturnReturnReasonCode = "limited_participation_dfi"
	TransactionSourceACHTransferReturnReturnReasonCodeIncorrectlyCodedOutboundInternationalPayment                TransactionSourceACHTransferReturnReturnReasonCode = "incorrectly_coded_outbound_international_payment"
	TransactionSourceACHTransferReturnReturnReasonCodeAccountSoldToAnotherDfi                                     TransactionSourceACHTransferReturnReturnReasonCode = "account_sold_to_another_dfi"
	TransactionSourceACHTransferReturnReturnReasonCodeAddendaError                                                TransactionSourceACHTransferReturnReturnReasonCode = "addenda_error"
	TransactionSourceACHTransferReturnReturnReasonCodeBeneficiaryOrAccountHolderDeceased                          TransactionSourceACHTransferReturnReturnReasonCode = "beneficiary_or_account_holder_deceased"
	TransactionSourceACHTransferReturnReturnReasonCodeCustomerAdvisedNotWithinAuthorizationTerms                  TransactionSourceACHTransferReturnReturnReasonCode = "customer_advised_not_within_authorization_terms"
	TransactionSourceACHTransferReturnReturnReasonCodeCorrectedReturn                                             TransactionSourceACHTransferReturnReturnReasonCode = "corrected_return"
	TransactionSourceACHTransferReturnReturnReasonCodeDuplicateEntry                                              TransactionSourceACHTransferReturnReturnReasonCode = "duplicate_entry"
	TransactionSourceACHTransferReturnReturnReasonCodeDuplicateReturn                                             TransactionSourceACHTransferReturnReturnReasonCode = "duplicate_return"
	TransactionSourceACHTransferReturnReturnReasonCodeEnrDuplicateEnrollment                                      TransactionSourceACHTransferReturnReturnReasonCode = "enr_duplicate_enrollment"
	TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidDfiAccountNumber                                  TransactionSourceACHTransferReturnReturnReasonCode = "enr_invalid_dfi_account_number"
	TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidIndividualIDNumber                                TransactionSourceACHTransferReturnReturnReasonCode = "enr_invalid_individual_id_number"
	TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidRepresentativePayeeIndicator                      TransactionSourceACHTransferReturnReturnReasonCode = "enr_invalid_representative_payee_indicator"
	TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidTransactionCode                                   TransactionSourceACHTransferReturnReturnReasonCode = "enr_invalid_transaction_code"
	TransactionSourceACHTransferReturnReturnReasonCodeEnrReturnOfEnrEntry                                         TransactionSourceACHTransferReturnReturnReasonCode = "enr_return_of_enr_entry"
	TransactionSourceACHTransferReturnReturnReasonCodeEnrRoutingNumberCheckDigitError                             TransactionSourceACHTransferReturnReturnReasonCode = "enr_routing_number_check_digit_error"
	TransactionSourceACHTransferReturnReturnReasonCodeEntryNotProcessedByGateway                                  TransactionSourceACHTransferReturnReturnReasonCode = "entry_not_processed_by_gateway"
	TransactionSourceACHTransferReturnReturnReasonCodeFieldError                                                  TransactionSourceACHTransferReturnReturnReasonCode = "field_error"
	TransactionSourceACHTransferReturnReturnReasonCodeForeignReceivingDfiUnableToSettle                           TransactionSourceACHTransferReturnReturnReasonCode = "foreign_receiving_dfi_unable_to_settle"
	TransactionSourceACHTransferReturnReturnReasonCodeIatEntryCodingError                                         TransactionSourceACHTransferReturnReturnReasonCode = "iat_entry_coding_error"
	TransactionSourceACHTransferReturnReturnReasonCodeImproperEffectiveEntryDate                                  TransactionSourceACHTransferReturnReturnReasonCode = "improper_effective_entry_date"
	TransactionSourceACHTransferReturnReturnReasonCodeImproperSourceDocumentSourceDocumentPresented               TransactionSourceACHTransferReturnReturnReasonCode = "improper_source_document_source_document_presented"
	TransactionSourceACHTransferReturnReturnReasonCodeInvalidCompanyID                                            TransactionSourceACHTransferReturnReturnReasonCode = "invalid_company_id"
	TransactionSourceACHTransferReturnReturnReasonCodeInvalidForeignReceivingDfiIdentification                    TransactionSourceACHTransferReturnReturnReasonCode = "invalid_foreign_receiving_dfi_identification"
	TransactionSourceACHTransferReturnReturnReasonCodeInvalidIndividualIDNumber                                   TransactionSourceACHTransferReturnReturnReasonCode = "invalid_individual_id_number"
	TransactionSourceACHTransferReturnReturnReasonCodeItemAndRckEntryPresentedForPayment                          TransactionSourceACHTransferReturnReturnReasonCode = "item_and_rck_entry_presented_for_payment"
	TransactionSourceACHTransferReturnReturnReasonCodeItemRelatedToRckEntryIsIneligible                           TransactionSourceACHTransferReturnReturnReasonCode = "item_related_to_rck_entry_is_ineligible"
	TransactionSourceACHTransferReturnReturnReasonCodeMandatoryFieldError                                         TransactionSourceACHTransferReturnReturnReasonCode = "mandatory_field_error"
	TransactionSourceACHTransferReturnReturnReasonCodeMisroutedDishonoredReturn                                   TransactionSourceACHTransferReturnReturnReasonCode = "misrouted_dishonored_return"
	TransactionSourceACHTransferReturnReturnReasonCodeMisroutedReturn                                             TransactionSourceACHTransferReturnReturnReasonCode = "misrouted_return"
	TransactionSourceACHTransferReturnReturnReasonCodeNoErrorsFound                                               TransactionSourceACHTransferReturnReturnReasonCode = "no_errors_found"
	TransactionSourceACHTransferReturnReturnReasonCodeNonAcceptanceOfR62DishonoredReturn                          TransactionSourceACHTransferReturnReturnReasonCode = "non_acceptance_of_r62_dishonored_return"
	TransactionSourceACHTransferReturnReturnReasonCodeNonParticipantInIatProgram                                  TransactionSourceACHTransferReturnReturnReasonCode = "non_participant_in_iat_program"
	TransactionSourceACHTransferReturnReturnReasonCodePermissibleReturnEntry                                      TransactionSourceACHTransferReturnReturnReasonCode = "permissible_return_entry"
	TransactionSourceACHTransferReturnReturnReasonCodePermissibleReturnEntryNotAccepted                           TransactionSourceACHTransferReturnReturnReasonCode = "permissible_return_entry_not_accepted"
	TransactionSourceACHTransferReturnReturnReasonCodeRdfiNonSettlement                                           TransactionSourceACHTransferReturnReturnReasonCode = "rdfi_non_settlement"
	TransactionSourceACHTransferReturnReturnReasonCodeRdfiParticipantInCheckTruncationProgram                     TransactionSourceACHTransferReturnReturnReasonCode = "rdfi_participant_in_check_truncation_program"
	TransactionSourceACHTransferReturnReturnReasonCodeRepresentativePayeeDeceasedOrUnableToContinueInThatCapacity TransactionSourceACHTransferReturnReturnReasonCode = "representative_payee_deceased_or_unable_to_continue_in_that_capacity"
	TransactionSourceACHTransferReturnReturnReasonCodeReturnNotADuplicate                                         TransactionSourceACHTransferReturnReturnReasonCode = "return_not_a_duplicate"
	TransactionSourceACHTransferReturnReturnReasonCodeReturnOfErroneousOrReversingDebit                           TransactionSourceACHTransferReturnReturnReasonCode = "return_of_erroneous_or_reversing_debit"
	TransactionSourceACHTransferReturnReturnReasonCodeReturnOfImproperCreditEntry                                 TransactionSourceACHTransferReturnReturnReasonCode = "return_of_improper_credit_entry"
	TransactionSourceACHTransferReturnReturnReasonCodeReturnOfImproperDebitEntry                                  TransactionSourceACHTransferReturnReturnReasonCode = "return_of_improper_debit_entry"
	TransactionSourceACHTransferReturnReturnReasonCodeReturnOfXckEntry                                            TransactionSourceACHTransferReturnReturnReasonCode = "return_of_xck_entry"
	TransactionSourceACHTransferReturnReturnReasonCodeSourceDocumentPresentedForPayment                           TransactionSourceACHTransferReturnReturnReasonCode = "source_document_presented_for_payment"
	TransactionSourceACHTransferReturnReturnReasonCodeStateLawAffectingRckAcceptance                              TransactionSourceACHTransferReturnReturnReasonCode = "state_law_affecting_rck_acceptance"
	TransactionSourceACHTransferReturnReturnReasonCodeStopPaymentOnItemRelatedToRckEntry                          TransactionSourceACHTransferReturnReturnReasonCode = "stop_payment_on_item_related_to_rck_entry"
	TransactionSourceACHTransferReturnReturnReasonCodeStopPaymentOnSourceDocument                                 TransactionSourceACHTransferReturnReturnReasonCode = "stop_payment_on_source_document"
	TransactionSourceACHTransferReturnReturnReasonCodeTimelyOriginalReturn                                        TransactionSourceACHTransferReturnReturnReasonCode = "timely_original_return"
	TransactionSourceACHTransferReturnReturnReasonCodeTraceNumberError                                            TransactionSourceACHTransferReturnReturnReasonCode = "trace_number_error"
	TransactionSourceACHTransferReturnReturnReasonCodeUntimelyDishonoredReturn                                    TransactionSourceACHTransferReturnReturnReasonCode = "untimely_dishonored_return"
	TransactionSourceACHTransferReturnReturnReasonCodeUntimelyReturn                                              TransactionSourceACHTransferReturnReturnReasonCode = "untimely_return"
)

// IsKnown reports whether TransactionSourceACHTransferReturnReturnReasonCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceACHTransferReturnReturnReasonCode) IsKnown() bool {
	switch r {
	case TransactionSourceACHTransferReturnReturnReasonCodeInsufficientFund, TransactionSourceACHTransferReturnReturnReasonCodeNoAccount, TransactionSourceACHTransferReturnReturnReasonCodeAccountClosed, TransactionSourceACHTransferReturnReturnReasonCodeInvalidAccountNumberStructure, TransactionSourceACHTransferReturnReturnReasonCodeAccountFrozenEntryReturnedPerOfacInstruction, TransactionSourceACHTransferReturnReturnReasonCodeCreditEntryRefusedByReceiver, TransactionSourceACHTransferReturnReturnReasonCodeUnauthorizedDebitToConsumerAccountUsingCorporateSecCode, TransactionSourceACHTransferReturnReturnReasonCodeCorporateCustomerAdvisedNotAuthorized, TransactionSourceACHTransferReturnReturnReasonCodePaymentStopped, TransactionSourceACHTransferReturnReturnReasonCodeNonTransactionAccount, TransactionSourceACHTransferReturnReturnReasonCodeUncollectedFunds, TransactionSourceACHTransferReturnReturnReasonCodeRoutingNumberCheckDigitError, TransactionSourceACHTransferReturnReturnReasonCodeCustomerAdvisedUnauthorizedImproperIneligibleOrIncomplete, TransactionSourceACHTransferReturnReturnReasonCodeAmountFieldError, TransactionSourceACHTransferReturnReturnReasonCodeAuthorizationRevokedByCustomer, TransactionSourceACHTransferReturnReturnReasonCodeInvalidACHRoutingNumber, TransactionSourceACHTransferReturnReturnReasonCodeFileRecordEditCriteria, TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidIndividualName, TransactionSourceACHTransferReturnReturnReasonCodeReturnedPerOdfiRequest, TransactionSourceACHTransferReturnReturnReasonCodeLimitedParticipationDfi, TransactionSourceACHTransferReturnReturnReasonCodeIncorrectlyCodedOutboundInternationalPayment, TransactionSourceACHTransferReturnReturnReasonCodeAccountSoldToAnotherDfi, TransactionSourceACHTransferReturnReturnReasonCodeAddendaError, TransactionSourceACHTransferReturnReturnReasonCodeBeneficiaryOrAccountHolderDeceased, TransactionSourceACHTransferReturnReturnReasonCodeCustomerAdvisedNotWithinAuthorizationTerms, TransactionSourceACHTransferReturnReturnReasonCodeCorrectedReturn, TransactionSourceACHTransferReturnReturnReasonCodeDuplicateEntry, TransactionSourceACHTransferReturnReturnReasonCodeDuplicateReturn, TransactionSourceACHTransferReturnReturnReasonCodeEnrDuplicateEnrollment, TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidDfiAccountNumber, TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidIndividualIDNumber, TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidRepresentativePayeeIndicator, TransactionSourceACHTransferReturnReturnReasonCodeEnrInvalidTransactionCode, TransactionSourceACHTransferReturnReturnReasonCodeEnrReturnOfEnrEntry, TransactionSourceACHTransferReturnReturnReasonCodeEnrRoutingNumberCheckDigitError, TransactionSourceACHTransferReturnReturnReasonCodeEntryNotProcessedByGateway, TransactionSourceACHTransferReturnReturnReasonCodeFieldError, TransactionSourceACHTransferReturnReturnReasonCodeForeignReceivingDfiUnableToSettle, TransactionSourceACHTransferReturnReturnReasonCodeIatEntryCodingError, TransactionSourceACHTransferReturnReturnReasonCodeImproperEffectiveEntryDate, TransactionSourceACHTransferReturnReturnReasonCodeImproperSourceDocumentSourceDocumentPresented, TransactionSourceACHTransferReturnReturnReasonCodeInvalidCompanyID, TransactionSourceACHTransferReturnReturnReasonCodeInvalidForeignReceivingDfiIdentification, TransactionSourceACHTransferReturnReturnReasonCodeInvalidIndividualIDNumber, TransactionSourceACHTransferReturnReturnReasonCodeItemAndRckEntryPresentedForPayment, TransactionSourceACHTransferReturnReturnReasonCodeItemRelatedToRckEntryIsIneligible, TransactionSourceACHTransferReturnReturnReasonCodeMandatoryFieldError, TransactionSourceACHTransferReturnReturnReasonCodeMisroutedDishonoredReturn, TransactionSourceACHTransferReturnReturnReasonCodeMisroutedReturn, TransactionSourceACHTransferReturnReturnReasonCodeNoErrorsFound, TransactionSourceACHTransferReturnReturnReasonCodeNonAcceptanceOfR62DishonoredReturn, TransactionSourceACHTransferReturnReturnReasonCodeNonParticipantInIatProgram, TransactionSourceACHTransferReturnReturnReasonCodePermissibleReturnEntry, TransactionSourceACHTransferReturnReturnReasonCodePermissibleReturnEntryNotAccepted, TransactionSourceACHTransferReturnReturnReasonCodeRdfiNonSettlement, TransactionSourceACHTransferReturnReturnReasonCodeRdfiParticipantInCheckTruncationProgram, TransactionSourceACHTransferReturnReturnReasonCodeRepresentativePayeeDeceasedOrUnableToContinueInThatCapacity, TransactionSourceACHTransferReturnReturnReasonCodeReturnNotADuplicate, TransactionSourceACHTransferReturnReturnReasonCodeReturnOfErroneousOrReversingDebit, TransactionSourceACHTransferReturnReturnReasonCodeReturnOfImproperCreditEntry, TransactionSourceACHTransferReturnReturnReasonCodeReturnOfImproperDebitEntry, TransactionSourceACHTransferReturnReturnReasonCodeReturnOfXckEntry, TransactionSourceACHTransferReturnReturnReasonCodeSourceDocumentPresentedForPayment, TransactionSourceACHTransferReturnReturnReasonCodeStateLawAffectingRckAcceptance, TransactionSourceACHTransferReturnReturnReasonCodeStopPaymentOnItemRelatedToRckEntry, TransactionSourceACHTransferReturnReturnReasonCodeStopPaymentOnSourceDocument, TransactionSourceACHTransferReturnReturnReasonCodeTimelyOriginalReturn, TransactionSourceACHTransferReturnReturnReasonCodeTraceNumberError, TransactionSourceACHTransferReturnReturnReasonCodeUntimelyDishonoredReturn, TransactionSourceACHTransferReturnReturnReasonCodeUntimelyReturn:
		return true
	}
	return false
}

// TransactionSourceCardDisputeFinancialNetwork the network that the Card
// Dispute is associated with.
type TransactionSourceCardDisputeFinancialNetwork string

const (
	TransactionSourceCardDisputeFinancialNetworkVisa  TransactionSourceCardDisputeFinancialNetwork = "visa"
	TransactionSourceCardDisputeFinancialNetworkPulse TransactionSourceCardDisputeFinancialNetwork = "pulse"
)

// IsKnown reports whether TransactionSourceCardDisputeFinancialNetwork is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardDisputeFinancialNetwork) IsKnown() bool {
	switch r {
	case TransactionSourceCardDisputeFinancialNetworkVisa, TransactionSourceCardDisputeFinancialNetworkPulse:
		return true
	}
	return false
}

// TransactionSourceCardDisputeFinancialVisaEventType the type of card dispute
// financial event.
type TransactionSourceCardDisputeFinancialVisaEventType string

const (
	TransactionSourceCardDisputeFinancialVisaEventTypeChargebackSubmitted                    TransactionSourceCardDisputeFinancialVisaEventType = "chargeback_submitted"
	TransactionSourceCardDisputeFinancialVisaEventTypeMerchantPrearbitrationDeclineSubmitted TransactionSourceCardDisputeFinancialVisaEventType = "merchant_prearbitration_decline_submitted"
	TransactionSourceCardDisputeFinancialVisaEventTypeMerchantPrearbitrationReceived         TransactionSourceCardDisputeFinancialVisaEventType = "merchant_prearbitration_received"
	TransactionSourceCardDisputeFinancialVisaEventTypeRepresented                            TransactionSourceCardDisputeFinancialVisaEventType = "represented"
	TransactionSourceCardDisputeFinancialVisaEventTypeUserPrearbitrationDeclineReceived      TransactionSourceCardDisputeFinancialVisaEventType = "user_prearbitration_decline_received"
	TransactionSourceCardDisputeFinancialVisaEventTypeUserPrearbitrationSubmitted            TransactionSourceCardDisputeFinancialVisaEventType = "user_prearbitration_submitted"
	TransactionSourceCardDisputeFinancialVisaEventTypeUserWithdrawalSubmitted                TransactionSourceCardDisputeFinancialVisaEventType = "user_withdrawal_submitted"
)

// IsKnown reports whether TransactionSourceCardDisputeFinancialVisaEventType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardDisputeFinancialVisaEventType) IsKnown() bool {
	switch r {
	case TransactionSourceCardDisputeFinancialVisaEventTypeChargebackSubmitted, TransactionSourceCardDisputeFinancialVisaEventTypeMerchantPrearbitrationDeclineSubmitted, TransactionSourceCardDisputeFinancialVisaEventTypeMerchantPrearbitrationReceived, TransactionSourceCardDisputeFinancialVisaEventTypeRepresented, TransactionSourceCardDisputeFinancialVisaEventTypeUserPrearbitrationDeclineReceived, TransactionSourceCardDisputeFinancialVisaEventTypeUserPrearbitrationSubmitted, TransactionSourceCardDisputeFinancialVisaEventTypeUserWithdrawalSubmitted:
		return true
	}
	return false
}

// TransactionSourceCardFinancialActioner whether this financial was approved
// by Increase, the card network through
// stand-in processing, or the user through a real-time decision.
type TransactionSourceCardFinancialActioner string

const (
	TransactionSourceCardFinancialActionerUser     TransactionSourceCardFinancialActioner = "user"
	TransactionSourceCardFinancialActionerIncrease TransactionSourceCardFinancialActioner = "increase"
	TransactionSourceCardFinancialActionerNetwork  TransactionSourceCardFinancialActioner = "network"
)

// IsKnown reports whether TransactionSourceCardFinancialActioner is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardFinancialActioner) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialActionerUser, TransactionSourceCardFinancialActionerIncrease, TransactionSourceCardFinancialActionerNetwork:
		return true
	}
	return false
}

// TransactionSourceCardFinancialCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's currency.
type TransactionSourceCardFinancialCurrency string

const (
	TransactionSourceCardFinancialCurrencyUsd TransactionSourceCardFinancialCurrency = "USD"
)

// IsKnown reports whether TransactionSourceCardFinancialCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardFinancialCurrency) IsKnown() bool {
	return r == TransactionSourceCardFinancialCurrencyUsd
}

// TransactionSourceCardFinancialDirection the direction describes the
// direction the funds will move, either from the
// cardholder to the merchant or from the merchant to the cardholder.
type TransactionSourceCardFinancialDirection string

const (
	TransactionSourceCardFinancialDirectionSettlement TransactionSourceCardFinancialDirection = "settlement"
	TransactionSourceCardFinancialDirectionRefund     TransactionSourceCardFinancialDirection = "refund"
)

// IsKnown reports whether TransactionSourceCardFinancialDirection is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardFinancialDirection) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialDirectionSettlement, TransactionSourceCardFinancialDirectionRefund:
		return true
	}
	return false
}

// TransactionSourceCardFinancialNetworkDetailsCategory the payment network
// used to process this card authorization.
type TransactionSourceCardFinancialNetworkDetailsCategory string

const (
	TransactionSourceCardFinancialNetworkDetailsCategoryVisa  TransactionSourceCardFinancialNetworkDetailsCategory = "visa"
	TransactionSourceCardFinancialNetworkDetailsCategoryPulse TransactionSourceCardFinancialNetworkDetailsCategory = "pulse"
)

// IsKnown reports whether TransactionSourceCardFinancialNetworkDetailsCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardFinancialNetworkDetailsCategory) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialNetworkDetailsCategoryVisa, TransactionSourceCardFinancialNetworkDetailsCategoryPulse:
		return true
	}
	return false
}

// TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator for
// electronic commerce transactions, this identifies the level of security used
// in obtaining the customer's payment credential. For mail or telephone order
// transactions, identifies the type of mail or telephone order.
type TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator string

const (
	TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder                                          TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "mail_phone_order"
	TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorRecurring                                               TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "recurring"
	TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorInstallment                                             TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "installment"
	TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder                                   TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "unknown_mail_phone_order"
	TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce                                TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "secure_electronic_commerce"
	TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction_at_3ds_capable_merchant"
	TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction                     TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "non_authenticated_security_transaction"
	TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction                                    TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator = "non_secure_transaction"
)

// IsKnown reports whether TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorMailPhoneOrder, TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorRecurring, TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorInstallment, TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorUnknownMailPhoneOrder, TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorSecureElectronicCommerce, TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransactionAt3DSCapableMerchant, TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonAuthenticatedSecurityTransaction, TransactionSourceCardFinancialNetworkDetailsVisaElectronicCommerceIndicatorNonSecureTransaction:
		return true
	}
	return false
}

// TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode the
// method used to enter the cardholder's primary account number and card
// expiration date.
type TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode string

const (
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeUnknown                    TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "unknown"
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeManual                     TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "manual"
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv        TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe_no_cvv"
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeOpticalCode                TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "optical_code"
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard      TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card"
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeContactless                TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "contactless"
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile           TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "credential_on_file"
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe             TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "magnetic_stripe"
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe  TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "contactless_magnetic_stripe"
	TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode = "integrated_circuit_card_no_cvv"
)

// IsKnown reports whether TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryMode) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeUnknown, TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeManual, TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeMagneticStripeNoCvv, TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeOpticalCode, TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCard, TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeContactless, TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeCredentialOnFile, TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeMagneticStripe, TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeContactlessMagneticStripe, TransactionSourceCardFinancialNetworkDetailsVisaPointOfServiceEntryModeIntegratedCircuitCardNoCvv:
		return true
	}
	return false
}

// TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason only
// present when `actioner: network`. Describes why a card authorization was
// approved or declined by Visa through stand-in processing.
type TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason string

const (
	TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonIssuerError                                              TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason = "issuer_error"
	TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard                                      TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason = "invalid_physical_card"
	TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram                                        TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason = "invalid_cryptogram"
	TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue         TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason = "invalid_cardholder_authentication_verification_value"
	TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonInternalVisaError                                        TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason = "internal_visa_error"
	TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason = "merchant_transaction_advisory_service_authentication_required"
	TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock                      TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason = "payment_fraud_disruption_acquirer_block"
	TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonOther                                                    TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason = "other"
)

// IsKnown reports whether TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReason) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonIssuerError, TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidPhysicalCard, TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidCryptogram, TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonInvalidCardholderAuthenticationVerificationValue, TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonInternalVisaError, TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonMerchantTransactionAdvisoryServiceAuthenticationRequired, TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonPaymentFraudDisruptionAcquirerBlock, TransactionSourceCardFinancialNetworkDetailsVisaStandInProcessingReasonOther:
		return true
	}
	return false
}

// TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability the
// capability of the terminal being used to read the card. Shows whether a
// terminal can e.g., accept chip cards or if it only supports magnetic stripe
// reads. This reflects the highest capability of the terminal — for example, a
// terminal that supports both chip and magnetic stripe will be identified as
// chip-capable.
type TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability string

const (
	TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityUnknown                     TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability = "unknown"
	TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed             TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability = "terminal_not_used"
	TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe              TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability = "magnetic_stripe"
	TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityBarcode                     TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability = "barcode"
	TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability = "optical_character_recognition"
	TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless           TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability = "chip_or_contactless"
	TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly             TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability = "contactless_only"
	TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityNoCapability                TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability = "no_capability"
)

// IsKnown reports whether TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapability) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityUnknown, TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityTerminalNotUsed, TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityMagneticStripe, TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityBarcode, TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityOpticalCharacterRecognition, TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityChipOrContactless, TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityContactlessOnly, TransactionSourceCardFinancialNetworkDetailsVisaTerminalEntryCapabilityNoCapability:
		return true
	}
	return false
}

// TransactionSourceCardFinancialProcessingCategory the processing category
// describes the intent behind the financial, such as
// whether it was used for bill payments or an automatic fuel dispenser.
type TransactionSourceCardFinancialProcessingCategory string

const (
	TransactionSourceCardFinancialProcessingCategoryAccountFunding         TransactionSourceCardFinancialProcessingCategory = "account_funding"
	TransactionSourceCardFinancialProcessingCategoryAutomaticFuelDispenser TransactionSourceCardFinancialProcessingCategory = "automatic_fuel_dispenser"
	TransactionSourceCardFinancialProcessingCategoryBillPayment            TransactionSourceCardFinancialProcessingCategory = "bill_payment"
	TransactionSourceCardFinancialProcessingCategoryOriginalCredit         TransactionSourceCardFinancialProcessingCategory = "original_credit"
	TransactionSourceCardFinancialProcessingCategoryPurchase               TransactionSourceCardFinancialProcessingCategory = "purchase"
	TransactionSourceCardFinancialProcessingCategoryQuasiCash              TransactionSourceCardFinancialProcessingCategory = "quasi_cash"
	TransactionSourceCardFinancialProcessingCategoryRefund                 TransactionSourceCardFinancialProcessingCategory = "refund"
	TransactionSourceCardFinancialProcessingCategoryCashDisbursement       TransactionSourceCardFinancialProcessingCategory = "cash_disbursement"
	TransactionSourceCardFinancialProcessingCategoryCashDeposit            TransactionSourceCardFinancialProcessingCategory = "cash_deposit"
	TransactionSourceCardFinancialProcessingCategoryBalanceInquiry         TransactionSourceCardFinancialProcessingCategory = "balance_inquiry"
	TransactionSourceCardFinancialProcessingCategoryUnknown                TransactionSourceCardFinancialProcessingCategory = "unknown"
)

// IsKnown reports whether TransactionSourceCardFinancialProcessingCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardFinancialProcessingCategory) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialProcessingCategoryAccountFunding, TransactionSourceCardFinancialProcessingCategoryAutomaticFuelDispenser, TransactionSourceCardFinancialProcessingCategoryBillPayment, TransactionSourceCardFinancialProcessingCategoryOriginalCredit, TransactionSourceCardFinancialProcessingCategoryPurchase, TransactionSourceCardFinancialProcessingCategoryQuasiCash, TransactionSourceCardFinancialProcessingCategoryRefund, TransactionSourceCardFinancialProcessingCategoryCashDisbursement, TransactionSourceCardFinancialProcessingCategoryCashDeposit, TransactionSourceCardFinancialProcessingCategoryBalanceInquiry, TransactionSourceCardFinancialProcessingCategoryUnknown:
		return true
	}
	return false
}

// TransactionSourceCardFinancialSchemeFeesCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type TransactionSourceCardFinancialSchemeFeesCurrency string

const (
	TransactionSourceCardFinancialSchemeFeesCurrencyUsd TransactionSourceCardFinancialSchemeFeesCurrency = "USD"
)

// IsKnown reports whether TransactionSourceCardFinancialSchemeFeesCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardFinancialSchemeFeesCurrency) IsKnown() bool {
	return r == TransactionSourceCardFinancialSchemeFeesCurrencyUsd
}

// TransactionSourceCardFinancialSchemeFeesFeeType the type of fee being
// assessed.
type TransactionSourceCardFinancialSchemeFeesFeeType string

const (
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  TransactionSourceCardFinancialSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   TransactionSourceCardFinancialSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              TransactionSourceCardFinancialSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         TransactionSourceCardFinancialSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                TransactionSourceCardFinancialSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              TransactionSourceCardFinancialSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale TransactionSourceCardFinancialSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       TransactionSourceCardFinancialSchemeFeesFeeType = "visa_authorization_address_verification_service"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAdvancedAuthorization                         TransactionSourceCardFinancialSchemeFeesFeeType = "visa_advanced_authorization"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaMessageTransmission                           TransactionSourceCardFinancialSchemeFeesFeeType = "visa_message_transmission"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAccountVerificationDomestic                   TransactionSourceCardFinancialSchemeFeesFeeType = "visa_account_verification_domestic"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAccountVerificationInternational              TransactionSourceCardFinancialSchemeFeesFeeType = "visa_account_verification_international"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAccountVerificationCanada                     TransactionSourceCardFinancialSchemeFeesFeeType = "visa_account_verification_canada"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        TransactionSourceCardFinancialSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    TransactionSourceCardFinancialSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    TransactionSourceCardFinancialSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       TransactionSourceCardFinancialSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaPurchaseDomestic                              TransactionSourceCardFinancialSchemeFeesFeeType = "visa_purchase_domestic"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaPurchaseInternational                         TransactionSourceCardFinancialSchemeFeesFeeType = "visa_purchase_international"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaCreditPurchaseToken                           TransactionSourceCardFinancialSchemeFeesFeeType = "visa_credit_purchase_token"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaDebitPurchaseToken                            TransactionSourceCardFinancialSchemeFeesFeeType = "visa_debit_purchase_token"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaClearingTransmission                          TransactionSourceCardFinancialSchemeFeesFeeType = "visa_clearing_transmission"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaDirectAuthorization                           TransactionSourceCardFinancialSchemeFeesFeeType = "visa_direct_authorization"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaDirectTransactionDomestic                     TransactionSourceCardFinancialSchemeFeesFeeType = "visa_direct_transaction_domestic"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaServiceCommercialCredit                       TransactionSourceCardFinancialSchemeFeesFeeType = "visa_service_commercial_credit"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            TransactionSourceCardFinancialSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            TransactionSourceCardFinancialSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	TransactionSourceCardFinancialSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           TransactionSourceCardFinancialSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	TransactionSourceCardFinancialSchemeFeesFeeTypePulseSwitchFee                                    TransactionSourceCardFinancialSchemeFeesFeeType = "pulse_switch_fee"
)

// IsKnown reports whether TransactionSourceCardFinancialSchemeFeesFeeType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardFinancialSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAdvancedAuthorization, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaMessageTransmission, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAccountVerificationDomestic, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAccountVerificationInternational, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAccountVerificationCanada, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaCorporateAcceptanceFee, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaPurchaseDomestic, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaPurchaseInternational, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaCreditPurchaseToken, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaDebitPurchaseToken, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaClearingTransmission, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaDirectAuthorization, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaDirectTransactionDomestic, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaServiceCommercialCredit, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, TransactionSourceCardFinancialSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, TransactionSourceCardFinancialSchemeFeesFeeTypePulseSwitchFee:
		return true
	}
	return false
}

// TransactionSourceCardFinancialType A constant representing the object's
// type. For this resource it will always be
// `card_financial`.
type TransactionSourceCardFinancialType string

const (
	TransactionSourceCardFinancialTypeCardFinancial TransactionSourceCardFinancialType = "card_financial"
)

// IsKnown reports whether TransactionSourceCardFinancialType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardFinancialType) IsKnown() bool {
	return r == TransactionSourceCardFinancialTypeCardFinancial
}

// TransactionSourceCardFinancialVerificationCardVerificationCodeResult the
// result of verifying the Card Verification Code.
type TransactionSourceCardFinancialVerificationCardVerificationCodeResult string

const (
	TransactionSourceCardFinancialVerificationCardVerificationCodeResultNotChecked TransactionSourceCardFinancialVerificationCardVerificationCodeResult = "not_checked"
	TransactionSourceCardFinancialVerificationCardVerificationCodeResultMatch      TransactionSourceCardFinancialVerificationCardVerificationCodeResult = "match"
	TransactionSourceCardFinancialVerificationCardVerificationCodeResultNoMatch    TransactionSourceCardFinancialVerificationCardVerificationCodeResult = "no_match"
)

// IsKnown reports whether TransactionSourceCardFinancialVerificationCardVerificationCodeResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardFinancialVerificationCardVerificationCodeResult) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialVerificationCardVerificationCodeResultNotChecked, TransactionSourceCardFinancialVerificationCardVerificationCodeResultMatch, TransactionSourceCardFinancialVerificationCardVerificationCodeResultNoMatch:
		return true
	}
	return false
}

// TransactionSourceCardFinancialVerificationCardholderAddressResult the
// address verification result returned to the card network.
type TransactionSourceCardFinancialVerificationCardholderAddressResult string

const (
	TransactionSourceCardFinancialVerificationCardholderAddressResultNotChecked                       TransactionSourceCardFinancialVerificationCardholderAddressResult = "not_checked"
	TransactionSourceCardFinancialVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch    TransactionSourceCardFinancialVerificationCardholderAddressResult = "postal_code_match_address_no_match"
	TransactionSourceCardFinancialVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch    TransactionSourceCardFinancialVerificationCardholderAddressResult = "postal_code_no_match_address_match"
	TransactionSourceCardFinancialVerificationCardholderAddressResultMatch                            TransactionSourceCardFinancialVerificationCardholderAddressResult = "match"
	TransactionSourceCardFinancialVerificationCardholderAddressResultNoMatch                          TransactionSourceCardFinancialVerificationCardholderAddressResult = "no_match"
	TransactionSourceCardFinancialVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked TransactionSourceCardFinancialVerificationCardholderAddressResult = "postal_code_match_address_not_checked"
)

// IsKnown reports whether TransactionSourceCardFinancialVerificationCardholderAddressResult is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardFinancialVerificationCardholderAddressResult) IsKnown() bool {
	switch r {
	case TransactionSourceCardFinancialVerificationCardholderAddressResultNotChecked, TransactionSourceCardFinancialVerificationCardholderAddressResultPostalCodeMatchAddressNoMatch, TransactionSourceCardFinancialVerificationCardholderAddressResultPostalCodeNoMatchAddressMatch, TransactionSourceCardFinancialVerificationCardholderAddressResultMatch, TransactionSourceCardFinancialVerificationCardholderAddressResultNoMatch, TransactionSourceCardFinancialVerificationCardholderAddressResultPostalCodeMatchAddressNotChecked:
		return true
	}
	return false
}

// TransactionSourceCardRefundCashbackCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the cashback.
type TransactionSourceCardRefundCashbackCurrency string

const (
	TransactionSourceCardRefundCashbackCurrencyUsd TransactionSourceCardRefundCashbackCurrency = "USD"
)

// IsKnown reports whether TransactionSourceCardRefundCashbackCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardRefundCashbackCurrency) IsKnown() bool {
	return r == TransactionSourceCardRefundCashbackCurrencyUsd
}

// TransactionSourceCardRefundCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's settlement currency.
type TransactionSourceCardRefundCurrency string

const (
	TransactionSourceCardRefundCurrencyUsd TransactionSourceCardRefundCurrency = "USD"
)

// IsKnown reports whether TransactionSourceCardRefundCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardRefundCurrency) IsKnown() bool {
	return r == TransactionSourceCardRefundCurrencyUsd
}

// TransactionSourceCardRefundInterchangeCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the interchange
// reimbursement.
type TransactionSourceCardRefundInterchangeCurrency string

const (
	TransactionSourceCardRefundInterchangeCurrencyUsd TransactionSourceCardRefundInterchangeCurrency = "USD"
)

// IsKnown reports whether TransactionSourceCardRefundInterchangeCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardRefundInterchangeCurrency) IsKnown() bool {
	return r == TransactionSourceCardRefundInterchangeCurrencyUsd
}

// TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges additional
// charges (gas, late fee, etc.) being billed.
type TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges string

const (
	TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesNoExtraCharge    TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges = "no_extra_charge"
	TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesGas              TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges = "gas"
	TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesExtraMileage     TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges = "extra_mileage"
	TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesLateReturn       TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges = "late_return"
	TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesOneWayServiceFee TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges = "one_way_service_fee"
	TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesParkingViolation TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges = "parking_violation"
)

// IsKnown reports whether TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardRefundPurchaseDetailsCarRentalExtraCharges) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesNoExtraCharge, TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesGas, TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesExtraMileage, TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesLateReturn, TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesOneWayServiceFee, TransactionSourceCardRefundPurchaseDetailsCarRentalExtraChargesParkingViolation:
		return true
	}
	return false
}

// TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicator an
// indicator that the cardholder is being billed for a reserved vehicle that
// was
// not actually rented (that is, a "no-show" charge).
type TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicator string

const (
	TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicatorNotApplicable               TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicator = "not_applicable"
	TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicatorNoShowForSpecializedVehicle TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicator = "no_show_for_specialized_vehicle"
)

// IsKnown reports whether TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicatorNotApplicable, TransactionSourceCardRefundPurchaseDetailsCarRentalNoShowIndicatorNoShowForSpecializedVehicle:
		return true
	}
	return false
}

// TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges additional
// charges (phone, late check-out, etc.) being billed.
type TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges string

const (
	TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesNoExtraCharge TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges = "no_extra_charge"
	TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesRestaurant    TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges = "restaurant"
	TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesGiftShop      TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges = "gift_shop"
	TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesMiniBar       TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges = "mini_bar"
	TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesTelephone     TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges = "telephone"
	TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesOther         TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges = "other"
	TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesLaundry       TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges = "laundry"
)

// IsKnown reports whether TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardRefundPurchaseDetailsLodgingExtraCharges) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesNoExtraCharge, TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesRestaurant, TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesGiftShop, TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesMiniBar, TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesTelephone, TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesOther, TransactionSourceCardRefundPurchaseDetailsLodgingExtraChargesLaundry:
		return true
	}
	return false
}

// TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicator indicator
// that the cardholder is being billed for a reserved room that was not
// actually used.
type TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicator string

const (
	TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicatorNotApplicable TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicator = "not_applicable"
	TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicatorNoShow        TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicator = "no_show"
)

// IsKnown reports whether TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicatorNotApplicable, TransactionSourceCardRefundPurchaseDetailsLodgingNoShowIndicatorNoShow:
		return true
	}
	return false
}

// TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormat the
// format of the purchase identifier.
type TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormat string

const (
	TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatFreeText              TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormat = "free_text"
	TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatOrderNumber           TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormat = "order_number"
	TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatRentalAgreementNumber TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormat = "rental_agreement_number"
	TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatHotelFolioNumber      TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormat = "hotel_folio_number"
	TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatInvoiceNumber         TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormat = "invoice_number"
)

// IsKnown reports whether TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormat is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormat) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatFreeText, TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatOrderNumber, TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatRentalAgreementNumber, TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatHotelFolioNumber, TransactionSourceCardRefundPurchaseDetailsPurchaseIdentifierFormatInvoiceNumber:
		return true
	}
	return false
}

// TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator indicates
// the reason for a credit to the cardholder.
type TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator string

const (
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorNoCredit                                                        TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator = "no_credit"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation                 TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator = "passenger_transport_ancillary_purchase_cancellation"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator = "airline_ticket_and_passenger_transport_ancillary_purchase_cancellation"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorOther                                                           TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator = "other"
)

// IsKnown reports whether TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorNoCredit, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryCreditReasonIndicatorOther:
		return true
	}
	return false
}

// TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory category
// of the ancillary service.
type TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory string

const (
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryNone                  TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "none"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryBundledService        TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "bundled_service"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryBaggageFee            TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "baggage_fee"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryChangeFee             TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "change_fee"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryCargo                 TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "cargo"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryCarbonOffset          TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "carbon_offset"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryFrequentFlyer         TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "frequent_flyer"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryGiftCard              TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "gift_card"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryGroundTransport       TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "ground_transport"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryInFlightEntertainment TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "in_flight_entertainment"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryLounge                TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "lounge"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryMedical               TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "medical"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryMealBeverage          TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "meal_beverage"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryOther                 TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "other"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryPassengerAssistFee    TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "passenger_assist_fee"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryPets                  TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "pets"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategorySeatFees              TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "seat_fees"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryStandby               TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "standby"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryServiceFee            TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "service_fee"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryStore                 TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "store"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryTravelService         TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "travel_service"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryUnaccompaniedTravel   TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "unaccompanied_travel"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryUpgrades              TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "upgrades"
	TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryWifi                  TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory = "wifi"
)

// IsKnown reports whether TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategory) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryNone, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryBundledService, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryBaggageFee, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryChangeFee, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryCargo, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryCarbonOffset, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryFrequentFlyer, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryGiftCard, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryGroundTransport, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryInFlightEntertainment, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryLounge, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryMedical, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryMealBeverage, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryOther, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryPassengerAssistFee, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryPets, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategorySeatFees, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryStandby, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryServiceFee, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryStore, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryTravelService, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryUnaccompaniedTravel, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryUpgrades, TransactionSourceCardRefundPurchaseDetailsTravelAncillaryServicesCategoryWifi:
		return true
	}
	return false
}

// TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator indicates
// the reason for a credit to the cardholder.
type TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator string

const (
	TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorNoCredit                                                        TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator = "no_credit"
	TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation                 TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator = "passenger_transport_ancillary_purchase_cancellation"
	TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator = "airline_ticket_and_passenger_transport_ancillary_purchase_cancellation"
	TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketCancellation                                       TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator = "airline_ticket_cancellation"
	TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorOther                                                           TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator = "other"
	TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorPartialRefundOfAirlineTicket                                    TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator = "partial_refund_of_airline_ticket"
)

// IsKnown reports whether TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorNoCredit, TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation, TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation, TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketCancellation, TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorOther, TransactionSourceCardRefundPurchaseDetailsTravelCreditReasonIndicatorPartialRefundOfAirlineTicket:
		return true
	}
	return false
}

// TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicator indicates
// whether this ticket is non-refundable.
type TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicator string

const (
	TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicatorNoRestrictions                TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicator = "no_restrictions"
	TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicatorRestrictedNonRefundableTicket TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicator = "restricted_non_refundable_ticket"
)

// IsKnown reports whether TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicatorNoRestrictions, TransactionSourceCardRefundPurchaseDetailsTravelRestrictedTicketIndicatorRestrictedNonRefundableTicket:
		return true
	}
	return false
}

// TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicator indicates
// why a ticket was changed.
type TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicator string

const (
	TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicatorNone                   TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicator = "none"
	TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicatorChangeToExistingTicket TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicator = "change_to_existing_ticket"
	TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicatorNewTicket              TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicator = "new_ticket"
)

// IsKnown reports whether TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicatorNone, TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicatorChangeToExistingTicket, TransactionSourceCardRefundPurchaseDetailsTravelTicketChangeIndicatorNewTicket:
		return true
	}
	return false
}

// TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCode indicates
// whether a stopover is allowed on this ticket.
type TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCode string

const (
	TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCodeNone               TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCode = "none"
	TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCodeStopOverAllowed    TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCode = "stop_over_allowed"
	TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCodeStopOverNotAllowed TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCode = "stop_over_not_allowed"
)

// IsKnown reports whether TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCode) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCodeNone, TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCodeStopOverAllowed, TransactionSourceCardRefundPurchaseDetailsTravelTripLegsStopOverCodeStopOverNotAllowed:
		return true
	}
	return false
}

// TransactionSourceCardRefundSchemeFeesCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type TransactionSourceCardRefundSchemeFeesCurrency string

const (
	TransactionSourceCardRefundSchemeFeesCurrencyUsd TransactionSourceCardRefundSchemeFeesCurrency = "USD"
)

// IsKnown reports whether TransactionSourceCardRefundSchemeFeesCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardRefundSchemeFeesCurrency) IsKnown() bool {
	return r == TransactionSourceCardRefundSchemeFeesCurrencyUsd
}

// TransactionSourceCardRefundSchemeFeesFeeType the type of fee being assessed.
type TransactionSourceCardRefundSchemeFeesFeeType string

const (
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  TransactionSourceCardRefundSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   TransactionSourceCardRefundSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              TransactionSourceCardRefundSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         TransactionSourceCardRefundSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                TransactionSourceCardRefundSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              TransactionSourceCardRefundSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale TransactionSourceCardRefundSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       TransactionSourceCardRefundSchemeFeesFeeType = "visa_authorization_address_verification_service"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAdvancedAuthorization                         TransactionSourceCardRefundSchemeFeesFeeType = "visa_advanced_authorization"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaMessageTransmission                           TransactionSourceCardRefundSchemeFeesFeeType = "visa_message_transmission"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAccountVerificationDomestic                   TransactionSourceCardRefundSchemeFeesFeeType = "visa_account_verification_domestic"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAccountVerificationInternational              TransactionSourceCardRefundSchemeFeesFeeType = "visa_account_verification_international"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAccountVerificationCanada                     TransactionSourceCardRefundSchemeFeesFeeType = "visa_account_verification_canada"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        TransactionSourceCardRefundSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    TransactionSourceCardRefundSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    TransactionSourceCardRefundSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       TransactionSourceCardRefundSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaPurchaseDomestic                              TransactionSourceCardRefundSchemeFeesFeeType = "visa_purchase_domestic"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaPurchaseInternational                         TransactionSourceCardRefundSchemeFeesFeeType = "visa_purchase_international"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaCreditPurchaseToken                           TransactionSourceCardRefundSchemeFeesFeeType = "visa_credit_purchase_token"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaDebitPurchaseToken                            TransactionSourceCardRefundSchemeFeesFeeType = "visa_debit_purchase_token"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaClearingTransmission                          TransactionSourceCardRefundSchemeFeesFeeType = "visa_clearing_transmission"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaDirectAuthorization                           TransactionSourceCardRefundSchemeFeesFeeType = "visa_direct_authorization"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaDirectTransactionDomestic                     TransactionSourceCardRefundSchemeFeesFeeType = "visa_direct_transaction_domestic"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaServiceCommercialCredit                       TransactionSourceCardRefundSchemeFeesFeeType = "visa_service_commercial_credit"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            TransactionSourceCardRefundSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            TransactionSourceCardRefundSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	TransactionSourceCardRefundSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           TransactionSourceCardRefundSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	TransactionSourceCardRefundSchemeFeesFeeTypePulseSwitchFee                                    TransactionSourceCardRefundSchemeFeesFeeType = "pulse_switch_fee"
)

// IsKnown reports whether TransactionSourceCardRefundSchemeFeesFeeType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardRefundSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case TransactionSourceCardRefundSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, TransactionSourceCardRefundSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAdvancedAuthorization, TransactionSourceCardRefundSchemeFeesFeeTypeVisaMessageTransmission, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAccountVerificationDomestic, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAccountVerificationInternational, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAccountVerificationCanada, TransactionSourceCardRefundSchemeFeesFeeTypeVisaCorporateAcceptanceFee, TransactionSourceCardRefundSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, TransactionSourceCardRefundSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, TransactionSourceCardRefundSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, TransactionSourceCardRefundSchemeFeesFeeTypeVisaPurchaseDomestic, TransactionSourceCardRefundSchemeFeesFeeTypeVisaPurchaseInternational, TransactionSourceCardRefundSchemeFeesFeeTypeVisaCreditPurchaseToken, TransactionSourceCardRefundSchemeFeesFeeTypeVisaDebitPurchaseToken, TransactionSourceCardRefundSchemeFeesFeeTypeVisaClearingTransmission, TransactionSourceCardRefundSchemeFeesFeeTypeVisaDirectAuthorization, TransactionSourceCardRefundSchemeFeesFeeTypeVisaDirectTransactionDomestic, TransactionSourceCardRefundSchemeFeesFeeTypeVisaServiceCommercialCredit, TransactionSourceCardRefundSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, TransactionSourceCardRefundSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, TransactionSourceCardRefundSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, TransactionSourceCardRefundSchemeFeesFeeTypePulseSwitchFee:
		return true
	}
	return false
}

// TransactionSourceCardRefundType A constant representing the object's type.
// For this resource it will always be
// `card_refund`.
type TransactionSourceCardRefundType string

const (
	TransactionSourceCardRefundTypeCardRefund TransactionSourceCardRefundType = "card_refund"
)

// IsKnown reports whether TransactionSourceCardRefundType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardRefundType) IsKnown() bool {
	return r == TransactionSourceCardRefundTypeCardRefund
}

// TransactionSourceCardRevenuePaymentCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the transaction
// currency.
type TransactionSourceCardRevenuePaymentCurrency string

const (
	TransactionSourceCardRevenuePaymentCurrencyUsd TransactionSourceCardRevenuePaymentCurrency = "USD"
)

// IsKnown reports whether TransactionSourceCardRevenuePaymentCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardRevenuePaymentCurrency) IsKnown() bool {
	return r == TransactionSourceCardRevenuePaymentCurrencyUsd
}

// TransactionSourceCardSettlementCashbackCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the cashback.
type TransactionSourceCardSettlementCashbackCurrency string

const (
	TransactionSourceCardSettlementCashbackCurrencyUsd TransactionSourceCardSettlementCashbackCurrency = "USD"
)

// IsKnown reports whether TransactionSourceCardSettlementCashbackCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardSettlementCashbackCurrency) IsKnown() bool {
	return r == TransactionSourceCardSettlementCashbackCurrencyUsd
}

// TransactionSourceCardSettlementCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's settlement currency.
type TransactionSourceCardSettlementCurrency string

const (
	TransactionSourceCardSettlementCurrencyUsd TransactionSourceCardSettlementCurrency = "USD"
)

// IsKnown reports whether TransactionSourceCardSettlementCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardSettlementCurrency) IsKnown() bool {
	return r == TransactionSourceCardSettlementCurrencyUsd
}

// TransactionSourceCardSettlementInterchangeCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the interchange
// reimbursement.
type TransactionSourceCardSettlementInterchangeCurrency string

const (
	TransactionSourceCardSettlementInterchangeCurrencyUsd TransactionSourceCardSettlementInterchangeCurrency = "USD"
)

// IsKnown reports whether TransactionSourceCardSettlementInterchangeCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardSettlementInterchangeCurrency) IsKnown() bool {
	return r == TransactionSourceCardSettlementInterchangeCurrencyUsd
}

// TransactionSourceCardSettlementNetwork the card network on which this
// transaction was processed.
type TransactionSourceCardSettlementNetwork string

const (
	TransactionSourceCardSettlementNetworkVisa  TransactionSourceCardSettlementNetwork = "visa"
	TransactionSourceCardSettlementNetworkPulse TransactionSourceCardSettlementNetwork = "pulse"
)

// IsKnown reports whether TransactionSourceCardSettlementNetwork is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardSettlementNetwork) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementNetworkVisa, TransactionSourceCardSettlementNetworkPulse:
		return true
	}
	return false
}

// TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges additional
// charges (gas, late fee, etc.) being billed.
type TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges string

const (
	TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesNoExtraCharge    TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges = "no_extra_charge"
	TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesGas              TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges = "gas"
	TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesExtraMileage     TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges = "extra_mileage"
	TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesLateReturn       TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges = "late_return"
	TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesOneWayServiceFee TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges = "one_way_service_fee"
	TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesParkingViolation TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges = "parking_violation"
)

// IsKnown reports whether TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraCharges) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesNoExtraCharge, TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesGas, TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesExtraMileage, TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesLateReturn, TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesOneWayServiceFee, TransactionSourceCardSettlementPurchaseDetailsCarRentalExtraChargesParkingViolation:
		return true
	}
	return false
}

// TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicator an
// indicator that the cardholder is being billed for a reserved vehicle that
// was
// not actually rented (that is, a "no-show" charge).
type TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicator string

const (
	TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicatorNotApplicable               TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicator = "not_applicable"
	TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicatorNoShowForSpecializedVehicle TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicator = "no_show_for_specialized_vehicle"
)

// IsKnown reports whether TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicatorNotApplicable, TransactionSourceCardSettlementPurchaseDetailsCarRentalNoShowIndicatorNoShowForSpecializedVehicle:
		return true
	}
	return false
}

// TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges additional
// charges (phone, late check-out, etc.) being billed.
type TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges string

const (
	TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesNoExtraCharge TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges = "no_extra_charge"
	TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesRestaurant    TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges = "restaurant"
	TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesGiftShop      TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges = "gift_shop"
	TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesMiniBar       TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges = "mini_bar"
	TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesTelephone     TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges = "telephone"
	TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesOther         TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges = "other"
	TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesLaundry       TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges = "laundry"
)

// IsKnown reports whether TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardSettlementPurchaseDetailsLodgingExtraCharges) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesNoExtraCharge, TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesRestaurant, TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesGiftShop, TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesMiniBar, TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesTelephone, TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesOther, TransactionSourceCardSettlementPurchaseDetailsLodgingExtraChargesLaundry:
		return true
	}
	return false
}

// TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicator indicator
// that the cardholder is being billed for a reserved room that was not
// actually used.
type TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicator string

const (
	TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicatorNotApplicable TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicator = "not_applicable"
	TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicatorNoShow        TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicator = "no_show"
)

// IsKnown reports whether TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicatorNotApplicable, TransactionSourceCardSettlementPurchaseDetailsLodgingNoShowIndicatorNoShow:
		return true
	}
	return false
}

// TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormat the
// format of the purchase identifier.
type TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormat string

const (
	TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatFreeText              TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "free_text"
	TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatOrderNumber           TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "order_number"
	TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatRentalAgreementNumber TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "rental_agreement_number"
	TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatHotelFolioNumber      TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "hotel_folio_number"
	TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatInvoiceNumber         TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormat = "invoice_number"
)

// IsKnown reports whether TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormat is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormat) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatFreeText, TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatOrderNumber, TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatRentalAgreementNumber, TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatHotelFolioNumber, TransactionSourceCardSettlementPurchaseDetailsPurchaseIdentifierFormatInvoiceNumber:
		return true
	}
	return false
}

// TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator indicates
// the reason for a credit to the cardholder.
type TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator string

const (
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorNoCredit                                                        TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator = "no_credit"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation                 TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator = "passenger_transport_ancillary_purchase_cancellation"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator = "airline_ticket_and_passenger_transport_ancillary_purchase_cancellation"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorOther                                                           TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator = "other"
)

// IsKnown reports whether TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorNoCredit, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryCreditReasonIndicatorOther:
		return true
	}
	return false
}

// TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory category
// of the ancillary service.
type TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory string

const (
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryNone                  TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "none"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryBundledService        TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "bundled_service"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryBaggageFee            TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "baggage_fee"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryChangeFee             TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "change_fee"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryCargo                 TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "cargo"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryCarbonOffset          TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "carbon_offset"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryFrequentFlyer         TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "frequent_flyer"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryGiftCard              TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "gift_card"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryGroundTransport       TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "ground_transport"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryInFlightEntertainment TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "in_flight_entertainment"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryLounge                TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "lounge"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryMedical               TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "medical"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryMealBeverage          TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "meal_beverage"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryOther                 TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "other"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryPassengerAssistFee    TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "passenger_assist_fee"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryPets                  TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "pets"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategorySeatFees              TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "seat_fees"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryStandby               TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "standby"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryServiceFee            TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "service_fee"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryStore                 TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "store"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryTravelService         TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "travel_service"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryUnaccompaniedTravel   TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "unaccompanied_travel"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryUpgrades              TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "upgrades"
	TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryWifi                  TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory = "wifi"
)

// IsKnown reports whether TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategory) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryNone, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryBundledService, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryBaggageFee, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryChangeFee, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryCargo, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryCarbonOffset, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryFrequentFlyer, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryGiftCard, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryGroundTransport, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryInFlightEntertainment, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryLounge, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryMedical, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryMealBeverage, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryOther, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryPassengerAssistFee, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryPets, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategorySeatFees, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryStandby, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryServiceFee, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryStore, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryTravelService, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryUnaccompaniedTravel, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryUpgrades, TransactionSourceCardSettlementPurchaseDetailsTravelAncillaryServicesCategoryWifi:
		return true
	}
	return false
}

// TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator indicates
// the reason for a credit to the cardholder.
type TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator string

const (
	TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorNoCredit                                                        TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "no_credit"
	TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation                 TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "passenger_transport_ancillary_purchase_cancellation"
	TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "airline_ticket_and_passenger_transport_ancillary_purchase_cancellation"
	TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketCancellation                                       TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "airline_ticket_cancellation"
	TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorOther                                                           TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "other"
	TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorPartialRefundOfAirlineTicket                                    TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator = "partial_refund_of_airline_ticket"
)

// IsKnown reports whether TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorNoCredit, TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorPassengerTransportAncillaryPurchaseCancellation, TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketAndPassengerTransportAncillaryPurchaseCancellation, TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorAirlineTicketCancellation, TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorOther, TransactionSourceCardSettlementPurchaseDetailsTravelCreditReasonIndicatorPartialRefundOfAirlineTicket:
		return true
	}
	return false
}

// TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator indicates
// whether this ticket is non-refundable.
type TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator string

const (
	TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicatorNoRestrictions                TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator = "no_restrictions"
	TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicatorRestrictedNonRefundableTicket TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator = "restricted_non_refundable_ticket"
)

// IsKnown reports whether TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicatorNoRestrictions, TransactionSourceCardSettlementPurchaseDetailsTravelRestrictedTicketIndicatorRestrictedNonRefundableTicket:
		return true
	}
	return false
}

// TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicator indicates
// why a ticket was changed.
type TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicator string

const (
	TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicatorNone                   TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicator = "none"
	TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicatorChangeToExistingTicket TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicator = "change_to_existing_ticket"
	TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicatorNewTicket              TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicator = "new_ticket"
)

// IsKnown reports whether TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicator is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicator) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicatorNone, TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicatorChangeToExistingTicket, TransactionSourceCardSettlementPurchaseDetailsTravelTicketChangeIndicatorNewTicket:
		return true
	}
	return false
}

// TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCode indicates
// whether a stopover is allowed on this ticket.
type TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCode string

const (
	TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeNone               TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCode = "none"
	TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeStopOverAllowed    TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCode = "stop_over_allowed"
	TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeStopOverNotAllowed TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCode = "stop_over_not_allowed"
)

// IsKnown reports whether TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCode) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeNone, TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeStopOverAllowed, TransactionSourceCardSettlementPurchaseDetailsTravelTripLegsStopOverCodeStopOverNotAllowed:
		return true
	}
	return false
}

// TransactionSourceCardSettlementSchemeFeesCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the fee
// reimbursement.
type TransactionSourceCardSettlementSchemeFeesCurrency string

const (
	TransactionSourceCardSettlementSchemeFeesCurrencyUsd TransactionSourceCardSettlementSchemeFeesCurrency = "USD"
)

// IsKnown reports whether TransactionSourceCardSettlementSchemeFeesCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardSettlementSchemeFeesCurrency) IsKnown() bool {
	return r == TransactionSourceCardSettlementSchemeFeesCurrencyUsd
}

// TransactionSourceCardSettlementSchemeFeesFeeType the type of fee being
// assessed.
type TransactionSourceCardSettlementSchemeFeesFeeType string

const (
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency  TransactionSourceCardSettlementSchemeFeesFeeType = "visa_international_service_assessment_single_currency"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency   TransactionSourceCardSettlementSchemeFeesFeeType = "visa_international_service_assessment_cross_currency"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale              TransactionSourceCardSettlementSchemeFeesFeeType = "visa_authorization_domestic_point_of_sale"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale         TransactionSourceCardSettlementSchemeFeesFeeType = "visa_authorization_international_point_of_sale"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale                TransactionSourceCardSettlementSchemeFeesFeeType = "visa_authorization_canada_point_of_sale"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale              TransactionSourceCardSettlementSchemeFeesFeeType = "visa_authorization_reversal_point_of_sale"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale TransactionSourceCardSettlementSchemeFeesFeeType = "visa_authorization_reversal_international_point_of_sale"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService       TransactionSourceCardSettlementSchemeFeesFeeType = "visa_authorization_address_verification_service"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAdvancedAuthorization                         TransactionSourceCardSettlementSchemeFeesFeeType = "visa_advanced_authorization"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaMessageTransmission                           TransactionSourceCardSettlementSchemeFeesFeeType = "visa_message_transmission"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAccountVerificationDomestic                   TransactionSourceCardSettlementSchemeFeesFeeType = "visa_account_verification_domestic"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAccountVerificationInternational              TransactionSourceCardSettlementSchemeFeesFeeType = "visa_account_verification_international"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAccountVerificationCanada                     TransactionSourceCardSettlementSchemeFeesFeeType = "visa_account_verification_canada"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaCorporateAcceptanceFee                        TransactionSourceCardSettlementSchemeFeesFeeType = "visa_corporate_acceptance_fee"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee                    TransactionSourceCardSettlementSchemeFeesFeeType = "visa_consumer_debit_acceptance_fee"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee                    TransactionSourceCardSettlementSchemeFeesFeeType = "visa_business_debit_acceptance_fee"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaPurchasingAcceptanceFee                       TransactionSourceCardSettlementSchemeFeesFeeType = "visa_purchasing_acceptance_fee"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaPurchaseDomestic                              TransactionSourceCardSettlementSchemeFeesFeeType = "visa_purchase_domestic"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaPurchaseInternational                         TransactionSourceCardSettlementSchemeFeesFeeType = "visa_purchase_international"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaCreditPurchaseToken                           TransactionSourceCardSettlementSchemeFeesFeeType = "visa_credit_purchase_token"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaDebitPurchaseToken                            TransactionSourceCardSettlementSchemeFeesFeeType = "visa_debit_purchase_token"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaClearingTransmission                          TransactionSourceCardSettlementSchemeFeesFeeType = "visa_clearing_transmission"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaDirectAuthorization                           TransactionSourceCardSettlementSchemeFeesFeeType = "visa_direct_authorization"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaDirectTransactionDomestic                     TransactionSourceCardSettlementSchemeFeesFeeType = "visa_direct_transaction_domestic"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaServiceCommercialCredit                       TransactionSourceCardSettlementSchemeFeesFeeType = "visa_service_commercial_credit"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit            TransactionSourceCardSettlementSchemeFeesFeeType = "visa_advertising_service_commercial_credit"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram            TransactionSourceCardSettlementSchemeFeesFeeType = "visa_community_growth_acceleration_program"
	TransactionSourceCardSettlementSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit           TransactionSourceCardSettlementSchemeFeesFeeType = "visa_processing_guarantee_commercial_credit"
	TransactionSourceCardSettlementSchemeFeesFeeTypePulseSwitchFee                                    TransactionSourceCardSettlementSchemeFeesFeeType = "pulse_switch_fee"
)

// IsKnown reports whether TransactionSourceCardSettlementSchemeFeesFeeType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardSettlementSchemeFeesFeeType) IsKnown() bool {
	switch r {
	case TransactionSourceCardSettlementSchemeFeesFeeTypeVisaInternationalServiceAssessmentSingleCurrency, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaInternationalServiceAssessmentCrossCurrency, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationDomesticPointOfSale, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationInternationalPointOfSale, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationCanadaPointOfSale, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationReversalPointOfSale, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationReversalInternationalPointOfSale, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAuthorizationAddressVerificationService, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAdvancedAuthorization, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaMessageTransmission, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAccountVerificationDomestic, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAccountVerificationInternational, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAccountVerificationCanada, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaCorporateAcceptanceFee, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaConsumerDebitAcceptanceFee, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaBusinessDebitAcceptanceFee, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaPurchasingAcceptanceFee, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaPurchaseDomestic, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaPurchaseInternational, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaCreditPurchaseToken, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaDebitPurchaseToken, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaClearingTransmission, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaDirectAuthorization, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaDirectTransactionDomestic, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaServiceCommercialCredit, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaAdvertisingServiceCommercialCredit, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaCommunityGrowthAccelerationProgram, TransactionSourceCardSettlementSchemeFeesFeeTypeVisaProcessingGuaranteeCommercialCredit, TransactionSourceCardSettlementSchemeFeesFeeTypePulseSwitchFee:
		return true
	}
	return false
}

// TransactionSourceCardSettlementType A constant representing the object's
// type. For this resource it will always be
// `card_settlement`.
type TransactionSourceCardSettlementType string

const (
	TransactionSourceCardSettlementTypeCardSettlement TransactionSourceCardSettlementType = "card_settlement"
)

// IsKnown reports whether TransactionSourceCardSettlementType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCardSettlementType) IsKnown() bool {
	return r == TransactionSourceCardSettlementTypeCardSettlement
}

// TransactionSourceCashbackPaymentCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the transaction
// currency.
type TransactionSourceCashbackPaymentCurrency string

const (
	TransactionSourceCashbackPaymentCurrencyUsd TransactionSourceCashbackPaymentCurrency = "USD"
)

// IsKnown reports whether TransactionSourceCashbackPaymentCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCashbackPaymentCurrency) IsKnown() bool {
	return r == TransactionSourceCashbackPaymentCurrencyUsd
}

// TransactionSourceCheckDepositAcceptanceCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's currency.
type TransactionSourceCheckDepositAcceptanceCurrency string

const (
	TransactionSourceCheckDepositAcceptanceCurrencyUsd TransactionSourceCheckDepositAcceptanceCurrency = "USD"
)

// IsKnown reports whether TransactionSourceCheckDepositAcceptanceCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCheckDepositAcceptanceCurrency) IsKnown() bool {
	return r == TransactionSourceCheckDepositAcceptanceCurrencyUsd
}

// TransactionSourceCheckDepositReturnCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
// transaction's currency.
type TransactionSourceCheckDepositReturnCurrency string

const (
	TransactionSourceCheckDepositReturnCurrencyUsd TransactionSourceCheckDepositReturnCurrency = "USD"
)

// IsKnown reports whether TransactionSourceCheckDepositReturnCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCheckDepositReturnCurrency) IsKnown() bool {
	return r == TransactionSourceCheckDepositReturnCurrencyUsd
}

// TransactionSourceCheckDepositReturnReturnReason why this check was returned
// by the bank holding the account it was drawn
// against.
type TransactionSourceCheckDepositReturnReturnReason string

const (
	TransactionSourceCheckDepositReturnReturnReasonACHConversionNotSupported TransactionSourceCheckDepositReturnReturnReason = "ach_conversion_not_supported"
	TransactionSourceCheckDepositReturnReturnReasonClosedAccount             TransactionSourceCheckDepositReturnReturnReason = "closed_account"
	TransactionSourceCheckDepositReturnReturnReasonDuplicateSubmission       TransactionSourceCheckDepositReturnReturnReason = "duplicate_submission"
	TransactionSourceCheckDepositReturnReturnReasonInsufficientFunds         TransactionSourceCheckDepositReturnReturnReason = "insufficient_funds"
	TransactionSourceCheckDepositReturnReturnReasonNoAccount                 TransactionSourceCheckDepositReturnReturnReason = "no_account"
	TransactionSourceCheckDepositReturnReturnReasonNotAuthorized             TransactionSourceCheckDepositReturnReturnReason = "not_authorized"
	TransactionSourceCheckDepositReturnReturnReasonStaleDated                TransactionSourceCheckDepositReturnReturnReason = "stale_dated"
	TransactionSourceCheckDepositReturnReturnReasonStopPayment               TransactionSourceCheckDepositReturnReturnReason = "stop_payment"
	TransactionSourceCheckDepositReturnReturnReasonUnknownReason             TransactionSourceCheckDepositReturnReturnReason = "unknown_reason"
	TransactionSourceCheckDepositReturnReturnReasonUnmatchedDetails          TransactionSourceCheckDepositReturnReturnReason = "unmatched_details"
	TransactionSourceCheckDepositReturnReturnReasonUnreadableImage           TransactionSourceCheckDepositReturnReturnReason = "unreadable_image"
	TransactionSourceCheckDepositReturnReturnReasonEndorsementIrregular      TransactionSourceCheckDepositReturnReturnReason = "endorsement_irregular"
	TransactionSourceCheckDepositReturnReturnReasonAlteredOrFictitiousItem   TransactionSourceCheckDepositReturnReturnReason = "altered_or_fictitious_item"
	TransactionSourceCheckDepositReturnReturnReasonFrozenOrBlockedAccount    TransactionSourceCheckDepositReturnReturnReason = "frozen_or_blocked_account"
	TransactionSourceCheckDepositReturnReturnReasonPostDated                 TransactionSourceCheckDepositReturnReturnReason = "post_dated"
	TransactionSourceCheckDepositReturnReturnReasonEndorsementMissing        TransactionSourceCheckDepositReturnReturnReason = "endorsement_missing"
	TransactionSourceCheckDepositReturnReturnReasonSignatureMissing          TransactionSourceCheckDepositReturnReturnReason = "signature_missing"
	TransactionSourceCheckDepositReturnReturnReasonStopPaymentSuspect        TransactionSourceCheckDepositReturnReturnReason = "stop_payment_suspect"
	TransactionSourceCheckDepositReturnReturnReasonUnusableImage             TransactionSourceCheckDepositReturnReturnReason = "unusable_image"
	TransactionSourceCheckDepositReturnReturnReasonImageFailsSecurityCheck   TransactionSourceCheckDepositReturnReturnReason = "image_fails_security_check"
	TransactionSourceCheckDepositReturnReturnReasonCannotDetermineAmount     TransactionSourceCheckDepositReturnReturnReason = "cannot_determine_amount"
	TransactionSourceCheckDepositReturnReturnReasonSignatureIrregular        TransactionSourceCheckDepositReturnReturnReason = "signature_irregular"
	TransactionSourceCheckDepositReturnReturnReasonNonCashItem               TransactionSourceCheckDepositReturnReturnReason = "non_cash_item"
	TransactionSourceCheckDepositReturnReturnReasonUnableToProcess           TransactionSourceCheckDepositReturnReturnReason = "unable_to_process"
	TransactionSourceCheckDepositReturnReturnReasonItemExceedsDollarLimit    TransactionSourceCheckDepositReturnReturnReason = "item_exceeds_dollar_limit"
	TransactionSourceCheckDepositReturnReturnReasonBranchOrAccountSold       TransactionSourceCheckDepositReturnReturnReason = "branch_or_account_sold"
)

// IsKnown reports whether TransactionSourceCheckDepositReturnReturnReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCheckDepositReturnReturnReason) IsKnown() bool {
	switch r {
	case TransactionSourceCheckDepositReturnReturnReasonACHConversionNotSupported, TransactionSourceCheckDepositReturnReturnReasonClosedAccount, TransactionSourceCheckDepositReturnReturnReasonDuplicateSubmission, TransactionSourceCheckDepositReturnReturnReasonInsufficientFunds, TransactionSourceCheckDepositReturnReturnReasonNoAccount, TransactionSourceCheckDepositReturnReturnReasonNotAuthorized, TransactionSourceCheckDepositReturnReturnReasonStaleDated, TransactionSourceCheckDepositReturnReturnReasonStopPayment, TransactionSourceCheckDepositReturnReturnReasonUnknownReason, TransactionSourceCheckDepositReturnReturnReasonUnmatchedDetails, TransactionSourceCheckDepositReturnReturnReasonUnreadableImage, TransactionSourceCheckDepositReturnReturnReasonEndorsementIrregular, TransactionSourceCheckDepositReturnReturnReasonAlteredOrFictitiousItem, TransactionSourceCheckDepositReturnReturnReasonFrozenOrBlockedAccount, TransactionSourceCheckDepositReturnReturnReasonPostDated, TransactionSourceCheckDepositReturnReturnReasonEndorsementMissing, TransactionSourceCheckDepositReturnReturnReasonSignatureMissing, TransactionSourceCheckDepositReturnReturnReasonStopPaymentSuspect, TransactionSourceCheckDepositReturnReturnReasonUnusableImage, TransactionSourceCheckDepositReturnReturnReasonImageFailsSecurityCheck, TransactionSourceCheckDepositReturnReturnReasonCannotDetermineAmount, TransactionSourceCheckDepositReturnReturnReasonSignatureIrregular, TransactionSourceCheckDepositReturnReturnReasonNonCashItem, TransactionSourceCheckDepositReturnReturnReasonUnableToProcess, TransactionSourceCheckDepositReturnReturnReasonItemExceedsDollarLimit, TransactionSourceCheckDepositReturnReturnReasonBranchOrAccountSold:
		return true
	}
	return false
}

// TransactionSourceCheckTransferDepositType A constant representing the
// object's type. For this resource it will always be
// `check_transfer_deposit`.
type TransactionSourceCheckTransferDepositType string

const (
	TransactionSourceCheckTransferDepositTypeCheckTransferDeposit TransactionSourceCheckTransferDepositType = "check_transfer_deposit"
)

// IsKnown reports whether TransactionSourceCheckTransferDepositType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceCheckTransferDepositType) IsKnown() bool {
	return r == TransactionSourceCheckTransferDepositTypeCheckTransferDeposit
}

// TransactionSourceFeePaymentCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the transaction
// currency.
type TransactionSourceFeePaymentCurrency string

const (
	TransactionSourceFeePaymentCurrencyUsd TransactionSourceFeePaymentCurrency = "USD"
)

// IsKnown reports whether TransactionSourceFeePaymentCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceFeePaymentCurrency) IsKnown() bool {
	return r == TransactionSourceFeePaymentCurrencyUsd
}

// TransactionSourceInboundACHTransferAddendaCategory the type of addendum.
type TransactionSourceInboundACHTransferAddendaCategory string

const (
	TransactionSourceInboundACHTransferAddendaCategoryFreeform TransactionSourceInboundACHTransferAddendaCategory = "freeform"
)

// IsKnown reports whether TransactionSourceInboundACHTransferAddendaCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceInboundACHTransferAddendaCategory) IsKnown() bool {
	return r == TransactionSourceInboundACHTransferAddendaCategoryFreeform
}

// TransactionSourceInboundCheckAdjustmentReason the reason for the adjustment.
type TransactionSourceInboundCheckAdjustmentReason string

const (
	TransactionSourceInboundCheckAdjustmentReasonLateReturn        TransactionSourceInboundCheckAdjustmentReason = "late_return"
	TransactionSourceInboundCheckAdjustmentReasonWrongPayeeCredit  TransactionSourceInboundCheckAdjustmentReason = "wrong_payee_credit"
	TransactionSourceInboundCheckAdjustmentReasonAdjustedAmount    TransactionSourceInboundCheckAdjustmentReason = "adjusted_amount"
	TransactionSourceInboundCheckAdjustmentReasonNonConformingItem TransactionSourceInboundCheckAdjustmentReason = "non_conforming_item"
	TransactionSourceInboundCheckAdjustmentReasonPaid              TransactionSourceInboundCheckAdjustmentReason = "paid"
)

// IsKnown reports whether TransactionSourceInboundCheckAdjustmentReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceInboundCheckAdjustmentReason) IsKnown() bool {
	switch r {
	case TransactionSourceInboundCheckAdjustmentReasonLateReturn, TransactionSourceInboundCheckAdjustmentReasonWrongPayeeCredit, TransactionSourceInboundCheckAdjustmentReasonAdjustedAmount, TransactionSourceInboundCheckAdjustmentReasonNonConformingItem, TransactionSourceInboundCheckAdjustmentReasonPaid:
		return true
	}
	return false
}

// TransactionSourceInboundRealTimePaymentsTransferConfirmationCurrency the
// [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code of the transfer's
// currency. This will always be "USD" for a Real-Time Payments transfer.
type TransactionSourceInboundRealTimePaymentsTransferConfirmationCurrency string

const (
	TransactionSourceInboundRealTimePaymentsTransferConfirmationCurrencyUsd TransactionSourceInboundRealTimePaymentsTransferConfirmationCurrency = "USD"
)

// IsKnown reports whether TransactionSourceInboundRealTimePaymentsTransferConfirmationCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceInboundRealTimePaymentsTransferConfirmationCurrency) IsKnown() bool {
	return r == TransactionSourceInboundRealTimePaymentsTransferConfirmationCurrencyUsd
}

// TransactionSourceInterestPaymentCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the transaction
// currency.
type TransactionSourceInterestPaymentCurrency string

const (
	TransactionSourceInterestPaymentCurrencyUsd TransactionSourceInterestPaymentCurrency = "USD"
)

// IsKnown reports whether TransactionSourceInterestPaymentCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceInterestPaymentCurrency) IsKnown() bool {
	return r == TransactionSourceInterestPaymentCurrencyUsd
}

// TransactionSourceInternalSourceCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the transaction
// currency.
type TransactionSourceInternalSourceCurrency string

const (
	TransactionSourceInternalSourceCurrencyUsd TransactionSourceInternalSourceCurrency = "USD"
)

// IsKnown reports whether TransactionSourceInternalSourceCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceInternalSourceCurrency) IsKnown() bool {
	return r == TransactionSourceInternalSourceCurrencyUsd
}

// TransactionSourceInternalSourceReason an Internal Source is a transaction
// between you and Increase. This describes the
// reason for the transaction.
type TransactionSourceInternalSourceReason string

const (
	TransactionSourceInternalSourceReasonAccountClosure                    TransactionSourceInternalSourceReason = "account_closure"
	TransactionSourceInternalSourceReasonAccountRevenuePaymentDistribution TransactionSourceInternalSourceReason = "account_revenue_payment_distribution"
	TransactionSourceInternalSourceReasonBankDrawnCheck                    TransactionSourceInternalSourceReason = "bank_drawn_check"
	TransactionSourceInternalSourceReasonBankDrawnCheckCredit              TransactionSourceInternalSourceReason = "bank_drawn_check_credit"
	TransactionSourceInternalSourceReasonBankMigration                     TransactionSourceInternalSourceReason = "bank_migration"
	TransactionSourceInternalSourceReasonCheckAdjustment                   TransactionSourceInternalSourceReason = "check_adjustment"
	TransactionSourceInternalSourceReasonCollectionPayment                 TransactionSourceInternalSourceReason = "collection_payment"
	TransactionSourceInternalSourceReasonCollectionReceivable              TransactionSourceInternalSourceReason = "collection_receivable"
	TransactionSourceInternalSourceReasonDishonoredACHReturn               TransactionSourceInternalSourceReason = "dishonored_ach_return"
	TransactionSourceInternalSourceReasonEmpyrealAdjustment                TransactionSourceInternalSourceReason = "empyreal_adjustment"
	TransactionSourceInternalSourceReasonError                             TransactionSourceInternalSourceReason = "error"
	TransactionSourceInternalSourceReasonErrorCorrection                   TransactionSourceInternalSourceReason = "error_correction"
	TransactionSourceInternalSourceReasonFees                              TransactionSourceInternalSourceReason = "fees"
	TransactionSourceInternalSourceReasonGeneralLedgerTransfer             TransactionSourceInternalSourceReason = "general_ledger_transfer"
	TransactionSourceInternalSourceReasonInterest                          TransactionSourceInternalSourceReason = "interest"
	TransactionSourceInternalSourceReasonNegativeBalanceForgiveness        TransactionSourceInternalSourceReason = "negative_balance_forgiveness"
	TransactionSourceInternalSourceReasonSampleFunds                       TransactionSourceInternalSourceReason = "sample_funds"
	TransactionSourceInternalSourceReasonSampleFundsReturn                 TransactionSourceInternalSourceReason = "sample_funds_return"
)

// IsKnown reports whether TransactionSourceInternalSourceReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionSourceInternalSourceReason) IsKnown() bool {
	switch r {
	case TransactionSourceInternalSourceReasonAccountClosure, TransactionSourceInternalSourceReasonAccountRevenuePaymentDistribution, TransactionSourceInternalSourceReasonBankDrawnCheck, TransactionSourceInternalSourceReasonBankDrawnCheckCredit, TransactionSourceInternalSourceReasonBankMigration, TransactionSourceInternalSourceReasonCheckAdjustment, TransactionSourceInternalSourceReasonCollectionPayment, TransactionSourceInternalSourceReasonCollectionReceivable, TransactionSourceInternalSourceReasonDishonoredACHReturn, TransactionSourceInternalSourceReasonEmpyrealAdjustment, TransactionSourceInternalSourceReasonError, TransactionSourceInternalSourceReasonErrorCorrection, TransactionSourceInternalSourceReasonFees, TransactionSourceInternalSourceReasonGeneralLedgerTransfer, TransactionSourceInternalSourceReasonInterest, TransactionSourceInternalSourceReasonNegativeBalanceForgiveness, TransactionSourceInternalSourceReasonSampleFunds, TransactionSourceInternalSourceReasonSampleFundsReturn:
		return true
	}
	return false
}

// TransactionType A constant representing the object's type. For this resource
// it will always be
// `transaction`.
type TransactionType string

const (
	TransactionTypeTransaction TransactionType = "transaction"
)

// IsKnown reports whether TransactionType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionType) IsKnown() bool {
	return r == TransactionTypeTransaction
}

// TransactionListParamsCategoryIn models an Increase API object.
type TransactionListParamsCategoryIn string

const (
	TransactionListParamsCategoryInAccountTransferIntention                    TransactionListParamsCategoryIn = "account_transfer_intention"
	TransactionListParamsCategoryInACHTransferIntention                        TransactionListParamsCategoryIn = "ach_transfer_intention"
	TransactionListParamsCategoryInACHTransferRejection                        TransactionListParamsCategoryIn = "ach_transfer_rejection"
	TransactionListParamsCategoryInACHTransferReturn                           TransactionListParamsCategoryIn = "ach_transfer_return"
	TransactionListParamsCategoryInCashbackPayment                             TransactionListParamsCategoryIn = "cashback_payment"
	TransactionListParamsCategoryInCardDisputeAcceptance                       TransactionListParamsCategoryIn = "card_dispute_acceptance"
	TransactionListParamsCategoryInCardDisputeFinancial                        TransactionListParamsCategoryIn = "card_dispute_financial"
	TransactionListParamsCategoryInCardDisputeLoss                             TransactionListParamsCategoryIn = "card_dispute_loss"
	TransactionListParamsCategoryInCardRefund                                  TransactionListParamsCategoryIn = "card_refund"
	TransactionListParamsCategoryInCardSettlement                              TransactionListParamsCategoryIn = "card_settlement"
	TransactionListParamsCategoryInCardFinancial                               TransactionListParamsCategoryIn = "card_financial"
	TransactionListParamsCategoryInCardRevenuePayment                          TransactionListParamsCategoryIn = "card_revenue_payment"
	TransactionListParamsCategoryInCheckDepositAcceptance                      TransactionListParamsCategoryIn = "check_deposit_acceptance"
	TransactionListParamsCategoryInCheckDepositReturn                          TransactionListParamsCategoryIn = "check_deposit_return"
	TransactionListParamsCategoryInFednowTransferAcknowledgement               TransactionListParamsCategoryIn = "fednow_transfer_acknowledgement"
	TransactionListParamsCategoryInCheckTransferDeposit                        TransactionListParamsCategoryIn = "check_transfer_deposit"
	TransactionListParamsCategoryInFeePayment                                  TransactionListParamsCategoryIn = "fee_payment"
	TransactionListParamsCategoryInInboundACHTransfer                          TransactionListParamsCategoryIn = "inbound_ach_transfer"
	TransactionListParamsCategoryInInboundACHTransferReturnIntention           TransactionListParamsCategoryIn = "inbound_ach_transfer_return_intention"
	TransactionListParamsCategoryInInboundCheckDepositReturnIntention          TransactionListParamsCategoryIn = "inbound_check_deposit_return_intention"
	TransactionListParamsCategoryInInboundCheckAdjustment                      TransactionListParamsCategoryIn = "inbound_check_adjustment"
	TransactionListParamsCategoryInInboundFednowTransferConfirmation           TransactionListParamsCategoryIn = "inbound_fednow_transfer_confirmation"
	TransactionListParamsCategoryInInboundRealTimePaymentsTransferConfirmation TransactionListParamsCategoryIn = "inbound_real_time_payments_transfer_confirmation"
	TransactionListParamsCategoryInInboundWireReversal                         TransactionListParamsCategoryIn = "inbound_wire_reversal"
	TransactionListParamsCategoryInInboundWireTransfer                         TransactionListParamsCategoryIn = "inbound_wire_transfer"
	TransactionListParamsCategoryInInboundWireTransferReversal                 TransactionListParamsCategoryIn = "inbound_wire_transfer_reversal"
	TransactionListParamsCategoryInInterestPayment                             TransactionListParamsCategoryIn = "interest_payment"
	TransactionListParamsCategoryInInternalSource                              TransactionListParamsCategoryIn = "internal_source"
	TransactionListParamsCategoryInRealTimePaymentsTransferAcknowledgement     TransactionListParamsCategoryIn = "real_time_payments_transfer_acknowledgement"
	TransactionListParamsCategoryInSampleFunds                                 TransactionListParamsCategoryIn = "sample_funds"
	TransactionListParamsCategoryInWireTransferIntention                       TransactionListParamsCategoryIn = "wire_transfer_intention"
	TransactionListParamsCategoryInSwiftTransferIntention                      TransactionListParamsCategoryIn = "swift_transfer_intention"
	TransactionListParamsCategoryInSwiftTransferReturn                         TransactionListParamsCategoryIn = "swift_transfer_return"
	TransactionListParamsCategoryInCardPushTransferAcceptance                  TransactionListParamsCategoryIn = "card_push_transfer_acceptance"
	TransactionListParamsCategoryInAccountRevenuePayment                       TransactionListParamsCategoryIn = "account_revenue_payment"
	TransactionListParamsCategoryInBlockchainOnrampTransferIntention           TransactionListParamsCategoryIn = "blockchain_onramp_transfer_intention"
	TransactionListParamsCategoryInBlockchainOfframpTransferSettlement         TransactionListParamsCategoryIn = "blockchain_offramp_transfer_settlement"
	TransactionListParamsCategoryInOther                                       TransactionListParamsCategoryIn = "other"
)

// IsKnown reports whether TransactionListParamsCategoryIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r TransactionListParamsCategoryIn) IsKnown() bool {
	switch r {
	case TransactionListParamsCategoryInAccountTransferIntention, TransactionListParamsCategoryInACHTransferIntention, TransactionListParamsCategoryInACHTransferRejection, TransactionListParamsCategoryInACHTransferReturn, TransactionListParamsCategoryInCashbackPayment, TransactionListParamsCategoryInCardDisputeAcceptance, TransactionListParamsCategoryInCardDisputeFinancial, TransactionListParamsCategoryInCardDisputeLoss, TransactionListParamsCategoryInCardRefund, TransactionListParamsCategoryInCardSettlement, TransactionListParamsCategoryInCardFinancial, TransactionListParamsCategoryInCardRevenuePayment, TransactionListParamsCategoryInCheckDepositAcceptance, TransactionListParamsCategoryInCheckDepositReturn, TransactionListParamsCategoryInFednowTransferAcknowledgement, TransactionListParamsCategoryInCheckTransferDeposit, TransactionListParamsCategoryInFeePayment, TransactionListParamsCategoryInInboundACHTransfer, TransactionListParamsCategoryInInboundACHTransferReturnIntention, TransactionListParamsCategoryInInboundCheckDepositReturnIntention, TransactionListParamsCategoryInInboundCheckAdjustment, TransactionListParamsCategoryInInboundFednowTransferConfirmation, TransactionListParamsCategoryInInboundRealTimePaymentsTransferConfirmation, TransactionListParamsCategoryInInboundWireReversal, TransactionListParamsCategoryInInboundWireTransfer, TransactionListParamsCategoryInInboundWireTransferReversal, TransactionListParamsCategoryInInterestPayment, TransactionListParamsCategoryInInternalSource, TransactionListParamsCategoryInRealTimePaymentsTransferAcknowledgement, TransactionListParamsCategoryInSampleFunds, TransactionListParamsCategoryInWireTransferIntention, TransactionListParamsCategoryInSwiftTransferIntention, TransactionListParamsCategoryInSwiftTransferReturn, TransactionListParamsCategoryInCardPushTransferAcceptance, TransactionListParamsCategoryInAccountRevenuePayment, TransactionListParamsCategoryInBlockchainOnrampTransferIntention, TransactionListParamsCategoryInBlockchainOfframpTransferSettlement, TransactionListParamsCategoryInOther:
		return true
	}
	return false
}
