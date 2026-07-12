// This file models Increase API resources and requests for the
// EventSubscriptionService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// EventSubscription webhooks are event notifications we send to you by HTTPS
// POST requests. Event
// Subscriptions are how you configure your application to listen for them. You
// can
// create an Event Subscription through your
// [developer dashboard](https://dashboard.increase.com/developers/webhooks) or
// the
// API. For more information, see our
// [webhooks guide](https://increase.com/documentation/webhooks).
type EventSubscription struct {
	// The event subscription identifier.
	ID string `json:"id"`
	// The time the event subscription was created.
	CreatedAt time.Time `json:"created_at"`
	// The idempotency key you chose for this object. This value is unique across
	// Increase and is used to ensure that a request is only processed once. Learn
	// more
	// about [idempotency](https://increase.com/documentation/idempotency-keys).
	IdempotencyKey *string `json:"idempotency_key"`
	// If specified, this subscription will only receive webhooks for Events
	// associated
	// with this OAuth Connection.
	OAuthConnectionID *string `json:"oauth_connection_id"`
	// If specified, this subscription will only receive webhooks for Events with
	// the
	// specified `category`.
	SelectedEventCategories []EventSubscriptionSelectedEventCategory `json:"selected_event_categories"`
	// This indicates if we'll send notifications to this subscription.
	Status EventSubscriptionStatus `json:"status"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `event_subscription`.
	Type EventSubscriptionType `json:"type"`
	// The webhook url where we'll send notifications.
	URL string `json:"url"`
}

// EventSubscriptionSelectedEventCategory models an Increase API object.
type EventSubscriptionSelectedEventCategory struct {
	// The category of the Event.
	EventCategory *EventSubscriptionSelectedEventCategoriesEventCategory `json:"event_category"`
}

// EventSubscriptionCreateParams models an Increase API object.
type EventSubscriptionCreateParams struct {
	// The URL you'd like us to send webhooks to.
	URL string `json:"url"`
	// If specified, this subscription will only receive webhooks for Events
	// associated
	// with the specified OAuth Connection.
	OAuthConnectionID *string `json:"oauth_connection_id,omitempty"`
	// If specified, this subscription will only receive webhooks for Events with
	// the
	// specified `category`. If specifying a Real-Time Decision event category,
	// only
	// one Event Category can be specified for the Event Subscription.
	SelectedEventCategories []EventSubscriptionCreateParamsSelectedEventCategory `json:"selected_event_categories,omitempty"`
	// The key that will be used to sign webhooks. If no value is passed, a random
	// string will be used as default.
	SharedSecret *string `json:"shared_secret,omitempty"`
	// The status of the event subscription. Defaults to `active` if not specified.
	Status *EventSubscriptionCreateParamsStatus `json:"status,omitempty"`
}

// EventSubscriptionCreateParamsSelectedEventCategory models an Increase API
// object.
type EventSubscriptionCreateParamsSelectedEventCategory struct {
	// The category of the Event to subscribe to.
	EventCategory EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory `json:"event_category"`
}

// EventSubscriptionUpdateParams models an Increase API object.
type EventSubscriptionUpdateParams struct {
	// The status to update the Event Subscription with.
	Status *EventSubscriptionUpdateParamsStatus `json:"status,omitempty"`
}

// EventSubscriptionListParams models an Increase API object.
type EventSubscriptionListParams struct {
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
	Limit *int64 `json:"limit,omitempty"`
}

// EventSubscriptionSelectedEventCategoriesEventCategory the category of the
// Event.
type EventSubscriptionSelectedEventCategoriesEventCategory string

const (
	EventSubscriptionSelectedEventCategoriesEventCategoryAccountCreated                                       EventSubscriptionSelectedEventCategoriesEventCategory = "account.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryAccountUpdated                                       EventSubscriptionSelectedEventCategoriesEventCategory = "account.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryAccountNumberCreated                                 EventSubscriptionSelectedEventCategoriesEventCategory = "account_number.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryAccountNumberUpdated                                 EventSubscriptionSelectedEventCategoriesEventCategory = "account_number.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryAccountStatementCreated                              EventSubscriptionSelectedEventCategoriesEventCategory = "account_statement.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryAccountTransferCreated                               EventSubscriptionSelectedEventCategoriesEventCategory = "account_transfer.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryAccountTransferUpdated                               EventSubscriptionSelectedEventCategoriesEventCategory = "account_transfer.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryACHPrenotificationCreated                            EventSubscriptionSelectedEventCategoriesEventCategory = "ach_prenotification.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryACHPrenotificationUpdated                            EventSubscriptionSelectedEventCategoriesEventCategory = "ach_prenotification.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryACHTransferCreated                                   EventSubscriptionSelectedEventCategoriesEventCategory = "ach_transfer.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryACHTransferUpdated                                   EventSubscriptionSelectedEventCategoriesEventCategory = "ach_transfer.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryBlockchainAddressCreated                             EventSubscriptionSelectedEventCategoriesEventCategory = "blockchain_address.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryBlockchainAddressUpdated                             EventSubscriptionSelectedEventCategoriesEventCategory = "blockchain_address.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryBlockchainOfframpTransferCreated                     EventSubscriptionSelectedEventCategoriesEventCategory = "blockchain_offramp_transfer.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryBlockchainOfframpTransferUpdated                     EventSubscriptionSelectedEventCategoriesEventCategory = "blockchain_offramp_transfer.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryBlockchainOnrampTransferCreated                      EventSubscriptionSelectedEventCategoriesEventCategory = "blockchain_onramp_transfer.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryBlockchainOnrampTransferUpdated                      EventSubscriptionSelectedEventCategoriesEventCategory = "blockchain_onramp_transfer.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryBookkeepingAccountCreated                            EventSubscriptionSelectedEventCategoriesEventCategory = "bookkeeping_account.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryBookkeepingAccountUpdated                            EventSubscriptionSelectedEventCategoriesEventCategory = "bookkeeping_account.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryBookkeepingEntrySetUpdated                           EventSubscriptionSelectedEventCategoriesEventCategory = "bookkeeping_entry_set.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryCardCreated                                          EventSubscriptionSelectedEventCategoriesEventCategory = "card.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryCardUpdated                                          EventSubscriptionSelectedEventCategoriesEventCategory = "card.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryCardPaymentCreated                                   EventSubscriptionSelectedEventCategoriesEventCategory = "card_payment.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryCardPaymentUpdated                                   EventSubscriptionSelectedEventCategoriesEventCategory = "card_payment.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryCardPurchaseSupplementCreated                        EventSubscriptionSelectedEventCategoriesEventCategory = "card_purchase_supplement.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryCardProfileCreated                                   EventSubscriptionSelectedEventCategoriesEventCategory = "card_profile.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryCardProfileUpdated                                   EventSubscriptionSelectedEventCategoriesEventCategory = "card_profile.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryCardDisputeCreated                                   EventSubscriptionSelectedEventCategoriesEventCategory = "card_dispute.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryCardDisputeUpdated                                   EventSubscriptionSelectedEventCategoriesEventCategory = "card_dispute.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryCheckDepositCreated                                  EventSubscriptionSelectedEventCategoriesEventCategory = "check_deposit.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryCheckDepositUpdated                                  EventSubscriptionSelectedEventCategoriesEventCategory = "check_deposit.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryCheckTransferCreated                                 EventSubscriptionSelectedEventCategoriesEventCategory = "check_transfer.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryCheckTransferUpdated                                 EventSubscriptionSelectedEventCategoriesEventCategory = "check_transfer.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryDeclinedTransactionCreated                           EventSubscriptionSelectedEventCategoriesEventCategory = "declined_transaction.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryDigitalCardProfileCreated                            EventSubscriptionSelectedEventCategoriesEventCategory = "digital_card_profile.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryDigitalCardProfileUpdated                            EventSubscriptionSelectedEventCategoriesEventCategory = "digital_card_profile.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryDigitalWalletTokenCreated                            EventSubscriptionSelectedEventCategoriesEventCategory = "digital_wallet_token.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryDigitalWalletTokenUpdated                            EventSubscriptionSelectedEventCategoriesEventCategory = "digital_wallet_token.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryEntityCreated                                        EventSubscriptionSelectedEventCategoriesEventCategory = "entity.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryEntityUpdated                                        EventSubscriptionSelectedEventCategoriesEventCategory = "entity.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryEventSubscriptionCreated                             EventSubscriptionSelectedEventCategoriesEventCategory = "event_subscription.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryEventSubscriptionUpdated                             EventSubscriptionSelectedEventCategoriesEventCategory = "event_subscription.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryExportCreated                                        EventSubscriptionSelectedEventCategoriesEventCategory = "export.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryExportUpdated                                        EventSubscriptionSelectedEventCategoriesEventCategory = "export.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryExternalAccountCreated                               EventSubscriptionSelectedEventCategoriesEventCategory = "external_account.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryExternalAccountUpdated                               EventSubscriptionSelectedEventCategoriesEventCategory = "external_account.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryFednowTransferCreated                                EventSubscriptionSelectedEventCategoriesEventCategory = "fednow_transfer.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryFednowTransferUpdated                                EventSubscriptionSelectedEventCategoriesEventCategory = "fednow_transfer.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryFileCreated                                          EventSubscriptionSelectedEventCategoriesEventCategory = "file.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryGroupUpdated                                         EventSubscriptionSelectedEventCategoriesEventCategory = "group.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryGroupHeartbeat                                       EventSubscriptionSelectedEventCategoriesEventCategory = "group.heartbeat"
	EventSubscriptionSelectedEventCategoriesEventCategoryInboundACHTransferCreated                            EventSubscriptionSelectedEventCategoriesEventCategory = "inbound_ach_transfer.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryInboundACHTransferUpdated                            EventSubscriptionSelectedEventCategoriesEventCategory = "inbound_ach_transfer.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryInboundACHTransferReturnCreated                      EventSubscriptionSelectedEventCategoriesEventCategory = "inbound_ach_transfer_return.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryInboundACHTransferReturnUpdated                      EventSubscriptionSelectedEventCategoriesEventCategory = "inbound_ach_transfer_return.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryInboundCheckDepositCreated                           EventSubscriptionSelectedEventCategoriesEventCategory = "inbound_check_deposit.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryInboundCheckDepositUpdated                           EventSubscriptionSelectedEventCategoriesEventCategory = "inbound_check_deposit.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryInboundFednowTransferCreated                         EventSubscriptionSelectedEventCategoriesEventCategory = "inbound_fednow_transfer.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryInboundFednowTransferUpdated                         EventSubscriptionSelectedEventCategoriesEventCategory = "inbound_fednow_transfer.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryInboundMailItemCreated                               EventSubscriptionSelectedEventCategoriesEventCategory = "inbound_mail_item.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryInboundMailItemUpdated                               EventSubscriptionSelectedEventCategoriesEventCategory = "inbound_mail_item.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryInboundRealTimePaymentsTransferCreated               EventSubscriptionSelectedEventCategoriesEventCategory = "inbound_real_time_payments_transfer.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryInboundRealTimePaymentsTransferUpdated               EventSubscriptionSelectedEventCategoriesEventCategory = "inbound_real_time_payments_transfer.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryInboundWireDrawdownRequestCreated                    EventSubscriptionSelectedEventCategoriesEventCategory = "inbound_wire_drawdown_request.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryInboundWireTransferCreated                           EventSubscriptionSelectedEventCategoriesEventCategory = "inbound_wire_transfer.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryInboundWireTransferUpdated                           EventSubscriptionSelectedEventCategoriesEventCategory = "inbound_wire_transfer.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryIntrafiAccountEnrollmentCreated                      EventSubscriptionSelectedEventCategoriesEventCategory = "intrafi_account_enrollment.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryIntrafiAccountEnrollmentUpdated                      EventSubscriptionSelectedEventCategoriesEventCategory = "intrafi_account_enrollment.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryIntrafiExclusionCreated                              EventSubscriptionSelectedEventCategoriesEventCategory = "intrafi_exclusion.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryIntrafiExclusionUpdated                              EventSubscriptionSelectedEventCategoriesEventCategory = "intrafi_exclusion.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryLoanApplicationCreated                               EventSubscriptionSelectedEventCategoriesEventCategory = "loan_application.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryLoanApplicationUpdated                               EventSubscriptionSelectedEventCategoriesEventCategory = "loan_application.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryLoanDistributionCreated                              EventSubscriptionSelectedEventCategoriesEventCategory = "loan_distribution.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryLoanOfferCreated                                     EventSubscriptionSelectedEventCategoriesEventCategory = "loan_offer.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryLoanOfferUpdated                                     EventSubscriptionSelectedEventCategoriesEventCategory = "loan_offer.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryLoanPurchaseCreated                                  EventSubscriptionSelectedEventCategoriesEventCategory = "loan_purchase.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryLockboxCreated                                       EventSubscriptionSelectedEventCategoriesEventCategory = "lockbox.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryLockboxUpdated                                       EventSubscriptionSelectedEventCategoriesEventCategory = "lockbox.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryOAuthConnectionCreated                               EventSubscriptionSelectedEventCategoriesEventCategory = "oauth_connection.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryOAuthConnectionDeactivated                           EventSubscriptionSelectedEventCategoriesEventCategory = "oauth_connection.deactivated"
	EventSubscriptionSelectedEventCategoriesEventCategoryCardPushTransferCreated                              EventSubscriptionSelectedEventCategoriesEventCategory = "card_push_transfer.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryCardPushTransferUpdated                              EventSubscriptionSelectedEventCategoriesEventCategory = "card_push_transfer.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryCardValidationCreated                                EventSubscriptionSelectedEventCategoriesEventCategory = "card_validation.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryCardValidationUpdated                                EventSubscriptionSelectedEventCategoriesEventCategory = "card_validation.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryPendingTransactionCreated                            EventSubscriptionSelectedEventCategoriesEventCategory = "pending_transaction.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryPendingTransactionUpdated                            EventSubscriptionSelectedEventCategoriesEventCategory = "pending_transaction.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryPhysicalCardCreated                                  EventSubscriptionSelectedEventCategoriesEventCategory = "physical_card.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryPhysicalCardUpdated                                  EventSubscriptionSelectedEventCategoriesEventCategory = "physical_card.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryPhysicalCardProfileCreated                           EventSubscriptionSelectedEventCategoriesEventCategory = "physical_card_profile.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryPhysicalCardProfileUpdated                           EventSubscriptionSelectedEventCategoriesEventCategory = "physical_card_profile.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryPhysicalCheckCreated                                 EventSubscriptionSelectedEventCategoriesEventCategory = "physical_check.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryPhysicalCheckUpdated                                 EventSubscriptionSelectedEventCategoriesEventCategory = "physical_check.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryProgramCreated                                       EventSubscriptionSelectedEventCategoriesEventCategory = "program.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryProgramUpdated                                       EventSubscriptionSelectedEventCategoriesEventCategory = "program.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryProofOfAuthorizationRequestCreated                   EventSubscriptionSelectedEventCategoriesEventCategory = "proof_of_authorization_request.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryProofOfAuthorizationRequestUpdated                   EventSubscriptionSelectedEventCategoriesEventCategory = "proof_of_authorization_request.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryRealTimeDecisionCardAuthorizationRequested           EventSubscriptionSelectedEventCategoriesEventCategory = "real_time_decision.card_authorization_requested"
	EventSubscriptionSelectedEventCategoriesEventCategoryRealTimeDecisionCardBalanceInquiryRequested          EventSubscriptionSelectedEventCategoriesEventCategory = "real_time_decision.card_balance_inquiry_requested"
	EventSubscriptionSelectedEventCategoriesEventCategoryRealTimeDecisionDigitalWalletTokenRequested          EventSubscriptionSelectedEventCategoriesEventCategory = "real_time_decision.digital_wallet_token_requested"
	EventSubscriptionSelectedEventCategoriesEventCategoryRealTimeDecisionDigitalWalletAuthenticationRequested EventSubscriptionSelectedEventCategoriesEventCategory = "real_time_decision.digital_wallet_authentication_requested"
	EventSubscriptionSelectedEventCategoriesEventCategoryRealTimeDecisionCardAuthenticationRequested          EventSubscriptionSelectedEventCategoriesEventCategory = "real_time_decision.card_authentication_requested"
	EventSubscriptionSelectedEventCategoriesEventCategoryRealTimeDecisionCardAuthenticationChallengeRequested EventSubscriptionSelectedEventCategoriesEventCategory = "real_time_decision.card_authentication_challenge_requested"
	EventSubscriptionSelectedEventCategoriesEventCategoryRealTimePaymentsTransferCreated                      EventSubscriptionSelectedEventCategoriesEventCategory = "real_time_payments_transfer.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryRealTimePaymentsTransferUpdated                      EventSubscriptionSelectedEventCategoriesEventCategory = "real_time_payments_transfer.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryRealTimePaymentsRequestForPaymentCreated             EventSubscriptionSelectedEventCategoriesEventCategory = "real_time_payments_request_for_payment.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryRealTimePaymentsRequestForPaymentUpdated             EventSubscriptionSelectedEventCategoriesEventCategory = "real_time_payments_request_for_payment.updated"
	EventSubscriptionSelectedEventCategoriesEventCategorySwiftTransferCreated                                 EventSubscriptionSelectedEventCategoriesEventCategory = "swift_transfer.created"
	EventSubscriptionSelectedEventCategoriesEventCategorySwiftTransferUpdated                                 EventSubscriptionSelectedEventCategoriesEventCategory = "swift_transfer.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryTransactionCreated                                   EventSubscriptionSelectedEventCategoriesEventCategory = "transaction.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryWireDrawdownRequestCreated                           EventSubscriptionSelectedEventCategoriesEventCategory = "wire_drawdown_request.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryWireDrawdownRequestUpdated                           EventSubscriptionSelectedEventCategoriesEventCategory = "wire_drawdown_request.updated"
	EventSubscriptionSelectedEventCategoriesEventCategoryWireTransferCreated                                  EventSubscriptionSelectedEventCategoriesEventCategory = "wire_transfer.created"
	EventSubscriptionSelectedEventCategoriesEventCategoryWireTransferUpdated                                  EventSubscriptionSelectedEventCategoriesEventCategory = "wire_transfer.updated"
)

// IsKnown reports whether EventSubscriptionSelectedEventCategoriesEventCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EventSubscriptionSelectedEventCategoriesEventCategory) IsKnown() bool {
	switch r {
	case EventSubscriptionSelectedEventCategoriesEventCategoryAccountCreated, EventSubscriptionSelectedEventCategoriesEventCategoryAccountUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryAccountNumberCreated, EventSubscriptionSelectedEventCategoriesEventCategoryAccountNumberUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryAccountStatementCreated, EventSubscriptionSelectedEventCategoriesEventCategoryAccountTransferCreated, EventSubscriptionSelectedEventCategoriesEventCategoryAccountTransferUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryACHPrenotificationCreated, EventSubscriptionSelectedEventCategoriesEventCategoryACHPrenotificationUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryACHTransferCreated, EventSubscriptionSelectedEventCategoriesEventCategoryACHTransferUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryBlockchainAddressCreated, EventSubscriptionSelectedEventCategoriesEventCategoryBlockchainAddressUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryBlockchainOfframpTransferCreated, EventSubscriptionSelectedEventCategoriesEventCategoryBlockchainOfframpTransferUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryBlockchainOnrampTransferCreated, EventSubscriptionSelectedEventCategoriesEventCategoryBlockchainOnrampTransferUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryBookkeepingAccountCreated, EventSubscriptionSelectedEventCategoriesEventCategoryBookkeepingAccountUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryBookkeepingEntrySetUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryCardCreated, EventSubscriptionSelectedEventCategoriesEventCategoryCardUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryCardPaymentCreated, EventSubscriptionSelectedEventCategoriesEventCategoryCardPaymentUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryCardPurchaseSupplementCreated, EventSubscriptionSelectedEventCategoriesEventCategoryCardProfileCreated, EventSubscriptionSelectedEventCategoriesEventCategoryCardProfileUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryCardDisputeCreated, EventSubscriptionSelectedEventCategoriesEventCategoryCardDisputeUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryCheckDepositCreated, EventSubscriptionSelectedEventCategoriesEventCategoryCheckDepositUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryCheckTransferCreated, EventSubscriptionSelectedEventCategoriesEventCategoryCheckTransferUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryDeclinedTransactionCreated, EventSubscriptionSelectedEventCategoriesEventCategoryDigitalCardProfileCreated, EventSubscriptionSelectedEventCategoriesEventCategoryDigitalCardProfileUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryDigitalWalletTokenCreated, EventSubscriptionSelectedEventCategoriesEventCategoryDigitalWalletTokenUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryEntityCreated, EventSubscriptionSelectedEventCategoriesEventCategoryEntityUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryEventSubscriptionCreated, EventSubscriptionSelectedEventCategoriesEventCategoryEventSubscriptionUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryExportCreated, EventSubscriptionSelectedEventCategoriesEventCategoryExportUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryExternalAccountCreated, EventSubscriptionSelectedEventCategoriesEventCategoryExternalAccountUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryFednowTransferCreated, EventSubscriptionSelectedEventCategoriesEventCategoryFednowTransferUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryFileCreated, EventSubscriptionSelectedEventCategoriesEventCategoryGroupUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryGroupHeartbeat, EventSubscriptionSelectedEventCategoriesEventCategoryInboundACHTransferCreated, EventSubscriptionSelectedEventCategoriesEventCategoryInboundACHTransferUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryInboundACHTransferReturnCreated, EventSubscriptionSelectedEventCategoriesEventCategoryInboundACHTransferReturnUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryInboundCheckDepositCreated, EventSubscriptionSelectedEventCategoriesEventCategoryInboundCheckDepositUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryInboundFednowTransferCreated, EventSubscriptionSelectedEventCategoriesEventCategoryInboundFednowTransferUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryInboundMailItemCreated, EventSubscriptionSelectedEventCategoriesEventCategoryInboundMailItemUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryInboundRealTimePaymentsTransferCreated, EventSubscriptionSelectedEventCategoriesEventCategoryInboundRealTimePaymentsTransferUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryInboundWireDrawdownRequestCreated, EventSubscriptionSelectedEventCategoriesEventCategoryInboundWireTransferCreated, EventSubscriptionSelectedEventCategoriesEventCategoryInboundWireTransferUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryIntrafiAccountEnrollmentCreated, EventSubscriptionSelectedEventCategoriesEventCategoryIntrafiAccountEnrollmentUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryIntrafiExclusionCreated, EventSubscriptionSelectedEventCategoriesEventCategoryIntrafiExclusionUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryLoanApplicationCreated, EventSubscriptionSelectedEventCategoriesEventCategoryLoanApplicationUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryLoanDistributionCreated, EventSubscriptionSelectedEventCategoriesEventCategoryLoanOfferCreated, EventSubscriptionSelectedEventCategoriesEventCategoryLoanOfferUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryLoanPurchaseCreated, EventSubscriptionSelectedEventCategoriesEventCategoryLockboxCreated, EventSubscriptionSelectedEventCategoriesEventCategoryLockboxUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryOAuthConnectionCreated, EventSubscriptionSelectedEventCategoriesEventCategoryOAuthConnectionDeactivated, EventSubscriptionSelectedEventCategoriesEventCategoryCardPushTransferCreated, EventSubscriptionSelectedEventCategoriesEventCategoryCardPushTransferUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryCardValidationCreated, EventSubscriptionSelectedEventCategoriesEventCategoryCardValidationUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryPendingTransactionCreated, EventSubscriptionSelectedEventCategoriesEventCategoryPendingTransactionUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryPhysicalCardCreated, EventSubscriptionSelectedEventCategoriesEventCategoryPhysicalCardUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryPhysicalCardProfileCreated, EventSubscriptionSelectedEventCategoriesEventCategoryPhysicalCardProfileUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryPhysicalCheckCreated, EventSubscriptionSelectedEventCategoriesEventCategoryPhysicalCheckUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryProgramCreated, EventSubscriptionSelectedEventCategoriesEventCategoryProgramUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryProofOfAuthorizationRequestCreated, EventSubscriptionSelectedEventCategoriesEventCategoryProofOfAuthorizationRequestUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryRealTimeDecisionCardAuthorizationRequested, EventSubscriptionSelectedEventCategoriesEventCategoryRealTimeDecisionCardBalanceInquiryRequested, EventSubscriptionSelectedEventCategoriesEventCategoryRealTimeDecisionDigitalWalletTokenRequested, EventSubscriptionSelectedEventCategoriesEventCategoryRealTimeDecisionDigitalWalletAuthenticationRequested, EventSubscriptionSelectedEventCategoriesEventCategoryRealTimeDecisionCardAuthenticationRequested, EventSubscriptionSelectedEventCategoriesEventCategoryRealTimeDecisionCardAuthenticationChallengeRequested, EventSubscriptionSelectedEventCategoriesEventCategoryRealTimePaymentsTransferCreated, EventSubscriptionSelectedEventCategoriesEventCategoryRealTimePaymentsTransferUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryRealTimePaymentsRequestForPaymentCreated, EventSubscriptionSelectedEventCategoriesEventCategoryRealTimePaymentsRequestForPaymentUpdated, EventSubscriptionSelectedEventCategoriesEventCategorySwiftTransferCreated, EventSubscriptionSelectedEventCategoriesEventCategorySwiftTransferUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryTransactionCreated, EventSubscriptionSelectedEventCategoriesEventCategoryWireDrawdownRequestCreated, EventSubscriptionSelectedEventCategoriesEventCategoryWireDrawdownRequestUpdated, EventSubscriptionSelectedEventCategoriesEventCategoryWireTransferCreated, EventSubscriptionSelectedEventCategoriesEventCategoryWireTransferUpdated:
		return true
	}
	return false
}

// EventSubscriptionStatus this indicates if we'll send notifications to this
// subscription.
type EventSubscriptionStatus string

const (
	EventSubscriptionStatusActive   EventSubscriptionStatus = "active"
	EventSubscriptionStatusDisabled EventSubscriptionStatus = "disabled"
	EventSubscriptionStatusDeleted  EventSubscriptionStatus = "deleted"
)

// IsKnown reports whether EventSubscriptionStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EventSubscriptionStatus) IsKnown() bool {
	switch r {
	case EventSubscriptionStatusActive, EventSubscriptionStatusDisabled, EventSubscriptionStatusDeleted:
		return true
	}
	return false
}

// EventSubscriptionType A constant representing the object's type. For this
// resource it will always be
// `event_subscription`.
type EventSubscriptionType string

const (
	EventSubscriptionTypeEventSubscription EventSubscriptionType = "event_subscription"
)

// IsKnown reports whether EventSubscriptionType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EventSubscriptionType) IsKnown() bool {
	return r == EventSubscriptionTypeEventSubscription
}

// EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory the
// category of the Event to subscribe to.
type EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory string

const (
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryAccountCreated                                       EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "account.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryAccountUpdated                                       EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "account.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryAccountNumberCreated                                 EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "account_number.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryAccountNumberUpdated                                 EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "account_number.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryAccountStatementCreated                              EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "account_statement.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryAccountTransferCreated                               EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "account_transfer.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryAccountTransferUpdated                               EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "account_transfer.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryACHPrenotificationCreated                            EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "ach_prenotification.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryACHPrenotificationUpdated                            EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "ach_prenotification.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryACHTransferCreated                                   EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "ach_transfer.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryACHTransferUpdated                                   EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "ach_transfer.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryBlockchainAddressCreated                             EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "blockchain_address.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryBlockchainAddressUpdated                             EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "blockchain_address.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryBlockchainOfframpTransferCreated                     EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "blockchain_offramp_transfer.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryBlockchainOfframpTransferUpdated                     EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "blockchain_offramp_transfer.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryBlockchainOnrampTransferCreated                      EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "blockchain_onramp_transfer.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryBlockchainOnrampTransferUpdated                      EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "blockchain_onramp_transfer.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryBookkeepingAccountCreated                            EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "bookkeeping_account.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryBookkeepingAccountUpdated                            EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "bookkeeping_account.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryBookkeepingEntrySetUpdated                           EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "bookkeeping_entry_set.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardCreated                                          EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "card.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardUpdated                                          EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "card.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardPaymentCreated                                   EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "card_payment.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardPaymentUpdated                                   EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "card_payment.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardPurchaseSupplementCreated                        EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "card_purchase_supplement.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardProfileCreated                                   EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "card_profile.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardProfileUpdated                                   EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "card_profile.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardDisputeCreated                                   EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "card_dispute.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardDisputeUpdated                                   EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "card_dispute.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCheckDepositCreated                                  EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "check_deposit.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCheckDepositUpdated                                  EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "check_deposit.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCheckTransferCreated                                 EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "check_transfer.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCheckTransferUpdated                                 EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "check_transfer.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryDeclinedTransactionCreated                           EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "declined_transaction.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryDigitalCardProfileCreated                            EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "digital_card_profile.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryDigitalCardProfileUpdated                            EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "digital_card_profile.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryDigitalWalletTokenCreated                            EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "digital_wallet_token.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryDigitalWalletTokenUpdated                            EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "digital_wallet_token.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryEntityCreated                                        EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "entity.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryEntityUpdated                                        EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "entity.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryEventSubscriptionCreated                             EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "event_subscription.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryEventSubscriptionUpdated                             EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "event_subscription.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryExportCreated                                        EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "export.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryExportUpdated                                        EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "export.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryExternalAccountCreated                               EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "external_account.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryExternalAccountUpdated                               EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "external_account.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryFednowTransferCreated                                EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "fednow_transfer.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryFednowTransferUpdated                                EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "fednow_transfer.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryFileCreated                                          EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "file.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryGroupUpdated                                         EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "group.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryGroupHeartbeat                                       EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "group.heartbeat"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundACHTransferCreated                            EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "inbound_ach_transfer.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundACHTransferUpdated                            EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "inbound_ach_transfer.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundACHTransferReturnCreated                      EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "inbound_ach_transfer_return.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundACHTransferReturnUpdated                      EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "inbound_ach_transfer_return.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundCheckDepositCreated                           EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "inbound_check_deposit.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundCheckDepositUpdated                           EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "inbound_check_deposit.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundFednowTransferCreated                         EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "inbound_fednow_transfer.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundFednowTransferUpdated                         EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "inbound_fednow_transfer.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundMailItemCreated                               EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "inbound_mail_item.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundMailItemUpdated                               EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "inbound_mail_item.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundRealTimePaymentsTransferCreated               EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "inbound_real_time_payments_transfer.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundRealTimePaymentsTransferUpdated               EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "inbound_real_time_payments_transfer.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundWireDrawdownRequestCreated                    EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "inbound_wire_drawdown_request.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundWireTransferCreated                           EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "inbound_wire_transfer.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundWireTransferUpdated                           EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "inbound_wire_transfer.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryIntrafiAccountEnrollmentCreated                      EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "intrafi_account_enrollment.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryIntrafiAccountEnrollmentUpdated                      EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "intrafi_account_enrollment.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryIntrafiExclusionCreated                              EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "intrafi_exclusion.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryIntrafiExclusionUpdated                              EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "intrafi_exclusion.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryLoanApplicationCreated                               EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "loan_application.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryLoanApplicationUpdated                               EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "loan_application.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryLoanDistributionCreated                              EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "loan_distribution.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryLoanOfferCreated                                     EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "loan_offer.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryLoanOfferUpdated                                     EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "loan_offer.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryLoanPurchaseCreated                                  EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "loan_purchase.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryLockboxCreated                                       EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "lockbox.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryLockboxUpdated                                       EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "lockbox.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryOAuthConnectionCreated                               EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "oauth_connection.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryOAuthConnectionDeactivated                           EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "oauth_connection.deactivated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardPushTransferCreated                              EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "card_push_transfer.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardPushTransferUpdated                              EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "card_push_transfer.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardValidationCreated                                EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "card_validation.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardValidationUpdated                                EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "card_validation.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryPendingTransactionCreated                            EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "pending_transaction.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryPendingTransactionUpdated                            EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "pending_transaction.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryPhysicalCardCreated                                  EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "physical_card.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryPhysicalCardUpdated                                  EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "physical_card.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryPhysicalCardProfileCreated                           EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "physical_card_profile.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryPhysicalCardProfileUpdated                           EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "physical_card_profile.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryPhysicalCheckCreated                                 EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "physical_check.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryPhysicalCheckUpdated                                 EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "physical_check.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryProgramCreated                                       EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "program.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryProgramUpdated                                       EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "program.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryProofOfAuthorizationRequestCreated                   EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "proof_of_authorization_request.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryProofOfAuthorizationRequestUpdated                   EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "proof_of_authorization_request.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimeDecisionCardAuthorizationRequested           EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "real_time_decision.card_authorization_requested"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimeDecisionCardBalanceInquiryRequested          EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "real_time_decision.card_balance_inquiry_requested"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimeDecisionDigitalWalletTokenRequested          EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "real_time_decision.digital_wallet_token_requested"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimeDecisionDigitalWalletAuthenticationRequested EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "real_time_decision.digital_wallet_authentication_requested"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimeDecisionCardAuthenticationRequested          EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "real_time_decision.card_authentication_requested"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimeDecisionCardAuthenticationChallengeRequested EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "real_time_decision.card_authentication_challenge_requested"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimePaymentsTransferCreated                      EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "real_time_payments_transfer.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimePaymentsTransferUpdated                      EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "real_time_payments_transfer.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimePaymentsRequestForPaymentCreated             EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "real_time_payments_request_for_payment.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimePaymentsRequestForPaymentUpdated             EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "real_time_payments_request_for_payment.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategorySwiftTransferCreated                                 EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "swift_transfer.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategorySwiftTransferUpdated                                 EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "swift_transfer.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryTransactionCreated                                   EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "transaction.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryWireDrawdownRequestCreated                           EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "wire_drawdown_request.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryWireDrawdownRequestUpdated                           EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "wire_drawdown_request.updated"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryWireTransferCreated                                  EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "wire_transfer.created"
	EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryWireTransferUpdated                                  EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory = "wire_transfer.updated"
)

// IsKnown reports whether EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EventSubscriptionCreateParamsSelectedEventCategoriesEventCategory) IsKnown() bool {
	switch r {
	case EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryAccountCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryAccountUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryAccountNumberCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryAccountNumberUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryAccountStatementCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryAccountTransferCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryAccountTransferUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryACHPrenotificationCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryACHPrenotificationUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryACHTransferCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryACHTransferUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryBlockchainAddressCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryBlockchainAddressUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryBlockchainOfframpTransferCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryBlockchainOfframpTransferUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryBlockchainOnrampTransferCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryBlockchainOnrampTransferUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryBookkeepingAccountCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryBookkeepingAccountUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryBookkeepingEntrySetUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardPaymentCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardPaymentUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardPurchaseSupplementCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardProfileCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardProfileUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardDisputeCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardDisputeUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCheckDepositCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCheckDepositUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCheckTransferCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCheckTransferUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryDeclinedTransactionCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryDigitalCardProfileCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryDigitalCardProfileUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryDigitalWalletTokenCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryDigitalWalletTokenUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryEntityCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryEntityUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryEventSubscriptionCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryEventSubscriptionUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryExportCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryExportUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryExternalAccountCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryExternalAccountUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryFednowTransferCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryFednowTransferUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryFileCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryGroupUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryGroupHeartbeat, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundACHTransferCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundACHTransferUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundACHTransferReturnCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundACHTransferReturnUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundCheckDepositCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundCheckDepositUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundFednowTransferCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundFednowTransferUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundMailItemCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundMailItemUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundRealTimePaymentsTransferCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundRealTimePaymentsTransferUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundWireDrawdownRequestCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundWireTransferCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryInboundWireTransferUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryIntrafiAccountEnrollmentCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryIntrafiAccountEnrollmentUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryIntrafiExclusionCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryIntrafiExclusionUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryLoanApplicationCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryLoanApplicationUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryLoanDistributionCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryLoanOfferCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryLoanOfferUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryLoanPurchaseCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryLockboxCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryLockboxUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryOAuthConnectionCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryOAuthConnectionDeactivated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardPushTransferCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardPushTransferUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardValidationCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryCardValidationUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryPendingTransactionCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryPendingTransactionUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryPhysicalCardCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryPhysicalCardUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryPhysicalCardProfileCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryPhysicalCardProfileUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryPhysicalCheckCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryPhysicalCheckUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryProgramCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryProgramUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryProofOfAuthorizationRequestCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryProofOfAuthorizationRequestUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimeDecisionCardAuthorizationRequested, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimeDecisionCardBalanceInquiryRequested, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimeDecisionDigitalWalletTokenRequested, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimeDecisionDigitalWalletAuthenticationRequested, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimeDecisionCardAuthenticationRequested, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimeDecisionCardAuthenticationChallengeRequested, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimePaymentsTransferCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimePaymentsTransferUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimePaymentsRequestForPaymentCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryRealTimePaymentsRequestForPaymentUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategorySwiftTransferCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategorySwiftTransferUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryTransactionCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryWireDrawdownRequestCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryWireDrawdownRequestUpdated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryWireTransferCreated, EventSubscriptionCreateParamsSelectedEventCategoriesEventCategoryWireTransferUpdated:
		return true
	}
	return false
}

// EventSubscriptionCreateParamsStatus the status of the event subscription.
// Defaults to `active` if not specified.
type EventSubscriptionCreateParamsStatus string

const (
	EventSubscriptionCreateParamsStatusActive   EventSubscriptionCreateParamsStatus = "active"
	EventSubscriptionCreateParamsStatusDisabled EventSubscriptionCreateParamsStatus = "disabled"
)

// IsKnown reports whether EventSubscriptionCreateParamsStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EventSubscriptionCreateParamsStatus) IsKnown() bool {
	switch r {
	case EventSubscriptionCreateParamsStatusActive, EventSubscriptionCreateParamsStatusDisabled:
		return true
	}
	return false
}

// EventSubscriptionUpdateParamsStatus the status to update the Event
// Subscription with.
type EventSubscriptionUpdateParamsStatus string

const (
	EventSubscriptionUpdateParamsStatusActive   EventSubscriptionUpdateParamsStatus = "active"
	EventSubscriptionUpdateParamsStatusDisabled EventSubscriptionUpdateParamsStatus = "disabled"
	EventSubscriptionUpdateParamsStatusDeleted  EventSubscriptionUpdateParamsStatus = "deleted"
)

// IsKnown reports whether EventSubscriptionUpdateParamsStatus is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EventSubscriptionUpdateParamsStatus) IsKnown() bool {
	switch r {
	case EventSubscriptionUpdateParamsStatusActive, EventSubscriptionUpdateParamsStatusDisabled, EventSubscriptionUpdateParamsStatusDeleted:
		return true
	}
	return false
}
