// This file models Increase API resources and requests for the
// ACHTransferService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// ACHTransfer ACH transfers move funds between your Increase account and any
// other account
// accessible by the Automated Clearing House (ACH).
type ACHTransfer struct {
	// The ACH transfer's identifier.
	ID string `json:"id"`
	// The Account to which the transfer belongs.
	AccountID string `json:"account_id"`
	// The receiver's account number.
	AccountNumber string `json:"account_number"`
	// After the transfer is acknowledged by FedACH, this will contain supplemental
	// details. The Federal Reserve sends an acknowledgement message for each file
	// that
	// Increase submits.
	Acknowledgement *ACHTransferAcknowledgement `json:"acknowledgement"`
	// Additional information that will be sent to the recipient.
	Addenda *ACHTransferAddenda `json:"addenda"`
	// The transfer amount in USD cents. A positive amount indicates a credit
	// transfer
	// pushing funds to the receiving account. A negative amount indicates a debit
	// transfer pulling funds from the receiving account.
	Amount int64 `json:"amount"`
	// If your account requires approvals for transfers and the transfer was
	// approved,
	// this will contain details of the approval.
	Approval *ACHTransferApproval `json:"approval"`
	// If your account requires approvals for transfers and the transfer was not
	// approved, this will contain details of the cancellation.
	Cancellation *ACHTransferCancellation `json:"cancellation"`
	// The description of the date of the transfer.
	CompanyDescriptiveDate *string `json:"company_descriptive_date"`
	// The data you chose to associate with the transfer.
	CompanyDiscretionaryData *string `json:"company_discretionary_data"`
	// The description of the transfer you set to be shown to the recipient.
	CompanyEntryDescription *string `json:"company_entry_description"`
	// The company ID associated with the transfer.
	CompanyID string `json:"company_id"`
	// The name by which the recipient knows you.
	CompanyName *string `json:"company_name"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was created.
	CreatedAt time.Time `json:"created_at"`
	// What object created the transfer, either via the API or the dashboard.
	CreatedBy *ACHTransferCreatedBy `json:"created_by"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the
	// transfer's
	// currency. For ACH transfers this is always equal to `usd`.
	Currency ACHTransferCurrency `json:"currency"`
	// The type of entity that owns the receiver's account.
	DestinationAccountHolder ACHTransferDestinationAccountHolder `json:"destination_account_holder"`
	// The identifier of the External Account the transfer was made to, if any.
	ExternalAccountID *string `json:"external_account_id"`
	// The type of the receiver's bank account.
	Funding ACHTransferFunding `json:"funding"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// Increase will sometimes hold the funds for ACH debit transfers. If funds are
	// held, this sub-object will contain details of the hold.
	InboundFundsHold *ACHTransferInboundFundsHold `json:"inbound_funds_hold"`
	// Your internal identifier for the transfer recipient. This value is
	// informational
	// and not verified by the recipient's bank.
	IndividualID *string `json:"individual_id"`
	// The name of the transfer recipient. This value is informational and not
	// verified
	// by the recipient's bank.
	IndividualName *string `json:"individual_name"`
	// The transfer's network.
	Network ACHTransferNetwork `json:"network"`
	// If the receiving bank notifies that future transfers should use different
	// details, this will contain those details.
	NotificationsOfChange []ACHTransferNotificationsOfChange `json:"notifications_of_change"`
	// The ID for the pending transaction representing the transfer. A pending
	// transaction is created when the transfer
	// [requires approval](https://increase.com/documentation/transfer-approvals#transfer-approvals)
	// by someone else in your organization.
	PendingTransactionID *string `json:"pending_transaction_id"`
	// Configuration for how the effective date of the transfer will be set. This
	// determines same-day vs future-dated settlement timing. If not set, defaults
	// to a
	// `settlement_schedule` of `same_day`. If set, exactly one of the child
	// attributes
	// must be set.
	PreferredEffectiveDate ACHTransferPreferredEffectiveDate `json:"preferred_effective_date"`
	// If your transfer is returned, this will contain details of the return.
	Return *ACHTransferReturn `json:"return"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN) of the
	// receiver's bank.
	RoutingNumber string `json:"routing_number"`
	// A subhash containing information about when and how the transfer settled at
	// the
	// Federal Reserve.
	Settlement *ACHTransferSettlement `json:"settlement"`
	// The
	// [Standard Entry Class (SEC)
	// code](/documentation/ach-standard-entry-class-codes)
	// to use for the transfer.
	StandardEntryClassCode ACHTransferStandardEntryClassCode `json:"standard_entry_class_code"`
	// The descriptor that will show on the recipient's bank statement.
	StatementDescriptor string `json:"statement_descriptor"`
	// The lifecycle status of the transfer.
	Status ACHTransferStatus `json:"status"`
	// After the transfer is submitted to FedACH, this will contain supplemental
	// details. Increase batches transfers and submits a file to the Federal
	// Reserve
	// roughly every 30 minutes. The Federal Reserve processes ACH transfers during
	// weekdays according to their
	// [posted schedule](https://www.frbservices.org/resources/resource-centers/same-day-ach/fedach-processing-schedule.html).
	Submission *ACHTransferSubmission `json:"submission"`
	// The ID for the transaction funding the transfer.
	TransactionID *string `json:"transaction_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `ach_transfer`.
	Type ACHTransferType `json:"type"`
}

// ACHTransferAcknowledgement after the transfer is acknowledged by FedACH,
// this will contain supplemental
// details. The Federal Reserve sends an acknowledgement message for each file
// that
// Increase submits.
type ACHTransferAcknowledgement struct {
	// When the Federal Reserve acknowledged the submitted file containing this
	// transfer.
	AcknowledgedAt string `json:"acknowledged_at"`
}

// ACHTransferAddenda additional information that will be sent to the
// recipient.
type ACHTransferAddenda struct {
	// The type of the resource. We may add additional possible values for this
	// enum
	// over time; your application should be able to handle such additions
	// gracefully.
	Category ACHTransferAddendaCategory `json:"category"`
	// Unstructured `payment_related_information` passed through with the transfer.
	Freeform *ACHTransferAddendaFreeform `json:"freeform"`
	// Structured ASC X12 820 remittance advice records. Please reach out to
	// [support@increase.com](mailto:support@increase.com) for more information.
	PaymentOrderRemittanceAdvice *ACHTransferAddendaPaymentOrderRemittanceAdvice `json:"payment_order_remittance_advice"`
}

// ACHTransferAddendaFreeform unstructured `payment_related_information` passed
// through with the transfer.
type ACHTransferAddendaFreeform struct {
	// Each entry represents an addendum sent with the transfer.
	Entries []ACHTransferAddendaFreeformEntry `json:"entries"`
}

// ACHTransferAddendaFreeformEntry models an Increase API object.
type ACHTransferAddendaFreeformEntry struct {
	// The payment related information passed in the addendum.
	PaymentRelatedInformation string `json:"payment_related_information"`
}

// ACHTransferAddendaPaymentOrderRemittanceAdvice structured ASC X12 820
// remittance advice records. Please reach out to
// [support@increase.com](mailto:support@increase.com) for more information.
type ACHTransferAddendaPaymentOrderRemittanceAdvice struct {
	// ASC X12 RMR records for this specific transfer.
	Invoices []ACHTransferAddendaPaymentOrderRemittanceAdviceInvoice `json:"invoices"`
}

// ACHTransferAddendaPaymentOrderRemittanceAdviceInvoice models an Increase API
// object.
type ACHTransferAddendaPaymentOrderRemittanceAdviceInvoice struct {
	// The invoice number for this reference, determined in advance with the
	// receiver.
	InvoiceNumber string `json:"invoice_number"`
	// The amount that was paid for this invoice in the minor unit of its currency.
	// For
	// dollars, for example, this is cents.
	PaidAmount int64 `json:"paid_amount"`
}

// ACHTransferApproval if your account requires approvals for transfers and the
// transfer was approved,
// this will contain details of the approval.
type ACHTransferApproval struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was approved.
	ApprovedAt time.Time `json:"approved_at"`
	// If the Transfer was approved by a user in the dashboard, the email address
	// of
	// that user.
	ApprovedBy *string `json:"approved_by"`
}

// ACHTransferCancellation if your account requires approvals for transfers and
// the transfer was not
// approved, this will contain details of the cancellation.
type ACHTransferCancellation struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Transfer was canceled.
	CanceledAt time.Time `json:"canceled_at"`
	// If the Transfer was canceled by a user in the dashboard, the email address
	// of
	// that user.
	CanceledBy *string `json:"canceled_by"`
}

// ACHTransferCreatedBy what object created the transfer, either via the API or
// the dashboard.
type ACHTransferCreatedBy struct {
	// The type of object that created this transfer.
	Category ACHTransferCreatedByCategory `json:"category"`
	// If present, details about the API key that created the transfer.
	APIKey *ACHTransferCreatedByAPIKey `json:"api_key"`
	// If present, details about the OAuth Application that created the transfer.
	OAuthApplication *ACHTransferCreatedByOAuthApplication `json:"oauth_application"`
	// If present, details about the User that created the transfer.
	User *ACHTransferCreatedByUser `json:"user"`
}

// ACHTransferCreatedByAPIKey if present, details about the API key that
// created the transfer.
type ACHTransferCreatedByAPIKey struct {
	// The description set for the API key when it was created.
	Description *string `json:"description"`
}

// ACHTransferCreatedByOAuthApplication if present, details about the OAuth
// Application that created the transfer.
type ACHTransferCreatedByOAuthApplication struct {
	// The name of the OAuth Application.
	Name string `json:"name"`
}

// ACHTransferCreatedByUser if present, details about the User that created the
// transfer.
type ACHTransferCreatedByUser struct {
	// The email address of the User.
	Email string `json:"email"`
}

// ACHTransferInboundFundsHold increase will sometimes hold the funds for ACH
// debit transfers. If funds are
// held, this sub-object will contain details of the hold.
type ACHTransferInboundFundsHold struct {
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
	Currency ACHTransferInboundFundsHoldCurrency `json:"currency"`
	// The ID of the Transaction for which funds were held.
	HeldTransactionID *string `json:"held_transaction_id"`
	// The ID of the Pending Transaction representing the held funds.
	PendingTransactionID *string `json:"pending_transaction_id"`
	// When the hold was released (if it has been released).
	ReleasedAt *time.Time `json:"released_at"`
	// The status of the hold.
	Status ACHTransferInboundFundsHoldStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `inbound_funds_hold`.
	Type ACHTransferInboundFundsHoldType `json:"type"`
}

// ACHTransferNotificationsOfChange models an Increase API object.
type ACHTransferNotificationsOfChange struct {
	// The required type of change that is being signaled by the receiving
	// financial
	// institution.
	ChangeCode ACHTransferNotificationsOfChangeChangeCode `json:"change_code"`
	// The corrected account funding type that should be used in future ACHs to
	// this
	// account. This is derived from the corrected transaction code.
	CorrectedAccountFunding *ACHTransferNotificationsOfChangeCorrectedAccountFunding `json:"corrected_account_funding"`
	// The corrected account number that should be used in future ACHs to this
	// account.
	CorrectedAccountNumber *string `json:"corrected_account_number"`
	// The corrected individual identifier that should be used in future ACHs.
	CorrectedIndividualID *string `json:"corrected_individual_id"`
	// The corrected routing number that should be used in future ACHs to this
	// account.
	CorrectedRoutingNumber *string `json:"corrected_routing_number"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the notification occurred.
	CreatedAt time.Time `json:"created_at"`
}

