package repository

import (
	"context"
	"errors"

	"github.com/victo/go-crossborder-service/internal/domain"
	"github.com/victo/go-crossborder-service/internal/infrastructure"
	"github.com/victo/go-crossborder-service/internal/interfaces"
	"gorm.io/gorm"
)

type transactionRepo struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) interfaces.TransactionRepository {
	return &transactionRepo{db: db}
}

func (r *transactionRepo) Create(ctx context.Context, tx *domain.Transaction) error {
	db := infrastructure.GetDBFromContext(ctx, r.db)
	return db.WithContext(ctx).Create(tx).Error
}

func (r *transactionRepo) GetByID(ctx context.Context, id int64) (*domain.Transaction, error) {
	var tx domain.Transaction
	if err := r.db.WithContext(ctx).First(&tx, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &tx, nil
}

func (r *transactionRepo) GetByUserID(ctx context.Context, userID int64) ([]*domain.Transaction, error) {
	var txs []*domain.Transaction
	if err := r.db.WithContext(ctx).Where("sender_id = ? OR receiver_id = ?", userID, userID).Find(&txs).Error; err != nil {
		return nil, err
	}
	return txs, nil
}

func (r *transactionRepo) UpdateStatus(ctx context.Context, id int64, status domain.TransactionStatus) error {
	return r.db.WithContext(ctx).Model(&domain.Transaction{}).Where("id = ?", id).Update("status", status).Error
}
