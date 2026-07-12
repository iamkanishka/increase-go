// This file models Increase API resources and requests for the
// CheckTransferService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// CheckTransfer check Transfers move funds from your Increase account by
// mailing a physical
// check.
type CheckTransfer struct {
	// The Check transfer's identifier.
	ID string `json:"id"`
	// The identifier of the Account from which funds will be transferred.
	AccountID string `json:"account_id"`
	// The account number printed on the check.
	AccountNumber string `json:"account_number"`
	// The transfer amount in USD cents.
	Amount int64 `json:"amount"`
	// If your account requires approvals for transfers and the transfer was
	// approved,
	// this will contain details of the approval.
	Approval *CheckTransferApproval `json:"approval"`
	// If the Check Transfer was successfully deposited, this will contain the
	// identifier of the Inbound Check Deposit object with details of the deposit.
	// The
	// Inbound Check Deposit object will have information about any associated
	// Transactions for this Check Transfer.
	ApprovedInboundCheckDepositID *string `json:"approved_inbound_check_deposit_id"`
	// How the account's available balance should be checked.
	BalanceCheck *CheckTransferBalanceCheck `json:"balance_check"`
	// If your account requires approvals for transfers and the transfer was not
	// approved, this will contain details of the cancellation.
	Cancellation *CheckTransferCancellation `json:"cancellation"`
	// The check number printed on the check.
	CheckNumber string `json:"check_number"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was created.
	CreatedAt time.Time `json:"created_at"`
	// What object created the transfer, either via the API or the dashboard.
	CreatedBy *CheckTransferCreatedBy `json:"created_by"`
	// The [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) code for the check's
	// currency.
	Currency CheckTransferCurrency `json:"currency"`
	// Whether Increase will print and mail the check or if you will do it
	// yourself.
	FulfillmentMethod CheckTransferFulfillmentMethod `json:"fulfillment_method"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// If the check has been mailed by Increase, this will contain details of the
	// shipment.
	Mailing *CheckTransferMailing `json:"mailing"`
	// The ID for the pending transaction representing the transfer. A pending
	// transaction is created when the transfer
	// [requires approval](https://increase.com/documentation/transfer-approvals#transfer-approvals)
	// by someone else in your organization.
	PendingTransactionID *string `json:"pending_transaction_id"`
	// Details relating to the physical check that Increase will print and mail.
	// Will
	// be present if and only if `fulfillment_method` is equal to `physical_check`.
	PhysicalCheck *CheckTransferPhysicalCheck `json:"physical_check"`
	// The routing number printed on the check.
	RoutingNumber string `json:"routing_number"`
	// The identifier of the Account Number from which to send the transfer and
	// print
	// on the check.
	SourceAccountNumberID *string `json:"source_account_number_id"`
	// The lifecycle status of the transfer.
	Status CheckTransferStatus `json:"status"`
	// After a stop-payment is requested on the check, this will contain
	// supplemental
	// details.
	StopPaymentRequest *CheckTransferStopPaymentRequest `json:"stop_payment_request"`
	// After the transfer is submitted, this will contain supplemental details.
	Submission *CheckTransferSubmission `json:"submission"`
	// Details relating to the custom fulfillment you will perform. Will be present
	// if
	// and only if `fulfillment_method` is equal to `third_party`.
	ThirdParty *CheckTransferThirdParty `json:"third_party"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `check_transfer`.
	Type CheckTransferType `json:"type"`
	// If set, the check will be valid on or before this date. After this date, the
	// check transfer will be automatically stopped and deposits will not be
	// accepted.
	// For checks printed by Increase, this date is included on the check as its
	// expiry.
	ValidUntilDate *time.Time `json:"valid_until_date"`
}

// CheckTransferApproval if your account requires approvals for transfers and
// the transfer was approved,
// this will contain details of the approval.
type CheckTransferApproval struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the transfer was approved.
	ApprovedAt time.Time `json:"approved_at"`
	// If the Transfer was approved by a user in the dashboard, the email address
	// of
	// that user.
	ApprovedBy *string `json:"approved_by"`
}

// CheckTransferCancellation if your account requires approvals for transfers
// and the transfer was not
// approved, this will contain details of the cancellation.
type CheckTransferCancellation struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the Transfer was canceled.
	CanceledAt time.Time `json:"canceled_at"`
	// If the Transfer was canceled by a user in the dashboard, the email address
	// of
	// that user.
	CanceledBy *string `json:"canceled_by"`
}

// CheckTransferCreatedBy what object created the transfer, either via the API
// or the dashboard.
type CheckTransferCreatedBy struct {
	// The type of object that created this transfer.
	Category CheckTransferCreatedByCategory `json:"category"`
	// If present, details about the API key that created the transfer.
	APIKey *CheckTransferCreatedByAPIKey `json:"api_key"`
	// If present, details about the OAuth Application that created the transfer.
	OAuthApplication *CheckTransferCreatedByOAuthApplication `json:"oauth_application"`
	// If present, details about the User that created the transfer.
	User *CheckTransferCreatedByUser `json:"user"`
}

// CheckTransferCreatedByAPIKey if present, details about the API key that
// created the transfer.
type CheckTransferCreatedByAPIKey struct {
	// The description set for the API key when it was created.
	Description *string `json:"description"`
}

// CheckTransferCreatedByOAuthApplication if present, details about the OAuth
// Application that created the transfer.
type CheckTransferCreatedByOAuthApplication struct {
	// The name of the OAuth Application.
	Name string `json:"name"`
}

// CheckTransferCreatedByUser if present, details about the User that created
// the transfer.
type CheckTransferCreatedByUser struct {
	// The email address of the User.
	Email string `json:"email"`
}

// CheckTransferMailing if the check has been mailed by Increase, this will
// contain details of the
// shipment.
type CheckTransferMailing struct {
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the check was mailed.
	MailedAt time.Time `json:"mailed_at"`
}

// CheckTransferPhysicalCheck details relating to the physical check that
// Increase will print and mail. Will
// be present if and only if `fulfillment_method` is equal to `physical_check`.
type CheckTransferPhysicalCheck struct {
	// The ID of the file for the check attachment.
	AttachmentFileID *string `json:"attachment_file_id"`
	// The ID of the file for the check voucher image.
	CheckVoucherImageFileID *string `json:"check_voucher_image_file_id"`
	// Details for where Increase will mail the check.
	MailingAddress CheckTransferPhysicalCheckMailingAddress `json:"mailing_address"`
	// The descriptor that will be printed on the memo field on the check.
	Memo *string `json:"memo"`
	// The descriptor that will be printed on the letter included with the check.
	Note *string `json:"note"`
	// The payer of the check. This will be printed on the top-left portion of the
	// check and defaults to the return address if unspecified.
	Payer []CheckTransferPhysicalCheckPayer `json:"payer"`
	// The name that will be printed on the check.
	RecipientName string `json:"recipient_name"`
	// The return address to be printed on the check.
	ReturnAddress *CheckTransferPhysicalCheckReturnAddress `json:"return_address"`
	// A custom name printed above the Increase-managed return address.
	ReturnAddressName *string `json:"return_address_name"`
	// The shipping method for the check.
	ShippingMethod CheckTransferPhysicalCheckShippingMethod `json:"shipping_method"`
	// The signature that will appear on the check.
	Signature CheckTransferPhysicalCheckSignature `json:"signature"`
	// Tracking updates relating to the physical check's delivery.
	TrackingUpdates []CheckTransferPhysicalCheckTrackingUpdate `json:"tracking_updates"`
}

// CheckTransferPhysicalCheckMailingAddress details for where Increase will
// mail the check.
type CheckTransferPhysicalCheckMailingAddress struct {
	// The city of the check's destination.
	City *string `json:"city"`
	// The street address of the check's destination.
	Line1 *string `json:"line1"`
	// The second line of the address of the check's destination.
	Line2 *string `json:"line2"`
	// The name component of the check's mailing address.
	Name *string `json:"name"`
	// The phone number to be used in case of delivery issues at the check's
	// mailing
	// address. Only used for FedEx overnight shipping.
	Phone *string `json:"phone"`
	// The postal code of the check's destination.
	PostalCode *string `json:"postal_code"`
	// The state of the check's destination.
	State *string `json:"state"`
}

// CheckTransferPhysicalCheckPayer models an Increase API object.
type CheckTransferPhysicalCheckPayer struct {
	// The contents of the line.
	Contents string `json:"contents"`
}

// CheckTransferPhysicalCheckReturnAddress the return address to be printed on
// the check.
type CheckTransferPhysicalCheckReturnAddress struct {
	// The city of the check's destination.
	City *string `json:"city"`
	// The street address of the check's destination.
	Line1 *string `json:"line1"`
	// The second line of the address of the check's destination.
	Line2 *string `json:"line2"`
	// The name component of the check's return address.
	Name *string `json:"name"`
	// The shipper's phone number to be used in case of delivery issues. Only used
	// for
	// FedEx overnight shipping.
	Phone *string `json:"phone"`
	// The postal code of the check's destination.
	PostalCode *string `json:"postal_code"`
	// The state of the check's destination.
	State *string `json:"state"`
}

// CheckTransferPhysicalCheckSignature the signature that will appear on the
// check.
type CheckTransferPhysicalCheckSignature struct {
	// The ID of a File containing a PNG of the signature.
	ImageFileID *string `json:"image_file_id"`
	// The text that will appear as the signature on the check in cursive font.
	Text *string `json:"text"`
}

// CheckTransferPhysicalCheckTrackingUpdate models an Increase API object.
type CheckTransferPhysicalCheckTrackingUpdate struct {
	// The type of tracking event.
	Category CheckTransferPhysicalCheckTrackingUpdatesCategory `json:"category"`
	// The ISO 3166-1 alpha-2 country code for the country where the event took
	// place.
	Country string `json:"country"`
	// The [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601) date and time at
	// which
	// the tracking event took place.
	CreatedAt time.Time `json:"created_at"`
	// The postal code where the event took place.
	PostalCode string `json:"postal_code"`
}

// CheckTransferStopPaymentRequest after a stop-payment is requested on the
// check, this will contain supplemental
// details.
type CheckTransferStopPaymentRequest struct {
	// The reason why this transfer was stopped.
	Reason CheckTransferStopPaymentRequestReason `json:"reason"`
	// The time the stop-payment was requested.
	RequestedAt time.Time `json:"requested_at"`
	// The ID of the check transfer that was stopped.
	TransferID string `json:"transfer_id"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `check_transfer_stop_payment_request`.
	Type CheckTransferStopPaymentRequestType `json:"type"`
}

