package repository

import (
	"context"
	"errors"

	"github.com/victo/go-crossborder-service/internal/domain"
	"github.com/victo/go-crossborder-service/internal/infrastructure"
	"github.com/victo/go-crossborder-service/internal/interfaces"
	"gorm.io/gorm"
)

type walletRepo struct {
	db *gorm.DB
}

func NewWalletRepository(db *gorm.DB) interfaces.WalletRepository {
	return &walletRepo{db: db}
}

func (r *walletRepo) Create(ctx context.Context, wallet *domain.Wallet) error {
	db := infrastructure.GetDBFromContext(ctx, r.db)
	return db.WithContext(ctx).Create(wallet).Error
}

func (r *walletRepo) GetByUserID(ctx context.Context, userID int64) ([]*domain.Wallet, error) {
	var wallets []*domain.Wallet
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&wallets).Error; err != nil {
		return nil, err
	}
	return wallets, nil
}

func (r *walletRepo) GetByUserIDAndCurrency(ctx context.Context, userID int64, currency string) (*domain.Wallet, error) {
	var wallet domain.Wallet
	if err := r.db.WithContext(ctx).Where("user_id = ? AND currency = ?", userID, currency).First(&wallet).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &wallet, nil
}

func (r *walletRepo) UpdateBalance(ctx context.Context, walletID int64, amount float64) error {
	db := infrastructure.GetDBFromContext(ctx, r.db)
	result := db.WithContext(ctx).Model(&domain.Wallet{}).
		Where("id = ?", walletID).
		Update("balance", gorm.Expr("balance + ?", amount))
	
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
