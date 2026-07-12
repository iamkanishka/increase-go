// This file models Increase API resources and requests for the
// EventService resource. Generated from Increase's public API surface;
// hand-tuned for idiomatic Go (pointers for optional/nullable fields,
// plain encoding/json tags, no wrapper types).

package domain

import "time"

// Event events are records of things that happened to objects at Increase.
// Events are
// accessible via the List Events endpoint and can be delivered to your
// application
// via webhooks. For more information, see our
// [webhooks guide](https://increase.com/documentation/webhooks).
type Event struct {
	// The Event identifier.
	ID string `json:"id"`
	// The identifier of the object that generated this Event.
	AssociatedObjectID string `json:"associated_object_id"`
	// The type of the object that generated this Event.
	AssociatedObjectType string `json:"associated_object_type"`
	// The category of the Event. We may add additional possible values for this
	// enum
	// over time; your application should be able to handle such additions
	// gracefully.
	Category EventCategory `json:"category"`
	// The time the Event was created.
	CreatedAt time.Time `json:"created_at"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `event`.
	Type EventType `json:"type"`
}

// UnwrapWebhookEvent events are records of things that happened to objects at
// Increase. Events are
// accessible via the List Events endpoint and can be delivered to your
// application
// via webhooks. For more information, see our
// [webhooks guide](https://increase.com/documentation/webhooks).
type UnwrapWebhookEvent struct {
	// The Event identifier.
	ID string `json:"id"`
	// The identifier of the object that generated this Event.
	AssociatedObjectID string `json:"associated_object_id"`
	// The type of the object that generated this Event.
	AssociatedObjectType string `json:"associated_object_type"`
	// The category of the Event. We may add additional possible values for this
	// enum
	// over time; your application should be able to handle such additions
	// gracefully.
	Category UnwrapWebhookEventCategory `json:"category"`
	// The time the Event was created.
	CreatedAt time.Time `json:"created_at"`
	// A constant representing the object's type. For this resource it will always
	// be
	// `event`.
	Type UnwrapWebhookEventType `json:"type"`
}

// EventListParams models an Increase API object.
type EventListParams struct {
	// Filter Events to those belonging to the object with the provided identifier.
	AssociatedObjectID *string                   `json:"associated_object_id,omitempty"`
	Category           *EventListParamsCategory  `json:"category,omitempty"`
	CreatedAt          *EventListParamsCreatedAt `json:"created_at,omitempty"`
	// Return the page of entries after this one.
	Cursor *string `json:"cursor,omitempty"`
	// Limit the size of the list that is returned. The default (and maximum) is
	// 100
	// objects.
	Limit   *int64                  `json:"limit,omitempty"`
	OrderBy *EventListParamsOrderBy `json:"order_by,omitempty"`
}

// EventListParamsCategory models an Increase API object.
type EventListParamsCategory struct {
	// Filter Events for those with the specified category or categories. For GET
	// requests, this should be encoded as a comma-delimited string, such as
	// `?in=one,two,three`.
	In []EventListParamsCategoryIn `json:"in,omitempty"`
}

// EventListParamsCreatedAt models an Increase API object.
type EventListParamsCreatedAt struct {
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

// EventListParamsOrderBy models an Increase API object.
type EventListParamsOrderBy struct {
	// The direction to order in.
	Direction *EventListParamsOrderByDirection `json:"direction,omitempty"`
	// The field to order by.
	Field *EventListParamsOrderByField `json:"field,omitempty"`
}

// EventCategory the category of the Event. We may add additional possible
// values for this enum
// over time; your application should be able to handle such additions
// gracefully.
type EventCategory string

const (
	EventCategoryAccountCreated                                       EventCategory = "account.created"
	EventCategoryAccountUpdated                                       EventCategory = "account.updated"
	EventCategoryAccountNumberCreated                                 EventCategory = "account_number.created"
	EventCategoryAccountNumberUpdated                                 EventCategory = "account_number.updated"
	EventCategoryAccountStatementCreated                              EventCategory = "account_statement.created"
	EventCategoryAccountTransferCreated                               EventCategory = "account_transfer.created"
	EventCategoryAccountTransferUpdated                               EventCategory = "account_transfer.updated"
	EventCategoryACHPrenotificationCreated                            EventCategory = "ach_prenotification.created"
	EventCategoryACHPrenotificationUpdated                            EventCategory = "ach_prenotification.updated"
	EventCategoryACHTransferCreated                                   EventCategory = "ach_transfer.created"
	EventCategoryACHTransferUpdated                                   EventCategory = "ach_transfer.updated"
	EventCategoryBlockchainAddressCreated                             EventCategory = "blockchain_address.created"
	EventCategoryBlockchainAddressUpdated                             EventCategory = "blockchain_address.updated"
	EventCategoryBlockchainOfframpTransferCreated                     EventCategory = "blockchain_offramp_transfer.created"
	EventCategoryBlockchainOfframpTransferUpdated                     EventCategory = "blockchain_offramp_transfer.updated"
	EventCategoryBlockchainOnrampTransferCreated                      EventCategory = "blockchain_onramp_transfer.created"
	EventCategoryBlockchainOnrampTransferUpdated                      EventCategory = "blockchain_onramp_transfer.updated"
	EventCategoryBookkeepingAccountCreated                            EventCategory = "bookkeeping_account.created"
	EventCategoryBookkeepingAccountUpdated                            EventCategory = "bookkeeping_account.updated"
	EventCategoryBookkeepingEntrySetUpdated                           EventCategory = "bookkeeping_entry_set.updated"
	EventCategoryCardCreated                                          EventCategory = "card.created"
	EventCategoryCardUpdated                                          EventCategory = "card.updated"
	EventCategoryCardPaymentCreated                                   EventCategory = "card_payment.created"
	EventCategoryCardPaymentUpdated                                   EventCategory = "card_payment.updated"
	EventCategoryCardPurchaseSupplementCreated                        EventCategory = "card_purchase_supplement.created"
	EventCategoryCardProfileCreated                                   EventCategory = "card_profile.created"
	EventCategoryCardProfileUpdated                                   EventCategory = "card_profile.updated"
	EventCategoryCardDisputeCreated                                   EventCategory = "card_dispute.created"
	EventCategoryCardDisputeUpdated                                   EventCategory = "card_dispute.updated"
	EventCategoryCheckDepositCreated                                  EventCategory = "check_deposit.created"
	EventCategoryCheckDepositUpdated                                  EventCategory = "check_deposit.updated"
	EventCategoryCheckTransferCreated                                 EventCategory = "check_transfer.created"
	EventCategoryCheckTransferUpdated                                 EventCategory = "check_transfer.updated"
	EventCategoryDeclinedTransactionCreated                           EventCategory = "declined_transaction.created"
	EventCategoryDigitalCardProfileCreated                            EventCategory = "digital_card_profile.created"
	EventCategoryDigitalCardProfileUpdated                            EventCategory = "digital_card_profile.updated"
	EventCategoryDigitalWalletTokenCreated                            EventCategory = "digital_wallet_token.created"
	EventCategoryDigitalWalletTokenUpdated                            EventCategory = "digital_wallet_token.updated"
	EventCategoryEntityCreated                                        EventCategory = "entity.created"
	EventCategoryEntityUpdated                                        EventCategory = "entity.updated"
	EventCategoryEventSubscriptionCreated                             EventCategory = "event_subscription.created"
	EventCategoryEventSubscriptionUpdated                             EventCategory = "event_subscription.updated"
	EventCategoryExportCreated                                        EventCategory = "export.created"
	EventCategoryExportUpdated                                        EventCategory = "export.updated"
	EventCategoryExternalAccountCreated                               EventCategory = "external_account.created"
	EventCategoryExternalAccountUpdated                               EventCategory = "external_account.updated"
	EventCategoryFednowTransferCreated                                EventCategory = "fednow_transfer.created"
	EventCategoryFednowTransferUpdated                                EventCategory = "fednow_transfer.updated"
	EventCategoryFileCreated                                          EventCategory = "file.created"
	EventCategoryGroupUpdated                                         EventCategory = "group.updated"
	EventCategoryGroupHeartbeat                                       EventCategory = "group.heartbeat"
	EventCategoryInboundACHTransferCreated                            EventCategory = "inbound_ach_transfer.created"
	EventCategoryInboundACHTransferUpdated                            EventCategory = "inbound_ach_transfer.updated"
	EventCategoryInboundACHTransferReturnCreated                      EventCategory = "inbound_ach_transfer_return.created"
	EventCategoryInboundACHTransferReturnUpdated                      EventCategory = "inbound_ach_transfer_return.updated"
	EventCategoryInboundCheckDepositCreated                           EventCategory = "inbound_check_deposit.created"
	EventCategoryInboundCheckDepositUpdated                           EventCategory = "inbound_check_deposit.updated"
	EventCategoryInboundFednowTransferCreated                         EventCategory = "inbound_fednow_transfer.created"
	EventCategoryInboundFednowTransferUpdated                         EventCategory = "inbound_fednow_transfer.updated"
	EventCategoryInboundMailItemCreated                               EventCategory = "inbound_mail_item.created"
	EventCategoryInboundMailItemUpdated                               EventCategory = "inbound_mail_item.updated"
	EventCategoryInboundRealTimePaymentsTransferCreated               EventCategory = "inbound_real_time_payments_transfer.created"
	EventCategoryInboundRealTimePaymentsTransferUpdated               EventCategory = "inbound_real_time_payments_transfer.updated"
	EventCategoryInboundWireDrawdownRequestCreated                    EventCategory = "inbound_wire_drawdown_request.created"
	EventCategoryInboundWireTransferCreated                           EventCategory = "inbound_wire_transfer.created"
	EventCategoryInboundWireTransferUpdated                           EventCategory = "inbound_wire_transfer.updated"
	EventCategoryIntrafiAccountEnrollmentCreated                      EventCategory = "intrafi_account_enrollment.created"
	EventCategoryIntrafiAccountEnrollmentUpdated                      EventCategory = "intrafi_account_enrollment.updated"
	EventCategoryIntrafiExclusionCreated                              EventCategory = "intrafi_exclusion.created"
	EventCategoryIntrafiExclusionUpdated                              EventCategory = "intrafi_exclusion.updated"
	EventCategoryLoanApplicationCreated                               EventCategory = "loan_application.created"
	EventCategoryLoanApplicationUpdated                               EventCategory = "loan_application.updated"
	EventCategoryLoanDistributionCreated                              EventCategory = "loan_distribution.created"
	EventCategoryLoanOfferCreated                                     EventCategory = "loan_offer.created"
	EventCategoryLoanOfferUpdated                                     EventCategory = "loan_offer.updated"
	EventCategoryLoanPurchaseCreated                                  EventCategory = "loan_purchase.created"
	EventCategoryLockboxCreated                                       EventCategory = "lockbox.created"
	EventCategoryLockboxUpdated                                       EventCategory = "lockbox.updated"
	EventCategoryOAuthConnectionCreated                               EventCategory = "oauth_connection.created"
	EventCategoryOAuthConnectionDeactivated                           EventCategory = "oauth_connection.deactivated"
	EventCategoryCardPushTransferCreated                              EventCategory = "card_push_transfer.created"
	EventCategoryCardPushTransferUpdated                              EventCategory = "card_push_transfer.updated"
	EventCategoryCardValidationCreated                                EventCategory = "card_validation.created"
	EventCategoryCardValidationUpdated                                EventCategory = "card_validation.updated"
	EventCategoryPendingTransactionCreated                            EventCategory = "pending_transaction.created"
	EventCategoryPendingTransactionUpdated                            EventCategory = "pending_transaction.updated"
	EventCategoryPhysicalCardCreated                                  EventCategory = "physical_card.created"
	EventCategoryPhysicalCardUpdated                                  EventCategory = "physical_card.updated"
	EventCategoryPhysicalCardProfileCreated                           EventCategory = "physical_card_profile.created"
	EventCategoryPhysicalCardProfileUpdated                           EventCategory = "physical_card_profile.updated"
	EventCategoryPhysicalCheckCreated                                 EventCategory = "physical_check.created"
	EventCategoryPhysicalCheckUpdated                                 EventCategory = "physical_check.updated"
	EventCategoryProgramCreated                                       EventCategory = "program.created"
	EventCategoryProgramUpdated                                       EventCategory = "program.updated"
	EventCategoryProofOfAuthorizationRequestCreated                   EventCategory = "proof_of_authorization_request.created"
	EventCategoryProofOfAuthorizationRequestUpdated                   EventCategory = "proof_of_authorization_request.updated"
	EventCategoryRealTimeDecisionCardAuthorizationRequested           EventCategory = "real_time_decision.card_authorization_requested"
	EventCategoryRealTimeDecisionCardBalanceInquiryRequested          EventCategory = "real_time_decision.card_balance_inquiry_requested"
	EventCategoryRealTimeDecisionDigitalWalletTokenRequested          EventCategory = "real_time_decision.digital_wallet_token_requested"
	EventCategoryRealTimeDecisionDigitalWalletAuthenticationRequested EventCategory = "real_time_decision.digital_wallet_authentication_requested"
	EventCategoryRealTimeDecisionCardAuthenticationRequested          EventCategory = "real_time_decision.card_authentication_requested"
	EventCategoryRealTimeDecisionCardAuthenticationChallengeRequested EventCategory = "real_time_decision.card_authentication_challenge_requested"
	EventCategoryRealTimePaymentsTransferCreated                      EventCategory = "real_time_payments_transfer.created"
	EventCategoryRealTimePaymentsTransferUpdated                      EventCategory = "real_time_payments_transfer.updated"
	EventCategoryRealTimePaymentsRequestForPaymentCreated             EventCategory = "real_time_payments_request_for_payment.created"
	EventCategoryRealTimePaymentsRequestForPaymentUpdated             EventCategory = "real_time_payments_request_for_payment.updated"
	EventCategorySwiftTransferCreated                                 EventCategory = "swift_transfer.created"
	EventCategorySwiftTransferUpdated                                 EventCategory = "swift_transfer.updated"
	EventCategoryTransactionCreated                                   EventCategory = "transaction.created"
	EventCategoryWireDrawdownRequestCreated                           EventCategory = "wire_drawdown_request.created"
	EventCategoryWireDrawdownRequestUpdated                           EventCategory = "wire_drawdown_request.updated"
	EventCategoryWireTransferCreated                                  EventCategory = "wire_transfer.created"
	EventCategoryWireTransferUpdated                                  EventCategory = "wire_transfer.updated"
)

// IsKnown reports whether EventCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EventCategory) IsKnown() bool {
	switch r {
	case EventCategoryAccountCreated, EventCategoryAccountUpdated, EventCategoryAccountNumberCreated, EventCategoryAccountNumberUpdated, EventCategoryAccountStatementCreated, EventCategoryAccountTransferCreated, EventCategoryAccountTransferUpdated, EventCategoryACHPrenotificationCreated, EventCategoryACHPrenotificationUpdated, EventCategoryACHTransferCreated, EventCategoryACHTransferUpdated, EventCategoryBlockchainAddressCreated, EventCategoryBlockchainAddressUpdated, EventCategoryBlockchainOfframpTransferCreated, EventCategoryBlockchainOfframpTransferUpdated, EventCategoryBlockchainOnrampTransferCreated, EventCategoryBlockchainOnrampTransferUpdated, EventCategoryBookkeepingAccountCreated, EventCategoryBookkeepingAccountUpdated, EventCategoryBookkeepingEntrySetUpdated, EventCategoryCardCreated, EventCategoryCardUpdated, EventCategoryCardPaymentCreated, EventCategoryCardPaymentUpdated, EventCategoryCardPurchaseSupplementCreated, EventCategoryCardProfileCreated, EventCategoryCardProfileUpdated, EventCategoryCardDisputeCreated, EventCategoryCardDisputeUpdated, EventCategoryCheckDepositCreated, EventCategoryCheckDepositUpdated, EventCategoryCheckTransferCreated, EventCategoryCheckTransferUpdated, EventCategoryDeclinedTransactionCreated, EventCategoryDigitalCardProfileCreated, EventCategoryDigitalCardProfileUpdated, EventCategoryDigitalWalletTokenCreated, EventCategoryDigitalWalletTokenUpdated, EventCategoryEntityCreated, EventCategoryEntityUpdated, EventCategoryEventSubscriptionCreated, EventCategoryEventSubscriptionUpdated, EventCategoryExportCreated, EventCategoryExportUpdated, EventCategoryExternalAccountCreated, EventCategoryExternalAccountUpdated, EventCategoryFednowTransferCreated, EventCategoryFednowTransferUpdated, EventCategoryFileCreated, EventCategoryGroupUpdated, EventCategoryGroupHeartbeat, EventCategoryInboundACHTransferCreated, EventCategoryInboundACHTransferUpdated, EventCategoryInboundACHTransferReturnCreated, EventCategoryInboundACHTransferReturnUpdated, EventCategoryInboundCheckDepositCreated, EventCategoryInboundCheckDepositUpdated, EventCategoryInboundFednowTransferCreated, EventCategoryInboundFednowTransferUpdated, EventCategoryInboundMailItemCreated, EventCategoryInboundMailItemUpdated, EventCategoryInboundRealTimePaymentsTransferCreated, EventCategoryInboundRealTimePaymentsTransferUpdated, EventCategoryInboundWireDrawdownRequestCreated, EventCategoryInboundWireTransferCreated, EventCategoryInboundWireTransferUpdated, EventCategoryIntrafiAccountEnrollmentCreated, EventCategoryIntrafiAccountEnrollmentUpdated, EventCategoryIntrafiExclusionCreated, EventCategoryIntrafiExclusionUpdated, EventCategoryLoanApplicationCreated, EventCategoryLoanApplicationUpdated, EventCategoryLoanDistributionCreated, EventCategoryLoanOfferCreated, EventCategoryLoanOfferUpdated, EventCategoryLoanPurchaseCreated, EventCategoryLockboxCreated, EventCategoryLockboxUpdated, EventCategoryOAuthConnectionCreated, EventCategoryOAuthConnectionDeactivated, EventCategoryCardPushTransferCreated, EventCategoryCardPushTransferUpdated, EventCategoryCardValidationCreated, EventCategoryCardValidationUpdated, EventCategoryPendingTransactionCreated, EventCategoryPendingTransactionUpdated, EventCategoryPhysicalCardCreated, EventCategoryPhysicalCardUpdated, EventCategoryPhysicalCardProfileCreated, EventCategoryPhysicalCardProfileUpdated, EventCategoryPhysicalCheckCreated, EventCategoryPhysicalCheckUpdated, EventCategoryProgramCreated, EventCategoryProgramUpdated, EventCategoryProofOfAuthorizationRequestCreated, EventCategoryProofOfAuthorizationRequestUpdated, EventCategoryRealTimeDecisionCardAuthorizationRequested, EventCategoryRealTimeDecisionCardBalanceInquiryRequested, EventCategoryRealTimeDecisionDigitalWalletTokenRequested, EventCategoryRealTimeDecisionDigitalWalletAuthenticationRequested, EventCategoryRealTimeDecisionCardAuthenticationRequested, EventCategoryRealTimeDecisionCardAuthenticationChallengeRequested, EventCategoryRealTimePaymentsTransferCreated, EventCategoryRealTimePaymentsTransferUpdated, EventCategoryRealTimePaymentsRequestForPaymentCreated, EventCategoryRealTimePaymentsRequestForPaymentUpdated, EventCategorySwiftTransferCreated, EventCategorySwiftTransferUpdated, EventCategoryTransactionCreated, EventCategoryWireDrawdownRequestCreated, EventCategoryWireDrawdownRequestUpdated, EventCategoryWireTransferCreated, EventCategoryWireTransferUpdated:
		return true
	}
	return false
}

// EventType A constant representing the object's type. For this resource it
// will always be
// `event`.
type EventType string

const (
	EventTypeEvent EventType = "event"
)

// IsKnown reports whether EventType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EventType) IsKnown() bool {
	return r == EventTypeEvent
}

// UnwrapWebhookEventCategory the category of the Event. We may add additional
// possible values for this enum
// over time; your application should be able to handle such additions
// gracefully.
type UnwrapWebhookEventCategory string

const (
	UnwrapWebhookEventCategoryAccountCreated                                       UnwrapWebhookEventCategory = "account.created"
	UnwrapWebhookEventCategoryAccountUpdated                                       UnwrapWebhookEventCategory = "account.updated"
	UnwrapWebhookEventCategoryAccountNumberCreated                                 UnwrapWebhookEventCategory = "account_number.created"
	UnwrapWebhookEventCategoryAccountNumberUpdated                                 UnwrapWebhookEventCategory = "account_number.updated"
	UnwrapWebhookEventCategoryAccountStatementCreated                              UnwrapWebhookEventCategory = "account_statement.created"
	UnwrapWebhookEventCategoryAccountTransferCreated                               UnwrapWebhookEventCategory = "account_transfer.created"
	UnwrapWebhookEventCategoryAccountTransferUpdated                               UnwrapWebhookEventCategory = "account_transfer.updated"
	UnwrapWebhookEventCategoryACHPrenotificationCreated                            UnwrapWebhookEventCategory = "ach_prenotification.created"
	UnwrapWebhookEventCategoryACHPrenotificationUpdated                            UnwrapWebhookEventCategory = "ach_prenotification.updated"
	UnwrapWebhookEventCategoryACHTransferCreated                                   UnwrapWebhookEventCategory = "ach_transfer.created"
	UnwrapWebhookEventCategoryACHTransferUpdated                                   UnwrapWebhookEventCategory = "ach_transfer.updated"
	UnwrapWebhookEventCategoryBlockchainAddressCreated                             UnwrapWebhookEventCategory = "blockchain_address.created"
	UnwrapWebhookEventCategoryBlockchainAddressUpdated                             UnwrapWebhookEventCategory = "blockchain_address.updated"
	UnwrapWebhookEventCategoryBlockchainOfframpTransferCreated                     UnwrapWebhookEventCategory = "blockchain_offramp_transfer.created"
	UnwrapWebhookEventCategoryBlockchainOfframpTransferUpdated                     UnwrapWebhookEventCategory = "blockchain_offramp_transfer.updated"
	UnwrapWebhookEventCategoryBlockchainOnrampTransferCreated                      UnwrapWebhookEventCategory = "blockchain_onramp_transfer.created"
	UnwrapWebhookEventCategoryBlockchainOnrampTransferUpdated                      UnwrapWebhookEventCategory = "blockchain_onramp_transfer.updated"
	UnwrapWebhookEventCategoryBookkeepingAccountCreated                            UnwrapWebhookEventCategory = "bookkeeping_account.created"
	UnwrapWebhookEventCategoryBookkeepingAccountUpdated                            UnwrapWebhookEventCategory = "bookkeeping_account.updated"
	UnwrapWebhookEventCategoryBookkeepingEntrySetUpdated                           UnwrapWebhookEventCategory = "bookkeeping_entry_set.updated"
	UnwrapWebhookEventCategoryCardCreated                                          UnwrapWebhookEventCategory = "card.created"
	UnwrapWebhookEventCategoryCardUpdated                                          UnwrapWebhookEventCategory = "card.updated"
	UnwrapWebhookEventCategoryCardPaymentCreated                                   UnwrapWebhookEventCategory = "card_payment.created"
	UnwrapWebhookEventCategoryCardPaymentUpdated                                   UnwrapWebhookEventCategory = "card_payment.updated"
	UnwrapWebhookEventCategoryCardPurchaseSupplementCreated                        UnwrapWebhookEventCategory = "card_purchase_supplement.created"
	UnwrapWebhookEventCategoryCardProfileCreated                                   UnwrapWebhookEventCategory = "card_profile.created"
	UnwrapWebhookEventCategoryCardProfileUpdated                                   UnwrapWebhookEventCategory = "card_profile.updated"
	UnwrapWebhookEventCategoryCardDisputeCreated                                   UnwrapWebhookEventCategory = "card_dispute.created"
	UnwrapWebhookEventCategoryCardDisputeUpdated                                   UnwrapWebhookEventCategory = "card_dispute.updated"
	UnwrapWebhookEventCategoryCheckDepositCreated                                  UnwrapWebhookEventCategory = "check_deposit.created"
	UnwrapWebhookEventCategoryCheckDepositUpdated                                  UnwrapWebhookEventCategory = "check_deposit.updated"
	UnwrapWebhookEventCategoryCheckTransferCreated                                 UnwrapWebhookEventCategory = "check_transfer.created"
	UnwrapWebhookEventCategoryCheckTransferUpdated                                 UnwrapWebhookEventCategory = "check_transfer.updated"
	UnwrapWebhookEventCategoryDeclinedTransactionCreated                           UnwrapWebhookEventCategory = "declined_transaction.created"
	UnwrapWebhookEventCategoryDigitalCardProfileCreated                            UnwrapWebhookEventCategory = "digital_card_profile.created"
	UnwrapWebhookEventCategoryDigitalCardProfileUpdated                            UnwrapWebhookEventCategory = "digital_card_profile.updated"
	UnwrapWebhookEventCategoryDigitalWalletTokenCreated                            UnwrapWebhookEventCategory = "digital_wallet_token.created"
	UnwrapWebhookEventCategoryDigitalWalletTokenUpdated                            UnwrapWebhookEventCategory = "digital_wallet_token.updated"
	UnwrapWebhookEventCategoryEntityCreated                                        UnwrapWebhookEventCategory = "entity.created"
	UnwrapWebhookEventCategoryEntityUpdated                                        UnwrapWebhookEventCategory = "entity.updated"
	UnwrapWebhookEventCategoryEventSubscriptionCreated                             UnwrapWebhookEventCategory = "event_subscription.created"
	UnwrapWebhookEventCategoryEventSubscriptionUpdated                             UnwrapWebhookEventCategory = "event_subscription.updated"
	UnwrapWebhookEventCategoryExportCreated                                        UnwrapWebhookEventCategory = "export.created"
	UnwrapWebhookEventCategoryExportUpdated                                        UnwrapWebhookEventCategory = "export.updated"
	UnwrapWebhookEventCategoryExternalAccountCreated                               UnwrapWebhookEventCategory = "external_account.created"
	UnwrapWebhookEventCategoryExternalAccountUpdated                               UnwrapWebhookEventCategory = "external_account.updated"
	UnwrapWebhookEventCategoryFednowTransferCreated                                UnwrapWebhookEventCategory = "fednow_transfer.created"
	UnwrapWebhookEventCategoryFednowTransferUpdated                                UnwrapWebhookEventCategory = "fednow_transfer.updated"
	UnwrapWebhookEventCategoryFileCreated                                          UnwrapWebhookEventCategory = "file.created"
	UnwrapWebhookEventCategoryGroupUpdated                                         UnwrapWebhookEventCategory = "group.updated"
	UnwrapWebhookEventCategoryGroupHeartbeat                                       UnwrapWebhookEventCategory = "group.heartbeat"
	UnwrapWebhookEventCategoryInboundACHTransferCreated                            UnwrapWebhookEventCategory = "inbound_ach_transfer.created"
	UnwrapWebhookEventCategoryInboundACHTransferUpdated                            UnwrapWebhookEventCategory = "inbound_ach_transfer.updated"
	UnwrapWebhookEventCategoryInboundACHTransferReturnCreated                      UnwrapWebhookEventCategory = "inbound_ach_transfer_return.created"
	UnwrapWebhookEventCategoryInboundACHTransferReturnUpdated                      UnwrapWebhookEventCategory = "inbound_ach_transfer_return.updated"
	UnwrapWebhookEventCategoryInboundCheckDepositCreated                           UnwrapWebhookEventCategory = "inbound_check_deposit.created"
	UnwrapWebhookEventCategoryInboundCheckDepositUpdated                           UnwrapWebhookEventCategory = "inbound_check_deposit.updated"
	UnwrapWebhookEventCategoryInboundFednowTransferCreated                         UnwrapWebhookEventCategory = "inbound_fednow_transfer.created"
	UnwrapWebhookEventCategoryInboundFednowTransferUpdated                         UnwrapWebhookEventCategory = "inbound_fednow_transfer.updated"
	UnwrapWebhookEventCategoryInboundMailItemCreated                               UnwrapWebhookEventCategory = "inbound_mail_item.created"
	UnwrapWebhookEventCategoryInboundMailItemUpdated                               UnwrapWebhookEventCategory = "inbound_mail_item.updated"
	UnwrapWebhookEventCategoryInboundRealTimePaymentsTransferCreated               UnwrapWebhookEventCategory = "inbound_real_time_payments_transfer.created"
	UnwrapWebhookEventCategoryInboundRealTimePaymentsTransferUpdated               UnwrapWebhookEventCategory = "inbound_real_time_payments_transfer.updated"
	UnwrapWebhookEventCategoryInboundWireDrawdownRequestCreated                    UnwrapWebhookEventCategory = "inbound_wire_drawdown_request.created"
	UnwrapWebhookEventCategoryInboundWireTransferCreated                           UnwrapWebhookEventCategory = "inbound_wire_transfer.created"
	UnwrapWebhookEventCategoryInboundWireTransferUpdated                           UnwrapWebhookEventCategory = "inbound_wire_transfer.updated"
	UnwrapWebhookEventCategoryIntrafiAccountEnrollmentCreated                      UnwrapWebhookEventCategory = "intrafi_account_enrollment.created"
	UnwrapWebhookEventCategoryIntrafiAccountEnrollmentUpdated                      UnwrapWebhookEventCategory = "intrafi_account_enrollment.updated"
	UnwrapWebhookEventCategoryIntrafiExclusionCreated                              UnwrapWebhookEventCategory = "intrafi_exclusion.created"
	UnwrapWebhookEventCategoryIntrafiExclusionUpdated                              UnwrapWebhookEventCategory = "intrafi_exclusion.updated"
	UnwrapWebhookEventCategoryLoanApplicationCreated                               UnwrapWebhookEventCategory = "loan_application.created"
	UnwrapWebhookEventCategoryLoanApplicationUpdated                               UnwrapWebhookEventCategory = "loan_application.updated"
	UnwrapWebhookEventCategoryLoanDistributionCreated                              UnwrapWebhookEventCategory = "loan_distribution.created"
	UnwrapWebhookEventCategoryLoanOfferCreated                                     UnwrapWebhookEventCategory = "loan_offer.created"
	UnwrapWebhookEventCategoryLoanOfferUpdated                                     UnwrapWebhookEventCategory = "loan_offer.updated"
	UnwrapWebhookEventCategoryLoanPurchaseCreated                                  UnwrapWebhookEventCategory = "loan_purchase.created"
	UnwrapWebhookEventCategoryLockboxCreated                                       UnwrapWebhookEventCategory = "lockbox.created"
	UnwrapWebhookEventCategoryLockboxUpdated                                       UnwrapWebhookEventCategory = "lockbox.updated"
	UnwrapWebhookEventCategoryOAuthConnectionCreated                               UnwrapWebhookEventCategory = "oauth_connection.created"
	UnwrapWebhookEventCategoryOAuthConnectionDeactivated                           UnwrapWebhookEventCategory = "oauth_connection.deactivated"
	UnwrapWebhookEventCategoryCardPushTransferCreated                              UnwrapWebhookEventCategory = "card_push_transfer.created"
	UnwrapWebhookEventCategoryCardPushTransferUpdated                              UnwrapWebhookEventCategory = "card_push_transfer.updated"
	UnwrapWebhookEventCategoryCardValidationCreated                                UnwrapWebhookEventCategory = "card_validation.created"
	UnwrapWebhookEventCategoryCardValidationUpdated                                UnwrapWebhookEventCategory = "card_validation.updated"
	UnwrapWebhookEventCategoryPendingTransactionCreated                            UnwrapWebhookEventCategory = "pending_transaction.created"
	UnwrapWebhookEventCategoryPendingTransactionUpdated                            UnwrapWebhookEventCategory = "pending_transaction.updated"
	UnwrapWebhookEventCategoryPhysicalCardCreated                                  UnwrapWebhookEventCategory = "physical_card.created"
	UnwrapWebhookEventCategoryPhysicalCardUpdated                                  UnwrapWebhookEventCategory = "physical_card.updated"
	UnwrapWebhookEventCategoryPhysicalCardProfileCreated                           UnwrapWebhookEventCategory = "physical_card_profile.created"
	UnwrapWebhookEventCategoryPhysicalCardProfileUpdated                           UnwrapWebhookEventCategory = "physical_card_profile.updated"
	UnwrapWebhookEventCategoryPhysicalCheckCreated                                 UnwrapWebhookEventCategory = "physical_check.created"
	UnwrapWebhookEventCategoryPhysicalCheckUpdated                                 UnwrapWebhookEventCategory = "physical_check.updated"
	UnwrapWebhookEventCategoryProgramCreated                                       UnwrapWebhookEventCategory = "program.created"
	UnwrapWebhookEventCategoryProgramUpdated                                       UnwrapWebhookEventCategory = "program.updated"
	UnwrapWebhookEventCategoryProofOfAuthorizationRequestCreated                   UnwrapWebhookEventCategory = "proof_of_authorization_request.created"
	UnwrapWebhookEventCategoryProofOfAuthorizationRequestUpdated                   UnwrapWebhookEventCategory = "proof_of_authorization_request.updated"
	UnwrapWebhookEventCategoryRealTimeDecisionCardAuthorizationRequested           UnwrapWebhookEventCategory = "real_time_decision.card_authorization_requested"
	UnwrapWebhookEventCategoryRealTimeDecisionCardBalanceInquiryRequested          UnwrapWebhookEventCategory = "real_time_decision.card_balance_inquiry_requested"
	UnwrapWebhookEventCategoryRealTimeDecisionDigitalWalletTokenRequested          UnwrapWebhookEventCategory = "real_time_decision.digital_wallet_token_requested"
	UnwrapWebhookEventCategoryRealTimeDecisionDigitalWalletAuthenticationRequested UnwrapWebhookEventCategory = "real_time_decision.digital_wallet_authentication_requested"
	UnwrapWebhookEventCategoryRealTimeDecisionCardAuthenticationRequested          UnwrapWebhookEventCategory = "real_time_decision.card_authentication_requested"
	UnwrapWebhookEventCategoryRealTimeDecisionCardAuthenticationChallengeRequested UnwrapWebhookEventCategory = "real_time_decision.card_authentication_challenge_requested"
	UnwrapWebhookEventCategoryRealTimePaymentsTransferCreated                      UnwrapWebhookEventCategory = "real_time_payments_transfer.created"
	UnwrapWebhookEventCategoryRealTimePaymentsTransferUpdated                      UnwrapWebhookEventCategory = "real_time_payments_transfer.updated"
	UnwrapWebhookEventCategoryRealTimePaymentsRequestForPaymentCreated             UnwrapWebhookEventCategory = "real_time_payments_request_for_payment.created"
	UnwrapWebhookEventCategoryRealTimePaymentsRequestForPaymentUpdated             UnwrapWebhookEventCategory = "real_time_payments_request_for_payment.updated"
	UnwrapWebhookEventCategorySwiftTransferCreated                                 UnwrapWebhookEventCategory = "swift_transfer.created"
	UnwrapWebhookEventCategorySwiftTransferUpdated                                 UnwrapWebhookEventCategory = "swift_transfer.updated"
	UnwrapWebhookEventCategoryTransactionCreated                                   UnwrapWebhookEventCategory = "transaction.created"
	UnwrapWebhookEventCategoryWireDrawdownRequestCreated                           UnwrapWebhookEventCategory = "wire_drawdown_request.created"
	UnwrapWebhookEventCategoryWireDrawdownRequestUpdated                           UnwrapWebhookEventCategory = "wire_drawdown_request.updated"
	UnwrapWebhookEventCategoryWireTransferCreated                                  UnwrapWebhookEventCategory = "wire_transfer.created"
	UnwrapWebhookEventCategoryWireTransferUpdated                                  UnwrapWebhookEventCategory = "wire_transfer.updated"
)

// IsKnown reports whether UnwrapWebhookEventCategory is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r UnwrapWebhookEventCategory) IsKnown() bool {
	switch r {
	case UnwrapWebhookEventCategoryAccountCreated, UnwrapWebhookEventCategoryAccountUpdated, UnwrapWebhookEventCategoryAccountNumberCreated, UnwrapWebhookEventCategoryAccountNumberUpdated, UnwrapWebhookEventCategoryAccountStatementCreated, UnwrapWebhookEventCategoryAccountTransferCreated, UnwrapWebhookEventCategoryAccountTransferUpdated, UnwrapWebhookEventCategoryACHPrenotificationCreated, UnwrapWebhookEventCategoryACHPrenotificationUpdated, UnwrapWebhookEventCategoryACHTransferCreated, UnwrapWebhookEventCategoryACHTransferUpdated, UnwrapWebhookEventCategoryBlockchainAddressCreated, UnwrapWebhookEventCategoryBlockchainAddressUpdated, UnwrapWebhookEventCategoryBlockchainOfframpTransferCreated, UnwrapWebhookEventCategoryBlockchainOfframpTransferUpdated, UnwrapWebhookEventCategoryBlockchainOnrampTransferCreated, UnwrapWebhookEventCategoryBlockchainOnrampTransferUpdated, UnwrapWebhookEventCategoryBookkeepingAccountCreated, UnwrapWebhookEventCategoryBookkeepingAccountUpdated, UnwrapWebhookEventCategoryBookkeepingEntrySetUpdated, UnwrapWebhookEventCategoryCardCreated, UnwrapWebhookEventCategoryCardUpdated, UnwrapWebhookEventCategoryCardPaymentCreated, UnwrapWebhookEventCategoryCardPaymentUpdated, UnwrapWebhookEventCategoryCardPurchaseSupplementCreated, UnwrapWebhookEventCategoryCardProfileCreated, UnwrapWebhookEventCategoryCardProfileUpdated, UnwrapWebhookEventCategoryCardDisputeCreated, UnwrapWebhookEventCategoryCardDisputeUpdated, UnwrapWebhookEventCategoryCheckDepositCreated, UnwrapWebhookEventCategoryCheckDepositUpdated, UnwrapWebhookEventCategoryCheckTransferCreated, UnwrapWebhookEventCategoryCheckTransferUpdated, UnwrapWebhookEventCategoryDeclinedTransactionCreated, UnwrapWebhookEventCategoryDigitalCardProfileCreated, UnwrapWebhookEventCategoryDigitalCardProfileUpdated, UnwrapWebhookEventCategoryDigitalWalletTokenCreated, UnwrapWebhookEventCategoryDigitalWalletTokenUpdated, UnwrapWebhookEventCategoryEntityCreated, UnwrapWebhookEventCategoryEntityUpdated, UnwrapWebhookEventCategoryEventSubscriptionCreated, UnwrapWebhookEventCategoryEventSubscriptionUpdated, UnwrapWebhookEventCategoryExportCreated, UnwrapWebhookEventCategoryExportUpdated, UnwrapWebhookEventCategoryExternalAccountCreated, UnwrapWebhookEventCategoryExternalAccountUpdated, UnwrapWebhookEventCategoryFednowTransferCreated, UnwrapWebhookEventCategoryFednowTransferUpdated, UnwrapWebhookEventCategoryFileCreated, UnwrapWebhookEventCategoryGroupUpdated, UnwrapWebhookEventCategoryGroupHeartbeat, UnwrapWebhookEventCategoryInboundACHTransferCreated, UnwrapWebhookEventCategoryInboundACHTransferUpdated, UnwrapWebhookEventCategoryInboundACHTransferReturnCreated, UnwrapWebhookEventCategoryInboundACHTransferReturnUpdated, UnwrapWebhookEventCategoryInboundCheckDepositCreated, UnwrapWebhookEventCategoryInboundCheckDepositUpdated, UnwrapWebhookEventCategoryInboundFednowTransferCreated, UnwrapWebhookEventCategoryInboundFednowTransferUpdated, UnwrapWebhookEventCategoryInboundMailItemCreated, UnwrapWebhookEventCategoryInboundMailItemUpdated, UnwrapWebhookEventCategoryInboundRealTimePaymentsTransferCreated, UnwrapWebhookEventCategoryInboundRealTimePaymentsTransferUpdated, UnwrapWebhookEventCategoryInboundWireDrawdownRequestCreated, UnwrapWebhookEventCategoryInboundWireTransferCreated, UnwrapWebhookEventCategoryInboundWireTransferUpdated, UnwrapWebhookEventCategoryIntrafiAccountEnrollmentCreated, UnwrapWebhookEventCategoryIntrafiAccountEnrollmentUpdated, UnwrapWebhookEventCategoryIntrafiExclusionCreated, UnwrapWebhookEventCategoryIntrafiExclusionUpdated, UnwrapWebhookEventCategoryLoanApplicationCreated, UnwrapWebhookEventCategoryLoanApplicationUpdated, UnwrapWebhookEventCategoryLoanDistributionCreated, UnwrapWebhookEventCategoryLoanOfferCreated, UnwrapWebhookEventCategoryLoanOfferUpdated, UnwrapWebhookEventCategoryLoanPurchaseCreated, UnwrapWebhookEventCategoryLockboxCreated, UnwrapWebhookEventCategoryLockboxUpdated, UnwrapWebhookEventCategoryOAuthConnectionCreated, UnwrapWebhookEventCategoryOAuthConnectionDeactivated, UnwrapWebhookEventCategoryCardPushTransferCreated, UnwrapWebhookEventCategoryCardPushTransferUpdated, UnwrapWebhookEventCategoryCardValidationCreated, UnwrapWebhookEventCategoryCardValidationUpdated, UnwrapWebhookEventCategoryPendingTransactionCreated, UnwrapWebhookEventCategoryPendingTransactionUpdated, UnwrapWebhookEventCategoryPhysicalCardCreated, UnwrapWebhookEventCategoryPhysicalCardUpdated, UnwrapWebhookEventCategoryPhysicalCardProfileCreated, UnwrapWebhookEventCategoryPhysicalCardProfileUpdated, UnwrapWebhookEventCategoryPhysicalCheckCreated, UnwrapWebhookEventCategoryPhysicalCheckUpdated, UnwrapWebhookEventCategoryProgramCreated, UnwrapWebhookEventCategoryProgramUpdated, UnwrapWebhookEventCategoryProofOfAuthorizationRequestCreated, UnwrapWebhookEventCategoryProofOfAuthorizationRequestUpdated, UnwrapWebhookEventCategoryRealTimeDecisionCardAuthorizationRequested, UnwrapWebhookEventCategoryRealTimeDecisionCardBalanceInquiryRequested, UnwrapWebhookEventCategoryRealTimeDecisionDigitalWalletTokenRequested, UnwrapWebhookEventCategoryRealTimeDecisionDigitalWalletAuthenticationRequested, UnwrapWebhookEventCategoryRealTimeDecisionCardAuthenticationRequested, UnwrapWebhookEventCategoryRealTimeDecisionCardAuthenticationChallengeRequested, UnwrapWebhookEventCategoryRealTimePaymentsTransferCreated, UnwrapWebhookEventCategoryRealTimePaymentsTransferUpdated, UnwrapWebhookEventCategoryRealTimePaymentsRequestForPaymentCreated, UnwrapWebhookEventCategoryRealTimePaymentsRequestForPaymentUpdated, UnwrapWebhookEventCategorySwiftTransferCreated, UnwrapWebhookEventCategorySwiftTransferUpdated, UnwrapWebhookEventCategoryTransactionCreated, UnwrapWebhookEventCategoryWireDrawdownRequestCreated, UnwrapWebhookEventCategoryWireDrawdownRequestUpdated, UnwrapWebhookEventCategoryWireTransferCreated, UnwrapWebhookEventCategoryWireTransferUpdated:
		return true
	}
	return false
}

// UnwrapWebhookEventType A constant representing the object's type. For this
// resource it will always be
// `event`.
type UnwrapWebhookEventType string

const (
	UnwrapWebhookEventTypeEvent UnwrapWebhookEventType = "event"
)

// IsKnown reports whether UnwrapWebhookEventType is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r UnwrapWebhookEventType) IsKnown() bool {
	return r == UnwrapWebhookEventTypeEvent
}

// EventListParamsCategoryIn models an Increase API object.
type EventListParamsCategoryIn string

const (
	EventListParamsCategoryInAccountCreated                                       EventListParamsCategoryIn = "account.created"
	EventListParamsCategoryInAccountUpdated                                       EventListParamsCategoryIn = "account.updated"
	EventListParamsCategoryInAccountNumberCreated                                 EventListParamsCategoryIn = "account_number.created"
	EventListParamsCategoryInAccountNumberUpdated                                 EventListParamsCategoryIn = "account_number.updated"
	EventListParamsCategoryInAccountStatementCreated                              EventListParamsCategoryIn = "account_statement.created"
	EventListParamsCategoryInAccountTransferCreated                               EventListParamsCategoryIn = "account_transfer.created"
	EventListParamsCategoryInAccountTransferUpdated                               EventListParamsCategoryIn = "account_transfer.updated"
	EventListParamsCategoryInACHPrenotificationCreated                            EventListParamsCategoryIn = "ach_prenotification.created"
	EventListParamsCategoryInACHPrenotificationUpdated                            EventListParamsCategoryIn = "ach_prenotification.updated"
	EventListParamsCategoryInACHTransferCreated                                   EventListParamsCategoryIn = "ach_transfer.created"
	EventListParamsCategoryInACHTransferUpdated                                   EventListParamsCategoryIn = "ach_transfer.updated"
	EventListParamsCategoryInBlockchainAddressCreated                             EventListParamsCategoryIn = "blockchain_address.created"
	EventListParamsCategoryInBlockchainAddressUpdated                             EventListParamsCategoryIn = "blockchain_address.updated"
	EventListParamsCategoryInBlockchainOfframpTransferCreated                     EventListParamsCategoryIn = "blockchain_offramp_transfer.created"
	EventListParamsCategoryInBlockchainOfframpTransferUpdated                     EventListParamsCategoryIn = "blockchain_offramp_transfer.updated"
	EventListParamsCategoryInBlockchainOnrampTransferCreated                      EventListParamsCategoryIn = "blockchain_onramp_transfer.created"
	EventListParamsCategoryInBlockchainOnrampTransferUpdated                      EventListParamsCategoryIn = "blockchain_onramp_transfer.updated"
	EventListParamsCategoryInBookkeepingAccountCreated                            EventListParamsCategoryIn = "bookkeeping_account.created"
	EventListParamsCategoryInBookkeepingAccountUpdated                            EventListParamsCategoryIn = "bookkeeping_account.updated"
	EventListParamsCategoryInBookkeepingEntrySetUpdated                           EventListParamsCategoryIn = "bookkeeping_entry_set.updated"
	EventListParamsCategoryInCardCreated                                          EventListParamsCategoryIn = "card.created"
	EventListParamsCategoryInCardUpdated                                          EventListParamsCategoryIn = "card.updated"
	EventListParamsCategoryInCardPaymentCreated                                   EventListParamsCategoryIn = "card_payment.created"
	EventListParamsCategoryInCardPaymentUpdated                                   EventListParamsCategoryIn = "card_payment.updated"
	EventListParamsCategoryInCardPurchaseSupplementCreated                        EventListParamsCategoryIn = "card_purchase_supplement.created"
	EventListParamsCategoryInCardProfileCreated                                   EventListParamsCategoryIn = "card_profile.created"
	EventListParamsCategoryInCardProfileUpdated                                   EventListParamsCategoryIn = "card_profile.updated"
	EventListParamsCategoryInCardDisputeCreated                                   EventListParamsCategoryIn = "card_dispute.created"
	EventListParamsCategoryInCardDisputeUpdated                                   EventListParamsCategoryIn = "card_dispute.updated"
	EventListParamsCategoryInCheckDepositCreated                                  EventListParamsCategoryIn = "check_deposit.created"
	EventListParamsCategoryInCheckDepositUpdated                                  EventListParamsCategoryIn = "check_deposit.updated"
	EventListParamsCategoryInCheckTransferCreated                                 EventListParamsCategoryIn = "check_transfer.created"
	EventListParamsCategoryInCheckTransferUpdated                                 EventListParamsCategoryIn = "check_transfer.updated"
	EventListParamsCategoryInDeclinedTransactionCreated                           EventListParamsCategoryIn = "declined_transaction.created"
	EventListParamsCategoryInDigitalCardProfileCreated                            EventListParamsCategoryIn = "digital_card_profile.created"
	EventListParamsCategoryInDigitalCardProfileUpdated                            EventListParamsCategoryIn = "digital_card_profile.updated"
	EventListParamsCategoryInDigitalWalletTokenCreated                            EventListParamsCategoryIn = "digital_wallet_token.created"
	EventListParamsCategoryInDigitalWalletTokenUpdated                            EventListParamsCategoryIn = "digital_wallet_token.updated"
	EventListParamsCategoryInEntityCreated                                        EventListParamsCategoryIn = "entity.created"
	EventListParamsCategoryInEntityUpdated                                        EventListParamsCategoryIn = "entity.updated"
	EventListParamsCategoryInEventSubscriptionCreated                             EventListParamsCategoryIn = "event_subscription.created"
	EventListParamsCategoryInEventSubscriptionUpdated                             EventListParamsCategoryIn = "event_subscription.updated"
	EventListParamsCategoryInExportCreated                                        EventListParamsCategoryIn = "export.created"
	EventListParamsCategoryInExportUpdated                                        EventListParamsCategoryIn = "export.updated"
	EventListParamsCategoryInExternalAccountCreated                               EventListParamsCategoryIn = "external_account.created"
	EventListParamsCategoryInExternalAccountUpdated                               EventListParamsCategoryIn = "external_account.updated"
	EventListParamsCategoryInFednowTransferCreated                                EventListParamsCategoryIn = "fednow_transfer.created"
	EventListParamsCategoryInFednowTransferUpdated                                EventListParamsCategoryIn = "fednow_transfer.updated"
	EventListParamsCategoryInFileCreated                                          EventListParamsCategoryIn = "file.created"
	EventListParamsCategoryInGroupUpdated                                         EventListParamsCategoryIn = "group.updated"
	EventListParamsCategoryInGroupHeartbeat                                       EventListParamsCategoryIn = "group.heartbeat"
	EventListParamsCategoryInInboundACHTransferCreated                            EventListParamsCategoryIn = "inbound_ach_transfer.created"
	EventListParamsCategoryInInboundACHTransferUpdated                            EventListParamsCategoryIn = "inbound_ach_transfer.updated"
	EventListParamsCategoryInInboundACHTransferReturnCreated                      EventListParamsCategoryIn = "inbound_ach_transfer_return.created"
	EventListParamsCategoryInInboundACHTransferReturnUpdated                      EventListParamsCategoryIn = "inbound_ach_transfer_return.updated"
	EventListParamsCategoryInInboundCheckDepositCreated                           EventListParamsCategoryIn = "inbound_check_deposit.created"
	EventListParamsCategoryInInboundCheckDepositUpdated                           EventListParamsCategoryIn = "inbound_check_deposit.updated"
	EventListParamsCategoryInInboundFednowTransferCreated                         EventListParamsCategoryIn = "inbound_fednow_transfer.created"
	EventListParamsCategoryInInboundFednowTransferUpdated                         EventListParamsCategoryIn = "inbound_fednow_transfer.updated"
	EventListParamsCategoryInInboundMailItemCreated                               EventListParamsCategoryIn = "inbound_mail_item.created"
	EventListParamsCategoryInInboundMailItemUpdated                               EventListParamsCategoryIn = "inbound_mail_item.updated"
	EventListParamsCategoryInInboundRealTimePaymentsTransferCreated               EventListParamsCategoryIn = "inbound_real_time_payments_transfer.created"
	EventListParamsCategoryInInboundRealTimePaymentsTransferUpdated               EventListParamsCategoryIn = "inbound_real_time_payments_transfer.updated"
	EventListParamsCategoryInInboundWireDrawdownRequestCreated                    EventListParamsCategoryIn = "inbound_wire_drawdown_request.created"
	EventListParamsCategoryInInboundWireTransferCreated                           EventListParamsCategoryIn = "inbound_wire_transfer.created"
	EventListParamsCategoryInInboundWireTransferUpdated                           EventListParamsCategoryIn = "inbound_wire_transfer.updated"
	EventListParamsCategoryInIntrafiAccountEnrollmentCreated                      EventListParamsCategoryIn = "intrafi_account_enrollment.created"
	EventListParamsCategoryInIntrafiAccountEnrollmentUpdated                      EventListParamsCategoryIn = "intrafi_account_enrollment.updated"
	EventListParamsCategoryInIntrafiExclusionCreated                              EventListParamsCategoryIn = "intrafi_exclusion.created"
	EventListParamsCategoryInIntrafiExclusionUpdated                              EventListParamsCategoryIn = "intrafi_exclusion.updated"
	EventListParamsCategoryInLoanApplicationCreated                               EventListParamsCategoryIn = "loan_application.created"
	EventListParamsCategoryInLoanApplicationUpdated                               EventListParamsCategoryIn = "loan_application.updated"
	EventListParamsCategoryInLoanDistributionCreated                              EventListParamsCategoryIn = "loan_distribution.created"
	EventListParamsCategoryInLoanOfferCreated                                     EventListParamsCategoryIn = "loan_offer.created"
	EventListParamsCategoryInLoanOfferUpdated                                     EventListParamsCategoryIn = "loan_offer.updated"
	EventListParamsCategoryInLoanPurchaseCreated                                  EventListParamsCategoryIn = "loan_purchase.created"
	EventListParamsCategoryInLockboxCreated                                       EventListParamsCategoryIn = "lockbox.created"
	EventListParamsCategoryInLockboxUpdated                                       EventListParamsCategoryIn = "lockbox.updated"
	EventListParamsCategoryInOAuthConnectionCreated                               EventListParamsCategoryIn = "oauth_connection.created"
	EventListParamsCategoryInOAuthConnectionDeactivated                           EventListParamsCategoryIn = "oauth_connection.deactivated"
	EventListParamsCategoryInCardPushTransferCreated                              EventListParamsCategoryIn = "card_push_transfer.created"
	EventListParamsCategoryInCardPushTransferUpdated                              EventListParamsCategoryIn = "card_push_transfer.updated"
	EventListParamsCategoryInCardValidationCreated                                EventListParamsCategoryIn = "card_validation.created"
	EventListParamsCategoryInCardValidationUpdated                                EventListParamsCategoryIn = "card_validation.updated"
	EventListParamsCategoryInPendingTransactionCreated                            EventListParamsCategoryIn = "pending_transaction.created"
	EventListParamsCategoryInPendingTransactionUpdated                            EventListParamsCategoryIn = "pending_transaction.updated"
	EventListParamsCategoryInPhysicalCardCreated                                  EventListParamsCategoryIn = "physical_card.created"
	EventListParamsCategoryInPhysicalCardUpdated                                  EventListParamsCategoryIn = "physical_card.updated"
	EventListParamsCategoryInPhysicalCardProfileCreated                           EventListParamsCategoryIn = "physical_card_profile.created"
	EventListParamsCategoryInPhysicalCardProfileUpdated                           EventListParamsCategoryIn = "physical_card_profile.updated"
	EventListParamsCategoryInPhysicalCheckCreated                                 EventListParamsCategoryIn = "physical_check.created"
	EventListParamsCategoryInPhysicalCheckUpdated                                 EventListParamsCategoryIn = "physical_check.updated"
	EventListParamsCategoryInProgramCreated                                       EventListParamsCategoryIn = "program.created"
	EventListParamsCategoryInProgramUpdated                                       EventListParamsCategoryIn = "program.updated"
	EventListParamsCategoryInProofOfAuthorizationRequestCreated                   EventListParamsCategoryIn = "proof_of_authorization_request.created"
	EventListParamsCategoryInProofOfAuthorizationRequestUpdated                   EventListParamsCategoryIn = "proof_of_authorization_request.updated"
	EventListParamsCategoryInRealTimeDecisionCardAuthorizationRequested           EventListParamsCategoryIn = "real_time_decision.card_authorization_requested"
	EventListParamsCategoryInRealTimeDecisionCardBalanceInquiryRequested          EventListParamsCategoryIn = "real_time_decision.card_balance_inquiry_requested"
	EventListParamsCategoryInRealTimeDecisionDigitalWalletTokenRequested          EventListParamsCategoryIn = "real_time_decision.digital_wallet_token_requested"
	EventListParamsCategoryInRealTimeDecisionDigitalWalletAuthenticationRequested EventListParamsCategoryIn = "real_time_decision.digital_wallet_authentication_requested"
	EventListParamsCategoryInRealTimeDecisionCardAuthenticationRequested          EventListParamsCategoryIn = "real_time_decision.card_authentication_requested"
	EventListParamsCategoryInRealTimeDecisionCardAuthenticationChallengeRequested EventListParamsCategoryIn = "real_time_decision.card_authentication_challenge_requested"
	EventListParamsCategoryInRealTimePaymentsTransferCreated                      EventListParamsCategoryIn = "real_time_payments_transfer.created"
	EventListParamsCategoryInRealTimePaymentsTransferUpdated                      EventListParamsCategoryIn = "real_time_payments_transfer.updated"
	EventListParamsCategoryInRealTimePaymentsRequestForPaymentCreated             EventListParamsCategoryIn = "real_time_payments_request_for_payment.created"
	EventListParamsCategoryInRealTimePaymentsRequestForPaymentUpdated             EventListParamsCategoryIn = "real_time_payments_request_for_payment.updated"
	EventListParamsCategoryInSwiftTransferCreated                                 EventListParamsCategoryIn = "swift_transfer.created"
	EventListParamsCategoryInSwiftTransferUpdated                                 EventListParamsCategoryIn = "swift_transfer.updated"
	EventListParamsCategoryInTransactionCreated                                   EventListParamsCategoryIn = "transaction.created"
	EventListParamsCategoryInWireDrawdownRequestCreated                           EventListParamsCategoryIn = "wire_drawdown_request.created"
	EventListParamsCategoryInWireDrawdownRequestUpdated                           EventListParamsCategoryIn = "wire_drawdown_request.updated"
	EventListParamsCategoryInWireTransferCreated                                  EventListParamsCategoryIn = "wire_transfer.created"
	EventListParamsCategoryInWireTransferUpdated                                  EventListParamsCategoryIn = "wire_transfer.updated"
)

// IsKnown reports whether EventListParamsCategoryIn is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EventListParamsCategoryIn) IsKnown() bool {
	switch r {
	case EventListParamsCategoryInAccountCreated, EventListParamsCategoryInAccountUpdated, EventListParamsCategoryInAccountNumberCreated, EventListParamsCategoryInAccountNumberUpdated, EventListParamsCategoryInAccountStatementCreated, EventListParamsCategoryInAccountTransferCreated, EventListParamsCategoryInAccountTransferUpdated, EventListParamsCategoryInACHPrenotificationCreated, EventListParamsCategoryInACHPrenotificationUpdated, EventListParamsCategoryInACHTransferCreated, EventListParamsCategoryInACHTransferUpdated, EventListParamsCategoryInBlockchainAddressCreated, EventListParamsCategoryInBlockchainAddressUpdated, EventListParamsCategoryInBlockchainOfframpTransferCreated, EventListParamsCategoryInBlockchainOfframpTransferUpdated, EventListParamsCategoryInBlockchainOnrampTransferCreated, EventListParamsCategoryInBlockchainOnrampTransferUpdated, EventListParamsCategoryInBookkeepingAccountCreated, EventListParamsCategoryInBookkeepingAccountUpdated, EventListParamsCategoryInBookkeepingEntrySetUpdated, EventListParamsCategoryInCardCreated, EventListParamsCategoryInCardUpdated, EventListParamsCategoryInCardPaymentCreated, EventListParamsCategoryInCardPaymentUpdated, EventListParamsCategoryInCardPurchaseSupplementCreated, EventListParamsCategoryInCardProfileCreated, EventListParamsCategoryInCardProfileUpdated, EventListParamsCategoryInCardDisputeCreated, EventListParamsCategoryInCardDisputeUpdated, EventListParamsCategoryInCheckDepositCreated, EventListParamsCategoryInCheckDepositUpdated, EventListParamsCategoryInCheckTransferCreated, EventListParamsCategoryInCheckTransferUpdated, EventListParamsCategoryInDeclinedTransactionCreated, EventListParamsCategoryInDigitalCardProfileCreated, EventListParamsCategoryInDigitalCardProfileUpdated, EventListParamsCategoryInDigitalWalletTokenCreated, EventListParamsCategoryInDigitalWalletTokenUpdated, EventListParamsCategoryInEntityCreated, EventListParamsCategoryInEntityUpdated, EventListParamsCategoryInEventSubscriptionCreated, EventListParamsCategoryInEventSubscriptionUpdated, EventListParamsCategoryInExportCreated, EventListParamsCategoryInExportUpdated, EventListParamsCategoryInExternalAccountCreated, EventListParamsCategoryInExternalAccountUpdated, EventListParamsCategoryInFednowTransferCreated, EventListParamsCategoryInFednowTransferUpdated, EventListParamsCategoryInFileCreated, EventListParamsCategoryInGroupUpdated, EventListParamsCategoryInGroupHeartbeat, EventListParamsCategoryInInboundACHTransferCreated, EventListParamsCategoryInInboundACHTransferUpdated, EventListParamsCategoryInInboundACHTransferReturnCreated, EventListParamsCategoryInInboundACHTransferReturnUpdated, EventListParamsCategoryInInboundCheckDepositCreated, EventListParamsCategoryInInboundCheckDepositUpdated, EventListParamsCategoryInInboundFednowTransferCreated, EventListParamsCategoryInInboundFednowTransferUpdated, EventListParamsCategoryInInboundMailItemCreated, EventListParamsCategoryInInboundMailItemUpdated, EventListParamsCategoryInInboundRealTimePaymentsTransferCreated, EventListParamsCategoryInInboundRealTimePaymentsTransferUpdated, EventListParamsCategoryInInboundWireDrawdownRequestCreated, EventListParamsCategoryInInboundWireTransferCreated, EventListParamsCategoryInInboundWireTransferUpdated, EventListParamsCategoryInIntrafiAccountEnrollmentCreated, EventListParamsCategoryInIntrafiAccountEnrollmentUpdated, EventListParamsCategoryInIntrafiExclusionCreated, EventListParamsCategoryInIntrafiExclusionUpdated, EventListParamsCategoryInLoanApplicationCreated, EventListParamsCategoryInLoanApplicationUpdated, EventListParamsCategoryInLoanDistributionCreated, EventListParamsCategoryInLoanOfferCreated, EventListParamsCategoryInLoanOfferUpdated, EventListParamsCategoryInLoanPurchaseCreated, EventListParamsCategoryInLockboxCreated, EventListParamsCategoryInLockboxUpdated, EventListParamsCategoryInOAuthConnectionCreated, EventListParamsCategoryInOAuthConnectionDeactivated, EventListParamsCategoryInCardPushTransferCreated, EventListParamsCategoryInCardPushTransferUpdated, EventListParamsCategoryInCardValidationCreated, EventListParamsCategoryInCardValidationUpdated, EventListParamsCategoryInPendingTransactionCreated, EventListParamsCategoryInPendingTransactionUpdated, EventListParamsCategoryInPhysicalCardCreated, EventListParamsCategoryInPhysicalCardUpdated, EventListParamsCategoryInPhysicalCardProfileCreated, EventListParamsCategoryInPhysicalCardProfileUpdated, EventListParamsCategoryInPhysicalCheckCreated, EventListParamsCategoryInPhysicalCheckUpdated, EventListParamsCategoryInProgramCreated, EventListParamsCategoryInProgramUpdated, EventListParamsCategoryInProofOfAuthorizationRequestCreated, EventListParamsCategoryInProofOfAuthorizationRequestUpdated, EventListParamsCategoryInRealTimeDecisionCardAuthorizationRequested, EventListParamsCategoryInRealTimeDecisionCardBalanceInquiryRequested, EventListParamsCategoryInRealTimeDecisionDigitalWalletTokenRequested, EventListParamsCategoryInRealTimeDecisionDigitalWalletAuthenticationRequested, EventListParamsCategoryInRealTimeDecisionCardAuthenticationRequested, EventListParamsCategoryInRealTimeDecisionCardAuthenticationChallengeRequested, EventListParamsCategoryInRealTimePaymentsTransferCreated, EventListParamsCategoryInRealTimePaymentsTransferUpdated, EventListParamsCategoryInRealTimePaymentsRequestForPaymentCreated, EventListParamsCategoryInRealTimePaymentsRequestForPaymentUpdated, EventListParamsCategoryInSwiftTransferCreated, EventListParamsCategoryInSwiftTransferUpdated, EventListParamsCategoryInTransactionCreated, EventListParamsCategoryInWireDrawdownRequestCreated, EventListParamsCategoryInWireDrawdownRequestUpdated, EventListParamsCategoryInWireTransferCreated, EventListParamsCategoryInWireTransferUpdated:
		return true
	}
	return false
}

// EventListParamsOrderByDirection the direction to order in.
type EventListParamsOrderByDirection string

const (
	EventListParamsOrderByDirectionAscending  EventListParamsOrderByDirection = "ascending"
	EventListParamsOrderByDirectionDescending EventListParamsOrderByDirection = "descending"
)

// IsKnown reports whether EventListParamsOrderByDirection is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EventListParamsOrderByDirection) IsKnown() bool {
	switch r {
	case EventListParamsOrderByDirectionAscending, EventListParamsOrderByDirectionDescending:
		return true
	}
	return false
}

// EventListParamsOrderByField the field to order by.
type EventListParamsOrderByField string

const (
	EventListParamsOrderByFieldCreatedAt EventListParamsOrderByField = "created_at"
)

// IsKnown reports whether EventListParamsOrderByField is one of the known values
// documented for this field. Increase may add new values over time;
// your code should handle an unknown value gracefully rather than
// treating it as an error.
func (r EventListParamsOrderByField) IsKnown() bool {
	return r == EventListParamsOrderByFieldCreatedAt
}