// CheckTransferSubmission after the transfer is submitted, this will contain
// supplemental details.
type CheckTransferSubmission struct {
	// The ID of the file corresponding to an image of the check that was mailed,
	// if
	// available.
	PreviewFileID *string `json:"preview_file_id"`
	// The address we submitted to the printer. This is what is physically printed
	// on
	// the check.
	SubmittedAddress CheckTransferSubmissionSubmittedAddress `json:"submitted_address"`
	// When this check was submitted to our check printer.
	SubmittedAt time.Time `json:"submitted_at"`
	// The tracking number for the check shipment.
	TrackingNumber *string `json:"tracking_number"`
}

// CheckTransferSubmissionSubmittedAddress the address we submitted to the
// printer. This is what is physically printed on
// the check.
type CheckTransferSubmissionSubmittedAddress struct {
	// The submitted address city.
	City string `json:"city"`
	// The submitted address line 1.
	Line1 string `json:"line1"`
	// The submitted address line 2.
	Line2 *string `json:"line2"`
	// The submitted recipient name.
	RecipientName string `json:"recipient_name"`
	// The submitted address state.
	State string `json:"state"`
	// The submitted address zip.
	Zip string `json:"zip"`
}

// CheckTransferThirdParty details relating to the custom fulfillment you will
// perform. Will be present if
// and only if `fulfillment_method` is equal to `third_party`.
type CheckTransferThirdParty struct {
	// The name that you will print on the check.
	RecipientName *string `json:"recipient_name"`
}

