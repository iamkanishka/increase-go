// Package application is the application layer (use-case / service
// layer) of increase-go: it defines Client and one *XService per
// Increase resource, each a thin, strongly-typed wrapper over the
// ports.Transport port. It depends on domain (entities and
// request/response types) and ports (interfaces), never on net/http
// directly -- the default HTTP adapter,
// internal/infrastructure/transport.HTTPTransport, implements
// ports.Transport with automatic retries, idempotency-key injection,
// and structured logging.
//
// This package is not meant to be imported directly by SDK users -- the
// root increase package re-exports everything here (Client, New, every
// With* option, Error, and so on) as a stable public facade, so that
// import path stays github.com/iamkanishka/increase-go regardless of how
// the implementation underneath is organized.
package application

import (
	"github.com/iamkanishka/increase-go/internal/infrastructure/transport"
	"github.com/iamkanishka/increase-go/ports"
)

// Client is the entry point for the Increase API. Construct one with New.
type Client struct {
	Accounts                         *AccountService
	AccountNumbers                   *AccountNumberService
	AccountTransfers                 *AccountTransferService
	Cards                            *CardService
	CardPayments                     *CardPaymentService
	CardPurchaseSupplements          *CardPurchaseSupplementService
	CardDisputes                     *CardDisputeService
	PhysicalCards                    *PhysicalCardService
	DigitalCardProfiles              *DigitalCardProfileService
	PhysicalCardProfiles             *PhysicalCardProfileService
	DigitalWalletTokens              *DigitalWalletTokenService
	Transactions                     *TransactionService
	PendingTransactions              *PendingTransactionService
	DeclinedTransactions             *DeclinedTransactionService
	ACHTransfers                     *ACHTransferService
	InboundACHTransfers              *InboundACHTransferService
	ACHPrenotifications              *ACHPrenotificationService
	WireTransfers                    *WireTransferService
	InboundWireTransfers             *InboundWireTransferService
	WireDrawdownRequests             *WireDrawdownRequestService
	InboundWireDrawdownRequests      *InboundWireDrawdownRequestService
	CheckTransfers                   *CheckTransferService
	InboundCheckDeposits             *InboundCheckDepositService
	RealTimePaymentsTransfers        *RealTimePaymentsTransferService
	InboundRealTimePaymentsTransfers *InboundRealTimePaymentsTransferService
	FednowTransfers                  *FednowTransferService
	InboundFednowTransfers           *InboundFednowTransferService
	SwiftTransfers                   *SwiftTransferService
	CheckDeposits                    *CheckDepositService
	LockboxAddresses                 *LockboxAddressService
	LockboxRecipients                *LockboxRecipientService
	InboundMailItems                 *InboundMailItemService
	RoutingNumbers                   *RoutingNumberService
	ExternalAccounts                 *ExternalAccountService
	Entities                         *EntityService
	BeneficialOwners                 *BeneficialOwnerService
	SupplementalDocuments            *SupplementalDocumentService
	EntityOnboardingSessions         *EntityOnboardingSessionService
	Programs                         *ProgramService
	AccountStatements                *AccountStatementService
	Files                            *FileService
	FileLinks                        *FileLinkService
	Exports                          *ExportService
	Events                           *EventService
	EventSubscriptions               *EventSubscriptionService
	RealTimeDecisions                *RealTimeDecisionService
	Groups                           *GroupService
	OAuthApplications                *OAuthApplicationService
	OAuthConnections                 *OAuthConnectionService
	OAuthTokens                      *OAuthTokenService
	IntrafiAccountEnrollments        *IntrafiAccountEnrollmentService
	IntrafiBalances                  *IntrafiBalanceService
	IntrafiExclusions                *IntrafiExclusionService
	CardTokens                       *CardTokenService
	CardPushTransfers                *CardPushTransferService
	CardValidations                  *CardValidationService
	Simulations                      *SimulationService
}

// New builds a Client. With no options, it reads INCREASE_API_KEY from
// the environment and talks to the sandbox environment.
//
//	client := increase.New(
//		increase.WithAPIKey(os.Getenv("INCREASE_API_KEY")),
//		increase.WithEnvironment(increase.ProductionEnvironment),
//	)
func New(opts ...Option) *Client {
	cfg := newConfig(opts...)
	tr := transport.New(transport.Config{
		APIKey:     cfg.apiKey,
		BaseURL:    cfg.baseURL,
		HTTPClient: cfg.httpClient,
		MaxRetries: cfg.maxRetries,
		Logger:     cfg.logger,
		Headers:    cfg.headers,
	})
	return newClientWithTransport(tr)
}

