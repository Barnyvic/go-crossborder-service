package service

import (
	"context"

	"github.com/victo/go-crossborder-service/internal/domain"
	"github.com/victo/go-crossborder-service/internal/interfaces"
)

type transactionService struct {
	txRepo       interfaces.TransactionRepository
	walletRepo   interfaces.WalletRepository
	exchangeSvc  interfaces.ExchangeRateService
	queue        interfaces.Queue
}

func NewTransactionService(
	txRepo interfaces.TransactionRepository,
	walletRepo interfaces.WalletRepository,
	exchangeSvc interfaces.ExchangeRateService,
	queue interfaces.Queue,
) interfaces.TransactionService {
	return &transactionService{
		txRepo:      txRepo,
		walletRepo:  walletRepo,
		exchangeSvc: exchangeSvc,
		queue:       queue,
	}
}

func (s *transactionService) Transfer(ctx context.Context, senderID, receiverID int64, amount float64, currency string) (*domain.Transaction, error) {
	// 1. Validate Sender Wallet
	senderWallet, err := s.walletRepo.GetByUserIDAndCurrency(ctx, senderID, currency)
	if err != nil {
		return nil, err
	}

	if senderWallet.Balance < amount {
		return nil, domain.ErrInsufficientFunds
	}

	// 2. Get Receiver Wallet (Assume same currency for simplicity first, or handle conversion)
	// For cross-border, we need target currency. Let's assume receiver has a wallet in target currency.
	// But for this simplified flow, let's assume we are sending TO a specific currency.
	// If receiver doesn't have it, we might create it or fail.
	// Let's assume receiver wants to receive in EUR if sender sends in USD.
	// For now, let's just assume simple transfer logic: Source -> Target.
	// We need to know Target Currency. Let's assume the API passes it or we default to receiver's primary.
	// Let's simplify: Transfer takes source currency. Target currency is derived or passed.
	// The interface says `Transfer(..., currency string)`, let's assume this is Source Currency.
	// And let's assume we convert to whatever the receiver has or a default.
	// To make it robust, let's fetch receiver's wallet.
	
	// For this demo, let's assume we are converting to "USD" if source is not "USD", or vice versa.
	// Or better, let's just use the same currency for now to verify flow, OR implement conversion.
	// The prompt asked for "crossborder", so conversion is key.
	
	targetCurrency := "USD"
	if currency == "USD" {
		targetCurrency = "EUR"
	}

	// 3. Get Exchange Rate
	rate, err := s.exchangeSvc.GetRate(ctx, currency, targetCurrency)
	if err != nil {
		return nil, err
	}

	targetAmount := amount * rate

	// 4. Deduct from Sender Wallet (Atomic update)
	if err := s.walletRepo.UpdateBalance(ctx, senderWallet.ID, -amount); err != nil {
		return nil, err
	}

	// 5. Create Transaction Record (Pending)
	tx := &domain.Transaction{
		SenderID:       senderID,
		ReceiverID:     receiverID,
		SourceCurrency: currency,
		TargetCurrency: targetCurrency,
		SourceAmount:   amount,
		TargetAmount:   targetAmount,
		ExchangeRate:   rate,
		Status:         domain.TransactionStatusPending,
	}

	if err := s.txRepo.Create(ctx, tx); err != nil {
		// Rollback balance deduction if tx creation fails
		// In production, this should be a distributed transaction or handled more robustly
		_ = s.walletRepo.UpdateBalance(ctx, senderWallet.ID, amount)
		return nil, err
	}

	// 6. Publish to Queue for Processing (Async)
	if err := s.queue.Publish(ctx, "transactions", tx); err != nil {
		// If queue fails, we keep it as PENDING. A background job should pick up stuck PENDING txs.
		// For now, we just log/return error.
		return nil, err
	}

	return tx, nil
}

func (s *transactionService) Process(ctx context.Context, txID int64) error {
	tx, err := s.txRepo.GetByID(ctx, txID)
	if err != nil {
		return err
	}

	if tx.Status != domain.TransactionStatusPending {
		return nil // Already processed
	}

	// Credit Receiver
	// Find or Create Receiver Wallet
	receiverWallet, err := s.walletRepo.GetByUserIDAndCurrency(ctx, tx.ReceiverID, tx.TargetCurrency)
	if err != nil {
		if err == domain.ErrNotFound {
			// Create wallet if not exists
			receiverWallet = &domain.Wallet{
				UserID:   tx.ReceiverID,
				Currency: tx.TargetCurrency,
				Balance:  0,
			}
			if err := s.walletRepo.Create(ctx, receiverWallet); err != nil {
				return err
			}
		} else {
			return err
		}
	}

	if err := s.walletRepo.UpdateBalance(ctx, receiverWallet.ID, tx.TargetAmount); err != nil {
		return err
	}

	// Update Tx Status
	return s.txRepo.UpdateStatus(ctx, tx.ID, domain.TransactionStatusCompleted)
}

func (s *transactionService) GetHistory(ctx context.Context, userID int64) ([]*domain.Transaction, error) {
	return s.txRepo.GetByUserID(ctx, userID)
}