// CheckTransferCreateParams models an Increase API object.
type CheckTransferCreateParams struct {
	// The identifier for the account that will send the transfer.
	AccountID string `json:"account_id"`
	// The transfer amount in USD cents.
	Amount int64 `json:"amount"`
	// Whether Increase will print and mail the check or if you will do it
	// yourself.
	FulfillmentMethod CheckTransferCreateParamsFulfillmentMethod `json:"fulfillment_method"`
	// The identifier of the Account Number from which to send the transfer and
	// print
	// on the check.
	SourceAccountNumberID string `json:"source_account_number_id"`
	// How the account's available balance should be checked. If omitted, the
	// default
	// behavior is `balance_check: full`.
	BalanceCheck *CheckTransferCreateParamsBalanceCheck `json:"balance_check,omitempty"`
	// The check number Increase should use for the check. This should not contain
	// leading zeroes and must be unique across the `source_account_number`. If
	// this is
	// omitted, Increase will generate a check number for you.
	CheckNumber *string `json:"check_number,omitempty"`
	// Details relating to the physical check that Increase will print and mail.
	// This
	// is required if `fulfillment_method` is equal to `physical_check`. It must
	// not be
	// included if any other `fulfillment_method` is provided.
	PhysicalCheck *CheckTransferCreateParamsPhysicalCheck `json:"physical_check,omitempty"`
	// Whether the transfer requires explicit approval via the dashboard or API.
	RequireApproval *bool `json:"require_approval,omitempty"`
	// Details relating to the custom fulfillment you will perform. This is
	// required if
	// `fulfillment_method` is equal to `third_party`. It must not be included if
	// any
	// other `fulfillment_method` is provided.
	ThirdParty *CheckTransferCreateParamsThirdParty `json:"third_party,omitempty"`
	// If provided, the check will be valid on or before this date. After this
	// date,
	// the check transfer will be automatically stopped and deposits will not be
	// accepted. For checks printed by Increase, this date is included on the check
	// as
	// its expiry.
	ValidUntilDate *time.Time `json:"valid_until_date,omitempty"`
}