// ACHTransferPreferredEffectiveDate configuration for how the effective date
// of the transfer will be set. This
// determines same-day vs future-dated settlement timing. If not set, defaults
// to a
// `settlement_schedule` of `same_day`. If set, exactly one of the child
// attributes
// must be set.
type ACHTransferPreferredEffectiveDate struct {
	// A specific date in [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) format
	// to
	// use as the effective date when submitting this transfer.
	Date *time.Time `json:"date"`
	// A schedule by which Increase will choose an effective date for the transfer.
	SettlementSchedule *ACHTransferPreferredEffectiveDateSettlementSchedule `json:"settlement_schedule"`
}

// ACHTransferReturn if your transfer is returned, this will contain details of
// the return.
type ACHTransferReturn struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was created.
	CreatedAt time.Time `json:"created_at"`
	// The three character ACH return code, in the range R01 to R85.
	RawReturnReasonCode string `json:"raw_return_reason_code"`
	// Why the ACH Transfer was returned. This reason code is sent by the receiving
	// bank back to Increase.
	ReturnReasonCode ACHTransferReturnReturnReasonCode `json:"return_reason_code"`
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

// ACHTransferSettlement A subhash containing information about when and how
// the transfer settled at the
// Federal Reserve.
type ACHTransferSettlement struct {
	// When the funds for this transfer have settled at the destination bank at the
	// Federal Reserve.
	SettledAt time.Time `json:"settled_at"`
}

// ACHTransferSubmission after the transfer is submitted to FedACH, this will
// contain supplemental
// details. Increase batches transfers and submits a file to the Federal
// Reserve
// roughly every 30 minutes. The Federal Reserve processes ACH transfers during
// weekdays according to their
// [posted schedule](https://www.frbservices.org/resources/resource-centers/same-day-ach/fedach-processing-schedule.html).
type ACHTransferSubmission struct {
	// The timestamp by which any administrative returns are expected to be
	// received
	// by. This follows the NACHA guidelines for return windows, which are: "In
	// general, return entries must be received by the RDFI’s ACH Operator by its
	// deposit deadline for the return entry to be made available to the ODFI no
	// later
	// than the opening of business on the second banking day following the
	// Settlement
	// Date of the original entry.".
	AdministrativeReturnsExpectedBy time.Time `json:"administrative_returns_expected_by"`
	// The ACH transfer's effective date as sent to the Federal Reserve. If a
	// specific
	// date was configured using `preferred_effective_date`, this will match that
	// value. Otherwise, it will be the date selected (following the specified
	// settlement schedule) at the time the transfer was submitted.
	EffectiveDate time.Time `json:"effective_date"`
	// When the transfer is expected to settle in the recipient's account. Credits
	// may
	// be available sooner, at the receiving bank's discretion. The FedACH schedule
	// is
	// published
	// [here](https://www.frbservices.org/resources/resource-centers/same-day-ach/fedach-processing-schedule.html).
	ExpectedFundsSettlementAt time.Time `json:"expected_funds_settlement_at"`
	// The settlement schedule the transfer is expected to follow. This expectation
	// takes into account the `effective_date`, `submitted_at`, and the amount of
	// the
	// transfer.
	ExpectedSettlementSchedule ACHTransferSubmissionExpectedSettlementSchedule `json:"expected_settlement_schedule"`
	// When the ACH transfer was sent to FedACH.
	SubmittedAt time.Time `json:"submitted_at"`
	// A 15 digit number recorded in the Nacha file and transmitted to the
	// receiving
	// bank. Along with the amount, date, and originating routing number, this can
	// be
	// used to identify the ACH transfer at the receiving bank. ACH trace numbers
	// are
	// not unique, but are
	// [used to correlate
	// returns](https://increase.com/documentation/ach-returns#ach-returns).
	TraceNumber string `json:"trace_number"`
}

