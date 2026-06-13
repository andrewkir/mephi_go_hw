package models

type RegisterRequest struct {
	Username string `json:"username" validate:"required,min=3,max=50"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type TransferRequest struct {
	FromAccountID string  `json:"from_account_id" validate:"required,uuid"`
	ToAccountID   string  `json:"to_account_id" validate:"required,uuid"`
	Amount        float64 `json:"amount" validate:"gt=0"`
}