// CheckTransferCreateParamsPhysicalCheck details relating to the physical
// check that Increase will print and mail. This
// is required if `fulfillment_method` is equal to `physical_check`. It must
// not be
// included if any other `fulfillment_method` is provided.
type CheckTransferCreateParamsPhysicalCheck struct {
	// Details for where Increase will mail the check.
	MailingAddress CheckTransferCreateParamsPhysicalCheckMailingAddress `json:"mailing_address"`
	// The descriptor that will be printed on the memo field on the check.
	Memo string `json:"memo"`
	// The payer of the check. This will be printed on the top-left portion of the
	// check. This should be an array of up to 4 elements, each of which represents
	// a
	// line of the payer.
	Payer []CheckTransferCreateParamsPhysicalCheckPayer `json:"payer"`
	// The name that will be printed on the check in the 'To:' field.
	RecipientName string `json:"recipient_name"`
	// The ID of a File to be attached to the check. This must have
	// `purpose: check_attachment`. For details on pricing and restrictions, see
	// https://increase.com/documentation/originating-checks#printing-checks .
	AttachmentFileID *string `json:"attachment_file_id,omitempty"`
	// The ID of a File to be used as the check voucher image. This must have
	// `purpose: check_voucher_image`. For details on pricing and restrictions, see
	// https://increase.com/documentation/originating-checks#printing-checks .
	CheckVoucherImageFileID *string `json:"check_voucher_image_file_id,omitempty"`
	// The descriptor that will be printed on the letter included with the check.
	Note *string `json:"note,omitempty"`
	// The return address to be printed on the check. If omitted this will default
	// to
	// an Increase-owned address that will mark checks as delivery failed and shred
	// them.
	ReturnAddress *CheckTransferCreateParamsPhysicalCheckReturnAddress `json:"return_address,omitempty"`
	// A custom name to print above the default return address. Cannot be provided
	// together with `return_address`.
	ReturnAddressName *string `json:"return_address_name,omitempty"`
	// How to ship the check. For details on pricing, timing, and restrictions, see
	// https://increase.com/documentation/originating-checks#printing-checks .
	ShippingMethod *CheckTransferCreateParamsPhysicalCheckShippingMethod `json:"shipping_method,omitempty"`
	// The signature that will appear on the check. If not provided, the check will
	// be
	// printed with 'No Signature Required'. At most one of `text` and
	// `image_file_id`
	// may be provided.
	Signature *CheckTransferCreateParamsPhysicalCheckSignature `json:"signature,omitempty"`
}

// CheckTransferCreateParamsPhysicalCheckMailingAddress details for where
// Increase will mail the check.
type CheckTransferCreateParamsPhysicalCheckMailingAddress struct {
	// The city component of the check's destination address.
	City string `json:"city"`
	// The first line of the address component of the check's destination address.
	Line1 string `json:"line1"`
	// The postal code component of the check's destination address.
	PostalCode string `json:"postal_code"`
	// The US state component of the check's destination address.
	State string `json:"state"`
	// The second line of the address component of the check's destination address.
	Line2 *string `json:"line2,omitempty"`
	// The name component of the check's destination address. Defaults to the
	// provided
	// `recipient_name` parameter if `name` is not provided.
	Name *string `json:"name,omitempty"`
	// The phone number to associate with the check's destination address. The
	// phone
	// number is only used when `shipping_method` is `fedex_overnight` and will be
	// supplied to FedEx to be used in case of delivery issues.
	Phone *string `json:"phone,omitempty"`
}

// CheckTransferCreateParamsPhysicalCheckPayer models an Increase API object.
type CheckTransferCreateParamsPhysicalCheckPayer struct {
	// The contents of the line.
	Contents string `json:"contents"`
}

