package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"mephi_go_hw/internal/models"
)

type AccountRepository struct {
	db *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

// Создание счёта
func (r *AccountRepository) Create(account *models.Account) error {
	query := `
		INSERT INTO accounts (user_id, balance, currency)
		VALUES ($1, $2, $3)
		RETURNING id
	`
	return r.db.QueryRow(
		query,
		account.UserID,
		account.Balance,
		account.Currency,
	).Scan(&account.ID)
}

// Обновление баланса
func (r *AccountRepository) UpdateBalance(accountID string, amount float64) error {
	query := `
		UPDATE accounts
		SET balance = balance + $1
		WHERE id = $2
	`
	_, err := r.db.Exec(query, amount, accountID)
	return err
}

// Поиск по ID
func (r *AccountRepository) FindByID(id string) (*models.Account, error) {
	query := `SELECT id, user_id, balance, currency FROM accounts WHERE id = $1`
	account := &models.Account{}
	err := r.db.QueryRow(query, id).Scan(
		&account.ID,
		&account.UserID,
		&account.Balance,
		&account.Currency,
	)
	if err == sql.ErrNoRows {
		return nil, errors.New("счет не найден")
	}
	return account, err
}

// Поиск по user_id
func (r *AccountRepository) FindByUserID(userID string) ([]models.Account, error) {
	query := `SELECT id, user_id, balance, currency FROM accounts WHERE user_id = $1`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []models.Account
	for rows.Next() {
		var account models.Account
		if err := rows.Scan(
			&account.ID,
			&account.UserID,
			&account.Balance,
			&account.Currency,
		); err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}
	return accounts, nil
}

// UpdateBalanceTx обновляет баланс счета в рамках транзакции
func (r *AccountRepository) UpdateBalanceTx(tx *sql.Tx, accountID string, amount float64) error {
	query := `
        UPDATE accounts 
        SET balance = balance + $1,
            updated_at = NOW()
        WHERE id = $2
    `

	result, err := tx.Exec(query, amount, accountID)
	if err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("account not found")
	}

	return nil
}
