// This file models Increase API resources and requests for the
// CardDisputeService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// CardDispute if unauthorized activity occurs on a card, you can create a Card
// Dispute and
// we'll work with the card networks to return the funds if appropriate.
type CardDispute struct {
	// The Card Dispute identifier.
	ID string `json:"id"`
	// The amount of the dispute.
	Amount int64 `json:"amount"`
	// The Card that the Card Dispute is associated with.
	CardID string `json:"card_id"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Card Dispute was created.
	CreatedAt time.Time `json:"created_at"`
	// The identifier of the Transaction that was disputed.
	DisputedTransactionID string `json:"disputed_transaction_id"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// If the Card Dispute's status is `lost`, this will contain details of the
	// lost
	// dispute.
	Loss *CardDisputeLoss `json:"loss"`
	// The network that the Card Dispute is associated with.
	Network CardDisputeNetwork `json:"network"`
	// If the Card Dispute has been rejected, this will contain details of the
	// rejection.
	Rejection *CardDisputeRejection `json:"rejection"`
	// The status of the Card Dispute.
	Status CardDisputeStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `card_dispute`.
	Type CardDisputeType `json:"type"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the user submission is required by. Present only if status is
	// `user_submission_required` and a user submission is required by a certain
	// time.
	// Otherwise, this will be `nil`.
	UserSubmissionRequiredBy *time.Time `json:"user_submission_required_by"`
	// Card Dispute information for card payments processed over Visa's network.
	// This
	// field will be present in the JSON response if and only if `network` is equal
	// to
	// `visa`.
	Visa *CardDisputeVisa `json:"visa"`
	// If the Card Dispute's status is `won`, this will contain details of the won
	// dispute.
	Win *CardDisputeWin `json:"win"`
	// If the Card Dispute has been withdrawn, this will contain details of the
	// withdrawal.
	Withdrawal *CardDisputeWithdrawal `json:"withdrawal"`
}

// CardDisputeLoss if the Card Dispute's status is `lost`, this will contain
// details of the lost
// dispute.
type CardDisputeLoss struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Card Dispute was lost.
	LostAt time.Time `json:"lost_at"`
	// The reason the Card Dispute was lost.
	Reason CardDisputeLossReason `json:"reason"`
}

// CardDisputeRejection if the Card Dispute has been rejected, this will
// contain details of the
// rejection.
type CardDisputeRejection struct {
	// Why the Card Dispute was rejected.
	Explanation string `json:"explanation"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Card Dispute was rejected.
	RejectedAt time.Time `json:"rejected_at"`
}

// CardDisputeVisa card Dispute information for card payments processed over
// Visa's network. This
// field will be present in the JSON response if and only if `network` is equal
// to
// `visa`.
type CardDisputeVisa struct {
	// The network events for the Card Dispute.
	NetworkEvents []CardDisputeVisaNetworkEvent `json:"network_events"`
	// The category of the currently required user submission if the user wishes to
	// proceed with the dispute. Present if and only if status is
	// `user_submission_required`. Otherwise, this will be `nil`.
	RequiredUserSubmissionCategory *CardDisputeVisaRequiredUserSubmissionCategory `json:"required_user_submission_category"`
	// The user submissions for the Card Dispute.
	UserSubmissions []CardDisputeVisaUserSubmission `json:"user_submissions"`
}

// CardDisputeVisaNetworkEvent models an Increase API object.
type CardDisputeVisaNetworkEvent struct {
	// The files attached to the Visa Card Dispute User Submission.
	AttachmentFiles []CardDisputeVisaNetworkEventsAttachmentFile `json:"attachment_files"`
	// The category of the user submission. We may add additional possible values
	// for
	// this enum over time; your application should be able to handle such
	// additions
	// gracefully.
	Category CardDisputeVisaNetworkEventsCategory `json:"category"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Visa Card Dispute Network Event was created.
	CreatedAt time.Time `json:"created_at"`
	// The dispute financial transaction that resulted from the network event, if
	// any.
	DisputeFinancialTransactionID *string `json:"dispute_financial_transaction_id"`
	// A Card Dispute Chargeback Accepted Visa Network Event object. This field
	// will be
	// present in the JSON response if and only if `category` is equal to
	// `chargeback_accepted`. Contains the details specific to a chargeback
	// accepted
	// Visa Card Dispute Network Event, which represents that a chargeback has been
	// accepted by the merchant.
	ChargebackAccepted *CardDisputeVisaNetworkEventsChargebackAccepted `json:"chargeback_accepted"`
	// A Card Dispute Chargeback Submitted Visa Network Event object. This field
	// will
	// be present in the JSON response if and only if `category` is equal to
	// `chargeback_submitted`. Contains the details specific to a chargeback
	// submitted
	// Visa Card Dispute Network Event, which represents that a chargeback has been
	// submitted to the network.
	ChargebackSubmitted *CardDisputeVisaNetworkEventsChargebackSubmitted `json:"chargeback_submitted"`
	// A Card Dispute Chargeback Timed Out Visa Network Event object. This field
	// will
	// be present in the JSON response if and only if `category` is equal to
	// `chargeback_timed_out`. Contains the details specific to a chargeback timed
	// out
	// Visa Card Dispute Network Event, which represents that the chargeback has
	// timed
	// out in the user's favor.
	ChargebackTimedOut *CardDisputeVisaNetworkEventsChargebackTimedOut `json:"chargeback_timed_out"`
	// A Card Dispute Merchant Pre-Arbitration Decline Submitted Visa Network Event
	// object. This field will be present in the JSON response if and only if
	// `category` is equal to `merchant_prearbitration_decline_submitted`. Contains
	// the
	// details specific to a merchant prearbitration decline submitted Visa Card
	// Dispute Network Event, which represents that the user has declined the
	// merchant's request for a prearbitration request decision in their favor.
	MerchantPrearbitrationDeclineSubmitted *CardDisputeVisaNetworkEventsMerchantPrearbitrationDeclineSubmitted `json:"merchant_prearbitration_decline_submitted"`
	// A Card Dispute Merchant Pre-Arbitration Received Visa Network Event object.
	// This
	// field will be present in the JSON response if and only if `category` is
	// equal to
	// `merchant_prearbitration_received`. Contains the details specific to a
	// merchant
	// prearbitration received Visa Card Dispute Network Event, which represents
	// that
	// the merchant has issued a prearbitration request in the user's favor.
	MerchantPrearbitrationReceived *CardDisputeVisaNetworkEventsMerchantPrearbitrationReceived `json:"merchant_prearbitration_received"`
	// A Card Dispute Merchant Pre-Arbitration Timed Out Visa Network Event object.
	// This field will be present in the JSON response if and only if `category` is
	// equal to `merchant_prearbitration_timed_out`. Contains the details specific
	// to a
	// merchant prearbitration timed out Visa Card Dispute Network Event, which
	// represents that the user has timed out responding to the merchant's
	// prearbitration request.
	MerchantPrearbitrationTimedOut *CardDisputeVisaNetworkEventsMerchantPrearbitrationTimedOut `json:"merchant_prearbitration_timed_out"`
	// A Card Dispute Re-presented Visa Network Event object. This field will be
	// present in the JSON response if and only if `category` is equal to
	// `represented`. Contains the details specific to a re-presented Visa Card
	// Dispute
	// Network Event, which represents that the merchant has declined the user's
	// chargeback and has re-presented the payment.
	Represented *CardDisputeVisaNetworkEventsRepresented `json:"represented"`
	// A Card Dispute Re-presentment Timed Out Visa Network Event object. This
	// field
	// will be present in the JSON response if and only if `category` is equal to
	// `representment_timed_out`. Contains the details specific to a re-presentment
	// time-out Visa Card Dispute Network Event, which represents that the user did
	// not
	// respond to the re-presentment by the merchant within the time limit.
	RepresentmentTimedOut *CardDisputeVisaNetworkEventsRepresentmentTimedOut `json:"representment_timed_out"`
	// A Card Dispute User Pre-Arbitration Accepted Visa Network Event object. This
	// field will be present in the JSON response if and only if `category` is
	// equal to
	// `user_prearbitration_accepted`. Contains the details specific to a user
	// prearbitration accepted Visa Card Dispute Network Event, which represents
	// that
	// the merchant has accepted the user's prearbitration request in the user's
	// favor.
	UserPrearbitrationAccepted *CardDisputeVisaNetworkEventsUserPrearbitrationAccepted `json:"user_prearbitration_accepted"`
	// A Card Dispute User Pre-Arbitration Declined Visa Network Event object. This
	// field will be present in the JSON response if and only if `category` is
	// equal to
	// `user_prearbitration_declined`. Contains the details specific to a user
	// prearbitration declined Visa Card Dispute Network Event, which represents
	// that
	// the merchant has declined the user's prearbitration request.
	UserPrearbitrationDeclined *CardDisputeVisaNetworkEventsUserPrearbitrationDeclined `json:"user_prearbitration_declined"`
	// A Card Dispute User Pre-Arbitration Submitted Visa Network Event object.
	// This
	// field will be present in the JSON response if and only if `category` is
	// equal to
	// `user_prearbitration_submitted`. Contains the details specific to a user
	// prearbitration submitted Visa Card Dispute Network Event, which represents
	// that
	// the user's request for prearbitration has been submitted to the network.
	UserPrearbitrationSubmitted *CardDisputeVisaNetworkEventsUserPrearbitrationSubmitted `json:"user_prearbitration_submitted"`
	// A Card Dispute User Pre-Arbitration Timed Out Visa Network Event object.
	// This
	// field will be present in the JSON response if and only if `category` is
	// equal to
	// `user_prearbitration_timed_out`. Contains the details specific to a user
	// prearbitration timed out Visa Card Dispute Network Event, which represents
	// that
	// the merchant has timed out responding to the user's prearbitration request.
	UserPrearbitrationTimedOut *CardDisputeVisaNetworkEventsUserPrearbitrationTimedOut `json:"user_prearbitration_timed_out"`
	// A Card Dispute User Withdrawal Submitted Visa Network Event object. This
	// field
	// will be present in the JSON response if and only if `category` is equal to
	// `user_withdrawal_submitted`. Contains the details specific to a user
	// withdrawal
	// submitted Visa Card Dispute Network Event, which represents that the user's
	// request to withdraw the dispute has been submitted to the network.
	UserWithdrawalSubmitted *CardDisputeVisaNetworkEventsUserWithdrawalSubmitted `json:"user_withdrawal_submitted"`
}

// CardDisputeVisaNetworkEventsAttachmentFile models an Increase API object.
type CardDisputeVisaNetworkEventsAttachmentFile struct {
	// The ID of the file attached to the Card Dispute.
	FileID string `json:"file_id"`
}

// CardDisputeVisaNetworkEventsChargebackAccepted A Card Dispute Chargeback
// Accepted Visa Network Event object. This field will be
// present in the JSON response if and only if `category` is equal to
// `chargeback_accepted`. Contains the details specific to a chargeback
// accepted
// Visa Card Dispute Network Event, which represents that a chargeback has been
// accepted by the merchant.
type CardDisputeVisaNetworkEventsChargebackAccepted struct {
}

// CardDisputeVisaNetworkEventsChargebackSubmitted A Card Dispute Chargeback
// Submitted Visa Network Event object. This field will
// be present in the JSON response if and only if `category` is equal to
// `chargeback_submitted`. Contains the details specific to a chargeback
// submitted
// Visa Card Dispute Network Event, which represents that a chargeback has been
// submitted to the network.
type CardDisputeVisaNetworkEventsChargebackSubmitted struct {
}

// CardDisputeVisaNetworkEventsChargebackTimedOut A Card Dispute Chargeback
// Timed Out Visa Network Event object. This field will
// be present in the JSON response if and only if `category` is equal to
// `chargeback_timed_out`. Contains the details specific to a chargeback timed
// out
// Visa Card Dispute Network Event, which represents that the chargeback has
// timed
// out in the user's favor.
type CardDisputeVisaNetworkEventsChargebackTimedOut struct {
}

// CardDisputeVisaNetworkEventsMerchantPrearbitrationDeclineSubmitted A Card
// Dispute Merchant Pre-Arbitration Decline Submitted Visa Network Event
// object. This field will be present in the JSON response if and only if
// `category` is equal to `merchant_prearbitration_decline_submitted`. Contains
// the
// details specific to a merchant prearbitration decline submitted Visa Card
// Dispute Network Event, which represents that the user has declined the
// merchant's request for a prearbitration request decision in their favor.
type CardDisputeVisaNetworkEventsMerchantPrearbitrationDeclineSubmitted struct {
}

// CardDisputeVisaNetworkEventsMerchantPrearbitrationReceived A Card Dispute
// Merchant Pre-Arbitration Received Visa Network Event object. This
// field will be present in the JSON response if and only if `category` is
// equal to
// `merchant_prearbitration_received`. Contains the details specific to a
// merchant
// prearbitration received Visa Card Dispute Network Event, which represents
// that
// the merchant has issued a prearbitration request in the user's favor.
type CardDisputeVisaNetworkEventsMerchantPrearbitrationReceived struct {
	// Cardholder no longer disputes details. Present if and only if `reason` is
	// `cardholder_no_longer_disputes`.
	CardholderNoLongerDisputes *CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCardholderNoLongerDisputes `json:"cardholder_no_longer_disputes"`
	// Compelling evidence details. Present if and only if `reason` is
	// `compelling_evidence`.
	CompellingEvidence *CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidence `json:"compelling_evidence"`
	// Credit or reversal processed details. Present if and only if `reason` is
	// `credit_or_reversal_processed`.
	CreditOrReversalProcessed *CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCreditOrReversalProcessed `json:"credit_or_reversal_processed"`
	// Delayed charge transaction details. Present if and only if `reason` is
	// `delayed_charge_transaction`.
	DelayedChargeTransaction *CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedDelayedChargeTransaction `json:"delayed_charge_transaction"`
	// Evidence of imprint details. Present if and only if `reason` is
	// `evidence_of_imprint`.
	EvidenceOfImprint *CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedEvidenceOfImprint `json:"evidence_of_imprint"`
	// Invalid dispute details. Present if and only if `reason` is
	// `invalid_dispute`.
	InvalidDispute *CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedInvalidDispute `json:"invalid_dispute"`
	// Non-fiat currency or non-fungible token received details. Present if and
	// only if
	// `reason` is `non_fiat_currency_or_non_fungible_token_received`.
	NonFiatCurrencyOrNonFungibleTokenReceived *CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedNonFiatCurrencyOrNonFungibleTokenReceived `json:"non_fiat_currency_or_non_fungible_token_received"`
	// Prior undisputed non-fraud transactions details. Present if and only if
	// `reason`
	// is `prior_undisputed_non_fraud_transactions`.
	PriorUndisputedNonFraudTransactions *CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedPriorUndisputedNonFraudTransactions `json:"prior_undisputed_non_fraud_transactions"`
	// The reason the merchant re-presented the dispute.
	Reason CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReason `json:"reason"`
}

// CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCardholderNoLongerDisputes cardholder
// no longer disputes details. Present if and only if `reason` is
// `cardholder_no_longer_disputes`.
type CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCardholderNoLongerDisputes struct {
	// Explanation for why the merchant believes the cardholder no longer disputes
	// the
	// transaction.
	Explanation *string `json:"explanation"`
}

// CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidence compelling
// evidence details. Present if and only if `reason` is
// `compelling_evidence`.
type CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidence struct {
	// The category of compelling evidence provided by the merchant.
	Category CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory `json:"category"`
	// Explanation of the compelling evidence provided by the merchant.
	Explanation *string `json:"explanation"`
}

// CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCreditOrReversalProcessed credit
// or reversal processed details. Present if and only if `reason` is
// `credit_or_reversal_processed`.
type CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCreditOrReversalProcessed struct {
	// The amount of the credit or reversal in the minor unit of its currency. For
	// dollars, for example, this is cents.
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the credit
	// or
	// reversal's currency.
	Currency string `json:"currency"`
	// Explanation for why the merchant believes the credit or reversal was
	// processed.
	Explanation *string `json:"explanation"`
	// The date the credit or reversal was processed.
	ProcessedAt time.Time `json:"processed_at"`
}

// CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedDelayedChargeTransaction delayed
// charge transaction details. Present if and only if `reason` is
// `delayed_charge_transaction`.
type CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedDelayedChargeTransaction struct {
	// Additional details about the delayed charge transaction.
	Explanation *string `json:"explanation"`
}

// CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedEvidenceOfImprint evidence
// of imprint details. Present if and only if `reason` is
// `evidence_of_imprint`.
type CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedEvidenceOfImprint struct {
	// Explanation of the evidence of imprint.
	Explanation *string `json:"explanation"`
}

// CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedInvalidDispute invalid
// dispute details. Present if and only if `reason` is `invalid_dispute`.
type CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedInvalidDispute struct {
	// Explanation for why the dispute is considered invalid by the merchant.
	Explanation *string `json:"explanation"`
	// The reason a merchant considers the dispute invalid.
	Reason CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedInvalidDisputeReason `json:"reason"`
}

// CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedNonFiatCurrencyOrNonFungibleTokenReceived non-fiat
// currency or non-fungible token received details. Present if and only if
// `reason` is `non_fiat_currency_or_non_fungible_token_received`.
type CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedNonFiatCurrencyOrNonFungibleTokenReceived struct {
	// Blockchain transaction hash.
	BlockchainTransactionHash string `json:"blockchain_transaction_hash"`
	// Destination wallet address.
	DestinationWalletAddress string `json:"destination_wallet_address"`
	// Prior approved transactions.
	PriorApprovedTransactions *string `json:"prior_approved_transactions"`
}

// CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedPriorUndisputedNonFraudTransactions prior
// undisputed non-fraud transactions details. Present if and only if `reason`
// is `prior_undisputed_non_fraud_transactions`.
type CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedPriorUndisputedNonFraudTransactions struct {
	// Explanation of the prior undisputed non-fraud transactions provided by the
	// merchant.
	Explanation *string `json:"explanation"`
}

// CardDisputeVisaNetworkEventsMerchantPrearbitrationTimedOut A Card Dispute
// Merchant Pre-Arbitration Timed Out Visa Network Event object.
// This field will be present in the JSON response if and only if `category` is
// equal to `merchant_prearbitration_timed_out`. Contains the details specific
// to a
// merchant prearbitration timed out Visa Card Dispute Network Event, which
// represents that the user has timed out responding to the merchant's
// prearbitration request.
type CardDisputeVisaNetworkEventsMerchantPrearbitrationTimedOut struct {
}

// CardDisputeVisaNetworkEventsRepresented A Card Dispute Re-presented Visa
// Network Event object. This field will be
// present in the JSON response if and only if `category` is equal to
// `represented`. Contains the details specific to a re-presented Visa Card
// Dispute
// Network Event, which represents that the merchant has declined the user's
// chargeback and has re-presented the payment.
type CardDisputeVisaNetworkEventsRepresented struct {
	// Cardholder no longer disputes details. Present if and only if `reason` is
	// `cardholder_no_longer_disputes`.
	CardholderNoLongerDisputes *CardDisputeVisaNetworkEventsRepresentedCardholderNoLongerDisputes `json:"cardholder_no_longer_disputes"`
	// Credit or reversal processed details. Present if and only if `reason` is
	// `credit_or_reversal_processed`.
	CreditOrReversalProcessed *CardDisputeVisaNetworkEventsRepresentedCreditOrReversalProcessed `json:"credit_or_reversal_processed"`
	// Invalid dispute details. Present if and only if `reason` is
	// `invalid_dispute`.
	InvalidDispute *CardDisputeVisaNetworkEventsRepresentedInvalidDispute `json:"invalid_dispute"`
	// Non-fiat currency or non-fungible token as described details. Present if and
	// only if `reason` is `non_fiat_currency_or_non_fungible_token_as_described`.
	NonFiatCurrencyOrNonFungibleTokenAsDescribed *CardDisputeVisaNetworkEventsRepresentedNonFiatCurrencyOrNonFungibleTokenAsDescribed `json:"non_fiat_currency_or_non_fungible_token_as_described"`
	// Non-fiat currency or non-fungible token received details. Present if and
	// only if
	// `reason` is `non_fiat_currency_or_non_fungible_token_received`.
	NonFiatCurrencyOrNonFungibleTokenReceived *CardDisputeVisaNetworkEventsRepresentedNonFiatCurrencyOrNonFungibleTokenReceived `json:"non_fiat_currency_or_non_fungible_token_received"`
	// Proof of cash disbursement details. Present if and only if `reason` is
	// `proof_of_cash_disbursement`.
	ProofOfCashDisbursement *CardDisputeVisaNetworkEventsRepresentedProofOfCashDisbursement `json:"proof_of_cash_disbursement"`
	// The reason the merchant re-presented the dispute.
	Reason CardDisputeVisaNetworkEventsRepresentedReason `json:"reason"`
	// Reversal issued by merchant details. Present if and only if `reason` is
	// `reversal_issued`.
	ReversalIssued *CardDisputeVisaNetworkEventsRepresentedReversalIssued `json:"reversal_issued"`
}

// CardDisputeVisaNetworkEventsRepresentedCardholderNoLongerDisputes cardholder
// no longer disputes details. Present if and only if `reason` is
// `cardholder_no_longer_disputes`.
type CardDisputeVisaNetworkEventsRepresentedCardholderNoLongerDisputes struct {
	// Explanation for why the merchant believes the cardholder no longer disputes
	// the
	// transaction.
	Explanation *string `json:"explanation"`
}

// CardDisputeVisaNetworkEventsRepresentedCreditOrReversalProcessed credit or
// reversal processed details. Present if and only if `reason` is
// `credit_or_reversal_processed`.
type CardDisputeVisaNetworkEventsRepresentedCreditOrReversalProcessed struct {
	// The amount of the credit or reversal in the minor unit of its currency. For
	// dollars, for example, this is cents.
	Amount int64 `json:"amount"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the credit
	// or
	// reversal's currency.
	Currency string `json:"currency"`
	// Explanation for why the merchant believes the credit or reversal was
	// processed.
	Explanation *string `json:"explanation"`
	// The date the credit or reversal was processed.
	ProcessedAt time.Time `json:"processed_at"`
}

// CardDisputeVisaNetworkEventsRepresentedInvalidDispute invalid dispute
// details. Present if and only if `reason` is `invalid_dispute`.
type CardDisputeVisaNetworkEventsRepresentedInvalidDispute struct {
	// Explanation for why the dispute is considered invalid by the merchant.
	Explanation *string `json:"explanation"`
	// The reason a merchant considers the dispute invalid.
	Reason CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason `json:"reason"`
}

// CardDisputeVisaNetworkEventsRepresentedNonFiatCurrencyOrNonFungibleTokenAsDescribed non-fiat
// currency or non-fungible token as described details. Present if and
// only if `reason` is `non_fiat_currency_or_non_fungible_token_as_described`.
type CardDisputeVisaNetworkEventsRepresentedNonFiatCurrencyOrNonFungibleTokenAsDescribed struct {
}

// CardDisputeVisaNetworkEventsRepresentedNonFiatCurrencyOrNonFungibleTokenReceived non-fiat
// currency or non-fungible token received details. Present if and only if
// `reason` is `non_fiat_currency_or_non_fungible_token_received`.
type CardDisputeVisaNetworkEventsRepresentedNonFiatCurrencyOrNonFungibleTokenReceived struct {
	// Blockchain transaction hash.
	BlockchainTransactionHash string `json:"blockchain_transaction_hash"`
	// Destination wallet address.
	DestinationWalletAddress string `json:"destination_wallet_address"`
	// Prior approved transactions.
	PriorApprovedTransactions *string `json:"prior_approved_transactions"`
}

// CardDisputeVisaNetworkEventsRepresentedProofOfCashDisbursement proof of cash
// disbursement details. Present if and only if `reason` is
// `proof_of_cash_disbursement`.
type CardDisputeVisaNetworkEventsRepresentedProofOfCashDisbursement struct {
	// Explanation for why the merchant believes the evidence provides proof of
	// cash
	// disbursement.
	Explanation *string `json:"explanation"`
}

// CardDisputeVisaNetworkEventsRepresentedReversalIssued reversal issued by
// merchant details. Present if and only if `reason` is
// `reversal_issued`.
type CardDisputeVisaNetworkEventsRepresentedReversalIssued struct {
	// Explanation of the reversal issued by the merchant.
	Explanation *string `json:"explanation"`
}

// CardDisputeVisaNetworkEventsRepresentmentTimedOut A Card Dispute
// Re-presentment Timed Out Visa Network Event object. This field
// will be present in the JSON response if and only if `category` is equal to
// `representment_timed_out`. Contains the details specific to a re-presentment
// time-out Visa Card Dispute Network Event, which represents that the user did
// not
// respond to the re-presentment by the merchant within the time limit.
type CardDisputeVisaNetworkEventsRepresentmentTimedOut struct {
}

// CardDisputeVisaNetworkEventsUserPrearbitrationAccepted A Card Dispute User
// Pre-Arbitration Accepted Visa Network Event object. This
// field will be present in the JSON response if and only if `category` is
// equal to
// `user_prearbitration_accepted`. Contains the details specific to a user
// prearbitration accepted Visa Card Dispute Network Event, which represents
// that
// the merchant has accepted the user's prearbitration request in the user's
// favor.
type CardDisputeVisaNetworkEventsUserPrearbitrationAccepted struct {
}

// CardDisputeVisaNetworkEventsUserPrearbitrationDeclined A Card Dispute User
// Pre-Arbitration Declined Visa Network Event object. This
// field will be present in the JSON response if and only if `category` is
// equal to
// `user_prearbitration_declined`. Contains the details specific to a user
// prearbitration declined Visa Card Dispute Network Event, which represents
// that
// the merchant has declined the user's prearbitration request.
type CardDisputeVisaNetworkEventsUserPrearbitrationDeclined struct {
}

// CardDisputeVisaNetworkEventsUserPrearbitrationSubmitted A Card Dispute User
// Pre-Arbitration Submitted Visa Network Event object. This
// field will be present in the JSON response if and only if `category` is
// equal to
// `user_prearbitration_submitted`. Contains the details specific to a user
// prearbitration submitted Visa Card Dispute Network Event, which represents
// that
// the user's request for prearbitration has been submitted to the network.
type CardDisputeVisaNetworkEventsUserPrearbitrationSubmitted struct {
}

// CardDisputeVisaNetworkEventsUserPrearbitrationTimedOut A Card Dispute User
// Pre-Arbitration Timed Out Visa Network Event object. This
// field will be present in the JSON response if and only if `category` is
// equal to
// `user_prearbitration_timed_out`. Contains the details specific to a user
// prearbitration timed out Visa Card Dispute Network Event, which represents
// that
// the merchant has timed out responding to the user's prearbitration request.
type CardDisputeVisaNetworkEventsUserPrearbitrationTimedOut struct {
}

// CardDisputeVisaNetworkEventsUserWithdrawalSubmitted A Card Dispute User
// Withdrawal Submitted Visa Network Event object. This field
// will be present in the JSON response if and only if `category` is equal to
// `user_withdrawal_submitted`. Contains the details specific to a user
// withdrawal
// submitted Visa Card Dispute Network Event, which represents that the user's
// request to withdraw the dispute has been submitted to the network.
type CardDisputeVisaNetworkEventsUserWithdrawalSubmitted struct {
}

// CardDisputeVisaUserSubmission models an Increase API object.
type CardDisputeVisaUserSubmission struct {
	// The date and time at which the Visa Card Dispute User Submission was
	// reviewed
	// and accepted.
	AcceptedAt *time.Time `json:"accepted_at"`
	// The amount of the dispute if it is different from the amount of a prior user
	// submission or the disputed transaction.
	Amount *int64 `json:"amount"`
	// The files attached to the Visa Card Dispute User Submission.
	AttachmentFiles []CardDisputeVisaUserSubmissionsAttachmentFile `json:"attachment_files"`
	// The category of the user submission. We may add additional possible values
	// for
	// this enum over time; your application should be able to handle such
	// additions
	// gracefully.
	Category CardDisputeVisaUserSubmissionsCategory `json:"category"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Visa Card Dispute User Submission was created.
	CreatedAt time.Time `json:"created_at"`
	// The free-form explanation provided to Increase to provide more context for
	// the
	// user submission. This field is not sent directly to the card networks.
	Explanation *string `json:"explanation"`
	// The date and time at which Increase requested further information from the
	// user
	// for the Visa Card Dispute.
	FurtherInformationRequestedAt *time.Time `json:"further_information_requested_at"`
	// The reason for Increase requesting further information from the user for the
	// Visa Card Dispute.
	FurtherInformationRequestedReason *string `json:"further_information_requested_reason"`
	// The status of the Visa Card Dispute User Submission.
	Status CardDisputeVisaUserSubmissionsStatus `json:"status"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Visa Card Dispute User Submission was updated.
	UpdatedAt time.Time `json:"updated_at"`
	// A Visa Card Dispute Chargeback User Submission Chargeback Details object.
	// This
	// field will be present in the JSON response if and only if `category` is
	// equal to
	// `chargeback`. Contains the details specific to a Visa chargeback User
	// Submission
	// for a Card Dispute.
	Chargeback *CardDisputeVisaUserSubmissionsChargeback `json:"chargeback"`
	// A Visa Card Dispute Merchant Pre-Arbitration Decline User Submission object.
	// This field will be present in the JSON response if and only if `category` is
	// equal to `merchant_prearbitration_decline`. Contains the details specific to
	// a
	// merchant prearbitration decline Visa Card Dispute User Submission.
	MerchantPrearbitrationDecline *CardDisputeVisaUserSubmissionsMerchantPrearbitrationDecline `json:"merchant_prearbitration_decline"`
	// A Visa Card Dispute User-Initiated Pre-Arbitration User Submission object.
	// This
	// field will be present in the JSON response if and only if `category` is
	// equal to
	// `user_prearbitration`. Contains the details specific to a user-initiated
	// pre-arbitration Visa Card Dispute User Submission.
	UserPrearbitration *CardDisputeVisaUserSubmissionsUserPrearbitration `json:"user_prearbitration"`
}

// CardDisputeVisaUserSubmissionsAttachmentFile models an Increase API object.
type CardDisputeVisaUserSubmissionsAttachmentFile struct {
	// The ID of the file attached to the Card Dispute.
	FileID string `json:"file_id"`
}

