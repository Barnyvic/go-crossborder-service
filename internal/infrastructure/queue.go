package infrastructure

import (
	"context"
	"encoding/json"
	"log"

	"github.com/redis/go-redis/v9"
	"github.com/victo/go-crossborder-service/internal/interfaces"
)

type RedisQueue struct {
	client *redis.Client
}

func NewRedisQueue(client *redis.Client) interfaces.Queue {
	return &RedisQueue{client: client}
}

func (q *RedisQueue) Publish(ctx context.Context, topic string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return q.client.RPush(ctx, topic, data).Err()
}

func (q *RedisQueue) Subscribe(ctx context.Context, topic string, handler func(payload []byte) error) {
	go func() {
		for {
			result, err := q.client.BLPop(ctx, 0, topic).Result()
			if err != nil {
				log.Printf("Error reading from queue %s: %v", topic, err)
				continue
			}
			if len(result) < 2 {
				continue
			}
			if err := handler([]byte(result[1])); err != nil {
				log.Printf("Error handling message from %s: %v", topic, err)
			}
		}
	}()
}