// ACHTransferCreateParams models an Increase API object.
type ACHTransferCreateParams struct {
	// The Increase identifier for the account that will send the transfer.
	AccountID string `json:"account_id"`
	// The transfer amount in USD cents. A positive amount originates a credit
	// transfer
	// pushing funds to the receiving account. A negative amount originates a debit
	// transfer pulling funds from the receiving account.
	Amount int64 `json:"amount"`
	// A description you choose to give the transfer. This will be saved with the
	// transfer details, displayed in the dashboard, and returned by the API. If
	// `individual_name` and `company_name` are not explicitly set by this API, the
	// `statement_descriptor` will be sent in those fields to the receiving bank to
	// help the customer recognize the transfer. You are highly encouraged to pass
	// `individual_name` and `company_name` instead of relying on this fallback.
	StatementDescriptor string `json:"statement_descriptor"`
	// The receiver's account number. For credit transfers (positive `amount`) this
	// is
	// the account that funds will be sent to. For debit transfers (negative
	// `amount`)
	// this is the account that funds will be pulled from.
	AccountNumber *string `json:"account_number,omitempty"`
	// Additional information passed through to the receiving bank with the
	// transfer.
	// Most ACH transfers do not need this. Only set this if your recipient has
	// asked
	// for addendum data, typically unstructured remittance information. Corporate
	// Trade Exchange (CTX) flows can carry structured X12 remittance advice
	// instead.
	Addenda *ACHTransferCreateParamsAddenda `json:"addenda,omitempty"`
	// A description of the transfer date (typically `YYMMDD`), sent in the company
	// batch header. This value is informational and does not affect funds
	// movement,
	// settlement timing, or returns. Only set this if your recipient has asked for
	// it.
	CompanyDescriptiveDate *string `json:"company_descriptive_date,omitempty"`
	// Custom data sent in the company batch header. This value is informational
	// and
	// does not affect funds movement, settlement timing, or returns. Most ACH
	// transfers do not need this. Only set this if your recipient has asked for
	// it.
	CompanyDiscretionaryData *string `json:"company_discretionary_data,omitempty"`
	// A short description sent in the company batch header. Most receivers do not
	// surface this. Only set this if your recipient has asked for a specific value
	// or
	// if Nacha mandates one for your Standard Entry Class (SEC) code and use case.
	// For
	// example, Prearranged Payment and Deposit (PPD) payroll credits must use
	// `PAYROLL`, and reversals must use `REVERSAL`.
	CompanyEntryDescription *string `json:"company_entry_description,omitempty"`
	// The name by which the recipient knows you, sent in the company batch header.
	// We
	// recommend setting this on every transfer; if you do not, we fall back to the
	// ACH
	// company name configured on your account.
	CompanyName *string `json:"company_name,omitempty"`
	// The type of entity that owns the receiver's account.
	DestinationAccountHolder *ACHTransferCreateParamsDestinationAccountHolder `json:"destination_account_holder,omitempty"`
	// The ID of an External Account to initiate a transfer to. If this parameter
	// is
	// provided, `account_number`, `routing_number`, and `funding` must be absent.
	ExternalAccountID *string `json:"external_account_id,omitempty"`
	// The type of the receiver's bank account.
	Funding *ACHTransferCreateParamsFunding `json:"funding,omitempty"`
	// Your internal identifier for the transfer recipient. This value is
	// informational
	// and not verified by the recipient's bank. Most callers can leave this unset.
	IndividualID *string `json:"individual_id,omitempty"`
	// The name of the transfer recipient. This value is informational and not
	// verified
	// by the recipient's bank.
	IndividualName *string `json:"individual_name,omitempty"`
	// Configuration for how the effective date of the transfer will be set. This
	// determines same-day vs future-dated settlement timing. If not set, defaults
	// to a
	// `settlement_schedule` of `same_day`. If set, exactly one of the child
	// attributes
	// must be set.
	PreferredEffectiveDate *ACHTransferCreateParamsPreferredEffectiveDate `json:"preferred_effective_date,omitempty"`
	// Whether the transfer requires explicit approval via the dashboard or API.
	RequireApproval *bool `json:"require_approval,omitempty"`
	// The American Bankers' Association (ABA) Routing Transit Number (RTN) of the
	// receiver's bank.
	RoutingNumber *string `json:"routing_number,omitempty"`
	// The
	// [Standard Entry Class (SEC)
	// code](/documentation/ach-standard-entry-class-codes)
	// to use for the transfer. If not provided, the default is
	// `corporate_credit_or_debit`.
	StandardEntryClassCode *ACHTransferCreateParamsStandardEntryClassCode `json:"standard_entry_class_code,omitempty"`
	// The timing of the transaction.
	TransactionTiming *ACHTransferCreateParamsTransactionTiming `json:"transaction_timing,omitempty"`
}

// ACHTransferCreateParamsAddenda additional information passed through to the
// receiving bank with the transfer.
// Most ACH transfers do not need this. Only set this if your recipient has
// asked
// for addendum data, typically unstructured remittance information. Corporate
// Trade Exchange (CTX) flows can carry structured X12 remittance advice
// instead.
type ACHTransferCreateParamsAddenda struct {
	// The type of addenda to pass with the transfer.
	Category ACHTransferCreateParamsAddendaCategory `json:"category"`
	// Unstructured `payment_related_information` passed through with the transfer.
	// Required if and only if `category` is `freeform`.
	Freeform *ACHTransferCreateParamsAddendaFreeform `json:"freeform,omitempty"`
	// Structured ASC X12 820 remittance advice records. Please reach out to
	// [support@increase.com](mailto:support@increase.com) for more information.
	// Required if and only if `category` is `payment_order_remittance_advice`.
	PaymentOrderRemittanceAdvice *ACHTransferCreateParamsAddendaPaymentOrderRemittanceAdvice `json:"payment_order_remittance_advice,omitempty"`
}

// ACHTransferCreateParamsAddendaFreeform unstructured
// `payment_related_information` passed through with the transfer.
// Required if and only if `category` is `freeform`.
type ACHTransferCreateParamsAddendaFreeform struct {
	// Each entry represents an addendum sent with the transfer. Sending more than
	// one
	// addendum is only supported for transfers with `standard_entry_class_code` of
	// `corporate_trade_exchange` (CTX).
	Entries []ACHTransferCreateParamsAddendaFreeformEntry `json:"entries"`
}

// ACHTransferCreateParamsAddendaFreeformEntry models an Increase API object.
type ACHTransferCreateParamsAddendaFreeformEntry struct {
	// The payment related information passed in the addendum.
	PaymentRelatedInformation string `json:"payment_related_information"`
}

// ACHTransferCreateParamsAddendaPaymentOrderRemittanceAdvice structured ASC
// X12 820 remittance advice records. Please reach out to
// [support@increase.com](mailto:support@increase.com) for more information.
// Required if and only if `category` is `payment_order_remittance_advice`.
type ACHTransferCreateParamsAddendaPaymentOrderRemittanceAdvice struct {
	// ASC X12 RMR records for this specific transfer.
	Invoices []ACHTransferCreateParamsAddendaPaymentOrderRemittanceAdviceInvoice `json:"invoices"`
}

// ACHTransferCreateParamsAddendaPaymentOrderRemittanceAdviceInvoice models an
// Increase API object.
type ACHTransferCreateParamsAddendaPaymentOrderRemittanceAdviceInvoice struct {
	// The invoice number for this reference, determined in advance with the
	// receiver.
	InvoiceNumber string `json:"invoice_number"`
	// The amount that was paid for this invoice in the minor unit of its currency.
	// For
	// dollars, for example, this is cents.
	PaidAmount int64 `json:"paid_amount"`
}

// ACHTransferCreateParamsPreferredEffectiveDate configuration for how the
// effective date of the transfer will be set. This
// determines same-day vs future-dated settlement timing. If not set, defaults
// to a
// `settlement_schedule` of `same_day`. If set, exactly one of the child
// attributes
// must be set.
type ACHTransferCreateParamsPreferredEffectiveDate struct {
	// A specific date in [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) format
	// to
	// use as the effective date when submitting this transfer.
	Date *time.Time `json:"date,omitempty"`
	// A schedule by which Increase will choose an effective date for the transfer.
	SettlementSchedule *ACHTransferCreateParamsPreferredEffectiveDateSettlementSchedule `json:"settlement_schedule,omitempty"`
}

// ACHTransferListParams models an Increase API object.
type ACHTransferListParams struct {
	// Filter ACH Transfers to those that originated from the specified Account.
	AccountID *string                         `json:"account_id,omitempty"`
	CreatedAt *ACHTransferListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Filter ACH Transfers to those made to the specified External Account.
	ExternalAccountID *string `json:"external_account_id,omitempty"`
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
	Status *ACHTransferListParamsStatus `json:"status,omitempty"`
}

// ACHTransferListParamsCreatedAt models an Increase API object.
type ACHTransferListParamsCreatedAt struct {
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

// ACHTransferListParamsStatus models an Increase API object.
type ACHTransferListParamsStatus struct {
	// Return results whose value is in the provided list. For GET requests, this
	// should be encoded as a comma-delimited string, such as `?in=one,two,three`.
	In []ACHTransferListParamsStatusIn `json:"in,omitempty"`
}

// ACHTransferAddendaCategory the type of the resource. We may add additional
// possible values for this enum
// over time; your application should be able to handle such additions
// gracefully.
type ACHTransferAddendaCategory string

const (
	ACHTransferAddendaCategoryFreeform                     ACHTransferAddendaCategory = "freeform"
	ACHTransferAddendaCategoryPaymentOrderRemittanceAdvice ACHTransferAddendaCategory = "payment_order_remittance_advice"
	ACHTransferAddendaCategoryOther                        ACHTransferAddendaCategory = "other"
)

// IsKnown reports whether ACHTransferAddendaCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferAddendaCategory) IsKnown() bool {
	switch r {
	case ACHTransferAddendaCategoryFreeform, ACHTransferAddendaCategoryPaymentOrderRemittanceAdvice, ACHTransferAddendaCategoryOther:
		return true
	}
	return false
}

// ACHTransferCreatedByCategory the type of object that created this transfer.
type ACHTransferCreatedByCategory string

