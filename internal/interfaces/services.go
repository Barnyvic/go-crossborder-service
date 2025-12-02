package interfaces

import (
	"context"

	"github.com/victo/go-crossborder-service/internal/domain"
)

type AuthService interface {
	Register(ctx context.Context, name, email, password string) (*domain.User, error)
	Login(ctx context.Context, email, password string) (*domain.TokenPair, error)
	RefreshToken(ctx context.Context, refreshToken string) (*domain.TokenPair, error)
}

type TransactionService interface {
	Transfer(ctx context.Context, senderID, receiverID int64, amount float64, currency string) (*domain.Transaction, error)
	GetHistory(ctx context.Context, userID int64) ([]*domain.Transaction, error)
}

type ExchangeRateService interface {
	GetRate(ctx context.Context, from, to string) (float64, error)
}
