package infrastructure

import (
	"context"

	"github.com/victo/go-crossborder-service/internal/interfaces"
)

type MockExchangeRateProvider struct{}

func NewMockExchangeRateProvider() interfaces.ExchangeRateProvider {
	return &MockExchangeRateProvider{}
}

func (p *MockExchangeRateProvider) FetchRate(ctx context.Context, from, to string) (float64, error) {
	if from == to {
		return 1.0, nil
	}
	if from == "USD" && to == "EUR" {
		return 0.9, nil
	}
	if from == "EUR" && to == "USD" {
		return 1.1, nil
	}
	return 1.0, nil
}
