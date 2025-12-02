package service

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/victo/go-crossborder-service/internal/interfaces"
)

type exchangeService struct {
	provider interfaces.ExchangeRateProvider
	redis    *redis.Client
}

func NewExchangeService(provider interfaces.ExchangeRateProvider, redis *redis.Client) interfaces.ExchangeRateService {
	return &exchangeService{
		provider: provider,
		redis:    redis,
	}
}

func (s *exchangeService) GetRate(ctx context.Context, from, to string) (float64, error) {
	cacheKey := fmt.Sprintf("rate:%s:%s", from, to)

	val, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		return strconv.ParseFloat(val, 64)
	}

	rate, err := s.provider.FetchRate(ctx, from, to)
	if err != nil {
		return 0, err
	}

	s.redis.Set(ctx, cacheKey, rate, 10*time.Minute)

	return rate, nil
}