const (
	ACHTransferCreatedByCategoryAPIKey           ACHTransferCreatedByCategory = "api_key"
	ACHTransferCreatedByCategoryOAuthApplication ACHTransferCreatedByCategory = "oauth_application"
	ACHTransferCreatedByCategoryUser             ACHTransferCreatedByCategory = "user"
)

// IsKnown reports whether ACHTransferCreatedByCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferCreatedByCategory) IsKnown() bool {
	switch r {
	case ACHTransferCreatedByCategoryAPIKey, ACHTransferCreatedByCategoryOAuthApplication, ACHTransferCreatedByCategoryUser:
		return true
	}
	return false
}

// ACHTransferCurrency the [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217)
// code for the transfer's
// currency. For ACH transfers this is always equal to `usd`.
type ACHTransferCurrency string

const (
	ACHTransferCurrencyUsd ACHTransferCurrency = "USD"
)

// IsKnown reports whether ACHTransferCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferCurrency) IsKnown() bool {
	return r == ACHTransferCurrencyUsd
}

// ACHTransferDestinationAccountHolder the type of entity that owns the
// receiver's account.
type ACHTransferDestinationAccountHolder string

const (
	ACHTransferDestinationAccountHolderBusiness   ACHTransferDestinationAccountHolder = "business"
	ACHTransferDestinationAccountHolderIndividual ACHTransferDestinationAccountHolder = "individual"
	ACHTransferDestinationAccountHolderUnknown    ACHTransferDestinationAccountHolder = "unknown"
)

// IsKnown reports whether ACHTransferDestinationAccountHolder is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferDestinationAccountHolder) IsKnown() bool {
	switch r {
	case ACHTransferDestinationAccountHolderBusiness, ACHTransferDestinationAccountHolderIndividual, ACHTransferDestinationAccountHolderUnknown:
		return true
	}
	return false
}

// ACHTransferFunding the type of the receiver's bank account.
type ACHTransferFunding string

const (
	ACHTransferFundingChecking      ACHTransferFunding = "checking"
	ACHTransferFundingSavings       ACHTransferFunding = "savings"
	ACHTransferFundingLoan          ACHTransferFunding = "loan"
	ACHTransferFundingGeneralLedger ACHTransferFunding = "general_ledger"
)

// IsKnown reports whether ACHTransferFunding is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferFunding) IsKnown() bool {
	switch r {
	case ACHTransferFundingChecking, ACHTransferFundingSavings, ACHTransferFundingLoan, ACHTransferFundingGeneralLedger:
		return true
	}
	return false
}

// ACHTransferInboundFundsHoldCurrency the [ISO
// 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the hold's
// currency.
type ACHTransferInboundFundsHoldCurrency string

const (
	ACHTransferInboundFundsHoldCurrencyUsd ACHTransferInboundFundsHoldCurrency = "USD"
)

// IsKnown reports whether ACHTransferInboundFundsHoldCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferInboundFundsHoldCurrency) IsKnown() bool {
	return r == ACHTransferInboundFundsHoldCurrencyUsd
}

// ACHTransferInboundFundsHoldStatus the status of the hold.
type ACHTransferInboundFundsHoldStatus string

const (
	ACHTransferInboundFundsHoldStatusHeld     ACHTransferInboundFundsHoldStatus = "held"
	ACHTransferInboundFundsHoldStatusComplete ACHTransferInboundFundsHoldStatus = "complete"
)

// IsKnown reports whether ACHTransferInboundFundsHoldStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferInboundFundsHoldStatus) IsKnown() bool {
	switch r {
	case ACHTransferInboundFundsHoldStatusHeld, ACHTransferInboundFundsHoldStatusComplete:
		return true
	}
	return false
}

// ACHTransferInboundFundsHoldType A constant representing the object's type.
// For this resource it will always be
// `inbound_funds_hold`.
type ACHTransferInboundFundsHoldType string

const (
	ACHTransferInboundFundsHoldTypeInboundFundsHold ACHTransferInboundFundsHoldType = "inbound_funds_hold"
)

// IsKnown reports whether ACHTransferInboundFundsHoldType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferInboundFundsHoldType) IsKnown() bool {
	return r == ACHTransferInboundFundsHoldTypeInboundFundsHold
}

// ACHTransferNetwork the transfer's network.
type ACHTransferNetwork string

const (
	ACHTransferNetworkACH ACHTransferNetwork = "ach"
)

// IsKnown reports whether ACHTransferNetwork is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferNetwork) IsKnown() bool {
	return r == ACHTransferNetworkACH
}

// ACHTransferNotificationsOfChangeChangeCode the required type of change that
// is being signaled by the receiving financial
// institution.
type ACHTransferNotificationsOfChangeChangeCode string

const (
	ACHTransferNotificationsOfChangeChangeCodeIncorrectAccountNumber                                                      ACHTransferNotificationsOfChangeChangeCode = "incorrect_account_number"
	ACHTransferNotificationsOfChangeChangeCodeIncorrectRoutingNumber                                                      ACHTransferNotificationsOfChangeChangeCode = "incorrect_routing_number"
	ACHTransferNotificationsOfChangeChangeCodeIncorrectRoutingNumberAndAccountNumber                                      ACHTransferNotificationsOfChangeChangeCode = "incorrect_routing_number_and_account_number"
	ACHTransferNotificationsOfChangeChangeCodeIncorrectTransactionCode                                                    ACHTransferNotificationsOfChangeChangeCode = "incorrect_transaction_code"
	ACHTransferNotificationsOfChangeChangeCodeIncorrectAccountNumberAndTransactionCode                                    ACHTransferNotificationsOfChangeChangeCode = "incorrect_account_number_and_transaction_code"
	ACHTransferNotificationsOfChangeChangeCodeIncorrectRoutingNumberAccountNumberAndTransactionCode                       ACHTransferNotificationsOfChangeChangeCode = "incorrect_routing_number_account_number_and_transaction_code"
	ACHTransferNotificationsOfChangeChangeCodeIncorrectReceivingDepositoryFinancialInstitutionIdentification              ACHTransferNotificationsOfChangeChangeCode = "incorrect_receiving_depository_financial_institution_identification"
	ACHTransferNotificationsOfChangeChangeCodeIncorrectIndividualIdentificationNumber                                     ACHTransferNotificationsOfChangeChangeCode = "incorrect_individual_identification_number"
	ACHTransferNotificationsOfChangeChangeCodeAddendaFormatError                                                          ACHTransferNotificationsOfChangeChangeCode = "addenda_format_error"
	ACHTransferNotificationsOfChangeChangeCodeIncorrectStandardEntryClassCodeForOutboundInternationalPayment              ACHTransferNotificationsOfChangeChangeCode = "incorrect_standard_entry_class_code_for_outbound_international_payment"
	ACHTransferNotificationsOfChangeChangeCodeMisroutedNotificationOfChange                                               ACHTransferNotificationsOfChangeChangeCode = "misrouted_notification_of_change"
	ACHTransferNotificationsOfChangeChangeCodeIncorrectTraceNumber                                                        ACHTransferNotificationsOfChangeChangeCode = "incorrect_trace_number"
	ACHTransferNotificationsOfChangeChangeCodeIncorrectCompanyIdentificationNumber                                        ACHTransferNotificationsOfChangeChangeCode = "incorrect_company_identification_number"
	ACHTransferNotificationsOfChangeChangeCodeIncorrectIdentificationNumber                                               ACHTransferNotificationsOfChangeChangeCode = "incorrect_identification_number"
	ACHTransferNotificationsOfChangeChangeCodeIncorrectlyFormattedCorrectedData                                           ACHTransferNotificationsOfChangeChangeCode = "incorrectly_formatted_corrected_data"
	ACHTransferNotificationsOfChangeChangeCodeIncorrectDiscretionaryData                                                  ACHTransferNotificationsOfChangeChangeCode = "incorrect_discretionary_data"
	ACHTransferNotificationsOfChangeChangeCodeRoutingNumberNotFromOriginalEntryDetailRecord                               ACHTransferNotificationsOfChangeChangeCode = "routing_number_not_from_original_entry_detail_record"
	ACHTransferNotificationsOfChangeChangeCodeDepositoryFinancialInstitutionAccountNumberNotFromOriginalEntryDetailRecord ACHTransferNotificationsOfChangeChangeCode = "depository_financial_institution_account_number_not_from_original_entry_detail_record"
	ACHTransferNotificationsOfChangeChangeCodeIncorrectTransactionCodeByOriginatingDepositoryFinancialInstitution         ACHTransferNotificationsOfChangeChangeCode = "incorrect_transaction_code_by_originating_depository_financial_institution"
)

