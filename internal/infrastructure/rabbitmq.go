package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/victo/go-crossborder-service/internal/interfaces"
)

type RabbitMQAdapter struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

func NewRabbitMQAdapter(url string) (interfaces.Queue, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to rabbitmq: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	err = ch.ExchangeDeclare(
		"transactions_exchange",
		"direct",               
		true,                   
		false,                  
		false,                  
		false,                  
		nil,                    
	)
	if err != nil {
		return nil, fmt.Errorf("failed to declare exchange: %w", err)
	}

	err = ch.ExchangeDeclare(
		"transactions_dlx", 
		"direct",           
		true,               
		false,              
		false,              
		false,              
		nil,                
	)
	if err != nil {
		return nil, fmt.Errorf("failed to declare dlx: %w", err)
	}

	args := amqp.Table{
		"x-dead-letter-exchange":    "transactions_dlx",
		"x-dead-letter-routing-key": "transactions_dlq",
	}
	q, err := ch.QueueDeclare(
		"transactions_queue", 
		true,                 
		false,                
		false,                
		false,                
		args,                 
	)
	if err != nil {
		return nil, fmt.Errorf("failed to declare queue: %w", err)
	}

	err = ch.QueueBind(
		q.Name,                  
		"transactions",          
		"transactions_exchange", 
		false,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to bind queue: %w", err)
	}

	dlq, err := ch.QueueDeclare(
		"transactions_dlq", 
		true,               
		false,              
		false,              
		false,            
		nil,             
	)
	if err != nil {
		return nil, fmt.Errorf("failed to declare dlq: %w", err)
	}

	err = ch.QueueBind(
		dlq.Name,           
		"transactions_dlq", 
		"transactions_dlx", 
		false,	
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to bind dlq: %w", err)
	}

	return &RabbitMQAdapter{
		conn:    conn,
		channel: ch,
	}, nil
}

func (r *RabbitMQAdapter) Publish(ctx context.Context, topic string, payload interface{}) error {
	slog.Info("Publishing message", "topic", topic)
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	return r.channel.PublishWithContext(ctx,
		"transactions_exchange",
		topic,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
		})
}

func (r *RabbitMQAdapter) Subscribe(ctx context.Context, topic string, handler func(payload []byte) error) {
	msgs, err := r.channel.Consume(
		"transactions_queue", 
		"",                   
		false,                
		false,                
		false,                
		false,                
		nil,                  
	)
	if err != nil {
		log.Printf("Failed to register consumer: %v", err)
		return
	}

	go func() {
		for d := range msgs {
			log.Printf("Received a message: %s", d.Body)
			if err := handler(d.Body); err != nil {
				log.Printf("Error processing message: %v", err)
				d.Nack(false, false)
			} else {
				d.Ack(false)
			}
		}
	}()
}
