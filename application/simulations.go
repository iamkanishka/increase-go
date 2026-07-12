package application

import "github.com/iamkanishka/increase-go/ports"

// SimulationService groups every simulation-only operation, available
// exclusively in the sandbox environment. Simulations let you drive
// objects through their lifecycle (e.g. simulate an ACH transfer being
// acknowledged and settled) without waiting on real banking rails.
type SimulationService struct {
	InterestPayments                 *SimulationInterestPaymentService
	AccountRevenuePayments           *SimulationAccountRevenuePaymentService
	CardAuthorizations               *SimulationCardAuthorizationService
	CardBalanceInquiries             *SimulationCardBalanceInquiryService
	CardAuthorizationExpirations     *SimulationCardAuthorizationExpirationService
	CardSettlements                  *SimulationCardSettlementService
	CardReversals                    *SimulationCardReversalService
	CardIncrements                   *SimulationCardIncrementService
	CardFuelConfirmations            *SimulationCardFuelConfirmationService
	CardRefunds                      *SimulationCardRefundService
	CardAuthentications              *SimulationCardAuthenticationService
	CardPurchaseSupplements          *SimulationCardPurchaseSupplementService
	CardDisputes                     *SimulationCardDisputeService
	PhysicalCards                    *SimulationPhysicalCardService
	DigitalWalletTokenRequests       *SimulationDigitalWalletTokenRequestService
	PendingTransactions              *SimulationPendingTransactionService
	ACHTransfers                     *SimulationACHTransferService
	InboundACHTransfers              *SimulationInboundACHTransferService
	WireTransfers                    *SimulationWireTransferService
	InboundWireTransfers             *SimulationInboundWireTransferService
	WireDrawdownRequests             *SimulationWireDrawdownRequestService
	InboundWireDrawdownRequests      *SimulationInboundWireDrawdownRequestService
	CheckTransfers                   *SimulationCheckTransferService
	InboundCheckDeposits             *SimulationInboundCheckDepositService
	RealTimePaymentsTransfers        *SimulationRealTimePaymentsTransferService
	InboundRealTimePaymentsTransfers *SimulationInboundRealTimePaymentsTransferService
	InboundFednowTransfers           *SimulationInboundFednowTransferService
	CheckDeposits                    *SimulationCheckDepositService
	InboundMailItems                 *SimulationInboundMailItemService
	Entities                         *SimulationEntityService
	EntityOnboardingSessions         *SimulationEntityOnboardingSessionService
	Programs                         *SimulationProgramService
	AccountStatements                *SimulationAccountStatementService
	Exports                          *SimulationExportService
	CardTokens                       *SimulationCardTokenService
}

func newSimulationService(tr ports.Transport) *SimulationService {
	s := &SimulationService{}
	s.InterestPayments = newSimulationInterestPaymentService(tr)
	s.AccountRevenuePayments = newSimulationAccountRevenuePaymentService(tr)
	s.CardAuthorizations = newSimulationCardAuthorizationService(tr)
	s.CardBalanceInquiries = newSimulationCardBalanceInquiryService(tr)
	s.CardAuthorizationExpirations = newSimulationCardAuthorizationExpirationService(tr)
	s.CardSettlements = newSimulationCardSettlementService(tr)
	s.CardReversals = newSimulationCardReversalService(tr)
	s.CardIncrements = newSimulationCardIncrementService(tr)
	s.CardFuelConfirmations = newSimulationCardFuelConfirmationService(tr)
	s.CardRefunds = newSimulationCardRefundService(tr)
	s.CardAuthentications = newSimulationCardAuthenticationService(tr)
	s.CardPurchaseSupplements = newSimulationCardPurchaseSupplementService(tr)
	s.CardDisputes = newSimulationCardDisputeService(tr)
	s.PhysicalCards = newSimulationPhysicalCardService(tr)
	s.DigitalWalletTokenRequests = newSimulationDigitalWalletTokenRequestService(tr)
	s.PendingTransactions = newSimulationPendingTransactionService(tr)
	s.ACHTransfers = newSimulationACHTransferService(tr)
	s.InboundACHTransfers = newSimulationInboundACHTransferService(tr)
	s.WireTransfers = newSimulationWireTransferService(tr)
	s.InboundWireTransfers = newSimulationInboundWireTransferService(tr)
	s.WireDrawdownRequests = newSimulationWireDrawdownRequestService(tr)
	s.InboundWireDrawdownRequests = newSimulationInboundWireDrawdownRequestService(tr)
	s.CheckTransfers = newSimulationCheckTransferService(tr)
	s.InboundCheckDeposits = newSimulationInboundCheckDepositService(tr)
	s.RealTimePaymentsTransfers = newSimulationRealTimePaymentsTransferService(tr)
	s.InboundRealTimePaymentsTransfers = newSimulationInboundRealTimePaymentsTransferService(tr)
	s.InboundFednowTransfers = newSimulationInboundFednowTransferService(tr)
	s.CheckDeposits = newSimulationCheckDepositService(tr)
	s.InboundMailItems = newSimulationInboundMailItemService(tr)
	s.Entities = newSimulationEntityService(tr)
	s.EntityOnboardingSessions = newSimulationEntityOnboardingSessionService(tr)
	s.Programs = newSimulationProgramService(tr)
	s.AccountStatements = newSimulationAccountStatementService(tr)
	s.Exports = newSimulationExportService(tr)
	s.CardTokens = newSimulationCardTokenService(tr)
	return s
}