// IsKnown reports whether ACHTransferNotificationsOfChangeChangeCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferNotificationsOfChangeChangeCode) IsKnown() bool {
	switch r {
	case ACHTransferNotificationsOfChangeChangeCodeIncorrectAccountNumber, ACHTransferNotificationsOfChangeChangeCodeIncorrectRoutingNumber, ACHTransferNotificationsOfChangeChangeCodeIncorrectRoutingNumberAndAccountNumber, ACHTransferNotificationsOfChangeChangeCodeIncorrectTransactionCode, ACHTransferNotificationsOfChangeChangeCodeIncorrectAccountNumberAndTransactionCode, ACHTransferNotificationsOfChangeChangeCodeIncorrectRoutingNumberAccountNumberAndTransactionCode, ACHTransferNotificationsOfChangeChangeCodeIncorrectReceivingDepositoryFinancialInstitutionIdentification, ACHTransferNotificationsOfChangeChangeCodeIncorrectIndividualIdentificationNumber, ACHTransferNotificationsOfChangeChangeCodeAddendaFormatError, ACHTransferNotificationsOfChangeChangeCodeIncorrectStandardEntryClassCodeForOutboundInternationalPayment, ACHTransferNotificationsOfChangeChangeCodeMisroutedNotificationOfChange, ACHTransferNotificationsOfChangeChangeCodeIncorrectTraceNumber, ACHTransferNotificationsOfChangeChangeCodeIncorrectCompanyIdentificationNumber, ACHTransferNotificationsOfChangeChangeCodeIncorrectIdentificationNumber, ACHTransferNotificationsOfChangeChangeCodeIncorrectlyFormattedCorrectedData, ACHTransferNotificationsOfChangeChangeCodeIncorrectDiscretionaryData, ACHTransferNotificationsOfChangeChangeCodeRoutingNumberNotFromOriginalEntryDetailRecord, ACHTransferNotificationsOfChangeChangeCodeDepositoryFinancialInstitutionAccountNumberNotFromOriginalEntryDetailRecord, ACHTransferNotificationsOfChangeChangeCodeIncorrectTransactionCodeByOriginatingDepositoryFinancialInstitution:
		return true
	}
	return false
}

// ACHTransferNotificationsOfChangeCorrectedAccountFunding the corrected
// account funding type that should be used in future ACHs to this
// account. This is derived from the corrected transaction code.
type ACHTransferNotificationsOfChangeCorrectedAccountFunding string

const (
	ACHTransferNotificationsOfChangeCorrectedAccountFundingChecking      ACHTransferNotificationsOfChangeCorrectedAccountFunding = "checking"
	ACHTransferNotificationsOfChangeCorrectedAccountFundingSavings       ACHTransferNotificationsOfChangeCorrectedAccountFunding = "savings"
	ACHTransferNotificationsOfChangeCorrectedAccountFundingLoan          ACHTransferNotificationsOfChangeCorrectedAccountFunding = "loan"
	ACHTransferNotificationsOfChangeCorrectedAccountFundingGeneralLedger ACHTransferNotificationsOfChangeCorrectedAccountFunding = "general_ledger"
)

// IsKnown reports whether ACHTransferNotificationsOfChangeCorrectedAccountFunding is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferNotificationsOfChangeCorrectedAccountFunding) IsKnown() bool {
	switch r {
	case ACHTransferNotificationsOfChangeCorrectedAccountFundingChecking, ACHTransferNotificationsOfChangeCorrectedAccountFundingSavings, ACHTransferNotificationsOfChangeCorrectedAccountFundingLoan, ACHTransferNotificationsOfChangeCorrectedAccountFundingGeneralLedger:
		return true
	}
	return false
}

// ACHTransferPreferredEffectiveDateSettlementSchedule A schedule by which
// Increase will choose an effective date for the transfer.
type ACHTransferPreferredEffectiveDateSettlementSchedule string

const (
	ACHTransferPreferredEffectiveDateSettlementScheduleSameDay     ACHTransferPreferredEffectiveDateSettlementSchedule = "same_day"
	ACHTransferPreferredEffectiveDateSettlementScheduleFutureDated ACHTransferPreferredEffectiveDateSettlementSchedule = "future_dated"
)

// IsKnown reports whether ACHTransferPreferredEffectiveDateSettlementSchedule is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferPreferredEffectiveDateSettlementSchedule) IsKnown() bool {
	switch r {
	case ACHTransferPreferredEffectiveDateSettlementScheduleSameDay, ACHTransferPreferredEffectiveDateSettlementScheduleFutureDated:
		return true
	}
	return false
}

// ACHTransferReturnReturnReasonCode why the ACH Transfer was returned. This
// reason code is sent by the receiving
// bank back to Increase.
type ACHTransferReturnReturnReasonCode string

