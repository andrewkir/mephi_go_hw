package models

import "time"

type Credit struct {
	ID           string    `json:"id" db:"id"`
	UserID       string    `json:"user_id" db:"user_id"`
	AccountID    string    `json:"account_id" db:"account_id"`
	Amount       float64   `json:"amount" db:"amount" validate:"gt=0"`
	Term         int       `json:"term" db:"term" validate:"gte=1"` // Срок в месяцах
	InterestRate float64   `json:"interest_rate" db:"interest_rate" validate:"gt=0"`
	Status       string    `json:"status" db:"status" validate:"oneof=active closed overdue"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}
