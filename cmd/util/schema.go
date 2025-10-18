package util

import (
	"time"
)

type Account struct {
	Id          string            `json:"id"`
	Name        string            `json:"name"`
	Currency    string            `json:"currency"`
	CreatedAt   time.Time         `json:"created_at"`
	LastUpdated time.Time         `json:"last_updated"`
	Balance     int32             `json:"balance"`
	Snapshot    []AccountSnapshot `json:"snapshot"`
	// Metadata map[string]interface{}
}

type AccountSearchDocument struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type Transaction struct {
	ReferenceId string    `json:"reference_id"`
	Amount      int32     `json:"amount"`
	AccountID   string    `json:"account_id"`
	CreatedAt   time.Time `json:"created_at"`
	Direction   string    `json:"direction"`
}

type TransactionSearchDocument struct {
	Id        string `json:"reference_id"`
	AccountID string `json:"account_id"`
}

type AccountSnapshot struct {
	CurrentBalance int32     `json:"balance"`
	AsOf           time.Time `json:"as_of"`
}