const (
	ACHTransferReturnReturnReasonCodeInsufficientFund                                            ACHTransferReturnReturnReasonCode = "insufficient_fund"
	ACHTransferReturnReturnReasonCodeNoAccount                                                   ACHTransferReturnReturnReasonCode = "no_account"
	ACHTransferReturnReturnReasonCodeAccountClosed                                               ACHTransferReturnReturnReasonCode = "account_closed"
	ACHTransferReturnReturnReasonCodeInvalidAccountNumberStructure                               ACHTransferReturnReturnReasonCode = "invalid_account_number_structure"
	ACHTransferReturnReturnReasonCodeAccountFrozenEntryReturnedPerOfacInstruction                ACHTransferReturnReturnReasonCode = "account_frozen_entry_returned_per_ofac_instruction"
	ACHTransferReturnReturnReasonCodeCreditEntryRefusedByReceiver                                ACHTransferReturnReturnReasonCode = "credit_entry_refused_by_receiver"
	ACHTransferReturnReturnReasonCodeUnauthorizedDebitToConsumerAccountUsingCorporateSecCode     ACHTransferReturnReturnReasonCode = "unauthorized_debit_to_consumer_account_using_corporate_sec_code"
	ACHTransferReturnReturnReasonCodeCorporateCustomerAdvisedNotAuthorized                       ACHTransferReturnReturnReasonCode = "corporate_customer_advised_not_authorized"
	ACHTransferReturnReturnReasonCodePaymentStopped                                              ACHTransferReturnReturnReasonCode = "payment_stopped"
	ACHTransferReturnReturnReasonCodeNonTransactionAccount                                       ACHTransferReturnReturnReasonCode = "non_transaction_account"
	ACHTransferReturnReturnReasonCodeUncollectedFunds                                            ACHTransferReturnReturnReasonCode = "uncollected_funds"
	ACHTransferReturnReturnReasonCodeRoutingNumberCheckDigitError                                ACHTransferReturnReturnReasonCode = "routing_number_check_digit_error"
	ACHTransferReturnReturnReasonCodeCustomerAdvisedUnauthorizedImproperIneligibleOrIncomplete   ACHTransferReturnReturnReasonCode = "customer_advised_unauthorized_improper_ineligible_or_incomplete"
	ACHTransferReturnReturnReasonCodeAmountFieldError                                            ACHTransferReturnReturnReasonCode = "amount_field_error"
	ACHTransferReturnReturnReasonCodeAuthorizationRevokedByCustomer                              ACHTransferReturnReturnReasonCode = "authorization_revoked_by_customer"
	ACHTransferReturnReturnReasonCodeInvalidACHRoutingNumber                                     ACHTransferReturnReturnReasonCode = "invalid_ach_routing_number"
	ACHTransferReturnReturnReasonCodeFileRecordEditCriteria                                      ACHTransferReturnReturnReasonCode = "file_record_edit_criteria"
	ACHTransferReturnReturnReasonCodeEnrInvalidIndividualName                                    ACHTransferReturnReturnReasonCode = "enr_invalid_individual_name"
	ACHTransferReturnReturnReasonCodeReturnedPerOdfiRequest                                      ACHTransferReturnReturnReasonCode = "returned_per_odfi_request"
	ACHTransferReturnReturnReasonCodeLimitedParticipationDfi                                     ACHTransferReturnReturnReasonCode = "limited_participation_dfi"
	ACHTransferReturnReturnReasonCodeIncorrectlyCodedOutboundInternationalPayment                ACHTransferReturnReturnReasonCode = "incorrectly_coded_outbound_international_payment"
	ACHTransferReturnReturnReasonCodeAccountSoldToAnotherDfi                                     ACHTransferReturnReturnReasonCode = "account_sold_to_another_dfi"
	ACHTransferReturnReturnReasonCodeAddendaError                                                ACHTransferReturnReturnReasonCode = "addenda_error"
	ACHTransferReturnReturnReasonCodeBeneficiaryOrAccountHolderDeceased                          ACHTransferReturnReturnReasonCode = "beneficiary_or_account_holder_deceased"
	ACHTransferReturnReturnReasonCodeCustomerAdvisedNotWithinAuthorizationTerms                  ACHTransferReturnReturnReasonCode = "customer_advised_not_within_authorization_terms"
	ACHTransferReturnReturnReasonCodeCorrectedReturn                                             ACHTransferReturnReturnReasonCode = "corrected_return"
	ACHTransferReturnReturnReasonCodeDuplicateEntry                                              ACHTransferReturnReturnReasonCode = "duplicate_entry"
	ACHTransferReturnReturnReasonCodeDuplicateReturn                                             ACHTransferReturnReturnReasonCode = "duplicate_return"
	ACHTransferReturnReturnReasonCodeEnrDuplicateEnrollment                                      ACHTransferReturnReturnReasonCode = "enr_duplicate_enrollment"
	ACHTransferReturnReturnReasonCodeEnrInvalidDfiAccountNumber                                  ACHTransferReturnReturnReasonCode = "enr_invalid_dfi_account_number"
	ACHTransferReturnReturnReasonCodeEnrInvalidIndividualIDNumber                                ACHTransferReturnReturnReasonCode = "enr_invalid_individual_id_number"
	ACHTransferReturnReturnReasonCodeEnrInvalidRepresentativePayeeIndicator                      ACHTransferReturnReturnReasonCode = "enr_invalid_representative_payee_indicator"
	ACHTransferReturnReturnReasonCodeEnrInvalidTransactionCode                                   ACHTransferReturnReturnReasonCode = "enr_invalid_transaction_code"
	ACHTransferReturnReturnReasonCodeEnrReturnOfEnrEntry                                         ACHTransferReturnReturnReasonCode = "enr_return_of_enr_entry"
	ACHTransferReturnReturnReasonCodeEnrRoutingNumberCheckDigitError                             ACHTransferReturnReturnReasonCode = "enr_routing_number_check_digit_error"
	ACHTransferReturnReturnReasonCodeEntryNotProcessedByGateway                                  ACHTransferReturnReturnReasonCode = "entry_not_processed_by_gateway"
	ACHTransferReturnReturnReasonCodeFieldError                                                  ACHTransferReturnReturnReasonCode = "field_error"
	ACHTransferReturnReturnReasonCodeForeignReceivingDfiUnableToSettle                           ACHTransferReturnReturnReasonCode = "foreign_receiving_dfi_unable_to_settle"
	ACHTransferReturnReturnReasonCodeIatEntryCodingError                                         ACHTransferReturnReturnReasonCode = "iat_entry_coding_error"
	ACHTransferReturnReturnReasonCodeImproperEffectiveEntryDate                                  ACHTransferReturnReturnReasonCode = "improper_effective_entry_date"
	ACHTransferReturnReturnReasonCodeImproperSourceDocumentSourceDocumentPresented               ACHTransferReturnReturnReasonCode = "improper_source_document_source_document_presented"
	ACHTransferReturnReturnReasonCodeInvalidCompanyID                                            ACHTransferReturnReturnReasonCode = "invalid_company_id"
	ACHTransferReturnReturnReasonCodeInvalidForeignReceivingDfiIdentification                    ACHTransferReturnReturnReasonCode = "invalid_foreign_receiving_dfi_identification"
	ACHTransferReturnReturnReasonCodeInvalidIndividualIDNumber                                   ACHTransferReturnReturnReasonCode = "invalid_individual_id_number"
	ACHTransferReturnReturnReasonCodeItemAndRckEntryPresentedForPayment                          ACHTransferReturnReturnReasonCode = "item_and_rck_entry_presented_for_payment"
	ACHTransferReturnReturnReasonCodeItemRelatedToRckEntryIsIneligible                           ACHTransferReturnReturnReasonCode = "item_related_to_rck_entry_is_ineligible"
	ACHTransferReturnReturnReasonCodeMandatoryFieldError                                         ACHTransferReturnReturnReasonCode = "mandatory_field_error"
	ACHTransferReturnReturnReasonCodeMisroutedDishonoredReturn                                   ACHTransferReturnReturnReasonCode = "misrouted_dishonored_return"
	ACHTransferReturnReturnReasonCodeMisroutedReturn                                             ACHTransferReturnReturnReasonCode = "misrouted_return"
	ACHTransferReturnReturnReasonCodeNoErrorsFound                                               ACHTransferReturnReturnReasonCode = "no_errors_found"
	ACHTransferReturnReturnReasonCodeNonAcceptanceOfR62DishonoredReturn                          ACHTransferReturnReturnReasonCode = "non_acceptance_of_r62_dishonored_return"
	ACHTransferReturnReturnReasonCodeNonParticipantInIatProgram                                  ACHTransferReturnReturnReasonCode = "non_participant_in_iat_program"
	ACHTransferReturnReturnReasonCodePermissibleReturnEntry                                      ACHTransferReturnReturnReasonCode = "permissible_return_entry"
	ACHTransferReturnReturnReasonCodePermissibleReturnEntryNotAccepted                           ACHTransferReturnReturnReasonCode = "permissible_return_entry_not_accepted"
	ACHTransferReturnReturnReasonCodeRdfiNonSettlement                                           ACHTransferReturnReturnReasonCode = "rdfi_non_settlement"
	ACHTransferReturnReturnReasonCodeRdfiParticipantInCheckTruncationProgram                     ACHTransferReturnReturnReasonCode = "rdfi_participant_in_check_truncation_program"
	ACHTransferReturnReturnReasonCodeRepresentativePayeeDeceasedOrUnableToContinueInThatCapacity ACHTransferReturnReturnReasonCode = "representative_payee_deceased_or_unable_to_continue_in_that_capacity"
	ACHTransferReturnReturnReasonCodeReturnNotADuplicate                                         ACHTransferReturnReturnReasonCode = "return_not_a_duplicate"
	ACHTransferReturnReturnReasonCodeReturnOfErroneousOrReversingDebit                           ACHTransferReturnReturnReasonCode = "return_of_erroneous_or_reversing_debit"
	ACHTransferReturnReturnReasonCodeReturnOfImproperCreditEntry                                 ACHTransferReturnReturnReasonCode = "return_of_improper_credit_entry"
	ACHTransferReturnReturnReasonCodeReturnOfImproperDebitEntry                                  ACHTransferReturnReturnReasonCode = "return_of_improper_debit_entry"
	ACHTransferReturnReturnReasonCodeReturnOfXckEntry                                            ACHTransferReturnReturnReasonCode = "return_of_xck_entry"
	ACHTransferReturnReturnReasonCodeSourceDocumentPresentedForPayment                           ACHTransferReturnReturnReasonCode = "source_document_presented_for_payment"
	ACHTransferReturnReturnReasonCodeStateLawAffectingRckAcceptance                              ACHTransferReturnReturnReasonCode = "state_law_affecting_rck_acceptance"
	ACHTransferReturnReturnReasonCodeStopPaymentOnItemRelatedToRckEntry                          ACHTransferReturnReturnReasonCode = "stop_payment_on_item_related_to_rck_entry"
	ACHTransferReturnReturnReasonCodeStopPaymentOnSourceDocument                                 ACHTransferReturnReturnReasonCode = "stop_payment_on_source_document"
	ACHTransferReturnReturnReasonCodeTimelyOriginalReturn                                        ACHTransferReturnReturnReasonCode = "timely_original_return"
	ACHTransferReturnReturnReasonCodeTraceNumberError                                            ACHTransferReturnReturnReasonCode = "trace_number_error"
	ACHTransferReturnReturnReasonCodeUntimelyDishonoredReturn                                    ACHTransferReturnReturnReasonCode = "untimely_dishonored_return"
	ACHTransferReturnReturnReasonCodeUntimelyReturn                                              ACHTransferReturnReturnReasonCode = "untimely_return"
)