// CardDisputeVisaUserSubmissionsChargeback A Visa Card Dispute Chargeback User
// Submission Chargeback Details object. This
// field will be present in the JSON response if and only if `category` is
// equal to
// `chargeback`. Contains the details specific to a Visa chargeback User
// Submission
// for a Card Dispute.
type CardDisputeVisaUserSubmissionsChargeback struct {
	// Authorization. Present if and only if `category` is `authorization`.
	Authorization *CardDisputeVisaUserSubmissionsChargebackAuthorization `json:"authorization"`
	// Category.
	Category CardDisputeVisaUserSubmissionsChargebackCategory `json:"category"`
	// Canceled merchandise. Present if and only if `category` is
	// `consumer_canceled_merchandise`.
	ConsumerCanceledMerchandise *CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandise `json:"consumer_canceled_merchandise"`
	// Canceled recurring transaction. Present if and only if `category` is
	// `consumer_canceled_recurring_transaction`.
	ConsumerCanceledRecurringTransaction *CardDisputeVisaUserSubmissionsChargebackConsumerCanceledRecurringTransaction `json:"consumer_canceled_recurring_transaction"`
	// Canceled services. Present if and only if `category` is
	// `consumer_canceled_services`.
	ConsumerCanceledServices *CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServices `json:"consumer_canceled_services"`
	// Counterfeit merchandise. Present if and only if `category` is
	// `consumer_counterfeit_merchandise`.
	ConsumerCounterfeitMerchandise *CardDisputeVisaUserSubmissionsChargebackConsumerCounterfeitMerchandise `json:"consumer_counterfeit_merchandise"`
	// Credit not processed. Present if and only if `category` is
	// `consumer_credit_not_processed`.
	ConsumerCreditNotProcessed *CardDisputeVisaUserSubmissionsChargebackConsumerCreditNotProcessed `json:"consumer_credit_not_processed"`
	// Damaged or defective merchandise. Present if and only if `category` is
	// `consumer_damaged_or_defective_merchandise`.
	ConsumerDamagedOrDefectiveMerchandise *CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandise `json:"consumer_damaged_or_defective_merchandise"`
	// Merchandise misrepresentation. Present if and only if `category` is
	// `consumer_merchandise_misrepresentation`.
	ConsumerMerchandiseMisrepresentation *CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentation `json:"consumer_merchandise_misrepresentation"`
	// Merchandise not as described. Present if and only if `category` is
	// `consumer_merchandise_not_as_described`.
	ConsumerMerchandiseNotAsDescribed *CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribed `json:"consumer_merchandise_not_as_described"`
	// Merchandise not received. Present if and only if `category` is
	// `consumer_merchandise_not_received`.
	ConsumerMerchandiseNotReceived *CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceived `json:"consumer_merchandise_not_received"`
	// Non-receipt of cash. Present if and only if `category` is
	// `consumer_non_receipt_of_cash`.
	ConsumerNonReceiptOfCash *CardDisputeVisaUserSubmissionsChargebackConsumerNonReceiptOfCash `json:"consumer_non_receipt_of_cash"`
	// Original Credit Transaction (OCT) not accepted. Present if and only if
	// `category` is `consumer_original_credit_transaction_not_accepted`.
	ConsumerOriginalCreditTransactionNotAccepted *CardDisputeVisaUserSubmissionsChargebackConsumerOriginalCreditTransactionNotAccepted `json:"consumer_original_credit_transaction_not_accepted"`
	// Merchandise quality issue. Present if and only if `category` is
	// `consumer_quality_merchandise`.
	ConsumerQualityMerchandise *CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandise `json:"consumer_quality_merchandise"`
	// Services quality issue. Present if and only if `category` is
	// `consumer_quality_services`.
	ConsumerQualityServices *CardDisputeVisaUserSubmissionsChargebackConsumerQualityServices `json:"consumer_quality_services"`
	// Services misrepresentation. Present if and only if `category` is
	// `consumer_services_misrepresentation`.
	ConsumerServicesMisrepresentation *CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentation `json:"consumer_services_misrepresentation"`
	// Services not as described. Present if and only if `category` is
	// `consumer_services_not_as_described`.
	ConsumerServicesNotAsDescribed *CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribed `json:"consumer_services_not_as_described"`
	// Services not received. Present if and only if `category` is
	// `consumer_services_not_received`.
	ConsumerServicesNotReceived *CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceived `json:"consumer_services_not_received"`
	// Fraud. Present if and only if `category` is `fraud`.
	Fraud *CardDisputeVisaUserSubmissionsChargebackFraud `json:"fraud"`
	// Processing error. Present if and only if `category` is `processing_error`.
	ProcessingError *CardDisputeVisaUserSubmissionsChargebackProcessingError `json:"processing_error"`
}

