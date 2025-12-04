package interfaces

import (
	"context"
)

type ExchangeRateProvider interface {
	FetchRate(ctx context.Context, from, to string) (float64, error)
}

type Queue interface {
	Publish(ctx context.Context, topic string, payload interface{}) error
	Subscribe(ctx context.Context, topic string, handler func(payload []byte) error)
}

type TransactionManager interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}