// IsKnown reports whether ACHTransferReturnReturnReasonCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferReturnReturnReasonCode) IsKnown() bool {
	switch r {
	case ACHTransferReturnReturnReasonCodeInsufficientFund, ACHTransferReturnReturnReasonCodeNoAccount, ACHTransferReturnReturnReasonCodeAccountClosed, ACHTransferReturnReturnReasonCodeInvalidAccountNumberStructure, ACHTransferReturnReturnReasonCodeAccountFrozenEntryReturnedPerOfacInstruction, ACHTransferReturnReturnReasonCodeCreditEntryRefusedByReceiver, ACHTransferReturnReturnReasonCodeUnauthorizedDebitToConsumerAccountUsingCorporateSecCode, ACHTransferReturnReturnReasonCodeCorporateCustomerAdvisedNotAuthorized, ACHTransferReturnReturnReasonCodePaymentStopped, ACHTransferReturnReturnReasonCodeNonTransactionAccount, ACHTransferReturnReturnReasonCodeUncollectedFunds, ACHTransferReturnReturnReasonCodeRoutingNumberCheckDigitError, ACHTransferReturnReturnReasonCodeCustomerAdvisedUnauthorizedImproperIneligibleOrIncomplete, ACHTransferReturnReturnReasonCodeAmountFieldError, ACHTransferReturnReturnReasonCodeAuthorizationRevokedByCustomer, ACHTransferReturnReturnReasonCodeInvalidACHRoutingNumber, ACHTransferReturnReturnReasonCodeFileRecordEditCriteria, ACHTransferReturnReturnReasonCodeEnrInvalidIndividualName, ACHTransferReturnReturnReasonCodeReturnedPerOdfiRequest, ACHTransferReturnReturnReasonCodeLimitedParticipationDfi, ACHTransferReturnReturnReasonCodeIncorrectlyCodedOutboundInternationalPayment, ACHTransferReturnReturnReasonCodeAccountSoldToAnotherDfi, ACHTransferReturnReturnReasonCodeAddendaError, ACHTransferReturnReturnReasonCodeBeneficiaryOrAccountHolderDeceased, ACHTransferReturnReturnReasonCodeCustomerAdvisedNotWithinAuthorizationTerms, ACHTransferReturnReturnReasonCodeCorrectedReturn, ACHTransferReturnReturnReasonCodeDuplicateEntry, ACHTransferReturnReturnReasonCodeDuplicateReturn, ACHTransferReturnReturnReasonCodeEnrDuplicateEnrollment, ACHTransferReturnReturnReasonCodeEnrInvalidDfiAccountNumber, ACHTransferReturnReturnReasonCodeEnrInvalidIndividualIDNumber, ACHTransferReturnReturnReasonCodeEnrInvalidRepresentativePayeeIndicator, ACHTransferReturnReturnReasonCodeEnrInvalidTransactionCode, ACHTransferReturnReturnReasonCodeEnrReturnOfEnrEntry, ACHTransferReturnReturnReasonCodeEnrRoutingNumberCheckDigitError, ACHTransferReturnReturnReasonCodeEntryNotProcessedByGateway, ACHTransferReturnReturnReasonCodeFieldError, ACHTransferReturnReturnReasonCodeForeignReceivingDfiUnableToSettle, ACHTransferReturnReturnReasonCodeIatEntryCodingError, ACHTransferReturnReturnReasonCodeImproperEffectiveEntryDate, ACHTransferReturnReturnReasonCodeImproperSourceDocumentSourceDocumentPresented, ACHTransferReturnReturnReasonCodeInvalidCompanyID, ACHTransferReturnReturnReasonCodeInvalidForeignReceivingDfiIdentification, ACHTransferReturnReturnReasonCodeInvalidIndividualIDNumber, ACHTransferReturnReturnReasonCodeItemAndRckEntryPresentedForPayment, ACHTransferReturnReturnReasonCodeItemRelatedToRckEntryIsIneligible, ACHTransferReturnReturnReasonCodeMandatoryFieldError, ACHTransferReturnReturnReasonCodeMisroutedDishonoredReturn, ACHTransferReturnReturnReasonCodeMisroutedReturn, ACHTransferReturnReturnReasonCodeNoErrorsFound, ACHTransferReturnReturnReasonCodeNonAcceptanceOfR62DishonoredReturn, ACHTransferReturnReturnReasonCodeNonParticipantInIatProgram, ACHTransferReturnReturnReasonCodePermissibleReturnEntry, ACHTransferReturnReturnReasonCodePermissibleReturnEntryNotAccepted, ACHTransferReturnReturnReasonCodeRdfiNonSettlement, ACHTransferReturnReturnReasonCodeRdfiParticipantInCheckTruncationProgram, ACHTransferReturnReturnReasonCodeRepresentativePayeeDeceasedOrUnableToContinueInThatCapacity, ACHTransferReturnReturnReasonCodeReturnNotADuplicate, ACHTransferReturnReturnReasonCodeReturnOfErroneousOrReversingDebit, ACHTransferReturnReturnReasonCodeReturnOfImproperCreditEntry, ACHTransferReturnReturnReasonCodeReturnOfImproperDebitEntry, ACHTransferReturnReturnReasonCodeReturnOfXckEntry, ACHTransferReturnReturnReasonCodeSourceDocumentPresentedForPayment, ACHTransferReturnReturnReasonCodeStateLawAffectingRckAcceptance, ACHTransferReturnReturnReasonCodeStopPaymentOnItemRelatedToRckEntry, ACHTransferReturnReturnReasonCodeStopPaymentOnSourceDocument, ACHTransferReturnReturnReasonCodeTimelyOriginalReturn, ACHTransferReturnReturnReasonCodeTraceNumberError, ACHTransferReturnReturnReasonCodeUntimelyDishonoredReturn, ACHTransferReturnReturnReasonCodeUntimelyReturn:
		return true
	}
	return false
}

// ACHTransferStandardEntryClassCode the
// [Standard Entry Class (SEC)
// code](/documentation/ach-standard-entry-class-codes)
// to use for the transfer.
type ACHTransferStandardEntryClassCode string

const (
	ACHTransferStandardEntryClassCodeCorporateCreditOrDebit        ACHTransferStandardEntryClassCode = "corporate_credit_or_debit"
	ACHTransferStandardEntryClassCodeCorporateTradeExchange        ACHTransferStandardEntryClassCode = "corporate_trade_exchange"
	ACHTransferStandardEntryClassCodePrearrangedPaymentsAndDeposit ACHTransferStandardEntryClassCode = "prearranged_payments_and_deposit"
	ACHTransferStandardEntryClassCodeInternetInitiated             ACHTransferStandardEntryClassCode = "internet_initiated"
)

// IsKnown reports whether ACHTransferStandardEntryClassCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferStandardEntryClassCode) IsKnown() bool {
	switch r {
	case ACHTransferStandardEntryClassCodeCorporateCreditOrDebit, ACHTransferStandardEntryClassCodeCorporateTradeExchange, ACHTransferStandardEntryClassCodePrearrangedPaymentsAndDeposit, ACHTransferStandardEntryClassCodeInternetInitiated:
		return true
	}
	return false
}

// ACHTransferStatus the lifecycle status of the transfer.
type ACHTransferStatus string

const (
	ACHTransferStatusPendingApproval                    ACHTransferStatus = "pending_approval"
	ACHTransferStatusPendingTransferSessionConfirmation ACHTransferStatus = "pending_transfer_session_confirmation"
	ACHTransferStatusCanceled                           ACHTransferStatus = "canceled"
	ACHTransferStatusPendingSubmission                  ACHTransferStatus = "pending_submission"
	ACHTransferStatusPendingReviewing                   ACHTransferStatus = "pending_reviewing"
	ACHTransferStatusRequiresAttention                  ACHTransferStatus = "requires_attention"
	ACHTransferStatusRejected                           ACHTransferStatus = "rejected"
	ACHTransferStatusSubmitted                          ACHTransferStatus = "submitted"
	ACHTransferStatusReturned                           ACHTransferStatus = "returned"
)

// IsKnown reports whether ACHTransferStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferStatus) IsKnown() bool {
	switch r {
	case ACHTransferStatusPendingApproval, ACHTransferStatusPendingTransferSessionConfirmation, ACHTransferStatusCanceled, ACHTransferStatusPendingSubmission, ACHTransferStatusPendingReviewing, ACHTransferStatusRequiresAttention, ACHTransferStatusRejected, ACHTransferStatusSubmitted, ACHTransferStatusReturned:
		return true
	}
	return false
}

// ACHTransferSubmissionExpectedSettlementSchedule the settlement schedule the
// transfer is expected to follow. This expectation
// takes into account the `effective_date`, `submitted_at`, and the amount of
// the
// transfer.
type ACHTransferSubmissionExpectedSettlementSchedule string

const (
	ACHTransferSubmissionExpectedSettlementScheduleSameDay     ACHTransferSubmissionExpectedSettlementSchedule = "same_day"
	ACHTransferSubmissionExpectedSettlementScheduleFutureDated ACHTransferSubmissionExpectedSettlementSchedule = "future_dated"
)