// CardDisputeVisaUserSubmissionsChargebackAuthorization authorization. Present
// if and only if `category` is `authorization`.
type CardDisputeVisaUserSubmissionsChargebackAuthorization struct {
	// Account status.
	AccountStatus CardDisputeVisaUserSubmissionsChargebackAuthorizationAccountStatus `json:"account_status"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandise canceled
// merchandise. Present if and only if `category` is
// `consumer_canceled_merchandise`.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandise struct {
	// Cardholder cancellation.
	CardholderCancellation *CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellation `json:"cardholder_cancellation"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Not returned. Present if and only if `return_outcome` is `not_returned`.
	NotReturned *CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseNotReturned `json:"not_returned"`
	// Purchase explanation.
	PurchaseExplanation string `json:"purchase_explanation"`
	// Received or expected at.
	ReceivedOrExpectedAt time.Time `json:"received_or_expected_at"`
	// Return attempted. Present if and only if `return_outcome` is
	// `return_attempted`.
	ReturnAttempted *CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttempted `json:"return_attempted"`
	// Return outcome.
	ReturnOutcome CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnOutcome `json:"return_outcome"`
	// Returned. Present if and only if `return_outcome` is `returned`.
	Returned *CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturned `json:"returned"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellation cardholder
// cancellation.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellation struct {
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Canceled prior to ship date.
	CanceledPriorToShipDate CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate `json:"canceled_prior_to_ship_date"`
	// Cancellation policy provided.
	CancellationPolicyProvided CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided `json:"cancellation_policy_provided"`
	// Reason.
	Reason string `json:"reason"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseNotReturned not
// returned. Present if and only if `return_outcome` is `not_returned`.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseNotReturned struct {
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttempted return
// attempted. Present if and only if `return_outcome` is `return_attempted`.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttempted struct {
	// Attempt explanation.
	AttemptExplanation string `json:"attempt_explanation"`
	// Attempt reason.
	AttemptReason CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason `json:"attempt_reason"`
	// Attempted at.
	AttemptedAt time.Time `json:"attempted_at"`
	// Merchandise disposition.
	MerchandiseDisposition string `json:"merchandise_disposition"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturned returned.
// Present if and only if `return_outcome` is `returned`.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturned struct {
	// Merchant received return at.
	MerchantReceivedReturnAt *time.Time `json:"merchant_received_return_at"`
	// Other explanation. Required if and only if the return method is `other`.
	OtherExplanation *string `json:"other_explanation"`
	// Return method.
	ReturnMethod CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethod `json:"return_method"`
	// Returned at.
	ReturnedAt time.Time `json:"returned_at"`
	// Tracking number.
	TrackingNumber *string `json:"tracking_number"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledRecurringTransaction canceled
// recurring transaction. Present if and only if `category` is
// `consumer_canceled_recurring_transaction`.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledRecurringTransaction struct {
	// Cancellation target.
	CancellationTarget CardDisputeVisaUserSubmissionsChargebackConsumerCanceledRecurringTransactionCancellationTarget `json:"cancellation_target"`
	// Merchant contact methods.
	MerchantContactMethods CardDisputeVisaUserSubmissionsChargebackConsumerCanceledRecurringTransactionMerchantContactMethods `json:"merchant_contact_methods"`
	// Other form of payment explanation.
	OtherFormOfPaymentExplanation *string `json:"other_form_of_payment_explanation"`
	// Transaction or account canceled at.
	TransactionOrAccountCanceledAt time.Time `json:"transaction_or_account_canceled_at"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledRecurringTransactionMerchantContactMethods merchant
// contact methods.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledRecurringTransactionMerchantContactMethods struct {
	// Application name.
	ApplicationName *string `json:"application_name"`
	// Call center phone number.
	CallCenterPhoneNumber *string `json:"call_center_phone_number"`
	// Email address.
	EmailAddress *string `json:"email_address"`
	// In person address.
	InPersonAddress *string `json:"in_person_address"`
	// Mailing address.
	MailingAddress *string `json:"mailing_address"`
	// Text phone number.
	TextPhoneNumber *string `json:"text_phone_number"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServices canceled
// services. Present if and only if `category` is
// `consumer_canceled_services`.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServices struct {
	// Cardholder cancellation.
	CardholderCancellation CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesCardholderCancellation `json:"cardholder_cancellation"`
	// Contracted at.
	ContractedAt time.Time `json:"contracted_at"`
	// Guaranteed reservation explanation. Present if and only if `service_type` is
	// `guaranteed_reservation`.
	GuaranteedReservation *CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesGuaranteedReservation `json:"guaranteed_reservation"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Other service type explanation. Present if and only if `service_type` is
	// `other`.
	Other *CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesOther `json:"other"`
	// Purchase explanation.
	PurchaseExplanation string `json:"purchase_explanation"`
	// Service type.
	ServiceType CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesServiceType `json:"service_type"`
	// Timeshare explanation. Present if and only if `service_type` is `timeshare`.
	Timeshare *CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesTimeshare `json:"timeshare"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesCardholderCancellation cardholder
// cancellation.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesCardholderCancellation struct {
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Cancellation policy provided.
	CancellationPolicyProvided CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided `json:"cancellation_policy_provided"`
	// Reason.
	Reason string `json:"reason"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesGuaranteedReservation guaranteed
// reservation explanation. Present if and only if `service_type` is
// `guaranteed_reservation`.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesGuaranteedReservation struct {
	// Explanation.
	Explanation CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesGuaranteedReservationExplanation `json:"explanation"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesOther other
// service type explanation. Present if and only if `service_type` is
// `other`.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesOther struct {
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesTimeshare timeshare
// explanation. Present if and only if `service_type` is `timeshare`.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesTimeshare struct {
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCounterfeitMerchandise counterfeit
// merchandise. Present if and only if `category` is
// `consumer_counterfeit_merchandise`.
type CardDisputeVisaUserSubmissionsChargebackConsumerCounterfeitMerchandise struct {
	// Counterfeit explanation.
	CounterfeitExplanation string `json:"counterfeit_explanation"`
	// Disposition explanation.
	DispositionExplanation string `json:"disposition_explanation"`
	// Order explanation.
	OrderExplanation string `json:"order_explanation"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCreditNotProcessed credit
// not processed. Present if and only if `category` is
// `consumer_credit_not_processed`.
type CardDisputeVisaUserSubmissionsChargebackConsumerCreditNotProcessed struct {
	// Canceled or returned at.
	CanceledOrReturnedAt *time.Time `json:"canceled_or_returned_at"`
	// Credit expected at.
	CreditExpectedAt *time.Time `json:"credit_expected_at"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandise damaged
// or defective merchandise. Present if and only if `category` is
// `consumer_damaged_or_defective_merchandise`.
type CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandise struct {
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Not returned. Present if and only if `return_outcome` is `not_returned`.
	NotReturned *CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseNotReturned `json:"not_returned"`
	// Order and issue explanation.
	OrderAndIssueExplanation string `json:"order_and_issue_explanation"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
	// Return attempted. Present if and only if `return_outcome` is
	// `return_attempted`.
	ReturnAttempted *CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttempted `json:"return_attempted"`
	// Return outcome.
	ReturnOutcome CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcome `json:"return_outcome"`
	// Returned. Present if and only if `return_outcome` is `returned`.
	Returned *CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturned `json:"returned"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseNotReturned not
// returned. Present if and only if `return_outcome` is `not_returned`.
type CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseNotReturned struct {
}

// CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttempted return
// attempted. Present if and only if `return_outcome` is `return_attempted`.
type CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttempted struct {
	// Attempt explanation.
	AttemptExplanation string `json:"attempt_explanation"`
	// Attempt reason.
	AttemptReason CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason `json:"attempt_reason"`
	// Attempted at.
	AttemptedAt time.Time `json:"attempted_at"`
	// Merchandise disposition.
	MerchandiseDisposition string `json:"merchandise_disposition"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturned returned.
// Present if and only if `return_outcome` is `returned`.
type CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturned struct {
	// Merchant received return at.
	MerchantReceivedReturnAt *time.Time `json:"merchant_received_return_at"`
	// Other explanation. Required if and only if the return method is `other`.
	OtherExplanation *string `json:"other_explanation"`
	// Return method.
	ReturnMethod CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod `json:"return_method"`
	// Returned at.
	ReturnedAt time.Time `json:"returned_at"`
	// Tracking number.
	TrackingNumber *string `json:"tracking_number"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentation merchandise
// misrepresentation. Present if and only if `category` is
// `consumer_merchandise_misrepresentation`.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentation struct {
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Misrepresentation explanation.
	MisrepresentationExplanation string `json:"misrepresentation_explanation"`
	// Not returned. Present if and only if `return_outcome` is `not_returned`.
	NotReturned *CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationNotReturned `json:"not_returned"`
	// Purchase explanation.
	PurchaseExplanation string `json:"purchase_explanation"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
	// Return attempted. Present if and only if `return_outcome` is
	// `return_attempted`.
	ReturnAttempted *CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttempted `json:"return_attempted"`
	// Return outcome.
	ReturnOutcome CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnOutcome `json:"return_outcome"`
	// Returned. Present if and only if `return_outcome` is `returned`.
	Returned *CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturned `json:"returned"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationNotReturned not
// returned. Present if and only if `return_outcome` is `not_returned`.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationNotReturned struct {
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttempted return
// attempted. Present if and only if `return_outcome` is `return_attempted`.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttempted struct {
	// Attempt explanation.
	AttemptExplanation string `json:"attempt_explanation"`
	// Attempt reason.
	AttemptReason CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason `json:"attempt_reason"`
	// Attempted at.
	AttemptedAt time.Time `json:"attempted_at"`
	// Merchandise disposition.
	MerchandiseDisposition string `json:"merchandise_disposition"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturned returned.
// Present if and only if `return_outcome` is `returned`.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturned struct {
	// Merchant received return at.
	MerchantReceivedReturnAt *time.Time `json:"merchant_received_return_at"`
	// Other explanation. Required if and only if the return method is `other`.
	OtherExplanation *string `json:"other_explanation"`
	// Return method.
	ReturnMethod CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod `json:"return_method"`
	// Returned at.
	ReturnedAt time.Time `json:"returned_at"`
	// Tracking number.
	TrackingNumber *string `json:"tracking_number"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribed merchandise
// not as described. Present if and only if `category` is
// `consumer_merchandise_not_as_described`.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribed struct {
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
	// Return attempted. Present if and only if `return_outcome` is
	// `return_attempted`.
	ReturnAttempted *CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttempted `json:"return_attempted"`
	// Return outcome.
	ReturnOutcome CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnOutcome `json:"return_outcome"`
	// Returned. Present if and only if `return_outcome` is `returned`.
	Returned *CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturned `json:"returned"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttempted return
// attempted. Present if and only if `return_outcome` is `return_attempted`.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttempted struct {
	// Attempt explanation.
	AttemptExplanation string `json:"attempt_explanation"`
	// Attempt reason.
	AttemptReason CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason `json:"attempt_reason"`
	// Attempted at.
	AttemptedAt time.Time `json:"attempted_at"`
	// Merchandise disposition.
	MerchandiseDisposition string `json:"merchandise_disposition"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturned returned.
// Present if and only if `return_outcome` is `returned`.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturned struct {
	// Merchant received return at.
	MerchantReceivedReturnAt *time.Time `json:"merchant_received_return_at"`
	// Other explanation. Required if and only if the return method is `other`.
	OtherExplanation *string `json:"other_explanation"`
	// Return method.
	ReturnMethod CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod `json:"return_method"`
	// Returned at.
	ReturnedAt time.Time `json:"returned_at"`
	// Tracking number.
	TrackingNumber *string `json:"tracking_number"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceived merchandise
// not received. Present if and only if `category` is
// `consumer_merchandise_not_received`.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceived struct {
	// Cancellation outcome.
	CancellationOutcome CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedCancellationOutcome `json:"cancellation_outcome"`
	// Cardholder cancellation prior to expected receipt. Present if and only if
	// `cancellation_outcome` is
	// `cardholder_cancellation_prior_to_expected_receipt`.
	CardholderCancellationPriorToExpectedReceipt *CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedCardholderCancellationPriorToExpectedReceipt `json:"cardholder_cancellation_prior_to_expected_receipt"`
	// Delayed. Present if and only if `delivery_issue` is `delayed`.
	Delayed *CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayed `json:"delayed"`
	// Delivered to wrong location. Present if and only if `delivery_issue` is
	// `delivered_to_wrong_location`.
	DeliveredToWrongLocation *CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDeliveredToWrongLocation `json:"delivered_to_wrong_location"`
	// Delivery issue.
	DeliveryIssue CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDeliveryIssue `json:"delivery_issue"`
	// Last expected receipt at.
	LastExpectedReceiptAt time.Time `json:"last_expected_receipt_at"`
	// Merchant cancellation. Present if and only if `cancellation_outcome` is
	// `merchant_cancellation`.
	MerchantCancellation *CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedMerchantCancellation `json:"merchant_cancellation"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// No cancellation. Present if and only if `cancellation_outcome` is
	// `no_cancellation`.
	NoCancellation *CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedNoCancellation `json:"no_cancellation"`
	// Purchase information and explanation.
	PurchaseInfoAndExplanation string `json:"purchase_info_and_explanation"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedCardholderCancellationPriorToExpectedReceipt cardholder
// cancellation prior to expected receipt. Present if and only if
// `cancellation_outcome` is
// `cardholder_cancellation_prior_to_expected_receipt`.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedCardholderCancellationPriorToExpectedReceipt struct {
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Reason.
	Reason *string `json:"reason"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayed delayed.
// Present if and only if `delivery_issue` is `delayed`.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayed struct {
	// Explanation.
	Explanation string `json:"explanation"`
	// Not returned. Present if and only if `return_outcome` is `not_returned`.
	NotReturned *CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedNotReturned `json:"not_returned"`
	// Return attempted. Present if and only if `return_outcome` is
	// `return_attempted`.
	ReturnAttempted *CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturnAttempted `json:"return_attempted"`
	// Return outcome.
	ReturnOutcome CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcome `json:"return_outcome"`
	// Returned. Present if and only if `return_outcome` is `returned`.
	Returned *CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturned `json:"returned"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedNotReturned not
// returned. Present if and only if `return_outcome` is `not_returned`.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedNotReturned struct {
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturnAttempted return
// attempted. Present if and only if `return_outcome` is `return_attempted`.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturnAttempted struct {
	// Attempted at.
	AttemptedAt time.Time `json:"attempted_at"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturned returned.
// Present if and only if `return_outcome` is `returned`.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturned struct {
	// Merchant received return at.
	MerchantReceivedReturnAt time.Time `json:"merchant_received_return_at"`
	// Returned at.
	ReturnedAt time.Time `json:"returned_at"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDeliveredToWrongLocation delivered
// to wrong location. Present if and only if `delivery_issue` is
// `delivered_to_wrong_location`.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDeliveredToWrongLocation struct {
	// Agreed location.
	AgreedLocation string `json:"agreed_location"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedMerchantCancellation merchant
// cancellation. Present if and only if `cancellation_outcome` is
// `merchant_cancellation`.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedMerchantCancellation struct {
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedNoCancellation no
// cancellation. Present if and only if `cancellation_outcome` is
// `no_cancellation`.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedNoCancellation struct {
}

// CardDisputeVisaUserSubmissionsChargebackConsumerNonReceiptOfCash non-receipt
// of cash. Present if and only if `category` is
// `consumer_non_receipt_of_cash`.
type CardDisputeVisaUserSubmissionsChargebackConsumerNonReceiptOfCash struct {
}

// CardDisputeVisaUserSubmissionsChargebackConsumerOriginalCreditTransactionNotAccepted original
// Credit Transaction (OCT) not accepted. Present if and only if
// `category` is `consumer_original_credit_transaction_not_accepted`.
type CardDisputeVisaUserSubmissionsChargebackConsumerOriginalCreditTransactionNotAccepted struct {
	// Explanation.
	Explanation string `json:"explanation"`
	// Reason.
	Reason CardDisputeVisaUserSubmissionsChargebackConsumerOriginalCreditTransactionNotAcceptedReason `json:"reason"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandise merchandise
// quality issue. Present if and only if `category` is
// `consumer_quality_merchandise`.
type CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandise struct {
	// Expected at.
	ExpectedAt time.Time `json:"expected_at"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Not returned. Present if and only if `return_outcome` is `not_returned`.
	NotReturned *CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseNotReturned `json:"not_returned"`
	// Ongoing negotiations. Exclude if there is no evidence of ongoing
	// negotiations.
	OngoingNegotiations *CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseOngoingNegotiations `json:"ongoing_negotiations"`
	// Purchase information and quality issue.
	PurchaseInfoAndQualityIssue string `json:"purchase_info_and_quality_issue"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
	// Return attempted. Present if and only if `return_outcome` is
	// `return_attempted`.
	ReturnAttempted *CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttempted `json:"return_attempted"`
	// Return outcome.
	ReturnOutcome CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnOutcome `json:"return_outcome"`
	// Returned. Present if and only if `return_outcome` is `returned`.
	Returned *CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturned `json:"returned"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseNotReturned not
// returned. Present if and only if `return_outcome` is `not_returned`.
type CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseNotReturned struct {
}

// CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseOngoingNegotiations ongoing
// negotiations. Exclude if there is no evidence of ongoing negotiations.
type CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseOngoingNegotiations struct {
	// Explanation of the previous ongoing negotiations between the cardholder and
	// merchant.
	Explanation string `json:"explanation"`
	// Date the cardholder first notified the issuer of the dispute.
	IssuerFirstNotifiedAt time.Time `json:"issuer_first_notified_at"`
	// Started at.
	StartedAt time.Time `json:"started_at"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttempted return
// attempted. Present if and only if `return_outcome` is `return_attempted`.
type CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttempted struct {
	// Attempt explanation.
	AttemptExplanation string `json:"attempt_explanation"`
	// Attempt reason.
	AttemptReason CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason `json:"attempt_reason"`
	// Attempted at.
	AttemptedAt time.Time `json:"attempted_at"`
	// Merchandise disposition.
	MerchandiseDisposition string `json:"merchandise_disposition"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturned returned.
// Present if and only if `return_outcome` is `returned`.
type CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturned struct {
	// Merchant received return at.
	MerchantReceivedReturnAt *time.Time `json:"merchant_received_return_at"`
	// Other explanation. Required if and only if the return method is `other`.
	OtherExplanation *string `json:"other_explanation"`
	// Return method.
	ReturnMethod CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethod `json:"return_method"`
	// Returned at.
	ReturnedAt time.Time `json:"returned_at"`
	// Tracking number.
	TrackingNumber *string `json:"tracking_number"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerQualityServices services
// quality issue. Present if and only if `category` is
// `consumer_quality_services`.
type CardDisputeVisaUserSubmissionsChargebackConsumerQualityServices struct {
	// Cardholder cancellation.
	CardholderCancellation CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderCancellation `json:"cardholder_cancellation"`
	// Cardholder paid to have work redone.
	CardholderPaidToHaveWorkRedone *CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedone `json:"cardholder_paid_to_have_work_redone"`
	// Non-fiat currency or non-fungible token related and not matching
	// description.
	NonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription `json:"non_fiat_currency_or_non_fungible_token_related_and_not_matching_description"`
	// Ongoing negotiations. Exclude if there is no evidence of ongoing
	// negotiations.
	OngoingNegotiations *CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesOngoingNegotiations `json:"ongoing_negotiations"`
	// Purchase information and quality issue.
	PurchaseInfoAndQualityIssue string `json:"purchase_info_and_quality_issue"`
	// Whether the dispute is related to the quality of food from an eating place
	// or
	// restaurant. Must be provided when Merchant Category Code (MCC) is 5812, 5813
	// or 5814.
	RestaurantFoodRelated *CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesRestaurantFoodRelated `json:"restaurant_food_related"`
	// Services received at.
	ServicesReceivedAt time.Time `json:"services_received_at"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderCancellation cardholder
// cancellation.
type CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderCancellation struct {
	// Accepted by merchant.
	AcceptedByMerchant CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchant `json:"accepted_by_merchant"`
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Reason.
	Reason string `json:"reason"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesOngoingNegotiations ongoing
// negotiations. Exclude if there is no evidence of ongoing negotiations.
type CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesOngoingNegotiations struct {
	// Explanation of the previous ongoing negotiations between the cardholder and
	// merchant.
	Explanation string `json:"explanation"`
	// Date the cardholder first notified the issuer of the dispute.
	IssuerFirstNotifiedAt time.Time `json:"issuer_first_notified_at"`
	// Started at.
	StartedAt time.Time `json:"started_at"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentation services
// misrepresentation. Present if and only if `category` is
// `consumer_services_misrepresentation`.
type CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentation struct {
	// Cardholder cancellation.
	CardholderCancellation CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationCardholderCancellation `json:"cardholder_cancellation"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Misrepresentation explanation.
	MisrepresentationExplanation string `json:"misrepresentation_explanation"`
	// Purchase explanation.
	PurchaseExplanation string `json:"purchase_explanation"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationCardholderCancellation cardholder
// cancellation.
type CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationCardholderCancellation struct {
	// Accepted by merchant.
	AcceptedByMerchant CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant `json:"accepted_by_merchant"`
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Reason.
	Reason string `json:"reason"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribed services
// not as described. Present if and only if `category` is
// `consumer_services_not_as_described`.
type CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribed struct {
	// Cardholder cancellation.
	CardholderCancellation CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedCardholderCancellation `json:"cardholder_cancellation"`
	// Explanation of what was ordered and was not as described.
	Explanation string `json:"explanation"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedCardholderCancellation cardholder
// cancellation.
type CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedCardholderCancellation struct {
	// Accepted by merchant.
	AcceptedByMerchant CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant `json:"accepted_by_merchant"`
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Reason.
	Reason string `json:"reason"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceived services
// not received. Present if and only if `category` is
// `consumer_services_not_received`.
type CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceived struct {
	// Cancellation outcome.
	CancellationOutcome CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedCancellationOutcome `json:"cancellation_outcome"`
	// Cardholder cancellation prior to expected receipt. Present if and only if
	// `cancellation_outcome` is
	// `cardholder_cancellation_prior_to_expected_receipt`.
	CardholderCancellationPriorToExpectedReceipt *CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedCardholderCancellationPriorToExpectedReceipt `json:"cardholder_cancellation_prior_to_expected_receipt"`
	// Last expected receipt at.
	LastExpectedReceiptAt time.Time `json:"last_expected_receipt_at"`
	// Merchant cancellation. Present if and only if `cancellation_outcome` is
	// `merchant_cancellation`.
	MerchantCancellation *CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedMerchantCancellation `json:"merchant_cancellation"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// No cancellation. Present if and only if `cancellation_outcome` is
	// `no_cancellation`.
	NoCancellation *CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedNoCancellation `json:"no_cancellation"`
	// Purchase information and explanation.
	PurchaseInfoAndExplanation string `json:"purchase_info_and_explanation"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedCardholderCancellationPriorToExpectedReceipt cardholder
// cancellation prior to expected receipt. Present if and only if
// `cancellation_outcome` is
// `cardholder_cancellation_prior_to_expected_receipt`.
type CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedCardholderCancellationPriorToExpectedReceipt struct {
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Reason.
	Reason *string `json:"reason"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedMerchantCancellation merchant
// cancellation. Present if and only if `cancellation_outcome` is
// `merchant_cancellation`.
type CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedMerchantCancellation struct {
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
}

// CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedNoCancellation no
// cancellation. Present if and only if `cancellation_outcome` is
// `no_cancellation`.
type CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedNoCancellation struct {
}

// CardDisputeVisaUserSubmissionsChargebackFraud fraud. Present if and only if
// `category` is `fraud`.
type CardDisputeVisaUserSubmissionsChargebackFraud struct {
	// Fraud type.
	FraudType CardDisputeVisaUserSubmissionsChargebackFraudFraudType `json:"fraud_type"`
}

// CardDisputeVisaUserSubmissionsChargebackProcessingError processing error.
// Present if and only if `category` is `processing_error`.
type CardDisputeVisaUserSubmissionsChargebackProcessingError struct {
	// Duplicate transaction. Present if and only if `error_reason` is
	// `duplicate_transaction`.
	DuplicateTransaction *CardDisputeVisaUserSubmissionsChargebackProcessingErrorDuplicateTransaction `json:"duplicate_transaction"`
	// Error reason.
	ErrorReason CardDisputeVisaUserSubmissionsChargebackProcessingErrorErrorReason `json:"error_reason"`
	// Incorrect amount. Present if and only if `error_reason` is
	// `incorrect_amount`.
	IncorrectAmount *CardDisputeVisaUserSubmissionsChargebackProcessingErrorIncorrectAmount `json:"incorrect_amount"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeVisaUserSubmissionsChargebackProcessingErrorMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Paid by other means. Present if and only if `error_reason` is
	// `paid_by_other_means`.
	PaidByOtherMeans *CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeans `json:"paid_by_other_means"`
}

// CardDisputeVisaUserSubmissionsChargebackProcessingErrorDuplicateTransaction duplicate
// transaction. Present if and only if `error_reason` is
// `duplicate_transaction`.
type CardDisputeVisaUserSubmissionsChargebackProcessingErrorDuplicateTransaction struct {
	// Other transaction ID.
	OtherTransactionID string `json:"other_transaction_id"`
}

// CardDisputeVisaUserSubmissionsChargebackProcessingErrorIncorrectAmount incorrect
// amount. Present if and only if `error_reason` is `incorrect_amount`.
type CardDisputeVisaUserSubmissionsChargebackProcessingErrorIncorrectAmount struct {
	// Expected amount.
	ExpectedAmount int64 `json:"expected_amount"`
}

// CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeans paid
// by other means. Present if and only if `error_reason` is
// `paid_by_other_means`.
type CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeans struct {
	// Other form of payment evidence.
	OtherFormOfPaymentEvidence CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence `json:"other_form_of_payment_evidence"`
	// Other transaction ID.
	OtherTransactionID *string `json:"other_transaction_id"`
}

// CardDisputeVisaUserSubmissionsMerchantPrearbitrationDecline A Visa Card
// Dispute Merchant Pre-Arbitration Decline User Submission object.
// This field will be present in the JSON response if and only if `category` is
// equal to `merchant_prearbitration_decline`. Contains the details specific to
// a
// merchant prearbitration decline Visa Card Dispute User Submission.
type CardDisputeVisaUserSubmissionsMerchantPrearbitrationDecline struct {
	// The reason the user declined the merchant's request for pre-arbitration in
	// their
	// favor.
	Reason string `json:"reason"`
}

// CardDisputeVisaUserSubmissionsUserPrearbitration A Visa Card Dispute
// User-Initiated Pre-Arbitration User Submission object. This
// field will be present in the JSON response if and only if `category` is
// equal to
// `user_prearbitration`. Contains the details specific to a user-initiated
// pre-arbitration Visa Card Dispute User Submission.
type CardDisputeVisaUserSubmissionsUserPrearbitration struct {
	// Category change details for the pre-arbitration request, if requested.
	CategoryChange *CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChange `json:"category_change"`
	// The reason for the pre-arbitration request.
	Reason string `json:"reason"`
}

// CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChange category
// change details for the pre-arbitration request, if requested.
type CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChange struct {
	// The category the dispute is being changed to.
	Category CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory `json:"category"`
	// The reason for the pre-arbitration request.
	Reason string `json:"reason"`
}

// CardDisputeWin if the Card Dispute's status is `won`, this will contain
// details of the won
// dispute.
type CardDisputeWin struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Card Dispute was won.
	WonAt time.Time `json:"won_at"`
}

// CardDisputeWithdrawal if the Card Dispute has been withdrawn, this will
// contain details of the
// withdrawal.
type CardDisputeWithdrawal struct {
	// The explanation for the withdrawal of the Card Dispute.
	Explanation *string `json:"explanation"`
}

// CardDisputeCreateParams models an Increase API object.
type CardDisputeCreateParams struct {
	// The Transaction you wish to dispute. This Transaction must have a
	// `source_type`
	// of `card_settlement`.
	DisputedTransactionID string `json:"disputed_transaction_id"`
	// The network of the disputed transaction. Details specific to the network are
	// required under the sub-object with the same identifier as the network.
	Network CardDisputeCreateParamsNetwork `json:"network"`
	// The monetary amount of the part of the transaction that is being disputed.
	// This
	// is optional and will default to the full amount of the transaction if not
	// provided. If provided, the amount must be less than or equal to the amount
	// of
	// the transaction.
	Amount *int64 `json:"amount,omitempty"`
	// The files to be attached to the initial dispute submission.
	AttachmentFiles []CardDisputeCreateParamsAttachmentFile `json:"attachment_files,omitempty"`
	// The free-form explanation provided to Increase to provide more context for
	// the
	// user submission. This field is not sent directly to the card networks.
	Explanation *string `json:"explanation,omitempty"`
	// The Visa-specific parameters for the dispute. Required if and only if
	// `network`
	// is `visa`.
	Visa *CardDisputeCreateParamsVisa `json:"visa,omitempty"`
}

// CardDisputeCreateParamsAttachmentFile models an Increase API object.
type CardDisputeCreateParamsAttachmentFile struct {
	// The ID of the file to be attached. The file must have a `purpose` of
	// `card_dispute_attachment`.
	FileID string `json:"file_id"`
}

// CardDisputeCreateParamsVisa the Visa-specific parameters for the dispute.
// Required if and only if `network`
// is `visa`.
type CardDisputeCreateParamsVisa struct {
	// Category.
	Category CardDisputeCreateParamsVisaCategory `json:"category"`
	// Authorization. Required if and only if `category` is `authorization`.
	Authorization *CardDisputeCreateParamsVisaAuthorization `json:"authorization,omitempty"`
	// Canceled merchandise. Required if and only if `category` is
	// `consumer_canceled_merchandise`.
	ConsumerCanceledMerchandise *CardDisputeCreateParamsVisaConsumerCanceledMerchandise `json:"consumer_canceled_merchandise,omitempty"`
	// Canceled recurring transaction. Required if and only if `category` is
	// `consumer_canceled_recurring_transaction`.
	ConsumerCanceledRecurringTransaction *CardDisputeCreateParamsVisaConsumerCanceledRecurringTransaction `json:"consumer_canceled_recurring_transaction,omitempty"`
	// Canceled services. Required if and only if `category` is
	// `consumer_canceled_services`.
	ConsumerCanceledServices *CardDisputeCreateParamsVisaConsumerCanceledServices `json:"consumer_canceled_services,omitempty"`
	// Counterfeit merchandise. Required if and only if `category` is
	// `consumer_counterfeit_merchandise`.
	ConsumerCounterfeitMerchandise *CardDisputeCreateParamsVisaConsumerCounterfeitMerchandise `json:"consumer_counterfeit_merchandise,omitempty"`
	// Credit not processed. Required if and only if `category` is
	// `consumer_credit_not_processed`.
	ConsumerCreditNotProcessed *CardDisputeCreateParamsVisaConsumerCreditNotProcessed `json:"consumer_credit_not_processed,omitempty"`
	// Damaged or defective merchandise. Required if and only if `category` is
	// `consumer_damaged_or_defective_merchandise`.
	ConsumerDamagedOrDefectiveMerchandise *CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandise `json:"consumer_damaged_or_defective_merchandise,omitempty"`
	// Merchandise misrepresentation. Required if and only if `category` is
	// `consumer_merchandise_misrepresentation`.
	ConsumerMerchandiseMisrepresentation *CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentation `json:"consumer_merchandise_misrepresentation,omitempty"`
	// Merchandise not as described. Required if and only if `category` is
	// `consumer_merchandise_not_as_described`.
	ConsumerMerchandiseNotAsDescribed *CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribed `json:"consumer_merchandise_not_as_described,omitempty"`
	// Merchandise not received. Required if and only if `category` is
	// `consumer_merchandise_not_received`.
	ConsumerMerchandiseNotReceived *CardDisputeCreateParamsVisaConsumerMerchandiseNotReceived `json:"consumer_merchandise_not_received,omitempty"`
	// Non-receipt of cash. Required if and only if `category` is
	// `consumer_non_receipt_of_cash`.
	ConsumerNonReceiptOfCash *CardDisputeCreateParamsVisaConsumerNonReceiptOfCash `json:"consumer_non_receipt_of_cash,omitempty"`
	// Original Credit Transaction (OCT) not accepted. Required if and only if
	// `category` is `consumer_original_credit_transaction_not_accepted`.
	ConsumerOriginalCreditTransactionNotAccepted *CardDisputeCreateParamsVisaConsumerOriginalCreditTransactionNotAccepted `json:"consumer_original_credit_transaction_not_accepted,omitempty"`
	// Merchandise quality issue. Required if and only if `category` is
	// `consumer_quality_merchandise`.
	ConsumerQualityMerchandise *CardDisputeCreateParamsVisaConsumerQualityMerchandise `json:"consumer_quality_merchandise,omitempty"`
	// Services quality issue. Required if and only if `category` is
	// `consumer_quality_services`.
	ConsumerQualityServices *CardDisputeCreateParamsVisaConsumerQualityServices `json:"consumer_quality_services,omitempty"`
	// Services misrepresentation. Required if and only if `category` is
	// `consumer_services_misrepresentation`.
	ConsumerServicesMisrepresentation *CardDisputeCreateParamsVisaConsumerServicesMisrepresentation `json:"consumer_services_misrepresentation,omitempty"`
	// Services not as described. Required if and only if `category` is
	// `consumer_services_not_as_described`.
	ConsumerServicesNotAsDescribed *CardDisputeCreateParamsVisaConsumerServicesNotAsDescribed `json:"consumer_services_not_as_described,omitempty"`
	// Services not received. Required if and only if `category` is
	// `consumer_services_not_received`.
	ConsumerServicesNotReceived *CardDisputeCreateParamsVisaConsumerServicesNotReceived `json:"consumer_services_not_received,omitempty"`
	// Fraud. Required if and only if `category` is `fraud`.
	Fraud *CardDisputeCreateParamsVisaFraud `json:"fraud,omitempty"`
	// Processing error. Required if and only if `category` is `processing_error`.
	ProcessingError *CardDisputeCreateParamsVisaProcessingError `json:"processing_error,omitempty"`
}

// CardDisputeCreateParamsVisaAuthorization authorization. Required if and only
// if `category` is `authorization`.
type CardDisputeCreateParamsVisaAuthorization struct {
	// Account status.
	AccountStatus CardDisputeCreateParamsVisaAuthorizationAccountStatus `json:"account_status"`
}

// CardDisputeCreateParamsVisaConsumerCanceledMerchandise canceled merchandise.
// Required if and only if `category` is
// `consumer_canceled_merchandise`.
type CardDisputeCreateParamsVisaConsumerCanceledMerchandise struct {
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeCreateParamsVisaConsumerCanceledMerchandiseMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Purchase explanation.
	PurchaseExplanation string `json:"purchase_explanation"`
	// Received or expected at.
	ReceivedOrExpectedAt time.Time `json:"received_or_expected_at"`
	// Return outcome.
	ReturnOutcome CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnOutcome `json:"return_outcome"`
	// Cardholder cancellation.
	CardholderCancellation *CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellation `json:"cardholder_cancellation,omitempty"`
	// Not returned. Required if and only if `return_outcome` is `not_returned`.
	NotReturned *CardDisputeCreateParamsVisaConsumerCanceledMerchandiseNotReturned `json:"not_returned,omitempty"`
	// Return attempted. Required if and only if `return_outcome` is
	// `return_attempted`.
	ReturnAttempted *CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttempted `json:"return_attempted,omitempty"`
	// Returned. Required if and only if `return_outcome` is `returned`.
	Returned *CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturned `json:"returned,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellation cardholder
// cancellation.
type CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellation struct {
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Canceled prior to ship date.
	CanceledPriorToShipDate CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate `json:"canceled_prior_to_ship_date"`
	// Cancellation policy provided.
	CancellationPolicyProvided CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided `json:"cancellation_policy_provided"`
	// Reason.
	Reason string `json:"reason"`
}

// CardDisputeCreateParamsVisaConsumerCanceledMerchandiseNotReturned not
// returned. Required if and only if `return_outcome` is `not_returned`.
type CardDisputeCreateParamsVisaConsumerCanceledMerchandiseNotReturned struct {
}

// CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttempted return
// attempted. Required if and only if `return_outcome` is
// `return_attempted`.
type CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttempted struct {
	// Attempt explanation.
	AttemptExplanation string `json:"attempt_explanation"`
	// Attempt reason.
	AttemptReason CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReason `json:"attempt_reason"`
	// Attempted at.
	AttemptedAt time.Time `json:"attempted_at"`
	// Merchandise disposition.
	MerchandiseDisposition string `json:"merchandise_disposition"`
}

// CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturned returned.
// Required if and only if `return_outcome` is `returned`.
type CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturned struct {
	// Return method.
	ReturnMethod CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethod `json:"return_method"`
	// Returned at.
	ReturnedAt time.Time `json:"returned_at"`
	// Merchant received return at.
	MerchantReceivedReturnAt *time.Time `json:"merchant_received_return_at,omitempty"`
	// Other explanation. Required if and only if the return method is `other`.
	OtherExplanation *string `json:"other_explanation,omitempty"`
	// Tracking number.
	TrackingNumber *string `json:"tracking_number,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerCanceledRecurringTransaction canceled
// recurring transaction. Required if and only if `category` is
// `consumer_canceled_recurring_transaction`.
type CardDisputeCreateParamsVisaConsumerCanceledRecurringTransaction struct {
	// Cancellation target.
	CancellationTarget CardDisputeCreateParamsVisaConsumerCanceledRecurringTransactionCancellationTarget `json:"cancellation_target"`
	// Merchant contact methods.
	MerchantContactMethods CardDisputeCreateParamsVisaConsumerCanceledRecurringTransactionMerchantContactMethods `json:"merchant_contact_methods"`
	// Transaction or account canceled at.
	TransactionOrAccountCanceledAt time.Time `json:"transaction_or_account_canceled_at"`
	// Other form of payment explanation.
	OtherFormOfPaymentExplanation *string `json:"other_form_of_payment_explanation,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerCanceledRecurringTransactionMerchantContactMethods merchant
// contact methods.
type CardDisputeCreateParamsVisaConsumerCanceledRecurringTransactionMerchantContactMethods struct {
	// Application name.
	ApplicationName *string `json:"application_name,omitempty"`
	// Call center phone number.
	CallCenterPhoneNumber *string `json:"call_center_phone_number,omitempty"`
	// Email address.
	EmailAddress *string `json:"email_address,omitempty"`
	// In person address.
	InPersonAddress *string `json:"in_person_address,omitempty"`
	// Mailing address.
	MailingAddress *string `json:"mailing_address,omitempty"`
	// Text phone number.
	TextPhoneNumber *string `json:"text_phone_number,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerCanceledServices canceled services.
// Required if and only if `category` is
// `consumer_canceled_services`.
type CardDisputeCreateParamsVisaConsumerCanceledServices struct {
	// Cardholder cancellation.
	CardholderCancellation CardDisputeCreateParamsVisaConsumerCanceledServicesCardholderCancellation `json:"cardholder_cancellation"`
	// Contracted at.
	ContractedAt time.Time `json:"contracted_at"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeCreateParamsVisaConsumerCanceledServicesMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Purchase explanation.
	PurchaseExplanation string `json:"purchase_explanation"`
	// Service type.
	ServiceType CardDisputeCreateParamsVisaConsumerCanceledServicesServiceType `json:"service_type"`
	// Guaranteed reservation explanation. Required if and only if `service_type`
	// is
	// `guaranteed_reservation`.
	GuaranteedReservation *CardDisputeCreateParamsVisaConsumerCanceledServicesGuaranteedReservation `json:"guaranteed_reservation,omitempty"`
	// Other service type explanation. Required if and only if `service_type` is
	// `other`.
	Other *CardDisputeCreateParamsVisaConsumerCanceledServicesOther `json:"other,omitempty"`
	// Timeshare explanation. Required if and only if `service_type` is
	// `timeshare`.
	Timeshare *CardDisputeCreateParamsVisaConsumerCanceledServicesTimeshare `json:"timeshare,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerCanceledServicesCardholderCancellation cardholder
// cancellation.
type CardDisputeCreateParamsVisaConsumerCanceledServicesCardholderCancellation struct {
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Cancellation policy provided.
	CancellationPolicyProvided CardDisputeCreateParamsVisaConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided `json:"cancellation_policy_provided"`
	// Reason.
	Reason string `json:"reason"`
}

// CardDisputeCreateParamsVisaConsumerCanceledServicesGuaranteedReservation guaranteed
// reservation explanation. Required if and only if `service_type` is
// `guaranteed_reservation`.
type CardDisputeCreateParamsVisaConsumerCanceledServicesGuaranteedReservation struct {
	// Explanation.
	Explanation CardDisputeCreateParamsVisaConsumerCanceledServicesGuaranteedReservationExplanation `json:"explanation"`
}

// CardDisputeCreateParamsVisaConsumerCanceledServicesOther other service type
// explanation. Required if and only if `service_type` is
// `other`.
type CardDisputeCreateParamsVisaConsumerCanceledServicesOther struct {
}

// CardDisputeCreateParamsVisaConsumerCanceledServicesTimeshare timeshare
// explanation. Required if and only if `service_type` is `timeshare`.
type CardDisputeCreateParamsVisaConsumerCanceledServicesTimeshare struct {
}

// CardDisputeCreateParamsVisaConsumerCounterfeitMerchandise counterfeit
// merchandise. Required if and only if `category` is
// `consumer_counterfeit_merchandise`.
type CardDisputeCreateParamsVisaConsumerCounterfeitMerchandise struct {
	// Counterfeit explanation.
	CounterfeitExplanation string `json:"counterfeit_explanation"`
	// Disposition explanation.
	DispositionExplanation string `json:"disposition_explanation"`
	// Order explanation.
	OrderExplanation string `json:"order_explanation"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
}

// CardDisputeCreateParamsVisaConsumerCreditNotProcessed credit not processed.
// Required if and only if `category` is
// `consumer_credit_not_processed`.
type CardDisputeCreateParamsVisaConsumerCreditNotProcessed struct {
	// Canceled or returned at.
	CanceledOrReturnedAt *time.Time `json:"canceled_or_returned_at,omitempty"`
	// Credit expected at.
	CreditExpectedAt *time.Time `json:"credit_expected_at,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandise damaged or
// defective merchandise. Required if and only if `category` is
// `consumer_damaged_or_defective_merchandise`.
type CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandise struct {
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Order and issue explanation.
	OrderAndIssueExplanation string `json:"order_and_issue_explanation"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
	// Return outcome.
	ReturnOutcome CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnOutcome `json:"return_outcome"`
	// Not returned. Required if and only if `return_outcome` is `not_returned`.
	NotReturned *CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseNotReturned `json:"not_returned,omitempty"`
	// Return attempted. Required if and only if `return_outcome` is
	// `return_attempted`.
	ReturnAttempted *CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttempted `json:"return_attempted,omitempty"`
	// Returned. Required if and only if `return_outcome` is `returned`.
	Returned *CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturned `json:"returned,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseNotReturned not
// returned. Required if and only if `return_outcome` is `not_returned`.
type CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseNotReturned struct {
}

// CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttempted return
// attempted. Required if and only if `return_outcome` is
// `return_attempted`.
type CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttempted struct {
	// Attempt explanation.
	AttemptExplanation string `json:"attempt_explanation"`
	// Attempt reason.
	AttemptReason CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason `json:"attempt_reason"`
	// Attempted at.
	AttemptedAt time.Time `json:"attempted_at"`
	// Merchandise disposition.
	MerchandiseDisposition string `json:"merchandise_disposition"`
}

// CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturned returned.
// Required if and only if `return_outcome` is `returned`.
type CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturned struct {
	// Return method.
	ReturnMethod CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod `json:"return_method"`
	// Returned at.
	ReturnedAt time.Time `json:"returned_at"`
	// Merchant received return at.
	MerchantReceivedReturnAt *time.Time `json:"merchant_received_return_at,omitempty"`
	// Other explanation. Required if and only if the return method is `other`.
	OtherExplanation *string `json:"other_explanation,omitempty"`
	// Tracking number.
	TrackingNumber *string `json:"tracking_number,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentation merchandise
// misrepresentation. Required if and only if `category` is
// `consumer_merchandise_misrepresentation`.
type CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentation struct {
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Misrepresentation explanation.
	MisrepresentationExplanation string `json:"misrepresentation_explanation"`
	// Purchase explanation.
	PurchaseExplanation string `json:"purchase_explanation"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
	// Return outcome.
	ReturnOutcome CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnOutcome `json:"return_outcome"`
	// Not returned. Required if and only if `return_outcome` is `not_returned`.
	NotReturned *CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationNotReturned `json:"not_returned,omitempty"`
	// Return attempted. Required if and only if `return_outcome` is
	// `return_attempted`.
	ReturnAttempted *CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttempted `json:"return_attempted,omitempty"`
	// Returned. Required if and only if `return_outcome` is `returned`.
	Returned *CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturned `json:"returned,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationNotReturned not
// returned. Required if and only if `return_outcome` is `not_returned`.
type CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationNotReturned struct {
}

// CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttempted return
// attempted. Required if and only if `return_outcome` is
// `return_attempted`.
type CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttempted struct {
	// Attempt explanation.
	AttemptExplanation string `json:"attempt_explanation"`
	// Attempt reason.
	AttemptReason CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason `json:"attempt_reason"`
	// Attempted at.
	AttemptedAt time.Time `json:"attempted_at"`
	// Merchandise disposition.
	MerchandiseDisposition string `json:"merchandise_disposition"`
}

// CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturned returned.
// Required if and only if `return_outcome` is `returned`.
type CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturned struct {
	// Return method.
	ReturnMethod CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethod `json:"return_method"`
	// Returned at.
	ReturnedAt time.Time `json:"returned_at"`
	// Merchant received return at.
	MerchantReceivedReturnAt *time.Time `json:"merchant_received_return_at,omitempty"`
	// Other explanation. Required if and only if the return method is `other`.
	OtherExplanation *string `json:"other_explanation,omitempty"`
	// Tracking number.
	TrackingNumber *string `json:"tracking_number,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribed merchandise not
// as described. Required if and only if `category` is
// `consumer_merchandise_not_as_described`.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribed struct {
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
	// Return outcome.
	ReturnOutcome CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnOutcome `json:"return_outcome"`
	// Return attempted. Required if and only if `return_outcome` is
	// `return_attempted`.
	ReturnAttempted *CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttempted `json:"return_attempted,omitempty"`
	// Returned. Required if and only if `return_outcome` is `returned`.
	Returned *CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturned `json:"returned,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttempted return
// attempted. Required if and only if `return_outcome` is
// `return_attempted`.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttempted struct {
	// Attempt explanation.
	AttemptExplanation string `json:"attempt_explanation"`
	// Attempt reason.
	AttemptReason CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason `json:"attempt_reason"`
	// Attempted at.
	AttemptedAt time.Time `json:"attempted_at"`
	// Merchandise disposition.
	MerchandiseDisposition string `json:"merchandise_disposition"`
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturned returned.
// Required if and only if `return_outcome` is `returned`.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturned struct {
	// Return method.
	ReturnMethod CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethod `json:"return_method"`
	// Returned at.
	ReturnedAt time.Time `json:"returned_at"`
	// Merchant received return at.
	MerchantReceivedReturnAt *time.Time `json:"merchant_received_return_at,omitempty"`
	// Other explanation. Required if and only if the return method is `other`.
	OtherExplanation *string `json:"other_explanation,omitempty"`
	// Tracking number.
	TrackingNumber *string `json:"tracking_number,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotReceived merchandise not
// received. Required if and only if `category` is
// `consumer_merchandise_not_received`.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotReceived struct {
	// Cancellation outcome.
	CancellationOutcome CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedCancellationOutcome `json:"cancellation_outcome"`
	// Delivery issue.
	DeliveryIssue CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDeliveryIssue `json:"delivery_issue"`
	// Last expected receipt at.
	LastExpectedReceiptAt time.Time `json:"last_expected_receipt_at"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Purchase information and explanation.
	PurchaseInfoAndExplanation string `json:"purchase_info_and_explanation"`
	// Cardholder cancellation prior to expected receipt. Required if and only if
	// `cancellation_outcome` is
	// `cardholder_cancellation_prior_to_expected_receipt`.
	CardholderCancellationPriorToExpectedReceipt *CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedCardholderCancellationPriorToExpectedReceipt `json:"cardholder_cancellation_prior_to_expected_receipt,omitempty"`
	// Delayed. Required if and only if `delivery_issue` is `delayed`.
	Delayed *CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayed `json:"delayed,omitempty"`
	// Delivered to wrong location. Required if and only if `delivery_issue` is
	// `delivered_to_wrong_location`.
	DeliveredToWrongLocation *CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDeliveredToWrongLocation `json:"delivered_to_wrong_location,omitempty"`
	// Merchant cancellation. Required if and only if `cancellation_outcome` is
	// `merchant_cancellation`.
	MerchantCancellation *CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedMerchantCancellation `json:"merchant_cancellation,omitempty"`
	// No cancellation. Required if and only if `cancellation_outcome` is
	// `no_cancellation`.
	NoCancellation *CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedNoCancellation `json:"no_cancellation,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedCardholderCancellationPriorToExpectedReceipt cardholder
// cancellation prior to expected receipt. Required if and only if
// `cancellation_outcome` is
// `cardholder_cancellation_prior_to_expected_receipt`.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedCardholderCancellationPriorToExpectedReceipt struct {
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Reason.
	Reason *string `json:"reason,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayed delayed.
// Required if and only if `delivery_issue` is `delayed`.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayed struct {
	// Explanation.
	Explanation string `json:"explanation"`
	// Return outcome.
	ReturnOutcome CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturnOutcome `json:"return_outcome"`
	// Not returned. Required if and only if `return_outcome` is `not_returned`.
	NotReturned *CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedNotReturned `json:"not_returned,omitempty"`
	// Return attempted. Required if and only if `return_outcome` is
	// `return_attempted`.
	ReturnAttempted *CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturnAttempted `json:"return_attempted,omitempty"`
	// Returned. Required if and only if `return_outcome` is `returned`.
	Returned *CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturned `json:"returned,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedNotReturned not
// returned. Required if and only if `return_outcome` is `not_returned`.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedNotReturned struct {
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturnAttempted return
// attempted. Required if and only if `return_outcome` is
// `return_attempted`.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturnAttempted struct {
	// Attempted at.
	AttemptedAt time.Time `json:"attempted_at"`
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturned returned.
// Required if and only if `return_outcome` is `returned`.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturned struct {
	// Merchant received return at.
	MerchantReceivedReturnAt time.Time `json:"merchant_received_return_at"`
	// Returned at.
	ReturnedAt time.Time `json:"returned_at"`
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDeliveredToWrongLocation delivered
// to wrong location. Required if and only if `delivery_issue` is
// `delivered_to_wrong_location`.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDeliveredToWrongLocation struct {
	// Agreed location.
	AgreedLocation string `json:"agreed_location"`
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedMerchantCancellation merchant
// cancellation. Required if and only if `cancellation_outcome` is
// `merchant_cancellation`.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedMerchantCancellation struct {
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedNoCancellation no
// cancellation. Required if and only if `cancellation_outcome` is
// `no_cancellation`.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedNoCancellation struct {
}

// CardDisputeCreateParamsVisaConsumerNonReceiptOfCash non-receipt of cash.
// Required if and only if `category` is
// `consumer_non_receipt_of_cash`.
type CardDisputeCreateParamsVisaConsumerNonReceiptOfCash struct {
}

// CardDisputeCreateParamsVisaConsumerOriginalCreditTransactionNotAccepted original
// Credit Transaction (OCT) not accepted. Required if and only if
// `category` is `consumer_original_credit_transaction_not_accepted`.
type CardDisputeCreateParamsVisaConsumerOriginalCreditTransactionNotAccepted struct {
	// Explanation.
	Explanation string `json:"explanation"`
	// Reason.
	Reason CardDisputeCreateParamsVisaConsumerOriginalCreditTransactionNotAcceptedReason `json:"reason"`
}

// CardDisputeCreateParamsVisaConsumerQualityMerchandise merchandise quality
// issue. Required if and only if `category` is
// `consumer_quality_merchandise`.
type CardDisputeCreateParamsVisaConsumerQualityMerchandise struct {
	// Expected at.
	ExpectedAt time.Time `json:"expected_at"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeCreateParamsVisaConsumerQualityMerchandiseMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Purchase information and quality issue.
	PurchaseInfoAndQualityIssue string `json:"purchase_info_and_quality_issue"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
	// Return outcome.
	ReturnOutcome CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnOutcome `json:"return_outcome"`
	// Not returned. Required if and only if `return_outcome` is `not_returned`.
	NotReturned *CardDisputeCreateParamsVisaConsumerQualityMerchandiseNotReturned `json:"not_returned,omitempty"`
	// Ongoing negotiations. Exclude if there is no evidence of ongoing
	// negotiations.
	OngoingNegotiations *CardDisputeCreateParamsVisaConsumerQualityMerchandiseOngoingNegotiations `json:"ongoing_negotiations,omitempty"`
	// Return attempted. Required if and only if `return_outcome` is
	// `return_attempted`.
	ReturnAttempted *CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttempted `json:"return_attempted,omitempty"`
	// Returned. Required if and only if `return_outcome` is `returned`.
	Returned *CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturned `json:"returned,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerQualityMerchandiseNotReturned not
// returned. Required if and only if `return_outcome` is `not_returned`.
type CardDisputeCreateParamsVisaConsumerQualityMerchandiseNotReturned struct {
}

// CardDisputeCreateParamsVisaConsumerQualityMerchandiseOngoingNegotiations ongoing
// negotiations. Exclude if there is no evidence of ongoing negotiations.
type CardDisputeCreateParamsVisaConsumerQualityMerchandiseOngoingNegotiations struct {
	// Explanation of the previous ongoing negotiations between the cardholder and
	// merchant.
	Explanation string `json:"explanation"`
	// Date the cardholder first notified the issuer of the dispute.
	IssuerFirstNotifiedAt time.Time `json:"issuer_first_notified_at"`
	// Started at.
	StartedAt time.Time `json:"started_at"`
}

// CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttempted return
// attempted. Required if and only if `return_outcome` is
// `return_attempted`.
type CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttempted struct {
	// Attempt explanation.
	AttemptExplanation string `json:"attempt_explanation"`
	// Attempt reason.
	AttemptReason CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReason `json:"attempt_reason"`
	// Attempted at.
	AttemptedAt time.Time `json:"attempted_at"`
	// Merchandise disposition.
	MerchandiseDisposition string `json:"merchandise_disposition"`
}

// CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturned returned.
// Required if and only if `return_outcome` is `returned`.
type CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturned struct {
	// Return method.
	ReturnMethod CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethod `json:"return_method"`
	// Returned at.
	ReturnedAt time.Time `json:"returned_at"`
	// Merchant received return at.
	MerchantReceivedReturnAt *time.Time `json:"merchant_received_return_at,omitempty"`
	// Other explanation. Required if and only if the return method is `other`.
	OtherExplanation *string `json:"other_explanation,omitempty"`
	// Tracking number.
	TrackingNumber *string `json:"tracking_number,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerQualityServices services quality issue.
// Required if and only if `category` is
// `consumer_quality_services`.
type CardDisputeCreateParamsVisaConsumerQualityServices struct {
	// Cardholder cancellation.
	CardholderCancellation CardDisputeCreateParamsVisaConsumerQualityServicesCardholderCancellation `json:"cardholder_cancellation"`
	// Non-fiat currency or non-fungible token related and not matching
	// description.
	NonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription CardDisputeCreateParamsVisaConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription `json:"non_fiat_currency_or_non_fungible_token_related_and_not_matching_description"`
	// Purchase information and quality issue.
	PurchaseInfoAndQualityIssue string `json:"purchase_info_and_quality_issue"`
	// Services received at.
	ServicesReceivedAt time.Time `json:"services_received_at"`
	// Cardholder paid to have work redone.
	CardholderPaidToHaveWorkRedone *CardDisputeCreateParamsVisaConsumerQualityServicesCardholderPaidToHaveWorkRedone `json:"cardholder_paid_to_have_work_redone,omitempty"`
	// Ongoing negotiations. Exclude if there is no evidence of ongoing
	// negotiations.
	OngoingNegotiations *CardDisputeCreateParamsVisaConsumerQualityServicesOngoingNegotiations `json:"ongoing_negotiations,omitempty"`
	// Whether the dispute is related to the quality of food from an eating place
	// or
	// restaurant. Must be provided when Merchant Category Code (MCC) is 5812, 5813
	// or 5814.
	RestaurantFoodRelated *CardDisputeCreateParamsVisaConsumerQualityServicesRestaurantFoodRelated `json:"restaurant_food_related,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerQualityServicesCardholderCancellation cardholder
// cancellation.
type CardDisputeCreateParamsVisaConsumerQualityServicesCardholderCancellation struct {
	// Accepted by merchant.
	AcceptedByMerchant CardDisputeCreateParamsVisaConsumerQualityServicesCardholderCancellationAcceptedByMerchant `json:"accepted_by_merchant"`
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Reason.
	Reason string `json:"reason"`
}

// CardDisputeCreateParamsVisaConsumerQualityServicesOngoingNegotiations ongoing
// negotiations. Exclude if there is no evidence of ongoing negotiations.
type CardDisputeCreateParamsVisaConsumerQualityServicesOngoingNegotiations struct {
	// Explanation of the previous ongoing negotiations between the cardholder and
	// merchant.
	Explanation string `json:"explanation"`
	// Date the cardholder first notified the issuer of the dispute.
	IssuerFirstNotifiedAt time.Time `json:"issuer_first_notified_at"`
	// Started at.
	StartedAt time.Time `json:"started_at"`
}

// CardDisputeCreateParamsVisaConsumerServicesMisrepresentation services
// misrepresentation. Required if and only if `category` is
// `consumer_services_misrepresentation`.
type CardDisputeCreateParamsVisaConsumerServicesMisrepresentation struct {
	// Cardholder cancellation.
	CardholderCancellation CardDisputeCreateParamsVisaConsumerServicesMisrepresentationCardholderCancellation `json:"cardholder_cancellation"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeCreateParamsVisaConsumerServicesMisrepresentationMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Misrepresentation explanation.
	MisrepresentationExplanation string `json:"misrepresentation_explanation"`
	// Purchase explanation.
	PurchaseExplanation string `json:"purchase_explanation"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
}

// CardDisputeCreateParamsVisaConsumerServicesMisrepresentationCardholderCancellation cardholder
// cancellation.
type CardDisputeCreateParamsVisaConsumerServicesMisrepresentationCardholderCancellation struct {
	// Accepted by merchant.
	AcceptedByMerchant CardDisputeCreateParamsVisaConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant `json:"accepted_by_merchant"`
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Reason.
	Reason string `json:"reason"`
}

// CardDisputeCreateParamsVisaConsumerServicesNotAsDescribed services not as
// described. Required if and only if `category` is
// `consumer_services_not_as_described`.
type CardDisputeCreateParamsVisaConsumerServicesNotAsDescribed struct {
	// Cardholder cancellation.
	CardholderCancellation CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedCardholderCancellation `json:"cardholder_cancellation"`
	// Explanation of what was ordered and was not as described.
	Explanation string `json:"explanation"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
}

// CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedCardholderCancellation cardholder
// cancellation.
type CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedCardholderCancellation struct {
	// Accepted by merchant.
	AcceptedByMerchant CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant `json:"accepted_by_merchant"`
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Reason.
	Reason string `json:"reason"`
}

// CardDisputeCreateParamsVisaConsumerServicesNotReceived services not
// received. Required if and only if `category` is
// `consumer_services_not_received`.
type CardDisputeCreateParamsVisaConsumerServicesNotReceived struct {
	// Cancellation outcome.
	CancellationOutcome CardDisputeCreateParamsVisaConsumerServicesNotReceivedCancellationOutcome `json:"cancellation_outcome"`
	// Last expected receipt at.
	LastExpectedReceiptAt time.Time `json:"last_expected_receipt_at"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeCreateParamsVisaConsumerServicesNotReceivedMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Purchase information and explanation.
	PurchaseInfoAndExplanation string `json:"purchase_info_and_explanation"`
	// Cardholder cancellation prior to expected receipt. Required if and only if
	// `cancellation_outcome` is
	// `cardholder_cancellation_prior_to_expected_receipt`.
	CardholderCancellationPriorToExpectedReceipt *CardDisputeCreateParamsVisaConsumerServicesNotReceivedCardholderCancellationPriorToExpectedReceipt `json:"cardholder_cancellation_prior_to_expected_receipt,omitempty"`
	// Merchant cancellation. Required if and only if `cancellation_outcome` is
	// `merchant_cancellation`.
	MerchantCancellation *CardDisputeCreateParamsVisaConsumerServicesNotReceivedMerchantCancellation `json:"merchant_cancellation,omitempty"`
	// No cancellation. Required if and only if `cancellation_outcome` is
	// `no_cancellation`.
	NoCancellation *CardDisputeCreateParamsVisaConsumerServicesNotReceivedNoCancellation `json:"no_cancellation,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerServicesNotReceivedCardholderCancellationPriorToExpectedReceipt cardholder
// cancellation prior to expected receipt. Required if and only if
// `cancellation_outcome` is
// `cardholder_cancellation_prior_to_expected_receipt`.
type CardDisputeCreateParamsVisaConsumerServicesNotReceivedCardholderCancellationPriorToExpectedReceipt struct {
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Reason.
	Reason *string `json:"reason,omitempty"`
}

// CardDisputeCreateParamsVisaConsumerServicesNotReceivedMerchantCancellation merchant
// cancellation. Required if and only if `cancellation_outcome` is
// `merchant_cancellation`.
type CardDisputeCreateParamsVisaConsumerServicesNotReceivedMerchantCancellation struct {
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
}

// CardDisputeCreateParamsVisaConsumerServicesNotReceivedNoCancellation no
// cancellation. Required if and only if `cancellation_outcome` is
// `no_cancellation`.
type CardDisputeCreateParamsVisaConsumerServicesNotReceivedNoCancellation struct {
}

// CardDisputeCreateParamsVisaFraud fraud. Required if and only if `category`
// is `fraud`.
type CardDisputeCreateParamsVisaFraud struct {
	// Fraud type.
	FraudType CardDisputeCreateParamsVisaFraudFraudType `json:"fraud_type"`
}

// CardDisputeCreateParamsVisaProcessingError processing error. Required if and
// only if `category` is `processing_error`.
type CardDisputeCreateParamsVisaProcessingError struct {
	// Error reason.
	ErrorReason CardDisputeCreateParamsVisaProcessingErrorErrorReason `json:"error_reason"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeCreateParamsVisaProcessingErrorMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Duplicate transaction. Required if and only if `error_reason` is
	// `duplicate_transaction`.
	DuplicateTransaction *CardDisputeCreateParamsVisaProcessingErrorDuplicateTransaction `json:"duplicate_transaction,omitempty"`
	// Incorrect amount. Required if and only if `error_reason` is
	// `incorrect_amount`.
	IncorrectAmount *CardDisputeCreateParamsVisaProcessingErrorIncorrectAmount `json:"incorrect_amount,omitempty"`
	// Paid by other means. Required if and only if `error_reason` is
	// `paid_by_other_means`.
	PaidByOtherMeans *CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeans `json:"paid_by_other_means,omitempty"`
}

// CardDisputeCreateParamsVisaProcessingErrorDuplicateTransaction duplicate
// transaction. Required if and only if `error_reason` is
// `duplicate_transaction`.
type CardDisputeCreateParamsVisaProcessingErrorDuplicateTransaction struct {
	// Other transaction ID.
	OtherTransactionID string `json:"other_transaction_id"`
}

// CardDisputeCreateParamsVisaProcessingErrorIncorrectAmount incorrect amount.
// Required if and only if `error_reason` is `incorrect_amount`.
type CardDisputeCreateParamsVisaProcessingErrorIncorrectAmount struct {
	// Expected amount.
	ExpectedAmount int64 `json:"expected_amount"`
}

// CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeans paid by other
// means. Required if and only if `error_reason` is
// `paid_by_other_means`.
type CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeans struct {
	// Other form of payment evidence.
	OtherFormOfPaymentEvidence CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence `json:"other_form_of_payment_evidence"`
	// Other transaction ID.
	OtherTransactionID *string `json:"other_transaction_id,omitempty"`
}

// CardDisputeListParams models an Increase API object.
type CardDisputeListParams struct {
	CreatedAt *CardDisputeListParamsCreatedAt `json:"created_at,omitempty"`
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
	Limit  *int64                       `json:"limit,omitempty"`
	Status *CardDisputeListParamsStatus `json:"status,omitempty"`
}

// CardDisputeListParamsCreatedAt models an Increase API object.
type CardDisputeListParamsCreatedAt struct {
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

// CardDisputeListParamsStatus models an Increase API object.
type CardDisputeListParamsStatus struct {
	// Filter Card Disputes for those with the specified status or statuses. For
	// GET
	// requests, this should be encoded as a comma-delimited string, such as
	// `?in=one,two,three`.
	In []CardDisputeListParamsStatusIn `json:"in,omitempty"`
}

// CardDisputeSubmitUserSubmissionParams models an Increase API object.
type CardDisputeSubmitUserSubmissionParams struct {
	// The network of the Card Dispute. Details specific to the network are
	// required
	// under the sub-object with the same identifier as the network.
	Network CardDisputeSubmitUserSubmissionParamsNetwork `json:"network"`
	// The adjusted monetary amount of the part of the transaction that is being
	// disputed. This is optional and will default to the most recent amount
	// provided.
	// If provided, the amount must be less than or equal to the amount of the
	// transaction.
	Amount *int64 `json:"amount,omitempty"`
	// The files to be attached to the user submission.
	AttachmentFiles []CardDisputeSubmitUserSubmissionParamsAttachmentFile `json:"attachment_files,omitempty"`
	// The free-form explanation provided to Increase to provide more context for
	// the
	// user submission. This field is not sent directly to the card networks.
	Explanation *string `json:"explanation,omitempty"`
	// The Visa-specific parameters for the dispute. Required if and only if
	// `network`
	// is `visa`.
	Visa *CardDisputeSubmitUserSubmissionParamsVisa `json:"visa,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsAttachmentFile models an Increase API
// object.
type CardDisputeSubmitUserSubmissionParamsAttachmentFile struct {
	// The ID of the file to be attached. The file must have a `purpose` of
	// `card_dispute_attachment`.
	FileID string `json:"file_id"`
}

// CardDisputeSubmitUserSubmissionParamsVisa the Visa-specific parameters for
// the dispute. Required if and only if `network`
// is `visa`.
type CardDisputeSubmitUserSubmissionParamsVisa struct {
	// The category of the user submission. Details specific to the category are
	// required under the sub-object with the same identifier as the category.
	Category CardDisputeSubmitUserSubmissionParamsVisaCategory `json:"category"`
	// The chargeback details for the user submission. Required if and only if
	// `category` is `chargeback`.
	Chargeback *CardDisputeSubmitUserSubmissionParamsVisaChargeback `json:"chargeback,omitempty"`
	// The merchant pre-arbitration decline details for the user submission.
	// Required
	// if and only if `category` is `merchant_prearbitration_decline`.
	MerchantPrearbitrationDecline *CardDisputeSubmitUserSubmissionParamsVisaMerchantPrearbitrationDecline `json:"merchant_prearbitration_decline,omitempty"`
	// The user pre-arbitration details for the user submission. Required if and
	// only
	// if `category` is `user_prearbitration`.
	UserPrearbitration *CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitration `json:"user_prearbitration,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargeback the chargeback details
// for the user submission. Required if and only if
// `category` is `chargeback`.
type CardDisputeSubmitUserSubmissionParamsVisaChargeback struct {
	// Category.
	Category CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory `json:"category"`
	// Authorization. Required if and only if `category` is `authorization`.
	Authorization *CardDisputeSubmitUserSubmissionParamsVisaChargebackAuthorization `json:"authorization,omitempty"`
	// Canceled merchandise. Required if and only if `category` is
	// `consumer_canceled_merchandise`.
	ConsumerCanceledMerchandise *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandise `json:"consumer_canceled_merchandise,omitempty"`
	// Canceled recurring transaction. Required if and only if `category` is
	// `consumer_canceled_recurring_transaction`.
	ConsumerCanceledRecurringTransaction *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledRecurringTransaction `json:"consumer_canceled_recurring_transaction,omitempty"`
	// Canceled services. Required if and only if `category` is
	// `consumer_canceled_services`.
	ConsumerCanceledServices *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServices `json:"consumer_canceled_services,omitempty"`
	// Counterfeit merchandise. Required if and only if `category` is
	// `consumer_counterfeit_merchandise`.
	ConsumerCounterfeitMerchandise *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCounterfeitMerchandise `json:"consumer_counterfeit_merchandise,omitempty"`
	// Credit not processed. Required if and only if `category` is
	// `consumer_credit_not_processed`.
	ConsumerCreditNotProcessed *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCreditNotProcessed `json:"consumer_credit_not_processed,omitempty"`
	// Damaged or defective merchandise. Required if and only if `category` is
	// `consumer_damaged_or_defective_merchandise`.
	ConsumerDamagedOrDefectiveMerchandise *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandise `json:"consumer_damaged_or_defective_merchandise,omitempty"`
	// Merchandise misrepresentation. Required if and only if `category` is
	// `consumer_merchandise_misrepresentation`.
	ConsumerMerchandiseMisrepresentation *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentation `json:"consumer_merchandise_misrepresentation,omitempty"`
	// Merchandise not as described. Required if and only if `category` is
	// `consumer_merchandise_not_as_described`.
	ConsumerMerchandiseNotAsDescribed *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribed `json:"consumer_merchandise_not_as_described,omitempty"`
	// Merchandise not received. Required if and only if `category` is
	// `consumer_merchandise_not_received`.
	ConsumerMerchandiseNotReceived *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceived `json:"consumer_merchandise_not_received,omitempty"`
	// Non-receipt of cash. Required if and only if `category` is
	// `consumer_non_receipt_of_cash`.
	ConsumerNonReceiptOfCash *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerNonReceiptOfCash `json:"consumer_non_receipt_of_cash,omitempty"`
	// Original Credit Transaction (OCT) not accepted. Required if and only if
	// `category` is `consumer_original_credit_transaction_not_accepted`.
	ConsumerOriginalCreditTransactionNotAccepted *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerOriginalCreditTransactionNotAccepted `json:"consumer_original_credit_transaction_not_accepted,omitempty"`
	// Merchandise quality issue. Required if and only if `category` is
	// `consumer_quality_merchandise`.
	ConsumerQualityMerchandise *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandise `json:"consumer_quality_merchandise,omitempty"`
	// Services quality issue. Required if and only if `category` is
	// `consumer_quality_services`.
	ConsumerQualityServices *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServices `json:"consumer_quality_services,omitempty"`
	// Services misrepresentation. Required if and only if `category` is
	// `consumer_services_misrepresentation`.
	ConsumerServicesMisrepresentation *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentation `json:"consumer_services_misrepresentation,omitempty"`
	// Services not as described. Required if and only if `category` is
	// `consumer_services_not_as_described`.
	ConsumerServicesNotAsDescribed *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribed `json:"consumer_services_not_as_described,omitempty"`
	// Services not received. Required if and only if `category` is
	// `consumer_services_not_received`.
	ConsumerServicesNotReceived *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceived `json:"consumer_services_not_received,omitempty"`
	// Fraud. Required if and only if `category` is `fraud`.
	Fraud *CardDisputeSubmitUserSubmissionParamsVisaChargebackFraud `json:"fraud,omitempty"`
	// Processing error. Required if and only if `category` is `processing_error`.
	ProcessingError *CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingError `json:"processing_error,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackAuthorization authorization.
// Required if and only if `category` is `authorization`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackAuthorization struct {
	// Account status.
	AccountStatus CardDisputeSubmitUserSubmissionParamsVisaChargebackAuthorizationAccountStatus `json:"account_status"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandise canceled
// merchandise. Required if and only if `category` is
// `consumer_canceled_merchandise`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandise struct {
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Purchase explanation.
	PurchaseExplanation string `json:"purchase_explanation"`
	// Received or expected at.
	ReceivedOrExpectedAt time.Time `json:"received_or_expected_at"`
	// Return outcome.
	ReturnOutcome CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnOutcome `json:"return_outcome"`
	// Cardholder cancellation.
	CardholderCancellation *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellation `json:"cardholder_cancellation,omitempty"`
	// Not returned. Required if and only if `return_outcome` is `not_returned`.
	NotReturned *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseNotReturned `json:"not_returned,omitempty"`
	// Return attempted. Required if and only if `return_outcome` is
	// `return_attempted`.
	ReturnAttempted *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttempted `json:"return_attempted,omitempty"`
	// Returned. Required if and only if `return_outcome` is `returned`.
	Returned *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturned `json:"returned,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellation cardholder
// cancellation.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellation struct {
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Canceled prior to ship date.
	CanceledPriorToShipDate CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate `json:"canceled_prior_to_ship_date"`
	// Cancellation policy provided.
	CancellationPolicyProvided CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided `json:"cancellation_policy_provided"`
	// Reason.
	Reason string `json:"reason"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseNotReturned not
// returned. Required if and only if `return_outcome` is `not_returned`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseNotReturned struct {
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttempted return
// attempted. Required if and only if `return_outcome` is
// `return_attempted`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttempted struct {
	// Attempt explanation.
	AttemptExplanation string `json:"attempt_explanation"`
	// Attempt reason.
	AttemptReason CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason `json:"attempt_reason"`
	// Attempted at.
	AttemptedAt time.Time `json:"attempted_at"`
	// Merchandise disposition.
	MerchandiseDisposition string `json:"merchandise_disposition"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturned returned.
// Required if and only if `return_outcome` is `returned`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturned struct {
	// Return method.
	ReturnMethod CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethod `json:"return_method"`
	// Returned at.
	ReturnedAt time.Time `json:"returned_at"`
	// Merchant received return at.
	MerchantReceivedReturnAt *time.Time `json:"merchant_received_return_at,omitempty"`
	// Other explanation. Required if and only if the return method is `other`.
	OtherExplanation *string `json:"other_explanation,omitempty"`
	// Tracking number.
	TrackingNumber *string `json:"tracking_number,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledRecurringTransaction canceled
// recurring transaction. Required if and only if `category` is
// `consumer_canceled_recurring_transaction`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledRecurringTransaction struct {
	// Cancellation target.
	CancellationTarget CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledRecurringTransactionCancellationTarget `json:"cancellation_target"`
	// Merchant contact methods.
	MerchantContactMethods CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledRecurringTransactionMerchantContactMethods `json:"merchant_contact_methods"`
	// Transaction or account canceled at.
	TransactionOrAccountCanceledAt time.Time `json:"transaction_or_account_canceled_at"`
	// Other form of payment explanation.
	OtherFormOfPaymentExplanation *string `json:"other_form_of_payment_explanation,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledRecurringTransactionMerchantContactMethods merchant
// contact methods.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledRecurringTransactionMerchantContactMethods struct {
	// Application name.
	ApplicationName *string `json:"application_name,omitempty"`
	// Call center phone number.
	CallCenterPhoneNumber *string `json:"call_center_phone_number,omitempty"`
	// Email address.
	EmailAddress *string `json:"email_address,omitempty"`
	// In person address.
	InPersonAddress *string `json:"in_person_address,omitempty"`
	// Mailing address.
	MailingAddress *string `json:"mailing_address,omitempty"`
	// Text phone number.
	TextPhoneNumber *string `json:"text_phone_number,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServices canceled
// services. Required if and only if `category` is
// `consumer_canceled_services`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServices struct {
	// Cardholder cancellation.
	CardholderCancellation CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesCardholderCancellation `json:"cardholder_cancellation"`
	// Contracted at.
	ContractedAt time.Time `json:"contracted_at"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Purchase explanation.
	PurchaseExplanation string `json:"purchase_explanation"`
	// Service type.
	ServiceType CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesServiceType `json:"service_type"`
	// Guaranteed reservation explanation. Required if and only if `service_type`
	// is
	// `guaranteed_reservation`.
	GuaranteedReservation *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesGuaranteedReservation `json:"guaranteed_reservation,omitempty"`
	// Other service type explanation. Required if and only if `service_type` is
	// `other`.
	Other *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesOther `json:"other,omitempty"`
	// Timeshare explanation. Required if and only if `service_type` is
	// `timeshare`.
	Timeshare *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesTimeshare `json:"timeshare,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesCardholderCancellation cardholder
// cancellation.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesCardholderCancellation struct {
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Cancellation policy provided.
	CancellationPolicyProvided CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided `json:"cancellation_policy_provided"`
	// Reason.
	Reason string `json:"reason"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesGuaranteedReservation guaranteed
// reservation explanation. Required if and only if `service_type` is
// `guaranteed_reservation`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesGuaranteedReservation struct {
	// Explanation.
	Explanation CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesGuaranteedReservationExplanation `json:"explanation"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesOther other
// service type explanation. Required if and only if `service_type` is
// `other`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesOther struct {
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesTimeshare timeshare
// explanation. Required if and only if `service_type` is `timeshare`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesTimeshare struct {
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCounterfeitMerchandise counterfeit
// merchandise. Required if and only if `category` is
// `consumer_counterfeit_merchandise`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCounterfeitMerchandise struct {
	// Counterfeit explanation.
	CounterfeitExplanation string `json:"counterfeit_explanation"`
	// Disposition explanation.
	DispositionExplanation string `json:"disposition_explanation"`
	// Order explanation.
	OrderExplanation string `json:"order_explanation"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCreditNotProcessed credit
// not processed. Required if and only if `category` is
// `consumer_credit_not_processed`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCreditNotProcessed struct {
	// Canceled or returned at.
	CanceledOrReturnedAt *time.Time `json:"canceled_or_returned_at,omitempty"`
	// Credit expected at.
	CreditExpectedAt *time.Time `json:"credit_expected_at,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandise damaged
// or defective merchandise. Required if and only if `category` is
// `consumer_damaged_or_defective_merchandise`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandise struct {
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Order and issue explanation.
	OrderAndIssueExplanation string `json:"order_and_issue_explanation"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
	// Return outcome.
	ReturnOutcome CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcome `json:"return_outcome"`
	// Not returned. Required if and only if `return_outcome` is `not_returned`.
	NotReturned *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseNotReturned `json:"not_returned,omitempty"`
	// Return attempted. Required if and only if `return_outcome` is
	// `return_attempted`.
	ReturnAttempted *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttempted `json:"return_attempted,omitempty"`
	// Returned. Required if and only if `return_outcome` is `returned`.
	Returned *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturned `json:"returned,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseNotReturned not
// returned. Required if and only if `return_outcome` is `not_returned`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseNotReturned struct {
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttempted return
// attempted. Required if and only if `return_outcome` is
// `return_attempted`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttempted struct {
	// Attempt explanation.
	AttemptExplanation string `json:"attempt_explanation"`
	// Attempt reason.
	AttemptReason CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason `json:"attempt_reason"`
	// Attempted at.
	AttemptedAt time.Time `json:"attempted_at"`
	// Merchandise disposition.
	MerchandiseDisposition string `json:"merchandise_disposition"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturned returned.
// Required if and only if `return_outcome` is `returned`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturned struct {
	// Return method.
	ReturnMethod CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod `json:"return_method"`
	// Returned at.
	ReturnedAt time.Time `json:"returned_at"`
	// Merchant received return at.
	MerchantReceivedReturnAt *time.Time `json:"merchant_received_return_at,omitempty"`
	// Other explanation. Required if and only if the return method is `other`.
	OtherExplanation *string `json:"other_explanation,omitempty"`
	// Tracking number.
	TrackingNumber *string `json:"tracking_number,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentation merchandise
// misrepresentation. Required if and only if `category` is
// `consumer_merchandise_misrepresentation`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentation struct {
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Misrepresentation explanation.
	MisrepresentationExplanation string `json:"misrepresentation_explanation"`
	// Purchase explanation.
	PurchaseExplanation string `json:"purchase_explanation"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
	// Return outcome.
	ReturnOutcome CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnOutcome `json:"return_outcome"`
	// Not returned. Required if and only if `return_outcome` is `not_returned`.
	NotReturned *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationNotReturned `json:"not_returned,omitempty"`
	// Return attempted. Required if and only if `return_outcome` is
	// `return_attempted`.
	ReturnAttempted *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttempted `json:"return_attempted,omitempty"`
	// Returned. Required if and only if `return_outcome` is `returned`.
	Returned *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturned `json:"returned,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationNotReturned not
// returned. Required if and only if `return_outcome` is `not_returned`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationNotReturned struct {
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttempted return
// attempted. Required if and only if `return_outcome` is
// `return_attempted`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttempted struct {
	// Attempt explanation.
	AttemptExplanation string `json:"attempt_explanation"`
	// Attempt reason.
	AttemptReason CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason `json:"attempt_reason"`
	// Attempted at.
	AttemptedAt time.Time `json:"attempted_at"`
	// Merchandise disposition.
	MerchandiseDisposition string `json:"merchandise_disposition"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturned returned.
// Required if and only if `return_outcome` is `returned`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturned struct {
	// Return method.
	ReturnMethod CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod `json:"return_method"`
	// Returned at.
	ReturnedAt time.Time `json:"returned_at"`
	// Merchant received return at.
	MerchantReceivedReturnAt *time.Time `json:"merchant_received_return_at,omitempty"`
	// Other explanation. Required if and only if the return method is `other`.
	OtherExplanation *string `json:"other_explanation,omitempty"`
	// Tracking number.
	TrackingNumber *string `json:"tracking_number,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribed merchandise
// not as described. Required if and only if `category` is
// `consumer_merchandise_not_as_described`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribed struct {
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
	// Return outcome.
	ReturnOutcome CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnOutcome `json:"return_outcome"`
	// Return attempted. Required if and only if `return_outcome` is
	// `return_attempted`.
	ReturnAttempted *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttempted `json:"return_attempted,omitempty"`
	// Returned. Required if and only if `return_outcome` is `returned`.
	Returned *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturned `json:"returned,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttempted return
// attempted. Required if and only if `return_outcome` is
// `return_attempted`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttempted struct {
	// Attempt explanation.
	AttemptExplanation string `json:"attempt_explanation"`
	// Attempt reason.
	AttemptReason CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason `json:"attempt_reason"`
	// Attempted at.
	AttemptedAt time.Time `json:"attempted_at"`
	// Merchandise disposition.
	MerchandiseDisposition string `json:"merchandise_disposition"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturned returned.
// Required if and only if `return_outcome` is `returned`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturned struct {
	// Return method.
	ReturnMethod CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod `json:"return_method"`
	// Returned at.
	ReturnedAt time.Time `json:"returned_at"`
	// Merchant received return at.
	MerchantReceivedReturnAt *time.Time `json:"merchant_received_return_at,omitempty"`
	// Other explanation. Required if and only if the return method is `other`.
	OtherExplanation *string `json:"other_explanation,omitempty"`
	// Tracking number.
	TrackingNumber *string `json:"tracking_number,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceived merchandise
// not received. Required if and only if `category` is
// `consumer_merchandise_not_received`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceived struct {
	// Cancellation outcome.
	CancellationOutcome CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedCancellationOutcome `json:"cancellation_outcome"`
	// Delivery issue.
	DeliveryIssue CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDeliveryIssue `json:"delivery_issue"`
	// Last expected receipt at.
	LastExpectedReceiptAt time.Time `json:"last_expected_receipt_at"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Purchase information and explanation.
	PurchaseInfoAndExplanation string `json:"purchase_info_and_explanation"`
	// Cardholder cancellation prior to expected receipt. Required if and only if
	// `cancellation_outcome` is
	// `cardholder_cancellation_prior_to_expected_receipt`.
	CardholderCancellationPriorToExpectedReceipt *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedCardholderCancellationPriorToExpectedReceipt `json:"cardholder_cancellation_prior_to_expected_receipt,omitempty"`
	// Delayed. Required if and only if `delivery_issue` is `delayed`.
	Delayed *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayed `json:"delayed,omitempty"`
	// Delivered to wrong location. Required if and only if `delivery_issue` is
	// `delivered_to_wrong_location`.
	DeliveredToWrongLocation *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDeliveredToWrongLocation `json:"delivered_to_wrong_location,omitempty"`
	// Merchant cancellation. Required if and only if `cancellation_outcome` is
	// `merchant_cancellation`.
	MerchantCancellation *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedMerchantCancellation `json:"merchant_cancellation,omitempty"`
	// No cancellation. Required if and only if `cancellation_outcome` is
	// `no_cancellation`.
	NoCancellation *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedNoCancellation `json:"no_cancellation,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedCardholderCancellationPriorToExpectedReceipt cardholder
// cancellation prior to expected receipt. Required if and only if
// `cancellation_outcome` is
// `cardholder_cancellation_prior_to_expected_receipt`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedCardholderCancellationPriorToExpectedReceipt struct {
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Reason.
	Reason *string `json:"reason,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayed delayed.
// Required if and only if `delivery_issue` is `delayed`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayed struct {
	// Explanation.
	Explanation string `json:"explanation"`
	// Return outcome.
	ReturnOutcome CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcome `json:"return_outcome"`
	// Not returned. Required if and only if `return_outcome` is `not_returned`.
	NotReturned *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedNotReturned `json:"not_returned,omitempty"`
	// Return attempted. Required if and only if `return_outcome` is
	// `return_attempted`.
	ReturnAttempted *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturnAttempted `json:"return_attempted,omitempty"`
	// Returned. Required if and only if `return_outcome` is `returned`.
	Returned *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturned `json:"returned,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedNotReturned not
// returned. Required if and only if `return_outcome` is `not_returned`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedNotReturned struct {
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturnAttempted return
// attempted. Required if and only if `return_outcome` is
// `return_attempted`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturnAttempted struct {
	// Attempted at.
	AttemptedAt time.Time `json:"attempted_at"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturned returned.
// Required if and only if `return_outcome` is `returned`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturned struct {
	// Merchant received return at.
	MerchantReceivedReturnAt time.Time `json:"merchant_received_return_at"`
	// Returned at.
	ReturnedAt time.Time `json:"returned_at"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDeliveredToWrongLocation delivered
// to wrong location. Required if and only if `delivery_issue` is
// `delivered_to_wrong_location`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDeliveredToWrongLocation struct {
	// Agreed location.
	AgreedLocation string `json:"agreed_location"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedMerchantCancellation merchant
// cancellation. Required if and only if `cancellation_outcome` is
// `merchant_cancellation`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedMerchantCancellation struct {
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedNoCancellation no
// cancellation. Required if and only if `cancellation_outcome` is
// `no_cancellation`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedNoCancellation struct {
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerNonReceiptOfCash non-receipt
// of cash. Required if and only if `category` is
// `consumer_non_receipt_of_cash`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerNonReceiptOfCash struct {
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerOriginalCreditTransactionNotAccepted original
// Credit Transaction (OCT) not accepted. Required if and only if
// `category` is `consumer_original_credit_transaction_not_accepted`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerOriginalCreditTransactionNotAccepted struct {
	// Explanation.
	Explanation string `json:"explanation"`
	// Reason.
	Reason CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerOriginalCreditTransactionNotAcceptedReason `json:"reason"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandise merchandise
// quality issue. Required if and only if `category` is
// `consumer_quality_merchandise`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandise struct {
	// Expected at.
	ExpectedAt time.Time `json:"expected_at"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Purchase information and quality issue.
	PurchaseInfoAndQualityIssue string `json:"purchase_info_and_quality_issue"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
	// Return outcome.
	ReturnOutcome CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnOutcome `json:"return_outcome"`
	// Not returned. Required if and only if `return_outcome` is `not_returned`.
	NotReturned *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseNotReturned `json:"not_returned,omitempty"`
	// Ongoing negotiations. Exclude if there is no evidence of ongoing
	// negotiations.
	OngoingNegotiations *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseOngoingNegotiations `json:"ongoing_negotiations,omitempty"`
	// Return attempted. Required if and only if `return_outcome` is
	// `return_attempted`.
	ReturnAttempted *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttempted `json:"return_attempted,omitempty"`
	// Returned. Required if and only if `return_outcome` is `returned`.
	Returned *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturned `json:"returned,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseNotReturned not
// returned. Required if and only if `return_outcome` is `not_returned`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseNotReturned struct {
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseOngoingNegotiations ongoing
// negotiations. Exclude if there is no evidence of ongoing negotiations.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseOngoingNegotiations struct {
	// Explanation of the previous ongoing negotiations between the cardholder and
	// merchant.
	Explanation string `json:"explanation"`
	// Date the cardholder first notified the issuer of the dispute.
	IssuerFirstNotifiedAt time.Time `json:"issuer_first_notified_at"`
	// Started at.
	StartedAt time.Time `json:"started_at"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttempted return
// attempted. Required if and only if `return_outcome` is
// `return_attempted`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttempted struct {
	// Attempt explanation.
	AttemptExplanation string `json:"attempt_explanation"`
	// Attempt reason.
	AttemptReason CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason `json:"attempt_reason"`
	// Attempted at.
	AttemptedAt time.Time `json:"attempted_at"`
	// Merchandise disposition.
	MerchandiseDisposition string `json:"merchandise_disposition"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturned returned.
// Required if and only if `return_outcome` is `returned`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturned struct {
	// Return method.
	ReturnMethod CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethod `json:"return_method"`
	// Returned at.
	ReturnedAt time.Time `json:"returned_at"`
	// Merchant received return at.
	MerchantReceivedReturnAt *time.Time `json:"merchant_received_return_at,omitempty"`
	// Other explanation. Required if and only if the return method is `other`.
	OtherExplanation *string `json:"other_explanation,omitempty"`
	// Tracking number.
	TrackingNumber *string `json:"tracking_number,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServices services
// quality issue. Required if and only if `category` is
// `consumer_quality_services`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServices struct {
	// Cardholder cancellation.
	CardholderCancellation CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderCancellation `json:"cardholder_cancellation"`
	// Non-fiat currency or non-fungible token related and not matching
	// description.
	NonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription `json:"non_fiat_currency_or_non_fungible_token_related_and_not_matching_description"`
	// Purchase information and quality issue.
	PurchaseInfoAndQualityIssue string `json:"purchase_info_and_quality_issue"`
	// Services received at.
	ServicesReceivedAt time.Time `json:"services_received_at"`
	// Cardholder paid to have work redone.
	CardholderPaidToHaveWorkRedone *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedone `json:"cardholder_paid_to_have_work_redone,omitempty"`
	// Ongoing negotiations. Exclude if there is no evidence of ongoing
	// negotiations.
	OngoingNegotiations *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesOngoingNegotiations `json:"ongoing_negotiations,omitempty"`
	// Whether the dispute is related to the quality of food from an eating place
	// or
	// restaurant. Must be provided when Merchant Category Code (MCC) is 5812, 5813
	// or 5814.
	RestaurantFoodRelated *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesRestaurantFoodRelated `json:"restaurant_food_related,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderCancellation cardholder
// cancellation.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderCancellation struct {
	// Accepted by merchant.
	AcceptedByMerchant CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchant `json:"accepted_by_merchant"`
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Reason.
	Reason string `json:"reason"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesOngoingNegotiations ongoing
// negotiations. Exclude if there is no evidence of ongoing negotiations.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesOngoingNegotiations struct {
	// Explanation of the previous ongoing negotiations between the cardholder and
	// merchant.
	Explanation string `json:"explanation"`
	// Date the cardholder first notified the issuer of the dispute.
	IssuerFirstNotifiedAt time.Time `json:"issuer_first_notified_at"`
	// Started at.
	StartedAt time.Time `json:"started_at"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentation services
// misrepresentation. Required if and only if `category` is
// `consumer_services_misrepresentation`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentation struct {
	// Cardholder cancellation.
	CardholderCancellation CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationCardholderCancellation `json:"cardholder_cancellation"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Misrepresentation explanation.
	MisrepresentationExplanation string `json:"misrepresentation_explanation"`
	// Purchase explanation.
	PurchaseExplanation string `json:"purchase_explanation"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationCardholderCancellation cardholder
// cancellation.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationCardholderCancellation struct {
	// Accepted by merchant.
	AcceptedByMerchant CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant `json:"accepted_by_merchant"`
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Reason.
	Reason string `json:"reason"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribed services
// not as described. Required if and only if `category` is
// `consumer_services_not_as_described`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribed struct {
	// Cardholder cancellation.
	CardholderCancellation CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedCardholderCancellation `json:"cardholder_cancellation"`
	// Explanation of what was ordered and was not as described.
	Explanation string `json:"explanation"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Received at.
	ReceivedAt time.Time `json:"received_at"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedCardholderCancellation cardholder
// cancellation.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedCardholderCancellation struct {
	// Accepted by merchant.
	AcceptedByMerchant CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant `json:"accepted_by_merchant"`
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Reason.
	Reason string `json:"reason"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceived services
// not received. Required if and only if `category` is
// `consumer_services_not_received`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceived struct {
	// Cancellation outcome.
	CancellationOutcome CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedCancellationOutcome `json:"cancellation_outcome"`
	// Last expected receipt at.
	LastExpectedReceiptAt time.Time `json:"last_expected_receipt_at"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Purchase information and explanation.
	PurchaseInfoAndExplanation string `json:"purchase_info_and_explanation"`
	// Cardholder cancellation prior to expected receipt. Required if and only if
	// `cancellation_outcome` is
	// `cardholder_cancellation_prior_to_expected_receipt`.
	CardholderCancellationPriorToExpectedReceipt *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedCardholderCancellationPriorToExpectedReceipt `json:"cardholder_cancellation_prior_to_expected_receipt,omitempty"`
	// Merchant cancellation. Required if and only if `cancellation_outcome` is
	// `merchant_cancellation`.
	MerchantCancellation *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedMerchantCancellation `json:"merchant_cancellation,omitempty"`
	// No cancellation. Required if and only if `cancellation_outcome` is
	// `no_cancellation`.
	NoCancellation *CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedNoCancellation `json:"no_cancellation,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedCardholderCancellationPriorToExpectedReceipt cardholder
// cancellation prior to expected receipt. Required if and only if
// `cancellation_outcome` is
// `cardholder_cancellation_prior_to_expected_receipt`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedCardholderCancellationPriorToExpectedReceipt struct {
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
	// Reason.
	Reason *string `json:"reason,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedMerchantCancellation merchant
// cancellation. Required if and only if `cancellation_outcome` is
// `merchant_cancellation`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedMerchantCancellation struct {
	// Canceled at.
	CanceledAt time.Time `json:"canceled_at"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedNoCancellation no
// cancellation. Required if and only if `cancellation_outcome` is
// `no_cancellation`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedNoCancellation struct {
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackFraud fraud. Required if
// and only if `category` is `fraud`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackFraud struct {
	// Fraud type.
	FraudType CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudType `json:"fraud_type"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingError processing
// error. Required if and only if `category` is `processing_error`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingError struct {
	// Error reason.
	ErrorReason CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorErrorReason `json:"error_reason"`
	// Merchant resolution attempted.
	MerchantResolutionAttempted CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorMerchantResolutionAttempted `json:"merchant_resolution_attempted"`
	// Duplicate transaction. Required if and only if `error_reason` is
	// `duplicate_transaction`.
	DuplicateTransaction *CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorDuplicateTransaction `json:"duplicate_transaction,omitempty"`
	// Incorrect amount. Required if and only if `error_reason` is
	// `incorrect_amount`.
	IncorrectAmount *CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorIncorrectAmount `json:"incorrect_amount,omitempty"`
	// Paid by other means. Required if and only if `error_reason` is
	// `paid_by_other_means`.
	PaidByOtherMeans *CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeans `json:"paid_by_other_means,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorDuplicateTransaction duplicate
// transaction. Required if and only if `error_reason` is
// `duplicate_transaction`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorDuplicateTransaction struct {
	// Other transaction ID.
	OtherTransactionID string `json:"other_transaction_id"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorIncorrectAmount incorrect
// amount. Required if and only if `error_reason` is `incorrect_amount`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorIncorrectAmount struct {
	// Expected amount.
	ExpectedAmount int64 `json:"expected_amount"`
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeans paid
// by other means. Required if and only if `error_reason` is
// `paid_by_other_means`.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeans struct {
	// Other form of payment evidence.
	OtherFormOfPaymentEvidence CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence `json:"other_form_of_payment_evidence"`
	// Other transaction ID.
	OtherTransactionID *string `json:"other_transaction_id,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaMerchantPrearbitrationDecline the
// merchant pre-arbitration decline details for the user submission. Required
// if and only if `category` is `merchant_prearbitration_decline`.
type CardDisputeSubmitUserSubmissionParamsVisaMerchantPrearbitrationDecline struct {
	// The reason for declining the merchant's pre-arbitration request.
	Reason string `json:"reason"`
}

// CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitration the user
// pre-arbitration details for the user submission. Required if and only
// if `category` is `user_prearbitration`.
type CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitration struct {
	// The reason for the pre-arbitration request.
	Reason string `json:"reason"`
	// Category change details for the pre-arbitration request. Should only be
	// populated if the category of the dispute is being changed as part of the
	// pre-arbitration request.
	CategoryChange *CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChange `json:"category_change,omitempty"`
}

// CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChange category
// change details for the pre-arbitration request. Should only be
// populated if the category of the dispute is being changed as part of the
// pre-arbitration request.
type CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChange struct {
	Category CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory `json:"category"`
	// The reason for the category change.
	Reason string `json:"reason"`
}

// CardDisputeWithdrawParams models an Increase API object.
type CardDisputeWithdrawParams struct {
	// The explanation for withdrawing the Card Dispute.
	Explanation *string `json:"explanation,omitempty"`
}

// CardDisputeLossReason the reason the Card Dispute was lost.
type CardDisputeLossReason string

const (
	CardDisputeLossReasonUserWithdrawn CardDisputeLossReason = "user_withdrawn"
	CardDisputeLossReasonLoss          CardDisputeLossReason = "loss"
)

// IsKnown reports whether CardDisputeLossReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeLossReason) IsKnown() bool {
	switch r {
	case CardDisputeLossReasonUserWithdrawn, CardDisputeLossReasonLoss:
		return true
	}
	return false
}

// CardDisputeNetwork the network that the Card Dispute is associated with.
type CardDisputeNetwork string

const (
	CardDisputeNetworkVisa  CardDisputeNetwork = "visa"
	CardDisputeNetworkPulse CardDisputeNetwork = "pulse"
)

// IsKnown reports whether CardDisputeNetwork is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeNetwork) IsKnown() bool {
	switch r {
	case CardDisputeNetworkVisa, CardDisputeNetworkPulse:
		return true
	}
	return false
}

// CardDisputeStatus the status of the Card Dispute.
type CardDisputeStatus string

const (
	CardDisputeStatusUserSubmissionRequired          CardDisputeStatus = "user_submission_required"
	CardDisputeStatusPendingUserSubmissionReviewing  CardDisputeStatus = "pending_user_submission_reviewing"
	CardDisputeStatusPendingUserSubmissionSubmitting CardDisputeStatus = "pending_user_submission_submitting"
	CardDisputeStatusPendingUserWithdrawalSubmitting CardDisputeStatus = "pending_user_withdrawal_submitting"
	CardDisputeStatusPendingResponse                 CardDisputeStatus = "pending_response"
	CardDisputeStatusLost                            CardDisputeStatus = "lost"
	CardDisputeStatusWon                             CardDisputeStatus = "won"
	CardDisputeStatusRejected                        CardDisputeStatus = "rejected"
)

// IsKnown reports whether CardDisputeStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeStatus) IsKnown() bool {
	switch r {
	case CardDisputeStatusUserSubmissionRequired, CardDisputeStatusPendingUserSubmissionReviewing, CardDisputeStatusPendingUserSubmissionSubmitting, CardDisputeStatusPendingUserWithdrawalSubmitting, CardDisputeStatusPendingResponse, CardDisputeStatusLost, CardDisputeStatusWon, CardDisputeStatusRejected:
		return true
	}
	return false
}

// CardDisputeType A constant representing the object's type. For this resource
// it will always be
// `card_dispute`.
type CardDisputeType string

const (
	CardDisputeTypeCardDispute CardDisputeType = "card_dispute"
)

// IsKnown reports whether CardDisputeType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeType) IsKnown() bool {
	return r == CardDisputeTypeCardDispute
}

// CardDisputeVisaNetworkEventsCategory the category of the user submission. We
// may add additional possible values for
// this enum over time; your application should be able to handle such
// additions
// gracefully.
type CardDisputeVisaNetworkEventsCategory string

const (
	CardDisputeVisaNetworkEventsCategoryChargebackAccepted                     CardDisputeVisaNetworkEventsCategory = "chargeback_accepted"
	CardDisputeVisaNetworkEventsCategoryChargebackSubmitted                    CardDisputeVisaNetworkEventsCategory = "chargeback_submitted"
	CardDisputeVisaNetworkEventsCategoryChargebackTimedOut                     CardDisputeVisaNetworkEventsCategory = "chargeback_timed_out"
	CardDisputeVisaNetworkEventsCategoryMerchantPrearbitrationDeclineSubmitted CardDisputeVisaNetworkEventsCategory = "merchant_prearbitration_decline_submitted"
	CardDisputeVisaNetworkEventsCategoryMerchantPrearbitrationReceived         CardDisputeVisaNetworkEventsCategory = "merchant_prearbitration_received"
	CardDisputeVisaNetworkEventsCategoryMerchantPrearbitrationTimedOut         CardDisputeVisaNetworkEventsCategory = "merchant_prearbitration_timed_out"
	CardDisputeVisaNetworkEventsCategoryRepresented                            CardDisputeVisaNetworkEventsCategory = "represented"
	CardDisputeVisaNetworkEventsCategoryRepresentmentTimedOut                  CardDisputeVisaNetworkEventsCategory = "representment_timed_out"
	CardDisputeVisaNetworkEventsCategoryUserPrearbitrationAccepted             CardDisputeVisaNetworkEventsCategory = "user_prearbitration_accepted"
	CardDisputeVisaNetworkEventsCategoryUserPrearbitrationDeclined             CardDisputeVisaNetworkEventsCategory = "user_prearbitration_declined"
	CardDisputeVisaNetworkEventsCategoryUserPrearbitrationSubmitted            CardDisputeVisaNetworkEventsCategory = "user_prearbitration_submitted"
	CardDisputeVisaNetworkEventsCategoryUserPrearbitrationTimedOut             CardDisputeVisaNetworkEventsCategory = "user_prearbitration_timed_out"
	CardDisputeVisaNetworkEventsCategoryUserWithdrawalSubmitted                CardDisputeVisaNetworkEventsCategory = "user_withdrawal_submitted"
)

// IsKnown reports whether CardDisputeVisaNetworkEventsCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaNetworkEventsCategory) IsKnown() bool {
	switch r {
	case CardDisputeVisaNetworkEventsCategoryChargebackAccepted, CardDisputeVisaNetworkEventsCategoryChargebackSubmitted, CardDisputeVisaNetworkEventsCategoryChargebackTimedOut, CardDisputeVisaNetworkEventsCategoryMerchantPrearbitrationDeclineSubmitted, CardDisputeVisaNetworkEventsCategoryMerchantPrearbitrationReceived, CardDisputeVisaNetworkEventsCategoryMerchantPrearbitrationTimedOut, CardDisputeVisaNetworkEventsCategoryRepresented, CardDisputeVisaNetworkEventsCategoryRepresentmentTimedOut, CardDisputeVisaNetworkEventsCategoryUserPrearbitrationAccepted, CardDisputeVisaNetworkEventsCategoryUserPrearbitrationDeclined, CardDisputeVisaNetworkEventsCategoryUserPrearbitrationSubmitted, CardDisputeVisaNetworkEventsCategoryUserPrearbitrationTimedOut, CardDisputeVisaNetworkEventsCategoryUserWithdrawalSubmitted:
		return true
	}
	return false
}

// CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory the
// category of compelling evidence provided by the merchant.
type CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory string

const (
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryAuthorizedSigner                                                       CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory = "authorized_signer"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryDelivery                                                               CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory = "delivery"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryDeliveryAtPlaceOfEmployment                                            CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory = "delivery_at_place_of_employment"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryDigitalGoodsDownload                                                   CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory = "digital_goods_download"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryDynamicCurrencyConversionActivelyChosen                                CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory = "dynamic_currency_conversion_actively_chosen"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryFlightManifestAndPurchaseItinerary                                     CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory = "flight_manifest_and_purchase_itinerary"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryHouseholdMemberSigner                                                  CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory = "household_member_signer"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryLegitimateSpendAcrossPaymentTypesForSameMerchandise                    CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory = "legitimate_spend_across_payment_types_for_same_merchandise"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryMerchandiseUse                                                         CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory = "merchandise_use"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryPassengerTransportTicketUse                                            CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory = "passenger_transport_ticket_use"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryRecurringTransactionWithBindingContractOrPreviousUndisputedTransaction CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory = "recurring_transaction_with_binding_contract_or_previous_undisputed_transaction"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategorySignedDeliveryOrPickupForm                                             CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory = "signed_delivery_or_pickup_form"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategorySignedMailOrderPhoneOrderForm                                          CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory = "signed_mail_order_phone_order_form"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryTravelAndExpenseLoyaltyTransaction                                     CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory = "travel_and_expense_loyalty_transaction"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryTravelAndExpenseSubsequentPurchase                                     CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory = "travel_and_expense_subsequent_purchase"
)

// IsKnown reports whether CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategory) IsKnown() bool {
	switch r {
	case CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryAuthorizedSigner, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryDelivery, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryDeliveryAtPlaceOfEmployment, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryDigitalGoodsDownload, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryDynamicCurrencyConversionActivelyChosen, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryFlightManifestAndPurchaseItinerary, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryHouseholdMemberSigner, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryLegitimateSpendAcrossPaymentTypesForSameMerchandise, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryMerchandiseUse, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryPassengerTransportTicketUse, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryRecurringTransactionWithBindingContractOrPreviousUndisputedTransaction, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategorySignedDeliveryOrPickupForm, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategorySignedMailOrderPhoneOrderForm, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryTravelAndExpenseLoyaltyTransaction, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedCompellingEvidenceCategoryTravelAndExpenseSubsequentPurchase:
		return true
	}
	return false
}

// CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedInvalidDisputeReason the
// reason a merchant considers the dispute invalid.
type CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedInvalidDisputeReason string

const (
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedInvalidDisputeReasonOther                                  CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedInvalidDisputeReason = "other"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedInvalidDisputeReasonSpecialAuthorizationProceduresFollowed CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedInvalidDisputeReason = "special_authorization_procedures_followed"
)

// IsKnown reports whether CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedInvalidDisputeReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedInvalidDisputeReason) IsKnown() bool {
	switch r {
	case CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedInvalidDisputeReasonOther, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedInvalidDisputeReasonSpecialAuthorizationProceduresFollowed:
		return true
	}
	return false
}

// CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReason the reason
// the merchant re-presented the dispute.
type CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReason string

const (
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReasonCardholderNoLongerDisputes                CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReason = "cardholder_no_longer_disputes"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReasonCompellingEvidence                        CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReason = "compelling_evidence"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReasonCreditOrReversalProcessed                 CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReason = "credit_or_reversal_processed"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReasonDelayedChargeTransaction                  CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReason = "delayed_charge_transaction"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReasonEvidenceOfImprint                         CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReason = "evidence_of_imprint"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReasonInvalidDispute                            CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReason = "invalid_dispute"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReasonNonFiatCurrencyOrNonFungibleTokenReceived CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReason = "non_fiat_currency_or_non_fungible_token_received"
	CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReasonPriorUndisputedNonFraudTransactions       CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReason = "prior_undisputed_non_fraud_transactions"
)

// IsKnown reports whether CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReason) IsKnown() bool {
	switch r {
	case CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReasonCardholderNoLongerDisputes, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReasonCompellingEvidence, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReasonCreditOrReversalProcessed, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReasonDelayedChargeTransaction, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReasonEvidenceOfImprint, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReasonInvalidDispute, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReasonNonFiatCurrencyOrNonFungibleTokenReceived, CardDisputeVisaNetworkEventsMerchantPrearbitrationReceivedReasonPriorUndisputedNonFraudTransactions:
		return true
	}
	return false
}

// CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason the reason a
// merchant considers the dispute invalid.
type CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason string

const (
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonAutomaticTellerMachineTransactionProofProvided              CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "automatic_teller_machine_transaction_proof_provided"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonBalanceOfPartialPrepaymentNotPaid                           CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "balance_of_partial_prepayment_not_paid"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonCardholderCanceledBeforeExpectedMerchandiseReceiptDate      CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "cardholder_canceled_before_expected_merchandise_receipt_date"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonCardholderCanceledBeforeExpectedServicesReceiptDate         CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "cardholder_canceled_before_expected_services_receipt_date"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonCardholderCanceledDifferentDate                             CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "cardholder_canceled_different_date"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonCardholderDidNotCancelAccordingToPolicy                     CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "cardholder_did_not_cancel_according_to_policy"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonCardholderReceivedMerchandise                               CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "cardholder_received_merchandise"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonCountryCodeCorrect                                          CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "country_code_correct"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonCreditProcessedCorrectly                                    CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "credit_processed_correctly"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonCurrencyCorrect                                             CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "currency_correct"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonDisputeIsForQuality                                         CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "dispute_is_for_quality"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonDisputeIsForVisaCashBackTransactionPortion                  CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "dispute_is_for_visa_cash_back_transaction_portion"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonDisputedAmountIsValueAddedTax                               CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "disputed_amount_is_value_added_tax"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonDisputedAmountIsValueAddedTaxNoCreditReceiptProvided        CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "disputed_amount_is_value_added_tax_no_credit_receipt_provided"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonLimitedReturnOrCancellationPolicyProperlyDisclosed          CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "limited_return_or_cancellation_policy_properly_disclosed"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonMerchandiseHeldAtCardholderCustomsAgency                    CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "merchandise_held_at_cardholder_customs_agency"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonMerchandiseMatchesDescription                               CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "merchandise_matches_description"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonMerchandiseNotCounterfeit                                   CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "merchandise_not_counterfeit"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonMerchandiseNotDamaged                                       CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "merchandise_not_damaged"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonMerchandiseNotDefective                                     CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "merchandise_not_defective"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonMerchandiseProvidedPriorToCancellationDate                  CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "merchandise_provided_prior_to_cancellation_date"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonMerchandiseQualityMatchesDescription                        CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "merchandise_quality_matches_description"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonMerchandiseReturnNotAttempted                               CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "merchandise_return_not_attempted"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonMerchantNotNotifiedOfClosedAccount                          CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "merchant_not_notified_of_closed_account"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonNameOnFlightManifestMatchesPurchase                         CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "name_on_flight_manifest_matches_purchase"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonNoCreditReceiptProvided                                     CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "no_credit_receipt_provided"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonOther                                                       CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "other"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonProcessingErrorIncorrect                                    CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "processing_error_incorrect"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonReturnedMechandiseHeldAtCustomsAgencyOutsideMerchantCountry CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "returned_merchandise_held_at_customs_agency_outside_merchant_country"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonServicesMatchDescription                                    CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "services_match_description"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonServicesProvidedPriorToCancellationDate                     CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "services_provided_prior_to_cancellation_date"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonServicesUsedAfterCancellationDate                           CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "services_used_after_cancellation_date"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonTermsOfServiceNotMisrepresented                             CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "terms_of_service_not_misrepresented"
	CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonTransactionCodeCorrect                                      CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason = "transaction_code_correct"
)

// IsKnown reports whether CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReason) IsKnown() bool {
	switch r {
	case CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonAutomaticTellerMachineTransactionProofProvided, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonBalanceOfPartialPrepaymentNotPaid, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonCardholderCanceledBeforeExpectedMerchandiseReceiptDate, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonCardholderCanceledBeforeExpectedServicesReceiptDate, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonCardholderCanceledDifferentDate, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonCardholderDidNotCancelAccordingToPolicy, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonCardholderReceivedMerchandise, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonCountryCodeCorrect, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonCreditProcessedCorrectly, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonCurrencyCorrect, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonDisputeIsForQuality, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonDisputeIsForVisaCashBackTransactionPortion, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonDisputedAmountIsValueAddedTax, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonDisputedAmountIsValueAddedTaxNoCreditReceiptProvided, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonLimitedReturnOrCancellationPolicyProperlyDisclosed, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonMerchandiseHeldAtCardholderCustomsAgency, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonMerchandiseMatchesDescription, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonMerchandiseNotCounterfeit, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonMerchandiseNotDamaged, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonMerchandiseNotDefective, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonMerchandiseProvidedPriorToCancellationDate, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonMerchandiseQualityMatchesDescription, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonMerchandiseReturnNotAttempted, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonMerchantNotNotifiedOfClosedAccount, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonNameOnFlightManifestMatchesPurchase, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonNoCreditReceiptProvided, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonOther, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonProcessingErrorIncorrect, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonReturnedMechandiseHeldAtCustomsAgencyOutsideMerchantCountry, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonServicesMatchDescription, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonServicesProvidedPriorToCancellationDate, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonServicesUsedAfterCancellationDate, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonTermsOfServiceNotMisrepresented, CardDisputeVisaNetworkEventsRepresentedInvalidDisputeReasonTransactionCodeCorrect:
		return true
	}
	return false
}

// CardDisputeVisaNetworkEventsRepresentedReason the reason the merchant
// re-presented the dispute.
type CardDisputeVisaNetworkEventsRepresentedReason string

const (
	CardDisputeVisaNetworkEventsRepresentedReasonCardholderNoLongerDisputes                   CardDisputeVisaNetworkEventsRepresentedReason = "cardholder_no_longer_disputes"
	CardDisputeVisaNetworkEventsRepresentedReasonCreditOrReversalProcessed                    CardDisputeVisaNetworkEventsRepresentedReason = "credit_or_reversal_processed"
	CardDisputeVisaNetworkEventsRepresentedReasonInvalidDispute                               CardDisputeVisaNetworkEventsRepresentedReason = "invalid_dispute"
	CardDisputeVisaNetworkEventsRepresentedReasonNonFiatCurrencyOrNonFungibleTokenAsDescribed CardDisputeVisaNetworkEventsRepresentedReason = "non_fiat_currency_or_non_fungible_token_as_described"
	CardDisputeVisaNetworkEventsRepresentedReasonNonFiatCurrencyOrNonFungibleTokenReceived    CardDisputeVisaNetworkEventsRepresentedReason = "non_fiat_currency_or_non_fungible_token_received"
	CardDisputeVisaNetworkEventsRepresentedReasonProofOfCashDisbursement                      CardDisputeVisaNetworkEventsRepresentedReason = "proof_of_cash_disbursement"
	CardDisputeVisaNetworkEventsRepresentedReasonReversalIssued                               CardDisputeVisaNetworkEventsRepresentedReason = "reversal_issued"
)

// IsKnown reports whether CardDisputeVisaNetworkEventsRepresentedReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaNetworkEventsRepresentedReason) IsKnown() bool {
	switch r {
	case CardDisputeVisaNetworkEventsRepresentedReasonCardholderNoLongerDisputes, CardDisputeVisaNetworkEventsRepresentedReasonCreditOrReversalProcessed, CardDisputeVisaNetworkEventsRepresentedReasonInvalidDispute, CardDisputeVisaNetworkEventsRepresentedReasonNonFiatCurrencyOrNonFungibleTokenAsDescribed, CardDisputeVisaNetworkEventsRepresentedReasonNonFiatCurrencyOrNonFungibleTokenReceived, CardDisputeVisaNetworkEventsRepresentedReasonProofOfCashDisbursement, CardDisputeVisaNetworkEventsRepresentedReasonReversalIssued:
		return true
	}
	return false
}

// CardDisputeVisaRequiredUserSubmissionCategory the category of the currently
// required user submission if the user wishes to
// proceed with the dispute. Present if and only if status is
// `user_submission_required`. Otherwise, this will be `nil`.
type CardDisputeVisaRequiredUserSubmissionCategory string

const (
	CardDisputeVisaRequiredUserSubmissionCategoryChargeback                    CardDisputeVisaRequiredUserSubmissionCategory = "chargeback"
	CardDisputeVisaRequiredUserSubmissionCategoryMerchantPrearbitrationDecline CardDisputeVisaRequiredUserSubmissionCategory = "merchant_prearbitration_decline"
	CardDisputeVisaRequiredUserSubmissionCategoryUserPrearbitration            CardDisputeVisaRequiredUserSubmissionCategory = "user_prearbitration"
)

// IsKnown reports whether CardDisputeVisaRequiredUserSubmissionCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaRequiredUserSubmissionCategory) IsKnown() bool {
	switch r {
	case CardDisputeVisaRequiredUserSubmissionCategoryChargeback, CardDisputeVisaRequiredUserSubmissionCategoryMerchantPrearbitrationDecline, CardDisputeVisaRequiredUserSubmissionCategoryUserPrearbitration:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsCategory the category of the user submission.
// We may add additional possible values for
// this enum over time; your application should be able to handle such
// additions
// gracefully.
type CardDisputeVisaUserSubmissionsCategory string

const (
	CardDisputeVisaUserSubmissionsCategoryChargeback                    CardDisputeVisaUserSubmissionsCategory = "chargeback"
	CardDisputeVisaUserSubmissionsCategoryMerchantPrearbitrationDecline CardDisputeVisaUserSubmissionsCategory = "merchant_prearbitration_decline"
	CardDisputeVisaUserSubmissionsCategoryUserPrearbitration            CardDisputeVisaUserSubmissionsCategory = "user_prearbitration"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsCategory) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsCategoryChargeback, CardDisputeVisaUserSubmissionsCategoryMerchantPrearbitrationDecline, CardDisputeVisaUserSubmissionsCategoryUserPrearbitration:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsStatus the status of the Visa Card Dispute
// User Submission.
type CardDisputeVisaUserSubmissionsStatus string

const (
	CardDisputeVisaUserSubmissionsStatusAbandoned                   CardDisputeVisaUserSubmissionsStatus = "abandoned"
	CardDisputeVisaUserSubmissionsStatusAccepted                    CardDisputeVisaUserSubmissionsStatus = "accepted"
	CardDisputeVisaUserSubmissionsStatusFurtherInformationRequested CardDisputeVisaUserSubmissionsStatus = "further_information_requested"
	CardDisputeVisaUserSubmissionsStatusPendingReviewing            CardDisputeVisaUserSubmissionsStatus = "pending_reviewing"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsStatus) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsStatusAbandoned, CardDisputeVisaUserSubmissionsStatusAccepted, CardDisputeVisaUserSubmissionsStatusFurtherInformationRequested, CardDisputeVisaUserSubmissionsStatusPendingReviewing:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackAuthorizationAccountStatus account
// status.
type CardDisputeVisaUserSubmissionsChargebackAuthorizationAccountStatus string

const (
	CardDisputeVisaUserSubmissionsChargebackAuthorizationAccountStatusAccountClosed CardDisputeVisaUserSubmissionsChargebackAuthorizationAccountStatus = "account_closed"
	CardDisputeVisaUserSubmissionsChargebackAuthorizationAccountStatusCreditProblem CardDisputeVisaUserSubmissionsChargebackAuthorizationAccountStatus = "credit_problem"
	CardDisputeVisaUserSubmissionsChargebackAuthorizationAccountStatusFraud         CardDisputeVisaUserSubmissionsChargebackAuthorizationAccountStatus = "fraud"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackAuthorizationAccountStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackAuthorizationAccountStatus) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackAuthorizationAccountStatusAccountClosed, CardDisputeVisaUserSubmissionsChargebackAuthorizationAccountStatusCreditProblem, CardDisputeVisaUserSubmissionsChargebackAuthorizationAccountStatusFraud:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackCategory category.
type CardDisputeVisaUserSubmissionsChargebackCategory string

const (
	CardDisputeVisaUserSubmissionsChargebackCategoryAuthorization                                CardDisputeVisaUserSubmissionsChargebackCategory = "authorization"
	CardDisputeVisaUserSubmissionsChargebackCategoryConsumerCanceledMerchandise                  CardDisputeVisaUserSubmissionsChargebackCategory = "consumer_canceled_merchandise"
	CardDisputeVisaUserSubmissionsChargebackCategoryConsumerCanceledRecurringTransaction         CardDisputeVisaUserSubmissionsChargebackCategory = "consumer_canceled_recurring_transaction"
	CardDisputeVisaUserSubmissionsChargebackCategoryConsumerCanceledServices                     CardDisputeVisaUserSubmissionsChargebackCategory = "consumer_canceled_services"
	CardDisputeVisaUserSubmissionsChargebackCategoryConsumerCounterfeitMerchandise               CardDisputeVisaUserSubmissionsChargebackCategory = "consumer_counterfeit_merchandise"
	CardDisputeVisaUserSubmissionsChargebackCategoryConsumerCreditNotProcessed                   CardDisputeVisaUserSubmissionsChargebackCategory = "consumer_credit_not_processed"
	CardDisputeVisaUserSubmissionsChargebackCategoryConsumerDamagedOrDefectiveMerchandise        CardDisputeVisaUserSubmissionsChargebackCategory = "consumer_damaged_or_defective_merchandise"
	CardDisputeVisaUserSubmissionsChargebackCategoryConsumerMerchandiseMisrepresentation         CardDisputeVisaUserSubmissionsChargebackCategory = "consumer_merchandise_misrepresentation"
	CardDisputeVisaUserSubmissionsChargebackCategoryConsumerMerchandiseNotAsDescribed            CardDisputeVisaUserSubmissionsChargebackCategory = "consumer_merchandise_not_as_described"
	CardDisputeVisaUserSubmissionsChargebackCategoryConsumerMerchandiseNotReceived               CardDisputeVisaUserSubmissionsChargebackCategory = "consumer_merchandise_not_received"
	CardDisputeVisaUserSubmissionsChargebackCategoryConsumerNonReceiptOfCash                     CardDisputeVisaUserSubmissionsChargebackCategory = "consumer_non_receipt_of_cash"
	CardDisputeVisaUserSubmissionsChargebackCategoryConsumerOriginalCreditTransactionNotAccepted CardDisputeVisaUserSubmissionsChargebackCategory = "consumer_original_credit_transaction_not_accepted"
	CardDisputeVisaUserSubmissionsChargebackCategoryConsumerQualityMerchandise                   CardDisputeVisaUserSubmissionsChargebackCategory = "consumer_quality_merchandise"
	CardDisputeVisaUserSubmissionsChargebackCategoryConsumerQualityServices                      CardDisputeVisaUserSubmissionsChargebackCategory = "consumer_quality_services"
	CardDisputeVisaUserSubmissionsChargebackCategoryConsumerServicesMisrepresentation            CardDisputeVisaUserSubmissionsChargebackCategory = "consumer_services_misrepresentation"
	CardDisputeVisaUserSubmissionsChargebackCategoryConsumerServicesNotAsDescribed               CardDisputeVisaUserSubmissionsChargebackCategory = "consumer_services_not_as_described"
	CardDisputeVisaUserSubmissionsChargebackCategoryConsumerServicesNotReceived                  CardDisputeVisaUserSubmissionsChargebackCategory = "consumer_services_not_received"
	CardDisputeVisaUserSubmissionsChargebackCategoryFraud                                        CardDisputeVisaUserSubmissionsChargebackCategory = "fraud"
	CardDisputeVisaUserSubmissionsChargebackCategoryProcessingError                              CardDisputeVisaUserSubmissionsChargebackCategory = "processing_error"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackCategory) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackCategoryAuthorization, CardDisputeVisaUserSubmissionsChargebackCategoryConsumerCanceledMerchandise, CardDisputeVisaUserSubmissionsChargebackCategoryConsumerCanceledRecurringTransaction, CardDisputeVisaUserSubmissionsChargebackCategoryConsumerCanceledServices, CardDisputeVisaUserSubmissionsChargebackCategoryConsumerCounterfeitMerchandise, CardDisputeVisaUserSubmissionsChargebackCategoryConsumerCreditNotProcessed, CardDisputeVisaUserSubmissionsChargebackCategoryConsumerDamagedOrDefectiveMerchandise, CardDisputeVisaUserSubmissionsChargebackCategoryConsumerMerchandiseMisrepresentation, CardDisputeVisaUserSubmissionsChargebackCategoryConsumerMerchandiseNotAsDescribed, CardDisputeVisaUserSubmissionsChargebackCategoryConsumerMerchandiseNotReceived, CardDisputeVisaUserSubmissionsChargebackCategoryConsumerNonReceiptOfCash, CardDisputeVisaUserSubmissionsChargebackCategoryConsumerOriginalCreditTransactionNotAccepted, CardDisputeVisaUserSubmissionsChargebackCategoryConsumerQualityMerchandise, CardDisputeVisaUserSubmissionsChargebackCategoryConsumerQualityServices, CardDisputeVisaUserSubmissionsChargebackCategoryConsumerServicesMisrepresentation, CardDisputeVisaUserSubmissionsChargebackCategoryConsumerServicesNotAsDescribed, CardDisputeVisaUserSubmissionsChargebackCategoryConsumerServicesNotReceived, CardDisputeVisaUserSubmissionsChargebackCategoryFraud, CardDisputeVisaUserSubmissionsChargebackCategoryProcessingError:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate canceled
// prior to ship date.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDateCanceledPriorToShipDate    CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate = "canceled_prior_to_ship_date"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDateNotCanceledPriorToShipDate CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate = "not_canceled_prior_to_ship_date"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDateCanceledPriorToShipDate, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDateNotCanceledPriorToShipDate:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided cancellation
// policy provided.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvidedNotProvided CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided = "not_provided"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvidedProvided    CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided = "provided"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvidedNotProvided, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvidedProvided:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseMerchantResolutionAttempted string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseMerchantResolutionAttemptedAttempted            CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseMerchantResolutionAttempted = "attempted"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseMerchantResolutionAttemptedAttempted, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason attempt
// reason.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonMerchantNotResponding         CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason = "merchant_not_responding"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonNoReturnAuthorizationProvided CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason = "no_return_authorization_provided"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonNoReturnInstructions          CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason = "no_return_instructions"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonRequestedNotToReturn          CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason = "requested_not_to_return"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonReturnNotAccepted             CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason = "return_not_accepted"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonMerchantNotResponding, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonNoReturnAuthorizationProvided, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonNoReturnInstructions, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonRequestedNotToReturn, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonReturnNotAccepted:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnOutcome return
// outcome.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnOutcome string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnOutcomeNotReturned     CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnOutcome = "not_returned"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnOutcomeReturned        CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnOutcome = "returned"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnOutcomeReturnAttempted CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnOutcome = "return_attempted"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnOutcome) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnOutcomeNotReturned, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnOutcomeReturned, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnOutcomeReturnAttempted:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethod return
// method.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethod string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethodDhl           CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethod = "dhl"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethodFaceToFace    CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethod = "face_to_face"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethodFedex         CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethod = "fedex"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethodOther         CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethod = "other"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethodPostalService CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethod = "postal_service"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethodUps           CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethod = "ups"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethod) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethodDhl, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethodFaceToFace, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethodFedex, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethodOther, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethodPostalService, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledMerchandiseReturnedReturnMethodUps:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledRecurringTransactionCancellationTarget cancellation
// target.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledRecurringTransactionCancellationTarget string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledRecurringTransactionCancellationTargetAccount     CardDisputeVisaUserSubmissionsChargebackConsumerCanceledRecurringTransactionCancellationTarget = "account"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledRecurringTransactionCancellationTargetTransaction CardDisputeVisaUserSubmissionsChargebackConsumerCanceledRecurringTransactionCancellationTarget = "transaction"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerCanceledRecurringTransactionCancellationTarget is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerCanceledRecurringTransactionCancellationTarget) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerCanceledRecurringTransactionCancellationTargetAccount, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledRecurringTransactionCancellationTargetTransaction:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided cancellation
// policy provided.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvidedNotProvided CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided = "not_provided"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvidedProvided    CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided = "provided"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvidedNotProvided, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvidedProvided:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesGuaranteedReservationExplanation explanation.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesGuaranteedReservationExplanation string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesGuaranteedReservationExplanationCardholderCanceledPriorToService                         CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesGuaranteedReservationExplanation = "cardholder_canceled_prior_to_service"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesGuaranteedReservationExplanationCardholderCancellationAttemptWithin24HoursOfConfirmation CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesGuaranteedReservationExplanation = "cardholder_cancellation_attempt_within_24_hours_of_confirmation"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesGuaranteedReservationExplanationMerchantBilledNoShow                                     CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesGuaranteedReservationExplanation = "merchant_billed_no_show"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesGuaranteedReservationExplanation is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesGuaranteedReservationExplanation) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesGuaranteedReservationExplanationCardholderCanceledPriorToService, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesGuaranteedReservationExplanationCardholderCancellationAttemptWithin24HoursOfConfirmation, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesGuaranteedReservationExplanationMerchantBilledNoShow:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesMerchantResolutionAttempted string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesMerchantResolutionAttemptedAttempted            CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesMerchantResolutionAttempted = "attempted"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesMerchantResolutionAttemptedAttempted, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesServiceType service
// type.
type CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesServiceType string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesServiceTypeGuaranteedReservation CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesServiceType = "guaranteed_reservation"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesServiceTypeOther                 CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesServiceType = "other"
	CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesServiceTypeTimeshare             CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesServiceType = "timeshare"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesServiceType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesServiceType) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesServiceTypeGuaranteedReservation, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesServiceTypeOther, CardDisputeVisaUserSubmissionsChargebackConsumerCanceledServicesServiceTypeTimeshare:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttemptedAttempted            CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted = "attempted"
	CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttemptedAttempted, CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason attempt
// reason.
type CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonMerchantNotResponding         CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason = "merchant_not_responding"
	CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonNoReturnAuthorizationProvided CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason = "no_return_authorization_provided"
	CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonNoReturnInstructions          CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason = "no_return_instructions"
	CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonRequestedNotToReturn          CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason = "requested_not_to_return"
	CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonReturnNotAccepted             CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason = "return_not_accepted"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonMerchantNotResponding, CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonNoReturnAuthorizationProvided, CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonNoReturnInstructions, CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonRequestedNotToReturn, CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonReturnNotAccepted:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcome return
// outcome.
type CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcome string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcomeNotReturned     CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcome = "not_returned"
	CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcomeReturned        CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcome = "returned"
	CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcomeReturnAttempted CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcome = "return_attempted"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcome) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcomeNotReturned, CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcomeReturned, CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcomeReturnAttempted:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod return
// method.
type CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodDhl           CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod = "dhl"
	CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodFaceToFace    CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod = "face_to_face"
	CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodFedex         CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod = "fedex"
	CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodOther         CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod = "other"
	CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodPostalService CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod = "postal_service"
	CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodUps           CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod = "ups"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodDhl, CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodFaceToFace, CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodFedex, CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodOther, CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodPostalService, CardDisputeVisaUserSubmissionsChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodUps:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttempted string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttemptedAttempted            CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttempted = "attempted"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttemptedAttempted, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason attempt
// reason.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonMerchantNotResponding         CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason = "merchant_not_responding"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonNoReturnAuthorizationProvided CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason = "no_return_authorization_provided"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonNoReturnInstructions          CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason = "no_return_instructions"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonRequestedNotToReturn          CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason = "requested_not_to_return"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonReturnNotAccepted             CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason = "return_not_accepted"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonMerchantNotResponding, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonNoReturnAuthorizationProvided, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonNoReturnInstructions, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonRequestedNotToReturn, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonReturnNotAccepted:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnOutcome return
// outcome.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnOutcome string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnOutcomeNotReturned     CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnOutcome = "not_returned"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnOutcomeReturned        CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnOutcome = "returned"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnOutcomeReturnAttempted CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnOutcome = "return_attempted"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnOutcome) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnOutcomeNotReturned, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnOutcomeReturned, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnOutcomeReturnAttempted:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod return
// method.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodDhl           CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod = "dhl"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodFaceToFace    CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod = "face_to_face"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodFedex         CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod = "fedex"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodOther         CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod = "other"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodPostalService CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod = "postal_service"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodUps           CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod = "ups"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodDhl, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodFaceToFace, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodFedex, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodOther, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodPostalService, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodUps:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttemptedAttempted            CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted = "attempted"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttemptedAttempted, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason attempt
// reason.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonMerchantNotResponding         CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason = "merchant_not_responding"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonNoReturnAuthorizationProvided CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason = "no_return_authorization_provided"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonNoReturnInstructions          CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason = "no_return_instructions"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonRequestedNotToReturn          CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason = "requested_not_to_return"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonReturnNotAccepted             CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason = "return_not_accepted"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonMerchantNotResponding, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonNoReturnAuthorizationProvided, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonNoReturnInstructions, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonRequestedNotToReturn, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonReturnNotAccepted:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnOutcome return
// outcome.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnOutcome string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnOutcomeReturned        CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnOutcome = "returned"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnOutcomeReturnAttempted CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnOutcome = "return_attempted"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnOutcome) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnOutcomeReturned, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnOutcomeReturnAttempted:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod return
// method.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodDhl           CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod = "dhl"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodFaceToFace    CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod = "face_to_face"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodFedex         CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod = "fedex"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodOther         CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod = "other"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodPostalService CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod = "postal_service"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodUps           CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod = "ups"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodDhl, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodFaceToFace, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodFedex, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodOther, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodPostalService, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodUps:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedCancellationOutcome cancellation
// outcome.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedCancellationOutcome string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedCancellationOutcomeCardholderCancellationPriorToExpectedReceipt CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedCancellationOutcome = "cardholder_cancellation_prior_to_expected_receipt"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedCancellationOutcomeMerchantCancellation                         CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedCancellationOutcome = "merchant_cancellation"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedCancellationOutcomeNoCancellation                               CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedCancellationOutcome = "no_cancellation"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedCancellationOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedCancellationOutcome) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedCancellationOutcomeCardholderCancellationPriorToExpectedReceipt, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedCancellationOutcomeMerchantCancellation, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedCancellationOutcomeNoCancellation:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcome return
// outcome.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcome string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcomeNotReturned     CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcome = "not_returned"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcomeReturned        CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcome = "returned"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcomeReturnAttempted CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcome = "return_attempted"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcome) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcomeNotReturned, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcomeReturned, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcomeReturnAttempted:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDeliveryIssue delivery
// issue.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDeliveryIssue string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDeliveryIssueDelayed                  CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDeliveryIssue = "delayed"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDeliveryIssueDeliveredToWrongLocation CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDeliveryIssue = "delivered_to_wrong_location"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDeliveryIssue is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDeliveryIssue) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDeliveryIssueDelayed, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedDeliveryIssueDeliveredToWrongLocation:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttempted string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttemptedAttempted            CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttempted = "attempted"
	CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttemptedAttempted, CardDisputeVisaUserSubmissionsChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerOriginalCreditTransactionNotAcceptedReason reason.
type CardDisputeVisaUserSubmissionsChargebackConsumerOriginalCreditTransactionNotAcceptedReason string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerOriginalCreditTransactionNotAcceptedReasonProhibitedByLocalLawsOrRegulation CardDisputeVisaUserSubmissionsChargebackConsumerOriginalCreditTransactionNotAcceptedReason = "prohibited_by_local_laws_or_regulation"
	CardDisputeVisaUserSubmissionsChargebackConsumerOriginalCreditTransactionNotAcceptedReasonRecipientRefused                  CardDisputeVisaUserSubmissionsChargebackConsumerOriginalCreditTransactionNotAcceptedReason = "recipient_refused"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerOriginalCreditTransactionNotAcceptedReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerOriginalCreditTransactionNotAcceptedReason) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerOriginalCreditTransactionNotAcceptedReasonProhibitedByLocalLawsOrRegulation, CardDisputeVisaUserSubmissionsChargebackConsumerOriginalCreditTransactionNotAcceptedReasonRecipientRefused:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseMerchantResolutionAttempted string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseMerchantResolutionAttemptedAttempted            CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseMerchantResolutionAttempted = "attempted"
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseMerchantResolutionAttemptedAttempted, CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason attempt
// reason.
type CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonMerchantNotResponding         CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason = "merchant_not_responding"
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonNoReturnAuthorizationProvided CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason = "no_return_authorization_provided"
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonNoReturnInstructions          CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason = "no_return_instructions"
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonRequestedNotToReturn          CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason = "requested_not_to_return"
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonReturnNotAccepted             CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason = "return_not_accepted"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonMerchantNotResponding, CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonNoReturnAuthorizationProvided, CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonNoReturnInstructions, CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonRequestedNotToReturn, CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonReturnNotAccepted:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnOutcome return
// outcome.
type CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnOutcome string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnOutcomeNotReturned     CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnOutcome = "not_returned"
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnOutcomeReturned        CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnOutcome = "returned"
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnOutcomeReturnAttempted CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnOutcome = "return_attempted"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnOutcome) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnOutcomeNotReturned, CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnOutcomeReturned, CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnOutcomeReturnAttempted:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethod return
// method.
type CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethod string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethodDhl           CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethod = "dhl"
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethodFaceToFace    CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethod = "face_to_face"
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethodFedex         CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethod = "fedex"
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethodOther         CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethod = "other"
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethodPostalService CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethod = "postal_service"
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethodUps           CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethod = "ups"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethod) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethodDhl, CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethodFaceToFace, CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethodFedex, CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethodOther, CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethodPostalService, CardDisputeVisaUserSubmissionsChargebackConsumerQualityMerchandiseReturnedReturnMethodUps:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchant accepted
// by merchant.
type CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchant string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchantAccepted    CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchant = "accepted"
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchantNotAccepted CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchant = "not_accepted"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchant is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchant) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchantAccepted, CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchantNotAccepted:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedone cardholder
// paid to have work redone.
type CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedone string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedoneDidNotPayToHaveWorkRedone CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedone = "did_not_pay_to_have_work_redone"
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedonePaidToHaveWorkRedone      CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedone = "paid_to_have_work_redone"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedone is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedone) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedoneDidNotPayToHaveWorkRedone, CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedonePaidToHaveWorkRedone:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription non-fiat
// currency or non-fungible token related and not matching description.
type CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescriptionNotRelated CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription = "not_related"
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescriptionRelated    CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription = "related"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescriptionNotRelated, CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescriptionRelated:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesRestaurantFoodRelated whether
// the dispute is related to the quality of food from an eating place or
// restaurant. Must be provided when Merchant Category Code (MCC) is 5812, 5813
// or 5814.
type CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesRestaurantFoodRelated string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesRestaurantFoodRelatedNotRelated CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesRestaurantFoodRelated = "not_related"
	CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesRestaurantFoodRelatedRelated    CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesRestaurantFoodRelated = "related"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesRestaurantFoodRelated is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesRestaurantFoodRelated) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesRestaurantFoodRelatedNotRelated, CardDisputeVisaUserSubmissionsChargebackConsumerQualityServicesRestaurantFoodRelatedRelated:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant accepted
// by merchant.
type CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchantAccepted    CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant = "accepted"
	CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchantNotAccepted CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant = "not_accepted"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchantAccepted, CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchantNotAccepted:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationMerchantResolutionAttempted string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationMerchantResolutionAttemptedAttempted            CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationMerchantResolutionAttempted = "attempted"
	CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationMerchantResolutionAttemptedAttempted, CardDisputeVisaUserSubmissionsChargebackConsumerServicesMisrepresentationMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant accepted
// by merchant.
type CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchantAccepted    CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant = "accepted"
	CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchantNotAccepted CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant = "not_accepted"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchantAccepted, CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchantNotAccepted:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedMerchantResolutionAttempted string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedMerchantResolutionAttemptedAttempted            CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedMerchantResolutionAttempted = "attempted"
	CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedMerchantResolutionAttemptedAttempted, CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotAsDescribedMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedCancellationOutcome cancellation
// outcome.
type CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedCancellationOutcome string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedCancellationOutcomeCardholderCancellationPriorToExpectedReceipt CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedCancellationOutcome = "cardholder_cancellation_prior_to_expected_receipt"
	CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedCancellationOutcomeMerchantCancellation                         CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedCancellationOutcome = "merchant_cancellation"
	CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedCancellationOutcomeNoCancellation                               CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedCancellationOutcome = "no_cancellation"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedCancellationOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedCancellationOutcome) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedCancellationOutcomeCardholderCancellationPriorToExpectedReceipt, CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedCancellationOutcomeMerchantCancellation, CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedCancellationOutcomeNoCancellation:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedMerchantResolutionAttempted string

const (
	CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedMerchantResolutionAttemptedAttempted            CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedMerchantResolutionAttempted = "attempted"
	CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedMerchantResolutionAttemptedAttempted, CardDisputeVisaUserSubmissionsChargebackConsumerServicesNotReceivedMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackFraudFraudType fraud type.
type CardDisputeVisaUserSubmissionsChargebackFraudFraudType string

const (
	CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeAccountOrCredentialsTakeover CardDisputeVisaUserSubmissionsChargebackFraudFraudType = "account_or_credentials_takeover"
	CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeCardNotReceivedAsIssued      CardDisputeVisaUserSubmissionsChargebackFraudFraudType = "card_not_received_as_issued"
	CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeFraudulentApplication        CardDisputeVisaUserSubmissionsChargebackFraudFraudType = "fraudulent_application"
	CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeFraudulentUseOfAccountNumber CardDisputeVisaUserSubmissionsChargebackFraudFraudType = "fraudulent_use_of_account_number"
	CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeIncorrectProcessing          CardDisputeVisaUserSubmissionsChargebackFraudFraudType = "incorrect_processing"
	CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeIssuerReportedCounterfeit    CardDisputeVisaUserSubmissionsChargebackFraudFraudType = "issuer_reported_counterfeit"
	CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeLost                         CardDisputeVisaUserSubmissionsChargebackFraudFraudType = "lost"
	CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeManipulationOfAccountHolder  CardDisputeVisaUserSubmissionsChargebackFraudFraudType = "manipulation_of_account_holder"
	CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeMerchantMisrepresentation    CardDisputeVisaUserSubmissionsChargebackFraudFraudType = "merchant_misrepresentation"
	CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeMiscellaneous                CardDisputeVisaUserSubmissionsChargebackFraudFraudType = "miscellaneous"
	CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeStolen                       CardDisputeVisaUserSubmissionsChargebackFraudFraudType = "stolen"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackFraudFraudType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackFraudFraudType) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeAccountOrCredentialsTakeover, CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeCardNotReceivedAsIssued, CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeFraudulentApplication, CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeFraudulentUseOfAccountNumber, CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeIncorrectProcessing, CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeIssuerReportedCounterfeit, CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeLost, CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeManipulationOfAccountHolder, CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeMerchantMisrepresentation, CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeMiscellaneous, CardDisputeVisaUserSubmissionsChargebackFraudFraudTypeStolen:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackProcessingErrorErrorReason error
// reason.
type CardDisputeVisaUserSubmissionsChargebackProcessingErrorErrorReason string

const (
	CardDisputeVisaUserSubmissionsChargebackProcessingErrorErrorReasonDuplicateTransaction CardDisputeVisaUserSubmissionsChargebackProcessingErrorErrorReason = "duplicate_transaction"
	CardDisputeVisaUserSubmissionsChargebackProcessingErrorErrorReasonIncorrectAmount      CardDisputeVisaUserSubmissionsChargebackProcessingErrorErrorReason = "incorrect_amount"
	CardDisputeVisaUserSubmissionsChargebackProcessingErrorErrorReasonPaidByOtherMeans     CardDisputeVisaUserSubmissionsChargebackProcessingErrorErrorReason = "paid_by_other_means"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackProcessingErrorErrorReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackProcessingErrorErrorReason) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackProcessingErrorErrorReasonDuplicateTransaction, CardDisputeVisaUserSubmissionsChargebackProcessingErrorErrorReasonIncorrectAmount, CardDisputeVisaUserSubmissionsChargebackProcessingErrorErrorReasonPaidByOtherMeans:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackProcessingErrorMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeVisaUserSubmissionsChargebackProcessingErrorMerchantResolutionAttempted string

const (
	CardDisputeVisaUserSubmissionsChargebackProcessingErrorMerchantResolutionAttemptedAttempted            CardDisputeVisaUserSubmissionsChargebackProcessingErrorMerchantResolutionAttempted = "attempted"
	CardDisputeVisaUserSubmissionsChargebackProcessingErrorMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeVisaUserSubmissionsChargebackProcessingErrorMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackProcessingErrorMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackProcessingErrorMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackProcessingErrorMerchantResolutionAttemptedAttempted, CardDisputeVisaUserSubmissionsChargebackProcessingErrorMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence other
// form of payment evidence.
type CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence string

const (
	CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceCanceledCheck   CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence = "canceled_check"
	CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceCardTransaction CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence = "card_transaction"
	CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceCashReceipt     CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence = "cash_receipt"
	CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceOther           CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence = "other"
	CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceStatement       CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence = "statement"
	CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceVoucher         CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence = "voucher"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceCanceledCheck, CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceCardTransaction, CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceCashReceipt, CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceOther, CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceStatement, CardDisputeVisaUserSubmissionsChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceVoucher:
		return true
	}
	return false
}

// CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory the
// category the dispute is being changed to.
type CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory string

const (
	CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryAuthorization                                CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory = "authorization"
	CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerCanceledMerchandise                  CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory = "consumer_canceled_merchandise"
	CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerCanceledRecurringTransaction         CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory = "consumer_canceled_recurring_transaction"
	CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerCanceledServices                     CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory = "consumer_canceled_services"
	CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerCounterfeitMerchandise               CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory = "consumer_counterfeit_merchandise"
	CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerCreditNotProcessed                   CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory = "consumer_credit_not_processed"
	CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerDamagedOrDefectiveMerchandise        CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory = "consumer_damaged_or_defective_merchandise"
	CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerMerchandiseMisrepresentation         CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory = "consumer_merchandise_misrepresentation"
	CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerMerchandiseNotAsDescribed            CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory = "consumer_merchandise_not_as_described"
	CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerMerchandiseNotReceived               CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory = "consumer_merchandise_not_received"
	CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerNonReceiptOfCash                     CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory = "consumer_non_receipt_of_cash"
	CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerOriginalCreditTransactionNotAccepted CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory = "consumer_original_credit_transaction_not_accepted"
	CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerQualityMerchandise                   CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory = "consumer_quality_merchandise"
	CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerQualityServices                      CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory = "consumer_quality_services"
	CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerServicesMisrepresentation            CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory = "consumer_services_misrepresentation"
	CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerServicesNotAsDescribed               CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory = "consumer_services_not_as_described"
	CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerServicesNotReceived                  CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory = "consumer_services_not_received"
	CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryFraud                                        CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory = "fraud"
	CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryProcessingError                              CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory = "processing_error"
)

// IsKnown reports whether CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategory) IsKnown() bool {
	switch r {
	case CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryAuthorization, CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerCanceledMerchandise, CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerCanceledRecurringTransaction, CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerCanceledServices, CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerCounterfeitMerchandise, CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerCreditNotProcessed, CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerDamagedOrDefectiveMerchandise, CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerMerchandiseMisrepresentation, CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerMerchandiseNotAsDescribed, CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerMerchandiseNotReceived, CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerNonReceiptOfCash, CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerOriginalCreditTransactionNotAccepted, CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerQualityMerchandise, CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerQualityServices, CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerServicesMisrepresentation, CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerServicesNotAsDescribed, CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryConsumerServicesNotReceived, CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryFraud, CardDisputeVisaUserSubmissionsUserPrearbitrationCategoryChangeCategoryProcessingError:
		return true
	}
	return false
}

// CardDisputeCreateParamsNetwork the network of the disputed transaction.
// Details specific to the network are
// required under the sub-object with the same identifier as the network.
type CardDisputeCreateParamsNetwork string

const (
	CardDisputeCreateParamsNetworkVisa CardDisputeCreateParamsNetwork = "visa"
)

// IsKnown reports whether CardDisputeCreateParamsNetwork is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsNetwork) IsKnown() bool {
	return r == CardDisputeCreateParamsNetworkVisa
}

