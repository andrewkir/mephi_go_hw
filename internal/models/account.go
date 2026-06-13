package models

type Account struct {
	ID       string  `json:"id" db:"id"`
	UserID   string  `json:"user_id" db:"user_id"`
	Balance  float64 `json:"balance" db:"balance" validate:"gte=0"`
	Currency string  `json:"currency" db:"currency" validate:"oneof=RUB"`
}

// Проверка возможности списания
func (a *Account) CanWithdraw(amount float64) bool {
	return a.Balance >= amount
}
