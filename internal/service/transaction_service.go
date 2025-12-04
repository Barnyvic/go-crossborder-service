package service

import (
	"context"
	"log/slog"

	"github.com/victo/go-crossborder-service/internal/domain"
	"github.com/victo/go-crossborder-service/internal/interfaces"
)

type transactionService struct {
	txRepo       interfaces.TransactionRepository
	walletRepo   interfaces.WalletRepository
	exchangeSvc  interfaces.ExchangeRateService
	queue        interfaces.Queue
	tm           interfaces.TransactionManager
}

func NewTransactionService(
	txRepo interfaces.TransactionRepository,
	walletRepo interfaces.WalletRepository,
	exchangeSvc interfaces.ExchangeRateService,
	queue interfaces.Queue,
	tm interfaces.TransactionManager,
) interfaces.TransactionService {
	return &transactionService{
		txRepo:      txRepo,
		walletRepo:  walletRepo,
		exchangeSvc: exchangeSvc,
		queue:       queue,
		tm:          tm,
	}
}

func (s *transactionService) Transfer(ctx context.Context, senderID, receiverID int64, amount float64, currency string) (*domain.Transaction, error) {
	slog.Info("Transfer started", "sender_id", senderID, "receiver_id", receiverID, "amount", amount, "currency", currency)

	var tx *domain.Transaction

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		senderWallet, err := s.walletRepo.GetByUserIDAndCurrency(ctx, senderID, currency)
		if err != nil {
			return err
		}

		if senderWallet.Balance < amount {
			return domain.ErrInsufficientFunds
		}

			
		targetCurrency := "USD"
		if currency == "USD" {
			targetCurrency = "EUR"
		}

		
		rate, err := s.exchangeSvc.GetRate(ctx, currency, targetCurrency)
		if err != nil {
			return err
		}

		targetAmount := amount * rate

		
		if err := s.walletRepo.UpdateBalance(ctx, senderWallet.ID, -amount); err != nil {
			return err
		}

		
		tx = &domain.Transaction{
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
			return err
		}
		
		return nil
	})

	if err != nil {
		return nil, err
	}

	if err := s.queue.Publish(ctx, "transactions", tx); err != nil {
		slog.Error("Failed to publish transaction", "tx_id", tx.ID, "error", err)
	}

	return tx, nil
}

func (s *transactionService) Process(ctx context.Context, txID int64) error {
	slog.Info("Processing transaction", "tx_id", txID)
	tx, err := s.txRepo.GetByID(ctx, txID)
	if err != nil {
		return err
	}

	if tx.Status == domain.TransactionStatusCompleted {
		return nil 
	}
	if tx.Status == domain.TransactionStatusFailed {
		return nil 
	}

	receiverWallet, err := s.walletRepo.GetByUserIDAndCurrency(ctx, tx.ReceiverID, tx.TargetCurrency)
	if err != nil {
		if err == domain.ErrNotFound {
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
	return s.txRepo.UpdateStatus(ctx, tx.ID, domain.TransactionStatusCompleted)
}

func (s *transactionService) GetHistory(ctx context.Context, userID int64) ([]*domain.Transaction, error) {
	return s.txRepo.GetByUserID(ctx, userID)
}
