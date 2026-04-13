package model

import (
	"time"
)

type Transaction struct {
	ID              int       `json:"id" db:"id"`
	TransactionID   string    `json:"transaction_id" db:"transaction_id" csv:"transaction_id"`
	Timestamp       time.Time `json:"timestamp" db:"timestamp" csv:"timestamp"`
	AgentID         string    `json:"agent_id" db:"agent_id" csv:"agent_id"`
	ProductCategory string    `json:"product_category" db:"product_category" csv:"product_category"`
	Operator        string    `json:"operator" db:"operator" csv:"operator"`
	TargetNumber    string    `json:"target_number" db:"target_number" csv:"target_number"`
	Amount          float64   `json:"amount" db:"amount" csv:"amount"`
	PaymentMethod   string    `json:"payment_method" db:"payment_method" csv:"payment_method"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}