// CheckTransferCreateParamsPhysicalCheckReturnAddress the return address to be
// printed on the check. If omitted this will default to
// an Increase-owned address that will mark checks as delivery failed and shred
// them.
type CheckTransferCreateParamsPhysicalCheckReturnAddress struct {
	// The city of the return address.
	City string `json:"city"`
	// The first line of the return address.
	Line1 string `json:"line1"`
	// The name of the return address.
	Name string `json:"name"`
	// The postal code of the return address.
	PostalCode string `json:"postal_code"`
	// The US state of the return address.
	State string `json:"state"`
	// The second line of the return address.
	Line2 *string `json:"line2,omitempty"`
	// The phone number to associate with the shipper. The phone number is only
	// used
	// when `shipping_method` is `fedex_overnight` and will be supplied to FedEx to
	// be
	// used in case of delivery issues.
	Phone *string `json:"phone,omitempty"`
}

// CheckTransferCreateParamsPhysicalCheckSignature the signature that will
// appear on the check. If not provided, the check will be
// printed with 'No Signature Required'. At most one of `text` and
// `image_file_id`
// may be provided.
type CheckTransferCreateParamsPhysicalCheckSignature struct {
	// The ID of a File containing a PNG of the signature. This must have
	// `purpose: check_signature` and be a 1320x120 pixel PNG.
	ImageFileID *string `json:"image_file_id,omitempty"`
	// The text that will appear as the signature on the check in cursive font.
	Text *string `json:"text,omitempty"`
}

// CheckTransferCreateParamsThirdParty details relating to the custom
// fulfillment you will perform. This is required if
// `fulfillment_method` is equal to `third_party`. It must not be included if
// any
// other `fulfillment_method` is provided.
type CheckTransferCreateParamsThirdParty struct {
	// The pay-to name you will print on the check. If provided, this is used for
	// [Positive Pay](/documentation/positive-pay). If this is omitted, Increase
	// will
	// be unable to validate the payer name when the check is deposited.
	RecipientName *string `json:"recipient_name,omitempty"`
}

// CheckTransferListParams models an Increase API object.
type CheckTransferListParams struct {
	// Filter Check Transfers to those that originated from the specified Account.
	AccountID *string                           `json:"account_id,omitempty"`
	CreatedAt *CheckTransferListParamsCreatedAt `json:"created_at,omitempty"`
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
	Limit  *int64                         `json:"limit,omitempty"`
	Status *CheckTransferListParamsStatus `json:"status,omitempty"`
}

// CheckTransferListParamsCreatedAt models an Increase API object.
type CheckTransferListParamsCreatedAt struct {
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

// CheckTransferListParamsStatus models an Increase API object.
type CheckTransferListParamsStatus struct {
	// Filter Check Transfers to those that have the specified status. For GET
	// requests, this should be encoded as a comma-delimited string, such as
	// `?in=one,two,three`.
	In []CheckTransferListParamsStatusIn `json:"in,omitempty"`
}

// CheckTransferStopPaymentParams models an Increase API object.
type CheckTransferStopPaymentParams struct {
	// The reason why this transfer should be stopped.
	Reason *CheckTransferStopPaymentParamsReason `json:"reason,omitempty"`
}

// CheckTransferBalanceCheck how the account's available balance should be
// checked.
type CheckTransferBalanceCheck string

const (
	CheckTransferBalanceCheckFull CheckTransferBalanceCheck = "full"
	CheckTransferBalanceCheckNone CheckTransferBalanceCheck = "none"
)

// IsKnown reports whether CheckTransferBalanceCheck is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckTransferBalanceCheck) IsKnown() bool {
	switch r {
	case CheckTransferBalanceCheckFull, CheckTransferBalanceCheckNone:
		return true
	}
	return false
}

// CheckTransferCreatedByCategory the type of object that created this
// transfer.
type CheckTransferCreatedByCategory string

const (
	CheckTransferCreatedByCategoryAPIKey           CheckTransferCreatedByCategory = "api_key"
	CheckTransferCreatedByCategoryOAuthApplication CheckTransferCreatedByCategory = "oauth_application"
	CheckTransferCreatedByCategoryUser             CheckTransferCreatedByCategory = "user"
)

// IsKnown reports whether CheckTransferCreatedByCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckTransferCreatedByCategory) IsKnown() bool {
	switch r {
	case CheckTransferCreatedByCategoryAPIKey, CheckTransferCreatedByCategoryOAuthApplication, CheckTransferCreatedByCategoryUser:
		return true
	}
	return false
}