// CardDisputeCreateParamsVisaCategory category.
type CardDisputeCreateParamsVisaCategory string

const (
	CardDisputeCreateParamsVisaCategoryAuthorization                                CardDisputeCreateParamsVisaCategory = "authorization"
	CardDisputeCreateParamsVisaCategoryConsumerCanceledMerchandise                  CardDisputeCreateParamsVisaCategory = "consumer_canceled_merchandise"
	CardDisputeCreateParamsVisaCategoryConsumerCanceledRecurringTransaction         CardDisputeCreateParamsVisaCategory = "consumer_canceled_recurring_transaction"
	CardDisputeCreateParamsVisaCategoryConsumerCanceledServices                     CardDisputeCreateParamsVisaCategory = "consumer_canceled_services"
	CardDisputeCreateParamsVisaCategoryConsumerCounterfeitMerchandise               CardDisputeCreateParamsVisaCategory = "consumer_counterfeit_merchandise"
	CardDisputeCreateParamsVisaCategoryConsumerCreditNotProcessed                   CardDisputeCreateParamsVisaCategory = "consumer_credit_not_processed"
	CardDisputeCreateParamsVisaCategoryConsumerDamagedOrDefectiveMerchandise        CardDisputeCreateParamsVisaCategory = "consumer_damaged_or_defective_merchandise"
	CardDisputeCreateParamsVisaCategoryConsumerMerchandiseMisrepresentation         CardDisputeCreateParamsVisaCategory = "consumer_merchandise_misrepresentation"
	CardDisputeCreateParamsVisaCategoryConsumerMerchandiseNotAsDescribed            CardDisputeCreateParamsVisaCategory = "consumer_merchandise_not_as_described"
	CardDisputeCreateParamsVisaCategoryConsumerMerchandiseNotReceived               CardDisputeCreateParamsVisaCategory = "consumer_merchandise_not_received"
	CardDisputeCreateParamsVisaCategoryConsumerNonReceiptOfCash                     CardDisputeCreateParamsVisaCategory = "consumer_non_receipt_of_cash"
	CardDisputeCreateParamsVisaCategoryConsumerOriginalCreditTransactionNotAccepted CardDisputeCreateParamsVisaCategory = "consumer_original_credit_transaction_not_accepted"
	CardDisputeCreateParamsVisaCategoryConsumerQualityMerchandise                   CardDisputeCreateParamsVisaCategory = "consumer_quality_merchandise"
	CardDisputeCreateParamsVisaCategoryConsumerQualityServices                      CardDisputeCreateParamsVisaCategory = "consumer_quality_services"
	CardDisputeCreateParamsVisaCategoryConsumerServicesMisrepresentation            CardDisputeCreateParamsVisaCategory = "consumer_services_misrepresentation"
	CardDisputeCreateParamsVisaCategoryConsumerServicesNotAsDescribed               CardDisputeCreateParamsVisaCategory = "consumer_services_not_as_described"
	CardDisputeCreateParamsVisaCategoryConsumerServicesNotReceived                  CardDisputeCreateParamsVisaCategory = "consumer_services_not_received"
	CardDisputeCreateParamsVisaCategoryFraud                                        CardDisputeCreateParamsVisaCategory = "fraud"
	CardDisputeCreateParamsVisaCategoryProcessingError                              CardDisputeCreateParamsVisaCategory = "processing_error"
)

