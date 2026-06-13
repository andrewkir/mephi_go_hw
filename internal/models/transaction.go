package models

import "time"

type TransactionType string

const (
	TransactionDeposit  TransactionType = "deposit"
	TransactionWithdraw TransactionType = "withdraw"
	TransactionTransfer TransactionType = "transfer"
)

type Transaction struct {
	ID          string          `json:"id" db:"id"`
	AccountID   string          `json:"account_id" db:"account_id"`
	Amount      float64         `json:"amount" db:"amount"`
	Type        TransactionType `json:"type" db:"type" validate:"oneof=deposit withdraw transfer payment fee"`
	Description string          `json:"description,omitempty" db:"description"`
	RelatedID   *string         `json:"related_id,omitempty" db:"related_id"` // Указатель для nullable поля
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
}