// newClientWithTransport builds a Client around an arbitrary
// ports.Transport, bypassing the default HTTP adapter entirely. This is
// how tests substitute a fake transport; SDK users normally want New
// instead.
func newClientWithTransport(tr ports.Transport) *Client {
	c := &Client{}
	c.Accounts = newAccountService(tr)
	c.AccountNumbers = newAccountNumberService(tr)
	c.AccountTransfers = newAccountTransferService(tr)
	c.Cards = newCardService(tr)
	c.CardPayments = newCardPaymentService(tr)
	c.CardPurchaseSupplements = newCardPurchaseSupplementService(tr)
	c.CardDisputes = newCardDisputeService(tr)
	c.PhysicalCards = newPhysicalCardService(tr)
	c.DigitalCardProfiles = newDigitalCardProfileService(tr)
	c.PhysicalCardProfiles = newPhysicalCardProfileService(tr)
	c.DigitalWalletTokens = newDigitalWalletTokenService(tr)
	c.Transactions = newTransactionService(tr)
	c.PendingTransactions = newPendingTransactionService(tr)
	c.DeclinedTransactions = newDeclinedTransactionService(tr)
	c.ACHTransfers = newACHTransferService(tr)
	c.InboundACHTransfers = newInboundACHTransferService(tr)
	c.ACHPrenotifications = newACHPrenotificationService(tr)
	c.WireTransfers = newWireTransferService(tr)
	c.InboundWireTransfers = newInboundWireTransferService(tr)
	c.WireDrawdownRequests = newWireDrawdownRequestService(tr)
	c.InboundWireDrawdownRequests = newInboundWireDrawdownRequestService(tr)
	c.CheckTransfers = newCheckTransferService(tr)
	c.InboundCheckDeposits = newInboundCheckDepositService(tr)
	c.RealTimePaymentsTransfers = newRealTimePaymentsTransferService(tr)
	c.InboundRealTimePaymentsTransfers = newInboundRealTimePaymentsTransferService(tr)
	c.FednowTransfers = newFednowTransferService(tr)
	c.InboundFednowTransfers = newInboundFednowTransferService(tr)
	c.SwiftTransfers = newSwiftTransferService(tr)
	c.CheckDeposits = newCheckDepositService(tr)
	c.LockboxAddresses = newLockboxAddressService(tr)
	c.LockboxRecipients = newLockboxRecipientService(tr)
	c.InboundMailItems = newInboundMailItemService(tr)
	c.RoutingNumbers = newRoutingNumberService(tr)
	c.ExternalAccounts = newExternalAccountService(tr)
	c.Entities = newEntityService(tr)
	c.BeneficialOwners = newBeneficialOwnerService(tr)
	c.SupplementalDocuments = newSupplementalDocumentService(tr)
	c.EntityOnboardingSessions = newEntityOnboardingSessionService(tr)
	c.Programs = newProgramService(tr)
	c.AccountStatements = newAccountStatementService(tr)
	c.Files = newFileService(tr)
	c.FileLinks = newFileLinkService(tr)
	c.Exports = newExportService(tr)
	c.Events = newEventService(tr)
	c.EventSubscriptions = newEventSubscriptionService(tr)
	c.RealTimeDecisions = newRealTimeDecisionService(tr)
	c.Groups = newGroupService(tr)
	c.OAuthApplications = newOAuthApplicationService(tr)
	c.OAuthConnections = newOAuthConnectionService(tr)
	c.OAuthTokens = newOAuthTokenService(tr)
	c.IntrafiAccountEnrollments = newIntrafiAccountEnrollmentService(tr)
	c.IntrafiBalances = newIntrafiBalanceService(tr)
	c.IntrafiExclusions = newIntrafiExclusionService(tr)
	c.CardTokens = newCardTokenService(tr)
	c.CardPushTransfers = newCardPushTransferService(tr)
	c.CardValidations = newCardValidationService(tr)
	c.Simulations = newSimulationService(tr)
	return c
}
