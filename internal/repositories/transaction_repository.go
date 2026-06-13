package repositories

import (
	"database/sql"
	"fmt"
	"mephi_go_hw/internal/models"
	"time"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

// CreateTransaction - создание транзакции в рамках SQL-транзакции
func (r *TransactionRepository) CreateTransaction(tx *sql.Tx, transaction *models.Transaction) error {
	query := `
		INSERT INTO transactions (account_id, amount, type, description)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`
	return tx.QueryRow(
		query,
		transaction.AccountID,
		transaction.Amount,
		transaction.Type,
		transaction.Description,
	).Scan(&transaction.ID, &transaction.CreatedAt)
}

// История транзакций по счёту
func (r *TransactionRepository) FindByAccountID(accountID string) ([]models.Transaction, error) {
	query := `
		SELECT id, account_id, amount, type, description, created_at
		FROM transactions
		WHERE account_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(query, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []models.Transaction
	for rows.Next() {
		var tx models.Transaction
		if err := rows.Scan(
			&tx.ID,
			&tx.AccountID,
			&tx.Amount,
			&tx.Type,
			&tx.Description,
			&tx.CreatedAt,
		); err != nil {
			return nil, err
		}
		transactions = append(transactions, tx)
	}
	return transactions, nil
}

// BeginTransaction - начало транзакции
func (r *TransactionRepository) BeginTransaction() (*sql.Tx, error) {
	return r.db.Begin()
}

func (r *TransactionRepository) FindByUserIDAndPeriod(userID string, start, end time.Time) ([]models.Transaction, error) {
	query := `
        SELECT t.id, t.account_id, t.amount, t.type, t.description, t.related_id, t.created_at
        FROM transactions t
        JOIN accounts a ON t.account_id = a.id
        WHERE a.user_id = $1
        AND t.created_at BETWEEN $2 AND $3
        ORDER BY t.created_at DESC
    `

	rows, err := r.db.Query(query, userID, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to query transactions: %w", err)
	}
	defer rows.Close()

	var transactions []models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(
			&t.ID,
			&t.AccountID,
			&t.Amount,
			&t.Type,
			&t.Description,
			&t.RelatedID,
			&t.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		transactions = append(transactions, t)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return transactions, nil
}

// GetAccountBalance возвращает текущий баланс счета
func (r *TransactionRepository) GetAccountBalance(accountID string) (float64, error) {
	query := `
        SELECT balance 
        FROM accounts 
        WHERE id = $1
    `

	var balance float64
	err := r.db.QueryRow(query, accountID).Scan(&balance)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, fmt.Errorf("account not found")
		}
		return 0, fmt.Errorf("failed to get account balance: %w", err)
	}

	return balance, nil
}