// IsKnown reports whether CardDisputeCreateParamsVisaCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaCategory) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaCategoryAuthorization, CardDisputeCreateParamsVisaCategoryConsumerCanceledMerchandise, CardDisputeCreateParamsVisaCategoryConsumerCanceledRecurringTransaction, CardDisputeCreateParamsVisaCategoryConsumerCanceledServices, CardDisputeCreateParamsVisaCategoryConsumerCounterfeitMerchandise, CardDisputeCreateParamsVisaCategoryConsumerCreditNotProcessed, CardDisputeCreateParamsVisaCategoryConsumerDamagedOrDefectiveMerchandise, CardDisputeCreateParamsVisaCategoryConsumerMerchandiseMisrepresentation, CardDisputeCreateParamsVisaCategoryConsumerMerchandiseNotAsDescribed, CardDisputeCreateParamsVisaCategoryConsumerMerchandiseNotReceived, CardDisputeCreateParamsVisaCategoryConsumerNonReceiptOfCash, CardDisputeCreateParamsVisaCategoryConsumerOriginalCreditTransactionNotAccepted, CardDisputeCreateParamsVisaCategoryConsumerQualityMerchandise, CardDisputeCreateParamsVisaCategoryConsumerQualityServices, CardDisputeCreateParamsVisaCategoryConsumerServicesMisrepresentation, CardDisputeCreateParamsVisaCategoryConsumerServicesNotAsDescribed, CardDisputeCreateParamsVisaCategoryConsumerServicesNotReceived, CardDisputeCreateParamsVisaCategoryFraud, CardDisputeCreateParamsVisaCategoryProcessingError:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaAuthorizationAccountStatus account status.
type CardDisputeCreateParamsVisaAuthorizationAccountStatus string

