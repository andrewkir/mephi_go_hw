package models

import (
	"errors"
	"regexp"
	"time"
)

type User struct {
	ID        string    `json:"id" db:"id"`
	Username  string    `json:"username" db:"username" validate:"required,min=3,max=50"`
	Email     string    `json:"email" db:"email" validate:"required,email"`
	Password  string    `json:"-" db:"password"` // Не возвращается в JSON
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Валидация email и username
func (u *User) Validate() error {
	if matched, _ := regexp.MatchString(`^[a-zA-Z0-9_]+$`, u.Username); !matched {
		return errors.New("username может содержать только буквы, цифры и _")
	}
	return nil
}