// CheckTransferCurrency the [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217)
// code for the check's
// currency.
type CheckTransferCurrency string

const (
	CheckTransferCurrencyUsd CheckTransferCurrency = "USD"
)

// IsKnown reports whether CheckTransferCurrency is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckTransferCurrency) IsKnown() bool {
	return r == CheckTransferCurrencyUsd
}

// CheckTransferFulfillmentMethod whether Increase will print and mail the
// check or if you will do it yourself.
type CheckTransferFulfillmentMethod string

const (
	CheckTransferFulfillmentMethodPhysicalCheck CheckTransferFulfillmentMethod = "physical_check"
	CheckTransferFulfillmentMethodThirdParty    CheckTransferFulfillmentMethod = "third_party"
)

// IsKnown reports whether CheckTransferFulfillmentMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckTransferFulfillmentMethod) IsKnown() bool {
	switch r {
	case CheckTransferFulfillmentMethodPhysicalCheck, CheckTransferFulfillmentMethodThirdParty:
		return true
	}
	return false
}

// CheckTransferPhysicalCheckShippingMethod the shipping method for the check.
type CheckTransferPhysicalCheckShippingMethod string

const (
	CheckTransferPhysicalCheckShippingMethodUspsFirstClass CheckTransferPhysicalCheckShippingMethod = "usps_first_class"
	CheckTransferPhysicalCheckShippingMethodFedexOvernight CheckTransferPhysicalCheckShippingMethod = "fedex_overnight"
)

// IsKnown reports whether CheckTransferPhysicalCheckShippingMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckTransferPhysicalCheckShippingMethod) IsKnown() bool {
	switch r {
	case CheckTransferPhysicalCheckShippingMethodUspsFirstClass, CheckTransferPhysicalCheckShippingMethodFedexOvernight:
		return true
	}
	return false
}

// CheckTransferPhysicalCheckTrackingUpdatesCategory the type of tracking
// event.
type CheckTransferPhysicalCheckTrackingUpdatesCategory string

const (
	CheckTransferPhysicalCheckTrackingUpdatesCategoryInTransit            CheckTransferPhysicalCheckTrackingUpdatesCategory = "in_transit"
	CheckTransferPhysicalCheckTrackingUpdatesCategoryProcessedForDelivery CheckTransferPhysicalCheckTrackingUpdatesCategory = "processed_for_delivery"
	CheckTransferPhysicalCheckTrackingUpdatesCategoryDelivered            CheckTransferPhysicalCheckTrackingUpdatesCategory = "delivered"
	CheckTransferPhysicalCheckTrackingUpdatesCategoryDeliveryIssue        CheckTransferPhysicalCheckTrackingUpdatesCategory = "delivery_issue"
	CheckTransferPhysicalCheckTrackingUpdatesCategoryReturningToSender    CheckTransferPhysicalCheckTrackingUpdatesCategory = "returning_to_sender"
	CheckTransferPhysicalCheckTrackingUpdatesCategoryReturnedToSender     CheckTransferPhysicalCheckTrackingUpdatesCategory = "returned_to_sender"
)

// IsKnown reports whether CheckTransferPhysicalCheckTrackingUpdatesCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckTransferPhysicalCheckTrackingUpdatesCategory) IsKnown() bool {
	switch r {
	case CheckTransferPhysicalCheckTrackingUpdatesCategoryInTransit, CheckTransferPhysicalCheckTrackingUpdatesCategoryProcessedForDelivery, CheckTransferPhysicalCheckTrackingUpdatesCategoryDelivered, CheckTransferPhysicalCheckTrackingUpdatesCategoryDeliveryIssue, CheckTransferPhysicalCheckTrackingUpdatesCategoryReturningToSender, CheckTransferPhysicalCheckTrackingUpdatesCategoryReturnedToSender:
		return true
	}
	return false
}

// CheckTransferStatus the lifecycle status of the transfer.
type CheckTransferStatus string

const (
	CheckTransferStatusPendingApproval   CheckTransferStatus = "pending_approval"
	CheckTransferStatusCanceled          CheckTransferStatus = "canceled"
	CheckTransferStatusPendingSubmission CheckTransferStatus = "pending_submission"
	CheckTransferStatusPendingReviewing  CheckTransferStatus = "pending_reviewing"
	CheckTransferStatusRequiresAttention CheckTransferStatus = "requires_attention"
	CheckTransferStatusRejected          CheckTransferStatus = "rejected"
	CheckTransferStatusPendingMailing    CheckTransferStatus = "pending_mailing"
	CheckTransferStatusMailed            CheckTransferStatus = "mailed"
	CheckTransferStatusDeposited         CheckTransferStatus = "deposited"
	CheckTransferStatusStopped           CheckTransferStatus = "stopped"
	CheckTransferStatusReturned          CheckTransferStatus = "returned"
)

