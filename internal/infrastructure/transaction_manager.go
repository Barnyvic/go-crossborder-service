package infrastructure

import (
	"context"

	"github.com/victo/go-crossborder-service/internal/interfaces"
	"gorm.io/gorm"
)

type contextKey string

const txKey contextKey = "tx_db"

type gormTransactionManager struct {
	db *gorm.DB
}

func NewGormTransactionManager(db *gorm.DB) interfaces.TransactionManager {
	return &gormTransactionManager{db: db}
}

func (tm *gormTransactionManager) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	return tm.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txCtx := context.WithValue(ctx, txKey, tx)
		return fn(txCtx)
	})
}

func GetDBFromContext(ctx context.Context, fallback *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txKey).(*gorm.DB); ok {
		return tx
	}
	return fallback
}
