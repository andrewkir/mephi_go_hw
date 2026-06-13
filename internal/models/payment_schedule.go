package models

import "time"

type PaymentSchedule struct {
	ID       string    `json:"id" db:"id"`
	CreditID string    `json:"credit_id" db:"credit_id"`
	DueDate  time.Time `json:"due_date" db:"due_date"`
	Amount   float64   `json:"amount" db:"amount"`
	Status   string    `json:"status" db:"status" validate:"oneof=pending paid overdue"`
}