const (
	CardDisputeCreateParamsVisaAuthorizationAccountStatusAccountClosed CardDisputeCreateParamsVisaAuthorizationAccountStatus = "account_closed"
	CardDisputeCreateParamsVisaAuthorizationAccountStatusCreditProblem CardDisputeCreateParamsVisaAuthorizationAccountStatus = "credit_problem"
	CardDisputeCreateParamsVisaAuthorizationAccountStatusFraud         CardDisputeCreateParamsVisaAuthorizationAccountStatus = "fraud"
)

// IsKnown reports whether CardDisputeCreateParamsVisaAuthorizationAccountStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaAuthorizationAccountStatus) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaAuthorizationAccountStatusAccountClosed, CardDisputeCreateParamsVisaAuthorizationAccountStatusCreditProblem, CardDisputeCreateParamsVisaAuthorizationAccountStatusFraud:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerCanceledMerchandiseMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeCreateParamsVisaConsumerCanceledMerchandiseMerchantResolutionAttempted string

const (
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseMerchantResolutionAttemptedAttempted            CardDisputeCreateParamsVisaConsumerCanceledMerchandiseMerchantResolutionAttempted = "attempted"
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeCreateParamsVisaConsumerCanceledMerchandiseMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerCanceledMerchandiseMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerCanceledMerchandiseMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerCanceledMerchandiseMerchantResolutionAttemptedAttempted, CardDisputeCreateParamsVisaConsumerCanceledMerchandiseMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnOutcome return
// outcome.
type CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnOutcome string

const (
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnOutcomeNotReturned     CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnOutcome = "not_returned"
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnOutcomeReturned        CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnOutcome = "returned"
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnOutcomeReturnAttempted CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnOutcome = "return_attempted"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnOutcome) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnOutcomeNotReturned, CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnOutcomeReturned, CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnOutcomeReturnAttempted:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate canceled
// prior to ship date.
type CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate string

const (
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDateCanceledPriorToShipDate    CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate = "canceled_prior_to_ship_date"
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDateNotCanceledPriorToShipDate CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate = "not_canceled_prior_to_ship_date"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDateCanceledPriorToShipDate, CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDateNotCanceledPriorToShipDate:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided cancellation
// policy provided.
type CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided string

const (
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvidedNotProvided CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided = "not_provided"
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvidedProvided    CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided = "provided"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvidedNotProvided, CardDisputeCreateParamsVisaConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvidedProvided:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReason attempt
// reason.
type CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReason string

const (
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReasonMerchantNotResponding         CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReason = "merchant_not_responding"
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReasonNoReturnAuthorizationProvided CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReason = "no_return_authorization_provided"
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReasonNoReturnInstructions          CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReason = "no_return_instructions"
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReasonRequestedNotToReturn          CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReason = "requested_not_to_return"
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReasonReturnNotAccepted             CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReason = "return_not_accepted"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReason) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReasonMerchantNotResponding, CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReasonNoReturnAuthorizationProvided, CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReasonNoReturnInstructions, CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReasonRequestedNotToReturn, CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnAttemptedAttemptReasonReturnNotAccepted:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethod return
// method.
type CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethod string

const (
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethodDhl           CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethod = "dhl"
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethodFaceToFace    CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethod = "face_to_face"
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethodFedex         CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethod = "fedex"
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethodOther         CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethod = "other"
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethodPostalService CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethod = "postal_service"
	CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethodUps           CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethod = "ups"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethod) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethodDhl, CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethodFaceToFace, CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethodFedex, CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethodOther, CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethodPostalService, CardDisputeCreateParamsVisaConsumerCanceledMerchandiseReturnedReturnMethodUps:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerCanceledRecurringTransactionCancellationTarget cancellation
// target.
type CardDisputeCreateParamsVisaConsumerCanceledRecurringTransactionCancellationTarget string

const (
	CardDisputeCreateParamsVisaConsumerCanceledRecurringTransactionCancellationTargetAccount     CardDisputeCreateParamsVisaConsumerCanceledRecurringTransactionCancellationTarget = "account"
	CardDisputeCreateParamsVisaConsumerCanceledRecurringTransactionCancellationTargetTransaction CardDisputeCreateParamsVisaConsumerCanceledRecurringTransactionCancellationTarget = "transaction"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerCanceledRecurringTransactionCancellationTarget is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerCanceledRecurringTransactionCancellationTarget) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerCanceledRecurringTransactionCancellationTargetAccount, CardDisputeCreateParamsVisaConsumerCanceledRecurringTransactionCancellationTargetTransaction:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided cancellation
// policy provided.
type CardDisputeCreateParamsVisaConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided string

const (
	CardDisputeCreateParamsVisaConsumerCanceledServicesCardholderCancellationCancellationPolicyProvidedNotProvided CardDisputeCreateParamsVisaConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided = "not_provided"
	CardDisputeCreateParamsVisaConsumerCanceledServicesCardholderCancellationCancellationPolicyProvidedProvided    CardDisputeCreateParamsVisaConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided = "provided"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerCanceledServicesCardholderCancellationCancellationPolicyProvidedNotProvided, CardDisputeCreateParamsVisaConsumerCanceledServicesCardholderCancellationCancellationPolicyProvidedProvided:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerCanceledServicesMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeCreateParamsVisaConsumerCanceledServicesMerchantResolutionAttempted string

const (
	CardDisputeCreateParamsVisaConsumerCanceledServicesMerchantResolutionAttemptedAttempted            CardDisputeCreateParamsVisaConsumerCanceledServicesMerchantResolutionAttempted = "attempted"
	CardDisputeCreateParamsVisaConsumerCanceledServicesMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeCreateParamsVisaConsumerCanceledServicesMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerCanceledServicesMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerCanceledServicesMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerCanceledServicesMerchantResolutionAttemptedAttempted, CardDisputeCreateParamsVisaConsumerCanceledServicesMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerCanceledServicesServiceType service type.
type CardDisputeCreateParamsVisaConsumerCanceledServicesServiceType string

const (
	CardDisputeCreateParamsVisaConsumerCanceledServicesServiceTypeGuaranteedReservation CardDisputeCreateParamsVisaConsumerCanceledServicesServiceType = "guaranteed_reservation"
	CardDisputeCreateParamsVisaConsumerCanceledServicesServiceTypeOther                 CardDisputeCreateParamsVisaConsumerCanceledServicesServiceType = "other"
	CardDisputeCreateParamsVisaConsumerCanceledServicesServiceTypeTimeshare             CardDisputeCreateParamsVisaConsumerCanceledServicesServiceType = "timeshare"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerCanceledServicesServiceType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerCanceledServicesServiceType) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerCanceledServicesServiceTypeGuaranteedReservation, CardDisputeCreateParamsVisaConsumerCanceledServicesServiceTypeOther, CardDisputeCreateParamsVisaConsumerCanceledServicesServiceTypeTimeshare:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerCanceledServicesGuaranteedReservationExplanation explanation.
type CardDisputeCreateParamsVisaConsumerCanceledServicesGuaranteedReservationExplanation string

const (
	CardDisputeCreateParamsVisaConsumerCanceledServicesGuaranteedReservationExplanationCardholderCanceledPriorToService                         CardDisputeCreateParamsVisaConsumerCanceledServicesGuaranteedReservationExplanation = "cardholder_canceled_prior_to_service"
	CardDisputeCreateParamsVisaConsumerCanceledServicesGuaranteedReservationExplanationCardholderCancellationAttemptWithin24HoursOfConfirmation CardDisputeCreateParamsVisaConsumerCanceledServicesGuaranteedReservationExplanation = "cardholder_cancellation_attempt_within_24_hours_of_confirmation"
	CardDisputeCreateParamsVisaConsumerCanceledServicesGuaranteedReservationExplanationMerchantBilledNoShow                                     CardDisputeCreateParamsVisaConsumerCanceledServicesGuaranteedReservationExplanation = "merchant_billed_no_show"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerCanceledServicesGuaranteedReservationExplanation is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerCanceledServicesGuaranteedReservationExplanation) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerCanceledServicesGuaranteedReservationExplanationCardholderCanceledPriorToService, CardDisputeCreateParamsVisaConsumerCanceledServicesGuaranteedReservationExplanationCardholderCancellationAttemptWithin24HoursOfConfirmation, CardDisputeCreateParamsVisaConsumerCanceledServicesGuaranteedReservationExplanationMerchantBilledNoShow:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted string

const (
	CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttemptedAttempted            CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted = "attempted"
	CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttemptedAttempted, CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnOutcome return
// outcome.
type CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnOutcome string

const (
	CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnOutcomeNotReturned     CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnOutcome = "not_returned"
	CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnOutcomeReturned        CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnOutcome = "returned"
	CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnOutcomeReturnAttempted CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnOutcome = "return_attempted"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnOutcome) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnOutcomeNotReturned, CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnOutcomeReturned, CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnOutcomeReturnAttempted:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason attempt
// reason.
type CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason string

const (
	CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonMerchantNotResponding         CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason = "merchant_not_responding"
	CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonNoReturnAuthorizationProvided CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason = "no_return_authorization_provided"
	CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonNoReturnInstructions          CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason = "no_return_instructions"
	CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonRequestedNotToReturn          CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason = "requested_not_to_return"
	CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonReturnNotAccepted             CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason = "return_not_accepted"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonMerchantNotResponding, CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonNoReturnAuthorizationProvided, CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonNoReturnInstructions, CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonRequestedNotToReturn, CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonReturnNotAccepted:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod return
// method.
type CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod string

const (
	CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodDhl           CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod = "dhl"
	CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodFaceToFace    CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod = "face_to_face"
	CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodFedex         CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod = "fedex"
	CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodOther         CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod = "other"
	CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodPostalService CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod = "postal_service"
	CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodUps           CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod = "ups"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodDhl, CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodFaceToFace, CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodFedex, CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodOther, CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodPostalService, CardDisputeCreateParamsVisaConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodUps:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationMerchantResolutionAttempted string

const (
	CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationMerchantResolutionAttemptedAttempted            CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationMerchantResolutionAttempted = "attempted"
	CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationMerchantResolutionAttemptedAttempted, CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnOutcome return
// outcome.
type CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnOutcome string

const (
	CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnOutcomeNotReturned     CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnOutcome = "not_returned"
	CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnOutcomeReturned        CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnOutcome = "returned"
	CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnOutcomeReturnAttempted CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnOutcome = "return_attempted"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnOutcome) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnOutcomeNotReturned, CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnOutcomeReturned, CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnOutcomeReturnAttempted:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason attempt
// reason.
type CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason string

const (
	CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonMerchantNotResponding         CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason = "merchant_not_responding"
	CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonNoReturnAuthorizationProvided CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason = "no_return_authorization_provided"
	CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonNoReturnInstructions          CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason = "no_return_instructions"
	CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonRequestedNotToReturn          CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason = "requested_not_to_return"
	CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonReturnNotAccepted             CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason = "return_not_accepted"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonMerchantNotResponding, CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonNoReturnAuthorizationProvided, CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonNoReturnInstructions, CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonRequestedNotToReturn, CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonReturnNotAccepted:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethod return
// method.
type CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethod string

const (
	CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethodDhl           CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethod = "dhl"
	CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethodFaceToFace    CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethod = "face_to_face"
	CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethodFedex         CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethod = "fedex"
	CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethodOther         CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethod = "other"
	CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethodPostalService CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethod = "postal_service"
	CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethodUps           CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethod = "ups"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethod) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethodDhl, CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethodFaceToFace, CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethodFedex, CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethodOther, CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethodPostalService, CardDisputeCreateParamsVisaConsumerMerchandiseMisrepresentationReturnedReturnMethodUps:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted string

const (
	CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedMerchantResolutionAttemptedAttempted            CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted = "attempted"
	CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedMerchantResolutionAttemptedAttempted, CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnOutcome return
// outcome.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnOutcome string

const (
	CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnOutcomeReturned        CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnOutcome = "returned"
	CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnOutcomeReturnAttempted CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnOutcome = "return_attempted"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnOutcome) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnOutcomeReturned, CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnOutcomeReturnAttempted:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason attempt
// reason.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason string

const (
	CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonMerchantNotResponding         CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason = "merchant_not_responding"
	CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonNoReturnAuthorizationProvided CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason = "no_return_authorization_provided"
	CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonNoReturnInstructions          CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason = "no_return_instructions"
	CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonRequestedNotToReturn          CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason = "requested_not_to_return"
	CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonReturnNotAccepted             CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason = "return_not_accepted"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonMerchantNotResponding, CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonNoReturnAuthorizationProvided, CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonNoReturnInstructions, CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonRequestedNotToReturn, CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonReturnNotAccepted:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethod return
// method.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethod string

const (
	CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethodDhl           CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethod = "dhl"
	CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethodFaceToFace    CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethod = "face_to_face"
	CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethodFedex         CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethod = "fedex"
	CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethodOther         CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethod = "other"
	CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethodPostalService CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethod = "postal_service"
	CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethodUps           CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethod = "ups"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethod) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethodDhl, CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethodFaceToFace, CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethodFedex, CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethodOther, CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethodPostalService, CardDisputeCreateParamsVisaConsumerMerchandiseNotAsDescribedReturnedReturnMethodUps:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedCancellationOutcome cancellation
// outcome.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedCancellationOutcome string

const (
	CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedCancellationOutcomeCardholderCancellationPriorToExpectedReceipt CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedCancellationOutcome = "cardholder_cancellation_prior_to_expected_receipt"
	CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedCancellationOutcomeMerchantCancellation                         CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedCancellationOutcome = "merchant_cancellation"
	CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedCancellationOutcomeNoCancellation                               CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedCancellationOutcome = "no_cancellation"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedCancellationOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedCancellationOutcome) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedCancellationOutcomeCardholderCancellationPriorToExpectedReceipt, CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedCancellationOutcomeMerchantCancellation, CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedCancellationOutcomeNoCancellation:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDeliveryIssue delivery
// issue.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDeliveryIssue string

const (
	CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDeliveryIssueDelayed                  CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDeliveryIssue = "delayed"
	CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDeliveryIssueDeliveredToWrongLocation CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDeliveryIssue = "delivered_to_wrong_location"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDeliveryIssue is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDeliveryIssue) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDeliveryIssueDelayed, CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDeliveryIssueDeliveredToWrongLocation:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedMerchantResolutionAttempted string

const (
	CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedMerchantResolutionAttemptedAttempted            CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedMerchantResolutionAttempted = "attempted"
	CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedMerchantResolutionAttemptedAttempted, CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturnOutcome return
// outcome.
type CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturnOutcome string

const (
	CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturnOutcomeNotReturned     CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturnOutcome = "not_returned"
	CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturnOutcomeReturned        CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturnOutcome = "returned"
	CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturnOutcomeReturnAttempted CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturnOutcome = "return_attempted"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturnOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturnOutcome) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturnOutcomeNotReturned, CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturnOutcomeReturned, CardDisputeCreateParamsVisaConsumerMerchandiseNotReceivedDelayedReturnOutcomeReturnAttempted:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerOriginalCreditTransactionNotAcceptedReason reason.
type CardDisputeCreateParamsVisaConsumerOriginalCreditTransactionNotAcceptedReason string

const (
	CardDisputeCreateParamsVisaConsumerOriginalCreditTransactionNotAcceptedReasonProhibitedByLocalLawsOrRegulation CardDisputeCreateParamsVisaConsumerOriginalCreditTransactionNotAcceptedReason = "prohibited_by_local_laws_or_regulation"
	CardDisputeCreateParamsVisaConsumerOriginalCreditTransactionNotAcceptedReasonRecipientRefused                  CardDisputeCreateParamsVisaConsumerOriginalCreditTransactionNotAcceptedReason = "recipient_refused"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerOriginalCreditTransactionNotAcceptedReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerOriginalCreditTransactionNotAcceptedReason) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerOriginalCreditTransactionNotAcceptedReasonProhibitedByLocalLawsOrRegulation, CardDisputeCreateParamsVisaConsumerOriginalCreditTransactionNotAcceptedReasonRecipientRefused:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerQualityMerchandiseMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeCreateParamsVisaConsumerQualityMerchandiseMerchantResolutionAttempted string

const (
	CardDisputeCreateParamsVisaConsumerQualityMerchandiseMerchantResolutionAttemptedAttempted            CardDisputeCreateParamsVisaConsumerQualityMerchandiseMerchantResolutionAttempted = "attempted"
	CardDisputeCreateParamsVisaConsumerQualityMerchandiseMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeCreateParamsVisaConsumerQualityMerchandiseMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerQualityMerchandiseMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerQualityMerchandiseMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerQualityMerchandiseMerchantResolutionAttemptedAttempted, CardDisputeCreateParamsVisaConsumerQualityMerchandiseMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnOutcome return
// outcome.
type CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnOutcome string

const (
	CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnOutcomeNotReturned     CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnOutcome = "not_returned"
	CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnOutcomeReturned        CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnOutcome = "returned"
	CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnOutcomeReturnAttempted CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnOutcome = "return_attempted"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnOutcome) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnOutcomeNotReturned, CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnOutcomeReturned, CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnOutcomeReturnAttempted:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReason attempt
// reason.
type CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReason string

const (
	CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReasonMerchantNotResponding         CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReason = "merchant_not_responding"
	CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReasonNoReturnAuthorizationProvided CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReason = "no_return_authorization_provided"
	CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReasonNoReturnInstructions          CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReason = "no_return_instructions"
	CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReasonRequestedNotToReturn          CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReason = "requested_not_to_return"
	CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReasonReturnNotAccepted             CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReason = "return_not_accepted"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReason) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReasonMerchantNotResponding, CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReasonNoReturnAuthorizationProvided, CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReasonNoReturnInstructions, CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReasonRequestedNotToReturn, CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnAttemptedAttemptReasonReturnNotAccepted:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethod return
// method.
type CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethod string

const (
	CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethodDhl           CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethod = "dhl"
	CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethodFaceToFace    CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethod = "face_to_face"
	CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethodFedex         CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethod = "fedex"
	CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethodOther         CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethod = "other"
	CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethodPostalService CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethod = "postal_service"
	CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethodUps           CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethod = "ups"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethod) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethodDhl, CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethodFaceToFace, CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethodFedex, CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethodOther, CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethodPostalService, CardDisputeCreateParamsVisaConsumerQualityMerchandiseReturnedReturnMethodUps:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerQualityServicesCardholderCancellationAcceptedByMerchant accepted
// by merchant.
type CardDisputeCreateParamsVisaConsumerQualityServicesCardholderCancellationAcceptedByMerchant string

const (
	CardDisputeCreateParamsVisaConsumerQualityServicesCardholderCancellationAcceptedByMerchantAccepted    CardDisputeCreateParamsVisaConsumerQualityServicesCardholderCancellationAcceptedByMerchant = "accepted"
	CardDisputeCreateParamsVisaConsumerQualityServicesCardholderCancellationAcceptedByMerchantNotAccepted CardDisputeCreateParamsVisaConsumerQualityServicesCardholderCancellationAcceptedByMerchant = "not_accepted"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerQualityServicesCardholderCancellationAcceptedByMerchant is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerQualityServicesCardholderCancellationAcceptedByMerchant) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerQualityServicesCardholderCancellationAcceptedByMerchantAccepted, CardDisputeCreateParamsVisaConsumerQualityServicesCardholderCancellationAcceptedByMerchantNotAccepted:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription non-fiat
// currency or non-fungible token related and not matching description.
type CardDisputeCreateParamsVisaConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription string

const (
	CardDisputeCreateParamsVisaConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescriptionNotRelated CardDisputeCreateParamsVisaConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription = "not_related"
	CardDisputeCreateParamsVisaConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescriptionRelated    CardDisputeCreateParamsVisaConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription = "related"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescriptionNotRelated, CardDisputeCreateParamsVisaConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescriptionRelated:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerQualityServicesCardholderPaidToHaveWorkRedone cardholder
// paid to have work redone.
type CardDisputeCreateParamsVisaConsumerQualityServicesCardholderPaidToHaveWorkRedone string

const (
	CardDisputeCreateParamsVisaConsumerQualityServicesCardholderPaidToHaveWorkRedoneDidNotPayToHaveWorkRedone CardDisputeCreateParamsVisaConsumerQualityServicesCardholderPaidToHaveWorkRedone = "did_not_pay_to_have_work_redone"
	CardDisputeCreateParamsVisaConsumerQualityServicesCardholderPaidToHaveWorkRedonePaidToHaveWorkRedone      CardDisputeCreateParamsVisaConsumerQualityServicesCardholderPaidToHaveWorkRedone = "paid_to_have_work_redone"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerQualityServicesCardholderPaidToHaveWorkRedone is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerQualityServicesCardholderPaidToHaveWorkRedone) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerQualityServicesCardholderPaidToHaveWorkRedoneDidNotPayToHaveWorkRedone, CardDisputeCreateParamsVisaConsumerQualityServicesCardholderPaidToHaveWorkRedonePaidToHaveWorkRedone:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerQualityServicesRestaurantFoodRelated whether
// the dispute is related to the quality of food from an eating place or
// restaurant. Must be provided when Merchant Category Code (MCC) is 5812, 5813
// or 5814.
type CardDisputeCreateParamsVisaConsumerQualityServicesRestaurantFoodRelated string

const (
	CardDisputeCreateParamsVisaConsumerQualityServicesRestaurantFoodRelatedNotRelated CardDisputeCreateParamsVisaConsumerQualityServicesRestaurantFoodRelated = "not_related"
	CardDisputeCreateParamsVisaConsumerQualityServicesRestaurantFoodRelatedRelated    CardDisputeCreateParamsVisaConsumerQualityServicesRestaurantFoodRelated = "related"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerQualityServicesRestaurantFoodRelated is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerQualityServicesRestaurantFoodRelated) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerQualityServicesRestaurantFoodRelatedNotRelated, CardDisputeCreateParamsVisaConsumerQualityServicesRestaurantFoodRelatedRelated:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant accepted
// by merchant.
type CardDisputeCreateParamsVisaConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant string

const (
	CardDisputeCreateParamsVisaConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchantAccepted    CardDisputeCreateParamsVisaConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant = "accepted"
	CardDisputeCreateParamsVisaConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchantNotAccepted CardDisputeCreateParamsVisaConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant = "not_accepted"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchantAccepted, CardDisputeCreateParamsVisaConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchantNotAccepted:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerServicesMisrepresentationMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeCreateParamsVisaConsumerServicesMisrepresentationMerchantResolutionAttempted string

const (
	CardDisputeCreateParamsVisaConsumerServicesMisrepresentationMerchantResolutionAttemptedAttempted            CardDisputeCreateParamsVisaConsumerServicesMisrepresentationMerchantResolutionAttempted = "attempted"
	CardDisputeCreateParamsVisaConsumerServicesMisrepresentationMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeCreateParamsVisaConsumerServicesMisrepresentationMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerServicesMisrepresentationMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerServicesMisrepresentationMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerServicesMisrepresentationMerchantResolutionAttemptedAttempted, CardDisputeCreateParamsVisaConsumerServicesMisrepresentationMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant accepted
// by merchant.
type CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant string

const (
	CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchantAccepted    CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant = "accepted"
	CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchantNotAccepted CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant = "not_accepted"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchantAccepted, CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchantNotAccepted:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedMerchantResolutionAttempted string

const (
	CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedMerchantResolutionAttemptedAttempted            CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedMerchantResolutionAttempted = "attempted"
	CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedMerchantResolutionAttemptedAttempted, CardDisputeCreateParamsVisaConsumerServicesNotAsDescribedMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerServicesNotReceivedCancellationOutcome cancellation
// outcome.
type CardDisputeCreateParamsVisaConsumerServicesNotReceivedCancellationOutcome string

const (
	CardDisputeCreateParamsVisaConsumerServicesNotReceivedCancellationOutcomeCardholderCancellationPriorToExpectedReceipt CardDisputeCreateParamsVisaConsumerServicesNotReceivedCancellationOutcome = "cardholder_cancellation_prior_to_expected_receipt"
	CardDisputeCreateParamsVisaConsumerServicesNotReceivedCancellationOutcomeMerchantCancellation                         CardDisputeCreateParamsVisaConsumerServicesNotReceivedCancellationOutcome = "merchant_cancellation"
	CardDisputeCreateParamsVisaConsumerServicesNotReceivedCancellationOutcomeNoCancellation                               CardDisputeCreateParamsVisaConsumerServicesNotReceivedCancellationOutcome = "no_cancellation"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerServicesNotReceivedCancellationOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerServicesNotReceivedCancellationOutcome) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerServicesNotReceivedCancellationOutcomeCardholderCancellationPriorToExpectedReceipt, CardDisputeCreateParamsVisaConsumerServicesNotReceivedCancellationOutcomeMerchantCancellation, CardDisputeCreateParamsVisaConsumerServicesNotReceivedCancellationOutcomeNoCancellation:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaConsumerServicesNotReceivedMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeCreateParamsVisaConsumerServicesNotReceivedMerchantResolutionAttempted string

const (
	CardDisputeCreateParamsVisaConsumerServicesNotReceivedMerchantResolutionAttemptedAttempted            CardDisputeCreateParamsVisaConsumerServicesNotReceivedMerchantResolutionAttempted = "attempted"
	CardDisputeCreateParamsVisaConsumerServicesNotReceivedMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeCreateParamsVisaConsumerServicesNotReceivedMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeCreateParamsVisaConsumerServicesNotReceivedMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaConsumerServicesNotReceivedMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaConsumerServicesNotReceivedMerchantResolutionAttemptedAttempted, CardDisputeCreateParamsVisaConsumerServicesNotReceivedMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaFraudFraudType fraud type.
type CardDisputeCreateParamsVisaFraudFraudType string

const (
	CardDisputeCreateParamsVisaFraudFraudTypeAccountOrCredentialsTakeover CardDisputeCreateParamsVisaFraudFraudType = "account_or_credentials_takeover"
	CardDisputeCreateParamsVisaFraudFraudTypeCardNotReceivedAsIssued      CardDisputeCreateParamsVisaFraudFraudType = "card_not_received_as_issued"
	CardDisputeCreateParamsVisaFraudFraudTypeFraudulentApplication        CardDisputeCreateParamsVisaFraudFraudType = "fraudulent_application"
	CardDisputeCreateParamsVisaFraudFraudTypeFraudulentUseOfAccountNumber CardDisputeCreateParamsVisaFraudFraudType = "fraudulent_use_of_account_number"
	CardDisputeCreateParamsVisaFraudFraudTypeIncorrectProcessing          CardDisputeCreateParamsVisaFraudFraudType = "incorrect_processing"
	CardDisputeCreateParamsVisaFraudFraudTypeIssuerReportedCounterfeit    CardDisputeCreateParamsVisaFraudFraudType = "issuer_reported_counterfeit"
	CardDisputeCreateParamsVisaFraudFraudTypeLost                         CardDisputeCreateParamsVisaFraudFraudType = "lost"
	CardDisputeCreateParamsVisaFraudFraudTypeManipulationOfAccountHolder  CardDisputeCreateParamsVisaFraudFraudType = "manipulation_of_account_holder"
	CardDisputeCreateParamsVisaFraudFraudTypeMerchantMisrepresentation    CardDisputeCreateParamsVisaFraudFraudType = "merchant_misrepresentation"
	CardDisputeCreateParamsVisaFraudFraudTypeMiscellaneous                CardDisputeCreateParamsVisaFraudFraudType = "miscellaneous"
	CardDisputeCreateParamsVisaFraudFraudTypeStolen                       CardDisputeCreateParamsVisaFraudFraudType = "stolen"
)

// IsKnown reports whether CardDisputeCreateParamsVisaFraudFraudType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaFraudFraudType) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaFraudFraudTypeAccountOrCredentialsTakeover, CardDisputeCreateParamsVisaFraudFraudTypeCardNotReceivedAsIssued, CardDisputeCreateParamsVisaFraudFraudTypeFraudulentApplication, CardDisputeCreateParamsVisaFraudFraudTypeFraudulentUseOfAccountNumber, CardDisputeCreateParamsVisaFraudFraudTypeIncorrectProcessing, CardDisputeCreateParamsVisaFraudFraudTypeIssuerReportedCounterfeit, CardDisputeCreateParamsVisaFraudFraudTypeLost, CardDisputeCreateParamsVisaFraudFraudTypeManipulationOfAccountHolder, CardDisputeCreateParamsVisaFraudFraudTypeMerchantMisrepresentation, CardDisputeCreateParamsVisaFraudFraudTypeMiscellaneous, CardDisputeCreateParamsVisaFraudFraudTypeStolen:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaProcessingErrorErrorReason error reason.
type CardDisputeCreateParamsVisaProcessingErrorErrorReason string

const (
	CardDisputeCreateParamsVisaProcessingErrorErrorReasonDuplicateTransaction CardDisputeCreateParamsVisaProcessingErrorErrorReason = "duplicate_transaction"
	CardDisputeCreateParamsVisaProcessingErrorErrorReasonIncorrectAmount      CardDisputeCreateParamsVisaProcessingErrorErrorReason = "incorrect_amount"
	CardDisputeCreateParamsVisaProcessingErrorErrorReasonPaidByOtherMeans     CardDisputeCreateParamsVisaProcessingErrorErrorReason = "paid_by_other_means"
)

// IsKnown reports whether CardDisputeCreateParamsVisaProcessingErrorErrorReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaProcessingErrorErrorReason) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaProcessingErrorErrorReasonDuplicateTransaction, CardDisputeCreateParamsVisaProcessingErrorErrorReasonIncorrectAmount, CardDisputeCreateParamsVisaProcessingErrorErrorReasonPaidByOtherMeans:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaProcessingErrorMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeCreateParamsVisaProcessingErrorMerchantResolutionAttempted string

const (
	CardDisputeCreateParamsVisaProcessingErrorMerchantResolutionAttemptedAttempted            CardDisputeCreateParamsVisaProcessingErrorMerchantResolutionAttempted = "attempted"
	CardDisputeCreateParamsVisaProcessingErrorMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeCreateParamsVisaProcessingErrorMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeCreateParamsVisaProcessingErrorMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaProcessingErrorMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaProcessingErrorMerchantResolutionAttemptedAttempted, CardDisputeCreateParamsVisaProcessingErrorMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence other
// form of payment evidence.
type CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence string

const (
	CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceCanceledCheck   CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence = "canceled_check"
	CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceCardTransaction CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence = "card_transaction"
	CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceCashReceipt     CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence = "cash_receipt"
	CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceOther           CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence = "other"
	CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceStatement       CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence = "statement"
	CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceVoucher         CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence = "voucher"
)

// IsKnown reports whether CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence) IsKnown() bool {
	switch r {
	case CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceCanceledCheck, CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceCardTransaction, CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceCashReceipt, CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceOther, CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceStatement, CardDisputeCreateParamsVisaProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceVoucher:
		return true
	}
	return false
}

// CardDisputeListParamsStatusIn models an Increase API object.
type CardDisputeListParamsStatusIn string

const (
	CardDisputeListParamsStatusInUserSubmissionRequired          CardDisputeListParamsStatusIn = "user_submission_required"
	CardDisputeListParamsStatusInPendingUserSubmissionReviewing  CardDisputeListParamsStatusIn = "pending_user_submission_reviewing"
	CardDisputeListParamsStatusInPendingUserSubmissionSubmitting CardDisputeListParamsStatusIn = "pending_user_submission_submitting"
	CardDisputeListParamsStatusInPendingUserWithdrawalSubmitting CardDisputeListParamsStatusIn = "pending_user_withdrawal_submitting"
	CardDisputeListParamsStatusInPendingResponse                 CardDisputeListParamsStatusIn = "pending_response"
	CardDisputeListParamsStatusInLost                            CardDisputeListParamsStatusIn = "lost"
	CardDisputeListParamsStatusInWon                             CardDisputeListParamsStatusIn = "won"
	CardDisputeListParamsStatusInRejected                        CardDisputeListParamsStatusIn = "rejected"
)

// IsKnown reports whether CardDisputeListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeListParamsStatusIn) IsKnown() bool {
	switch r {
	case CardDisputeListParamsStatusInUserSubmissionRequired, CardDisputeListParamsStatusInPendingUserSubmissionReviewing, CardDisputeListParamsStatusInPendingUserSubmissionSubmitting, CardDisputeListParamsStatusInPendingUserWithdrawalSubmitting, CardDisputeListParamsStatusInPendingResponse, CardDisputeListParamsStatusInLost, CardDisputeListParamsStatusInWon, CardDisputeListParamsStatusInRejected:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsNetwork the network of the Card
// Dispute. Details specific to the network are required
// under the sub-object with the same identifier as the network.
type CardDisputeSubmitUserSubmissionParamsNetwork string

const (
	CardDisputeSubmitUserSubmissionParamsNetworkVisa CardDisputeSubmitUserSubmissionParamsNetwork = "visa"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsNetwork is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsNetwork) IsKnown() bool {
	return r == CardDisputeSubmitUserSubmissionParamsNetworkVisa
}

// CardDisputeSubmitUserSubmissionParamsVisaCategory the category of the user
// submission. Details specific to the category are
// required under the sub-object with the same identifier as the category.
type CardDisputeSubmitUserSubmissionParamsVisaCategory string

const (
	CardDisputeSubmitUserSubmissionParamsVisaCategoryChargeback                    CardDisputeSubmitUserSubmissionParamsVisaCategory = "chargeback"
	CardDisputeSubmitUserSubmissionParamsVisaCategoryMerchantPrearbitrationDecline CardDisputeSubmitUserSubmissionParamsVisaCategory = "merchant_prearbitration_decline"
	CardDisputeSubmitUserSubmissionParamsVisaCategoryUserPrearbitration            CardDisputeSubmitUserSubmissionParamsVisaCategory = "user_prearbitration"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaCategory) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaCategoryChargeback, CardDisputeSubmitUserSubmissionParamsVisaCategoryMerchantPrearbitrationDecline, CardDisputeSubmitUserSubmissionParamsVisaCategoryUserPrearbitration:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory category.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryAuthorization                                CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory = "authorization"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerCanceledMerchandise                  CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory = "consumer_canceled_merchandise"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerCanceledRecurringTransaction         CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory = "consumer_canceled_recurring_transaction"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerCanceledServices                     CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory = "consumer_canceled_services"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerCounterfeitMerchandise               CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory = "consumer_counterfeit_merchandise"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerCreditNotProcessed                   CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory = "consumer_credit_not_processed"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerDamagedOrDefectiveMerchandise        CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory = "consumer_damaged_or_defective_merchandise"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerMerchandiseMisrepresentation         CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory = "consumer_merchandise_misrepresentation"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerMerchandiseNotAsDescribed            CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory = "consumer_merchandise_not_as_described"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerMerchandiseNotReceived               CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory = "consumer_merchandise_not_received"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerNonReceiptOfCash                     CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory = "consumer_non_receipt_of_cash"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerOriginalCreditTransactionNotAccepted CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory = "consumer_original_credit_transaction_not_accepted"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerQualityMerchandise                   CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory = "consumer_quality_merchandise"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerQualityServices                      CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory = "consumer_quality_services"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerServicesMisrepresentation            CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory = "consumer_services_misrepresentation"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerServicesNotAsDescribed               CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory = "consumer_services_not_as_described"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerServicesNotReceived                  CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory = "consumer_services_not_received"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryFraud                                        CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory = "fraud"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryProcessingError                              CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory = "processing_error"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackCategory) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryAuthorization, CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerCanceledMerchandise, CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerCanceledRecurringTransaction, CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerCanceledServices, CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerCounterfeitMerchandise, CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerCreditNotProcessed, CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerDamagedOrDefectiveMerchandise, CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerMerchandiseMisrepresentation, CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerMerchandiseNotAsDescribed, CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerMerchandiseNotReceived, CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerNonReceiptOfCash, CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerOriginalCreditTransactionNotAccepted, CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerQualityMerchandise, CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerQualityServices, CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerServicesMisrepresentation, CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerServicesNotAsDescribed, CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryConsumerServicesNotReceived, CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryFraud, CardDisputeSubmitUserSubmissionParamsVisaChargebackCategoryProcessingError:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackAuthorizationAccountStatus account
// status.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackAuthorizationAccountStatus string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackAuthorizationAccountStatusAccountClosed CardDisputeSubmitUserSubmissionParamsVisaChargebackAuthorizationAccountStatus = "account_closed"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackAuthorizationAccountStatusCreditProblem CardDisputeSubmitUserSubmissionParamsVisaChargebackAuthorizationAccountStatus = "credit_problem"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackAuthorizationAccountStatusFraud         CardDisputeSubmitUserSubmissionParamsVisaChargebackAuthorizationAccountStatus = "fraud"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackAuthorizationAccountStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackAuthorizationAccountStatus) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackAuthorizationAccountStatusAccountClosed, CardDisputeSubmitUserSubmissionParamsVisaChargebackAuthorizationAccountStatusCreditProblem, CardDisputeSubmitUserSubmissionParamsVisaChargebackAuthorizationAccountStatusFraud:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseMerchantResolutionAttempted string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseMerchantResolutionAttemptedAttempted            CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseMerchantResolutionAttempted = "attempted"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseMerchantResolutionAttemptedAttempted, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnOutcome return
// outcome.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnOutcome string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnOutcomeNotReturned     CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnOutcome = "not_returned"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnOutcomeReturned        CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnOutcome = "returned"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnOutcomeReturnAttempted CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnOutcome = "return_attempted"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnOutcome) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnOutcomeNotReturned, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnOutcomeReturned, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnOutcomeReturnAttempted:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate canceled
// prior to ship date.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDateCanceledPriorToShipDate    CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate = "canceled_prior_to_ship_date"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDateNotCanceledPriorToShipDate CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate = "not_canceled_prior_to_ship_date"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDate) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDateCanceledPriorToShipDate, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCanceledPriorToShipDateNotCanceledPriorToShipDate:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided cancellation
// policy provided.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvidedNotProvided CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided = "not_provided"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvidedProvided    CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided = "provided"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvided) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvidedNotProvided, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseCardholderCancellationCancellationPolicyProvidedProvided:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason attempt
// reason.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonMerchantNotResponding         CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason = "merchant_not_responding"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonNoReturnAuthorizationProvided CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason = "no_return_authorization_provided"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonNoReturnInstructions          CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason = "no_return_instructions"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonRequestedNotToReturn          CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason = "requested_not_to_return"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonReturnNotAccepted             CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason = "return_not_accepted"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReason) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonMerchantNotResponding, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonNoReturnAuthorizationProvided, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonNoReturnInstructions, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonRequestedNotToReturn, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnAttemptedAttemptReasonReturnNotAccepted:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethod return
// method.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethod string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethodDhl           CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethod = "dhl"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethodFaceToFace    CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethod = "face_to_face"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethodFedex         CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethod = "fedex"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethodOther         CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethod = "other"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethodPostalService CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethod = "postal_service"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethodUps           CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethod = "ups"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethod) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethodDhl, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethodFaceToFace, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethodFedex, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethodOther, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethodPostalService, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledMerchandiseReturnedReturnMethodUps:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledRecurringTransactionCancellationTarget cancellation
// target.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledRecurringTransactionCancellationTarget string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledRecurringTransactionCancellationTargetAccount     CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledRecurringTransactionCancellationTarget = "account"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledRecurringTransactionCancellationTargetTransaction CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledRecurringTransactionCancellationTarget = "transaction"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledRecurringTransactionCancellationTarget is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledRecurringTransactionCancellationTarget) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledRecurringTransactionCancellationTargetAccount, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledRecurringTransactionCancellationTargetTransaction:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided cancellation
// policy provided.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvidedNotProvided CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided = "not_provided"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvidedProvided    CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided = "provided"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvided) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvidedNotProvided, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesCardholderCancellationCancellationPolicyProvidedProvided:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesMerchantResolutionAttempted string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesMerchantResolutionAttemptedAttempted            CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesMerchantResolutionAttempted = "attempted"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesMerchantResolutionAttemptedAttempted, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesServiceType service
// type.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesServiceType string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesServiceTypeGuaranteedReservation CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesServiceType = "guaranteed_reservation"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesServiceTypeOther                 CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesServiceType = "other"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesServiceTypeTimeshare             CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesServiceType = "timeshare"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesServiceType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesServiceType) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesServiceTypeGuaranteedReservation, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesServiceTypeOther, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesServiceTypeTimeshare:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesGuaranteedReservationExplanation explanation.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesGuaranteedReservationExplanation string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesGuaranteedReservationExplanationCardholderCanceledPriorToService                         CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesGuaranteedReservationExplanation = "cardholder_canceled_prior_to_service"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesGuaranteedReservationExplanationCardholderCancellationAttemptWithin24HoursOfConfirmation CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesGuaranteedReservationExplanation = "cardholder_cancellation_attempt_within_24_hours_of_confirmation"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesGuaranteedReservationExplanationMerchantBilledNoShow                                     CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesGuaranteedReservationExplanation = "merchant_billed_no_show"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesGuaranteedReservationExplanation is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesGuaranteedReservationExplanation) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesGuaranteedReservationExplanationCardholderCanceledPriorToService, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesGuaranteedReservationExplanationCardholderCancellationAttemptWithin24HoursOfConfirmation, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerCanceledServicesGuaranteedReservationExplanationMerchantBilledNoShow:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttemptedAttempted            CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted = "attempted"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttemptedAttempted, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcome return
// outcome.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcome string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcomeNotReturned     CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcome = "not_returned"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcomeReturned        CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcome = "returned"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcomeReturnAttempted CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcome = "return_attempted"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcome) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcomeNotReturned, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcomeReturned, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnOutcomeReturnAttempted:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason attempt
// reason.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonMerchantNotResponding         CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason = "merchant_not_responding"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonNoReturnAuthorizationProvided CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason = "no_return_authorization_provided"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonNoReturnInstructions          CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason = "no_return_instructions"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonRequestedNotToReturn          CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason = "requested_not_to_return"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonReturnNotAccepted             CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason = "return_not_accepted"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReason) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonMerchantNotResponding, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonNoReturnAuthorizationProvided, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonNoReturnInstructions, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonRequestedNotToReturn, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnAttemptedAttemptReasonReturnNotAccepted:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod return
// method.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodDhl           CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod = "dhl"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodFaceToFace    CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod = "face_to_face"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodFedex         CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod = "fedex"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodOther         CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod = "other"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodPostalService CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod = "postal_service"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodUps           CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod = "ups"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethod) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodDhl, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodFaceToFace, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodFedex, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodOther, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodPostalService, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerDamagedOrDefectiveMerchandiseReturnedReturnMethodUps:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttempted string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttemptedAttempted            CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttempted = "attempted"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttemptedAttempted, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnOutcome return
// outcome.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnOutcome string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnOutcomeNotReturned     CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnOutcome = "not_returned"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnOutcomeReturned        CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnOutcome = "returned"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnOutcomeReturnAttempted CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnOutcome = "return_attempted"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnOutcome) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnOutcomeNotReturned, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnOutcomeReturned, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnOutcomeReturnAttempted:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason attempt
// reason.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonMerchantNotResponding         CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason = "merchant_not_responding"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonNoReturnAuthorizationProvided CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason = "no_return_authorization_provided"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonNoReturnInstructions          CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason = "no_return_instructions"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonRequestedNotToReturn          CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason = "requested_not_to_return"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonReturnNotAccepted             CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason = "return_not_accepted"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReason) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonMerchantNotResponding, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonNoReturnAuthorizationProvided, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonNoReturnInstructions, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonRequestedNotToReturn, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnAttemptedAttemptReasonReturnNotAccepted:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod return
// method.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodDhl           CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod = "dhl"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodFaceToFace    CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod = "face_to_face"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodFedex         CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod = "fedex"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodOther         CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod = "other"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodPostalService CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod = "postal_service"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodUps           CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod = "ups"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethod) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodDhl, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodFaceToFace, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodFedex, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodOther, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodPostalService, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseMisrepresentationReturnedReturnMethodUps:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttemptedAttempted            CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted = "attempted"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttemptedAttempted, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnOutcome return
// outcome.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnOutcome string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnOutcomeReturned        CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnOutcome = "returned"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnOutcomeReturnAttempted CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnOutcome = "return_attempted"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnOutcome) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnOutcomeReturned, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnOutcomeReturnAttempted:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason attempt
// reason.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonMerchantNotResponding         CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason = "merchant_not_responding"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonNoReturnAuthorizationProvided CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason = "no_return_authorization_provided"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonNoReturnInstructions          CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason = "no_return_instructions"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonRequestedNotToReturn          CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason = "requested_not_to_return"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonReturnNotAccepted             CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason = "return_not_accepted"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReason) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonMerchantNotResponding, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonNoReturnAuthorizationProvided, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonNoReturnInstructions, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonRequestedNotToReturn, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnAttemptedAttemptReasonReturnNotAccepted:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod return
// method.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodDhl           CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod = "dhl"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodFaceToFace    CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod = "face_to_face"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodFedex         CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod = "fedex"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodOther         CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod = "other"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodPostalService CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod = "postal_service"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodUps           CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod = "ups"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethod) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodDhl, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodFaceToFace, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodFedex, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodOther, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodPostalService, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotAsDescribedReturnedReturnMethodUps:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedCancellationOutcome cancellation
// outcome.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedCancellationOutcome string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedCancellationOutcomeCardholderCancellationPriorToExpectedReceipt CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedCancellationOutcome = "cardholder_cancellation_prior_to_expected_receipt"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedCancellationOutcomeMerchantCancellation                         CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedCancellationOutcome = "merchant_cancellation"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedCancellationOutcomeNoCancellation                               CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedCancellationOutcome = "no_cancellation"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedCancellationOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedCancellationOutcome) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedCancellationOutcomeCardholderCancellationPriorToExpectedReceipt, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedCancellationOutcomeMerchantCancellation, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedCancellationOutcomeNoCancellation:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDeliveryIssue delivery
// issue.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDeliveryIssue string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDeliveryIssueDelayed                  CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDeliveryIssue = "delayed"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDeliveryIssueDeliveredToWrongLocation CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDeliveryIssue = "delivered_to_wrong_location"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDeliveryIssue is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDeliveryIssue) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDeliveryIssueDelayed, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDeliveryIssueDeliveredToWrongLocation:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttempted string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttemptedAttempted            CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttempted = "attempted"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttemptedAttempted, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcome return
// outcome.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcome string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcomeNotReturned     CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcome = "not_returned"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcomeReturned        CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcome = "returned"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcomeReturnAttempted CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcome = "return_attempted"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcome) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcomeNotReturned, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcomeReturned, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerMerchandiseNotReceivedDelayedReturnOutcomeReturnAttempted:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerOriginalCreditTransactionNotAcceptedReason reason.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerOriginalCreditTransactionNotAcceptedReason string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerOriginalCreditTransactionNotAcceptedReasonProhibitedByLocalLawsOrRegulation CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerOriginalCreditTransactionNotAcceptedReason = "prohibited_by_local_laws_or_regulation"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerOriginalCreditTransactionNotAcceptedReasonRecipientRefused                  CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerOriginalCreditTransactionNotAcceptedReason = "recipient_refused"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerOriginalCreditTransactionNotAcceptedReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerOriginalCreditTransactionNotAcceptedReason) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerOriginalCreditTransactionNotAcceptedReasonProhibitedByLocalLawsOrRegulation, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerOriginalCreditTransactionNotAcceptedReasonRecipientRefused:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseMerchantResolutionAttempted string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseMerchantResolutionAttemptedAttempted            CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseMerchantResolutionAttempted = "attempted"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseMerchantResolutionAttemptedAttempted, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnOutcome return
// outcome.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnOutcome string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnOutcomeNotReturned     CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnOutcome = "not_returned"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnOutcomeReturned        CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnOutcome = "returned"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnOutcomeReturnAttempted CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnOutcome = "return_attempted"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnOutcome) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnOutcomeNotReturned, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnOutcomeReturned, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnOutcomeReturnAttempted:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason attempt
// reason.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonMerchantNotResponding         CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason = "merchant_not_responding"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonNoReturnAuthorizationProvided CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason = "no_return_authorization_provided"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonNoReturnInstructions          CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason = "no_return_instructions"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonRequestedNotToReturn          CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason = "requested_not_to_return"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonReturnNotAccepted             CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason = "return_not_accepted"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReason) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonMerchantNotResponding, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonNoReturnAuthorizationProvided, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonNoReturnInstructions, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonRequestedNotToReturn, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnAttemptedAttemptReasonReturnNotAccepted:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethod return
// method.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethod string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethodDhl           CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethod = "dhl"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethodFaceToFace    CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethod = "face_to_face"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethodFedex         CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethod = "fedex"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethodOther         CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethod = "other"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethodPostalService CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethod = "postal_service"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethodUps           CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethod = "ups"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethod) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethodDhl, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethodFaceToFace, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethodFedex, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethodOther, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethodPostalService, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityMerchandiseReturnedReturnMethodUps:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchant accepted
// by merchant.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchant string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchantAccepted    CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchant = "accepted"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchantNotAccepted CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchant = "not_accepted"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchant is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchant) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchantAccepted, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderCancellationAcceptedByMerchantNotAccepted:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription non-fiat
// currency or non-fungible token related and not matching description.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescriptionNotRelated CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription = "not_related"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescriptionRelated    CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription = "related"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescription) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescriptionNotRelated, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesNonFiatCurrencyOrNonFungibleTokenRelatedAndNotMatchingDescriptionRelated:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedone cardholder
// paid to have work redone.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedone string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedoneDidNotPayToHaveWorkRedone CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedone = "did_not_pay_to_have_work_redone"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedonePaidToHaveWorkRedone      CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedone = "paid_to_have_work_redone"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedone is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedone) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedoneDidNotPayToHaveWorkRedone, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesCardholderPaidToHaveWorkRedonePaidToHaveWorkRedone:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesRestaurantFoodRelated whether
// the dispute is related to the quality of food from an eating place or
// restaurant. Must be provided when Merchant Category Code (MCC) is 5812, 5813
// or 5814.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesRestaurantFoodRelated string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesRestaurantFoodRelatedNotRelated CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesRestaurantFoodRelated = "not_related"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesRestaurantFoodRelatedRelated    CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesRestaurantFoodRelated = "related"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesRestaurantFoodRelated is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesRestaurantFoodRelated) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesRestaurantFoodRelatedNotRelated, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerQualityServicesRestaurantFoodRelatedRelated:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant accepted
// by merchant.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchantAccepted    CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant = "accepted"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchantNotAccepted CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant = "not_accepted"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchant) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchantAccepted, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationCardholderCancellationAcceptedByMerchantNotAccepted:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationMerchantResolutionAttempted string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationMerchantResolutionAttemptedAttempted            CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationMerchantResolutionAttempted = "attempted"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationMerchantResolutionAttemptedAttempted, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesMisrepresentationMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant accepted
// by merchant.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchantAccepted    CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant = "accepted"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchantNotAccepted CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant = "not_accepted"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchant) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchantAccepted, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedCardholderCancellationAcceptedByMerchantNotAccepted:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedMerchantResolutionAttempted string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedMerchantResolutionAttemptedAttempted            CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedMerchantResolutionAttempted = "attempted"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedMerchantResolutionAttemptedAttempted, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotAsDescribedMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedCancellationOutcome cancellation
// outcome.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedCancellationOutcome string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedCancellationOutcomeCardholderCancellationPriorToExpectedReceipt CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedCancellationOutcome = "cardholder_cancellation_prior_to_expected_receipt"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedCancellationOutcomeMerchantCancellation                         CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedCancellationOutcome = "merchant_cancellation"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedCancellationOutcomeNoCancellation                               CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedCancellationOutcome = "no_cancellation"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedCancellationOutcome is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedCancellationOutcome) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedCancellationOutcomeCardholderCancellationPriorToExpectedReceipt, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedCancellationOutcomeMerchantCancellation, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedCancellationOutcomeNoCancellation:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedMerchantResolutionAttempted string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedMerchantResolutionAttemptedAttempted            CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedMerchantResolutionAttempted = "attempted"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedMerchantResolutionAttemptedAttempted, CardDisputeSubmitUserSubmissionParamsVisaChargebackConsumerServicesNotReceivedMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudType fraud
// type.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudType string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeAccountOrCredentialsTakeover CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudType = "account_or_credentials_takeover"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeCardNotReceivedAsIssued      CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudType = "card_not_received_as_issued"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeFraudulentApplication        CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudType = "fraudulent_application"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeFraudulentUseOfAccountNumber CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudType = "fraudulent_use_of_account_number"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeIncorrectProcessing          CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudType = "incorrect_processing"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeIssuerReportedCounterfeit    CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudType = "issuer_reported_counterfeit"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeLost                         CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudType = "lost"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeManipulationOfAccountHolder  CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudType = "manipulation_of_account_holder"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeMerchantMisrepresentation    CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudType = "merchant_misrepresentation"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeMiscellaneous                CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudType = "miscellaneous"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeStolen                       CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudType = "stolen"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudType) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeAccountOrCredentialsTakeover, CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeCardNotReceivedAsIssued, CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeFraudulentApplication, CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeFraudulentUseOfAccountNumber, CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeIncorrectProcessing, CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeIssuerReportedCounterfeit, CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeLost, CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeManipulationOfAccountHolder, CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeMerchantMisrepresentation, CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeMiscellaneous, CardDisputeSubmitUserSubmissionParamsVisaChargebackFraudFraudTypeStolen:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorErrorReason error
// reason.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorErrorReason string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorErrorReasonDuplicateTransaction CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorErrorReason = "duplicate_transaction"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorErrorReasonIncorrectAmount      CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorErrorReason = "incorrect_amount"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorErrorReasonPaidByOtherMeans     CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorErrorReason = "paid_by_other_means"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorErrorReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorErrorReason) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorErrorReasonDuplicateTransaction, CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorErrorReasonIncorrectAmount, CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorErrorReasonPaidByOtherMeans:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorMerchantResolutionAttempted merchant
// resolution attempted.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorMerchantResolutionAttempted string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorMerchantResolutionAttemptedAttempted            CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorMerchantResolutionAttempted = "attempted"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorMerchantResolutionAttemptedProhibitedByLocalLaw CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorMerchantResolutionAttempted = "prohibited_by_local_law"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorMerchantResolutionAttempted is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorMerchantResolutionAttempted) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorMerchantResolutionAttemptedAttempted, CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorMerchantResolutionAttemptedProhibitedByLocalLaw:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence other
// form of payment evidence.
type CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence string

const (
	CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceCanceledCheck   CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence = "canceled_check"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceCardTransaction CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence = "card_transaction"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceCashReceipt     CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence = "cash_receipt"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceOther           CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence = "other"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceStatement       CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence = "statement"
	CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceVoucher         CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence = "voucher"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidence) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceCanceledCheck, CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceCardTransaction, CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceCashReceipt, CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceOther, CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceStatement, CardDisputeSubmitUserSubmissionParamsVisaChargebackProcessingErrorPaidByOtherMeansOtherFormOfPaymentEvidenceVoucher:
		return true
	}
	return false
}

// CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory models
// an Increase API object.
type CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory string

const (
	CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryAuthorization                                CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory = "authorization"
	CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerCanceledMerchandise                  CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory = "consumer_canceled_merchandise"
	CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerCanceledRecurringTransaction         CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory = "consumer_canceled_recurring_transaction"
	CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerCanceledServices                     CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory = "consumer_canceled_services"
	CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerCounterfeitMerchandise               CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory = "consumer_counterfeit_merchandise"
	CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerCreditNotProcessed                   CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory = "consumer_credit_not_processed"
	CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerDamagedOrDefectiveMerchandise        CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory = "consumer_damaged_or_defective_merchandise"
	CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerMerchandiseMisrepresentation         CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory = "consumer_merchandise_misrepresentation"
	CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerMerchandiseNotAsDescribed            CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory = "consumer_merchandise_not_as_described"
	CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerMerchandiseNotReceived               CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory = "consumer_merchandise_not_received"
	CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerNonReceiptOfCash                     CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory = "consumer_non_receipt_of_cash"
	CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerOriginalCreditTransactionNotAccepted CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory = "consumer_original_credit_transaction_not_accepted"
	CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerQualityMerchandise                   CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory = "consumer_quality_merchandise"
	CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerQualityServices                      CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory = "consumer_quality_services"
	CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerServicesMisrepresentation            CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory = "consumer_services_misrepresentation"
	CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerServicesNotAsDescribed               CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory = "consumer_services_not_as_described"
	CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerServicesNotReceived                  CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory = "consumer_services_not_received"
	CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryFraud                                        CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory = "fraud"
	CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryProcessingError                              CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory = "processing_error"
)

// IsKnown reports whether CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategory) IsKnown() bool {
	switch r {
	case CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryAuthorization, CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerCanceledMerchandise, CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerCanceledRecurringTransaction, CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerCanceledServices, CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerCounterfeitMerchandise, CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerCreditNotProcessed, CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerDamagedOrDefectiveMerchandise, CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerMerchandiseMisrepresentation, CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerMerchandiseNotAsDescribed, CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerMerchandiseNotReceived, CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerNonReceiptOfCash, CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerOriginalCreditTransactionNotAccepted, CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerQualityMerchandise, CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerQualityServices, CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerServicesMisrepresentation, CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerServicesNotAsDescribed, CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryConsumerServicesNotReceived, CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryFraud, CardDisputeSubmitUserSubmissionParamsVisaUserPrearbitrationCategoryChangeCategoryProcessingError:
		return true
	}
	return false
}
