package domain

import (
	"time"
)

type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "PENDING"
	TransactionStatusCompleted TransactionStatus = "COMPLETED"
	TransactionStatusFailed    TransactionStatus = "FAILED"
)

type Transaction struct {
	ID              int64             `json:"id"`
	SenderID        int64             `json:"sender_id"`
	ReceiverID      int64             `json:"receiver_id"` 
	SourceCurrency  string            `json:"source_currency"`
	TargetCurrency  string            `json:"target_currency"`
	SourceAmount    float64           `json:"source_amount"`
	TargetAmount    float64           `json:"target_amount"`
	ExchangeRate    float64           `json:"exchange_rate"`
	Status          TransactionStatus `json:"status"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