// IsKnown reports whether CheckTransferStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckTransferStatus) IsKnown() bool {
	switch r {
	case CheckTransferStatusPendingApproval, CheckTransferStatusCanceled, CheckTransferStatusPendingSubmission, CheckTransferStatusPendingReviewing, CheckTransferStatusRequiresAttention, CheckTransferStatusRejected, CheckTransferStatusPendingMailing, CheckTransferStatusMailed, CheckTransferStatusDeposited, CheckTransferStatusStopped, CheckTransferStatusReturned:
		return true
	}
	return false
}

// CheckTransferStopPaymentRequestReason the reason why this transfer was
// stopped.
type CheckTransferStopPaymentRequestReason string

const (
	CheckTransferStopPaymentRequestReasonMailDeliveryFailed   CheckTransferStopPaymentRequestReason = "mail_delivery_failed"
	CheckTransferStopPaymentRequestReasonRejectedByIncrease   CheckTransferStopPaymentRequestReason = "rejected_by_increase"
	CheckTransferStopPaymentRequestReasonNotAuthorized        CheckTransferStopPaymentRequestReason = "not_authorized"
	CheckTransferStopPaymentRequestReasonValidUntilDatePassed CheckTransferStopPaymentRequestReason = "valid_until_date_passed"
	CheckTransferStopPaymentRequestReasonUnknown              CheckTransferStopPaymentRequestReason = "unknown"
)

// IsKnown reports whether CheckTransferStopPaymentRequestReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckTransferStopPaymentRequestReason) IsKnown() bool {
	switch r {
	case CheckTransferStopPaymentRequestReasonMailDeliveryFailed, CheckTransferStopPaymentRequestReasonRejectedByIncrease, CheckTransferStopPaymentRequestReasonNotAuthorized, CheckTransferStopPaymentRequestReasonValidUntilDatePassed, CheckTransferStopPaymentRequestReasonUnknown:
		return true
	}
	return false
}

// CheckTransferStopPaymentRequestType A constant representing the object's
// type. For this resource it will always be
// `check_transfer_stop_payment_request`.
type CheckTransferStopPaymentRequestType string

const (
	CheckTransferStopPaymentRequestTypeCheckTransferStopPaymentRequest CheckTransferStopPaymentRequestType = "check_transfer_stop_payment_request"
)

// IsKnown reports whether CheckTransferStopPaymentRequestType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckTransferStopPaymentRequestType) IsKnown() bool {
	return r == CheckTransferStopPaymentRequestTypeCheckTransferStopPaymentRequest
}

// CheckTransferType A constant representing the object's type. For this
// resource it will always be
// `check_transfer`.
type CheckTransferType string

const (
	CheckTransferTypeCheckTransfer CheckTransferType = "check_transfer"
)

// IsKnown reports whether CheckTransferType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckTransferType) IsKnown() bool {
	return r == CheckTransferTypeCheckTransfer
}

// CheckTransferCreateParamsFulfillmentMethod whether Increase will print and
// mail the check or if you will do it yourself.
type CheckTransferCreateParamsFulfillmentMethod string

const (
	CheckTransferCreateParamsFulfillmentMethodPhysicalCheck CheckTransferCreateParamsFulfillmentMethod = "physical_check"
	CheckTransferCreateParamsFulfillmentMethodThirdParty    CheckTransferCreateParamsFulfillmentMethod = "third_party"
)

// IsKnown reports whether CheckTransferCreateParamsFulfillmentMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckTransferCreateParamsFulfillmentMethod) IsKnown() bool {
	switch r {
	case CheckTransferCreateParamsFulfillmentMethodPhysicalCheck, CheckTransferCreateParamsFulfillmentMethodThirdParty:
		return true
	}
	return false
}

// CheckTransferCreateParamsBalanceCheck how the account's available balance
// should be checked. If omitted, the default
// behavior is `balance_check: full`.
type CheckTransferCreateParamsBalanceCheck string

const (
	CheckTransferCreateParamsBalanceCheckFull CheckTransferCreateParamsBalanceCheck = "full"
	CheckTransferCreateParamsBalanceCheckNone CheckTransferCreateParamsBalanceCheck = "none"
)