// IsKnown reports whether ACHTransferSubmissionExpectedSettlementSchedule is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferSubmissionExpectedSettlementSchedule) IsKnown() bool {
	switch r {
	case ACHTransferSubmissionExpectedSettlementScheduleSameDay, ACHTransferSubmissionExpectedSettlementScheduleFutureDated:
		return true
	}
	return false
}

// ACHTransferType A constant representing the object's type. For this resource
// it will always be
// `ach_transfer`.
type ACHTransferType string

const (
	ACHTransferTypeACHTransfer ACHTransferType = "ach_transfer"
)

// IsKnown reports whether ACHTransferType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferType) IsKnown() bool {
	return r == ACHTransferTypeACHTransfer
}

// ACHTransferCreateParamsAddendaCategory the type of addenda to pass with the
// transfer.
type ACHTransferCreateParamsAddendaCategory string

const (
	ACHTransferCreateParamsAddendaCategoryFreeform                     ACHTransferCreateParamsAddendaCategory = "freeform"
	ACHTransferCreateParamsAddendaCategoryPaymentOrderRemittanceAdvice ACHTransferCreateParamsAddendaCategory = "payment_order_remittance_advice"
)

// IsKnown reports whether ACHTransferCreateParamsAddendaCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferCreateParamsAddendaCategory) IsKnown() bool {
	switch r {
	case ACHTransferCreateParamsAddendaCategoryFreeform, ACHTransferCreateParamsAddendaCategoryPaymentOrderRemittanceAdvice:
		return true
	}
	return false
}

// ACHTransferCreateParamsDestinationAccountHolder the type of entity that owns
// the receiver's account.
type ACHTransferCreateParamsDestinationAccountHolder string

const (
	ACHTransferCreateParamsDestinationAccountHolderBusiness   ACHTransferCreateParamsDestinationAccountHolder = "business"
	ACHTransferCreateParamsDestinationAccountHolderIndividual ACHTransferCreateParamsDestinationAccountHolder = "individual"
	ACHTransferCreateParamsDestinationAccountHolderUnknown    ACHTransferCreateParamsDestinationAccountHolder = "unknown"
)

// IsKnown reports whether ACHTransferCreateParamsDestinationAccountHolder is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferCreateParamsDestinationAccountHolder) IsKnown() bool {
	switch r {
	case ACHTransferCreateParamsDestinationAccountHolderBusiness, ACHTransferCreateParamsDestinationAccountHolderIndividual, ACHTransferCreateParamsDestinationAccountHolderUnknown:
		return true
	}
	return false
}

// ACHTransferCreateParamsFunding the type of the receiver's bank account.
type ACHTransferCreateParamsFunding string

const (
	ACHTransferCreateParamsFundingChecking      ACHTransferCreateParamsFunding = "checking"
	ACHTransferCreateParamsFundingSavings       ACHTransferCreateParamsFunding = "savings"
	ACHTransferCreateParamsFundingLoan          ACHTransferCreateParamsFunding = "loan"
	ACHTransferCreateParamsFundingGeneralLedger ACHTransferCreateParamsFunding = "general_ledger"
)

// IsKnown reports whether ACHTransferCreateParamsFunding is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferCreateParamsFunding) IsKnown() bool {
	switch r {
	case ACHTransferCreateParamsFundingChecking, ACHTransferCreateParamsFundingSavings, ACHTransferCreateParamsFundingLoan, ACHTransferCreateParamsFundingGeneralLedger:
		return true
	}
	return false
}

// ACHTransferCreateParamsPreferredEffectiveDateSettlementSchedule A schedule
// by which Increase will choose an effective date for the transfer.
type ACHTransferCreateParamsPreferredEffectiveDateSettlementSchedule string

const (
	ACHTransferCreateParamsPreferredEffectiveDateSettlementScheduleSameDay     ACHTransferCreateParamsPreferredEffectiveDateSettlementSchedule = "same_day"
	ACHTransferCreateParamsPreferredEffectiveDateSettlementScheduleFutureDated ACHTransferCreateParamsPreferredEffectiveDateSettlementSchedule = "future_dated"
)

// IsKnown reports whether ACHTransferCreateParamsPreferredEffectiveDateSettlementSchedule is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferCreateParamsPreferredEffectiveDateSettlementSchedule) IsKnown() bool {
	switch r {
	case ACHTransferCreateParamsPreferredEffectiveDateSettlementScheduleSameDay, ACHTransferCreateParamsPreferredEffectiveDateSettlementScheduleFutureDated:
		return true
	}
	return false
}

// ACHTransferCreateParamsStandardEntryClassCode the
// [Standard Entry Class (SEC)
// code](/documentation/ach-standard-entry-class-codes)
// to use for the transfer. If not provided, the default is
// `corporate_credit_or_debit`.
type ACHTransferCreateParamsStandardEntryClassCode string

const (
	ACHTransferCreateParamsStandardEntryClassCodeCorporateCreditOrDebit        ACHTransferCreateParamsStandardEntryClassCode = "corporate_credit_or_debit"
	ACHTransferCreateParamsStandardEntryClassCodeCorporateTradeExchange        ACHTransferCreateParamsStandardEntryClassCode = "corporate_trade_exchange"
	ACHTransferCreateParamsStandardEntryClassCodePrearrangedPaymentsAndDeposit ACHTransferCreateParamsStandardEntryClassCode = "prearranged_payments_and_deposit"
	ACHTransferCreateParamsStandardEntryClassCodeInternetInitiated             ACHTransferCreateParamsStandardEntryClassCode = "internet_initiated"
)

// IsKnown reports whether ACHTransferCreateParamsStandardEntryClassCode is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferCreateParamsStandardEntryClassCode) IsKnown() bool {
	switch r {
	case ACHTransferCreateParamsStandardEntryClassCodeCorporateCreditOrDebit, ACHTransferCreateParamsStandardEntryClassCodeCorporateTradeExchange, ACHTransferCreateParamsStandardEntryClassCodePrearrangedPaymentsAndDeposit, ACHTransferCreateParamsStandardEntryClassCodeInternetInitiated:
		return true
	}
	return false
}

// ACHTransferCreateParamsTransactionTiming the timing of the transaction.
type ACHTransferCreateParamsTransactionTiming string

const (
	ACHTransferCreateParamsTransactionTimingSynchronous  ACHTransferCreateParamsTransactionTiming = "synchronous"
	ACHTransferCreateParamsTransactionTimingAsynchronous ACHTransferCreateParamsTransactionTiming = "asynchronous"
)

// IsKnown reports whether ACHTransferCreateParamsTransactionTiming is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferCreateParamsTransactionTiming) IsKnown() bool {
	switch r {
	case ACHTransferCreateParamsTransactionTimingSynchronous, ACHTransferCreateParamsTransactionTimingAsynchronous:
		return true
	}
	return false
}

// ACHTransferListParamsStatusIn models an Increase API object.
type ACHTransferListParamsStatusIn string

const (
	ACHTransferListParamsStatusInPendingApproval                    ACHTransferListParamsStatusIn = "pending_approval"
	ACHTransferListParamsStatusInPendingTransferSessionConfirmation ACHTransferListParamsStatusIn = "pending_transfer_session_confirmation"
	ACHTransferListParamsStatusInCanceled                           ACHTransferListParamsStatusIn = "canceled"
	ACHTransferListParamsStatusInPendingSubmission                  ACHTransferListParamsStatusIn = "pending_submission"
	ACHTransferListParamsStatusInPendingReviewing                   ACHTransferListParamsStatusIn = "pending_reviewing"
	ACHTransferListParamsStatusInRequiresAttention                  ACHTransferListParamsStatusIn = "requires_attention"
	ACHTransferListParamsStatusInRejected                           ACHTransferListParamsStatusIn = "rejected"
	ACHTransferListParamsStatusInSubmitted                          ACHTransferListParamsStatusIn = "submitted"
	ACHTransferListParamsStatusInReturned                           ACHTransferListParamsStatusIn = "returned"
)

// IsKnown reports whether ACHTransferListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r ACHTransferListParamsStatusIn) IsKnown() bool {
	switch r {
	case ACHTransferListParamsStatusInPendingApproval, ACHTransferListParamsStatusInPendingTransferSessionConfirmation, ACHTransferListParamsStatusInCanceled, ACHTransferListParamsStatusInPendingSubmission, ACHTransferListParamsStatusInPendingReviewing, ACHTransferListParamsStatusInRequiresAttention, ACHTransferListParamsStatusInRejected, ACHTransferListParamsStatusInSubmitted, ACHTransferListParamsStatusInReturned:
		return true
	}
	return false
}
