package models

import "time"

type Card struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	AccountID string    `json:"account_id" db:"account_id"`
	Number    string    `json:"number" db:"-"`                       // Расшифровывается при запросе
	Expiry    string    `json:"expiry" db:"expiry" validate:"len=5"` // Формат MM/YY
	CVV       string    `json:"-" db:"-"`                            // Не сохраняется в чистом виде
	CVVHash   string    `json:"-" db:"cvv_hash"`                     // Хеш CVV
	HMAC      string    `json:"-" db:"hmac"`                         // HMAC для проверки данных
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