// IsKnown reports whether CheckTransferCreateParamsBalanceCheck is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckTransferCreateParamsBalanceCheck) IsKnown() bool {
	switch r {
	case CheckTransferCreateParamsBalanceCheckFull, CheckTransferCreateParamsBalanceCheckNone:
		return true
	}
	return false
}

// CheckTransferCreateParamsPhysicalCheckShippingMethod how to ship the check.
// For details on pricing, timing, and restrictions, see
// https://increase.com/documentation/originating-checks#printing-checks .
type CheckTransferCreateParamsPhysicalCheckShippingMethod string

const (
	CheckTransferCreateParamsPhysicalCheckShippingMethodUspsFirstClass CheckTransferCreateParamsPhysicalCheckShippingMethod = "usps_first_class"
	CheckTransferCreateParamsPhysicalCheckShippingMethodFedexOvernight CheckTransferCreateParamsPhysicalCheckShippingMethod = "fedex_overnight"
)

// IsKnown reports whether CheckTransferCreateParamsPhysicalCheckShippingMethod is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckTransferCreateParamsPhysicalCheckShippingMethod) IsKnown() bool {
	switch r {
	case CheckTransferCreateParamsPhysicalCheckShippingMethodUspsFirstClass, CheckTransferCreateParamsPhysicalCheckShippingMethodFedexOvernight:
		return true
	}
	return false
}

// CheckTransferListParamsStatusIn models an Increase API object.
type CheckTransferListParamsStatusIn string

const (
	CheckTransferListParamsStatusInPendingApproval   CheckTransferListParamsStatusIn = "pending_approval"
	CheckTransferListParamsStatusInCanceled          CheckTransferListParamsStatusIn = "canceled"
	CheckTransferListParamsStatusInPendingSubmission CheckTransferListParamsStatusIn = "pending_submission"
	CheckTransferListParamsStatusInPendingReviewing  CheckTransferListParamsStatusIn = "pending_reviewing"
	CheckTransferListParamsStatusInRequiresAttention CheckTransferListParamsStatusIn = "requires_attention"
	CheckTransferListParamsStatusInRejected          CheckTransferListParamsStatusIn = "rejected"
	CheckTransferListParamsStatusInPendingMailing    CheckTransferListParamsStatusIn = "pending_mailing"
	CheckTransferListParamsStatusInMailed            CheckTransferListParamsStatusIn = "mailed"
	CheckTransferListParamsStatusInDeposited         CheckTransferListParamsStatusIn = "deposited"
	CheckTransferListParamsStatusInStopped           CheckTransferListParamsStatusIn = "stopped"
	CheckTransferListParamsStatusInReturned          CheckTransferListParamsStatusIn = "returned"
)

// IsKnown reports whether CheckTransferListParamsStatusIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckTransferListParamsStatusIn) IsKnown() bool {
	switch r {
	case CheckTransferListParamsStatusInPendingApproval, CheckTransferListParamsStatusInCanceled, CheckTransferListParamsStatusInPendingSubmission, CheckTransferListParamsStatusInPendingReviewing, CheckTransferListParamsStatusInRequiresAttention, CheckTransferListParamsStatusInRejected, CheckTransferListParamsStatusInPendingMailing, CheckTransferListParamsStatusInMailed, CheckTransferListParamsStatusInDeposited, CheckTransferListParamsStatusInStopped, CheckTransferListParamsStatusInReturned:
		return true
	}
	return false
}

// CheckTransferStopPaymentParamsReason the reason why this transfer should be
// stopped.
type CheckTransferStopPaymentParamsReason string

const (
	CheckTransferStopPaymentParamsReasonMailDeliveryFailed   CheckTransferStopPaymentParamsReason = "mail_delivery_failed"
	CheckTransferStopPaymentParamsReasonNotAuthorized        CheckTransferStopPaymentParamsReason = "not_authorized"
	CheckTransferStopPaymentParamsReasonValidUntilDatePassed CheckTransferStopPaymentParamsReason = "valid_until_date_passed"
	CheckTransferStopPaymentParamsReasonUnknown              CheckTransferStopPaymentParamsReason = "unknown"
)

// IsKnown reports whether CheckTransferStopPaymentParamsReason is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r CheckTransferStopPaymentParamsReason) IsKnown() bool {
	switch r {
	case CheckTransferStopPaymentParamsReasonMailDeliveryFailed, CheckTransferStopPaymentParamsReasonNotAuthorized, CheckTransferStopPaymentParamsReasonValidUntilDatePassed, CheckTransferStopPaymentParamsReasonUnknown:
		return true
	}
	return false
}
