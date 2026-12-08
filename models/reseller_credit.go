package models

import "time"

// ResellerCredit holds a reseller's key-generation balance.
type ResellerCredit struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Balance   int64     `json:"balance" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreditTransaction is an append-only ledger row for balance changes.
type CreditTransaction struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	Amount       int64     `json:"amount"`
	BalanceAfter int64     `json:"balance_after" db:",default"`
	Reason       string    `json:"reason"`
	Reference    *string   `json:"reference"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
