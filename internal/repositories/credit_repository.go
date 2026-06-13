package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"mephi_go_hw/internal/models"
)

type CreditRepository struct {
	db *sql.DB
}

func NewCreditRepository(db *sql.DB) *CreditRepository {
	return &CreditRepository{db: db}
}

// Создание кредита
func (r *CreditRepository) Create(credit *models.Credit) error {
	query := `
		INSERT INTO credits (user_id, account_id, amount, term, interest_rate, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`
	return r.db.QueryRow(
		query,
		credit.UserID,
		credit.AccountID,
		credit.Amount,
		credit.Term,
		credit.InterestRate,
		credit.Status,
	).Scan(&credit.ID, &credit.CreatedAt)
}

// Добавление платежа в график
func (r *CreditRepository) AddPayment(payment *models.PaymentSchedule) error {
	query := `
		INSERT INTO payment_schedules (credit_id, due_date, amount, status)
		VALUES ($1, $2, $3, $4)
	`
	_, err := r.db.Exec(
		query,
		payment.CreditID,
		payment.DueDate,
		payment.Amount,
		payment.Status,
	)
	return err
}

// Поиск просроченных платежей
func (r *CreditRepository) FindOverduePayments() ([]models.PaymentSchedule, error) {
	query := `
		SELECT id, credit_id, due_date, amount, status
		FROM payment_schedules
		WHERE status = 'pending' AND due_date < NOW()
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []models.PaymentSchedule
	for rows.Next() {
		var payment models.PaymentSchedule
		if err := rows.Scan(
			&payment.ID,
			&payment.CreditID,
			&payment.DueDate,
			&payment.Amount,
			&payment.Status,
		); err != nil {
			return nil, err
		}
		payments = append(payments, payment)
	}
	return payments, nil
}

// Обновление суммы платежа (например, при штрафе)
func (r *CreditRepository) UpdatePaymentAmount(paymentID string, newAmount float64) error {
	query := `
		UPDATE payment_schedules
		SET amount = $1
		WHERE id = $2
	`
	_, err := r.db.Exec(query, newAmount, paymentID)
	return err
}

// Обновление статуса платежа (например, "paid" или "overdue")
func (r *CreditRepository) UpdatePaymentStatus(paymentID string, status string) error {
	query := `
		UPDATE payment_schedules
		SET status = $1
		WHERE id = $2
	`
	_, err := r.db.Exec(query, status, paymentID)
	return err
}

// GetCreditByID - получение кредита по ID
func (r *CreditRepository) GetCreditByID(id string) (*models.Credit, error) {
	query := `
        SELECT id, user_id, account_id, amount, term, interest_rate, status, created_at
        FROM credits 
        WHERE id = $1
    `
	credit := &models.Credit{}
	err := r.db.QueryRow(query, id).Scan(
		&credit.ID,
		&credit.UserID,
		&credit.AccountID,
		&credit.Amount,
		&credit.Term,
		&credit.InterestRate,
		&credit.Status,
		&credit.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("кредит не найден")
		}
		return nil, fmt.Errorf("ошибка получения кредита: %w", err)
	}
	return credit, nil
}

// GetPaymentsByCreditID - получение платежей по кредиту
func (r *CreditRepository) GetPaymentsByCreditID(creditID string) ([]models.PaymentSchedule, error) {
	query := `
        SELECT id, credit_id, due_date, amount, status
        FROM payment_schedules
        WHERE credit_id = $1
        ORDER BY due_date ASC
    `
	rows, err := r.db.Query(query, creditID)
	if err != nil {
		return nil, fmt.Errorf("ошибка запроса платежей: %w", err)
	}
	defer rows.Close()

	var payments []models.PaymentSchedule
	for rows.Next() {
		var payment models.PaymentSchedule
		if err := rows.Scan(
			&payment.ID,
			&payment.CreditID,
			&payment.DueDate,
			&payment.Amount,
			&payment.Status,
		); err != nil {
			return nil, fmt.Errorf("ошибка сканирования платежа: %w", err)
		}
		payments = append(payments, payment)
	}

	return payments, nil
}

// FindActiveByUserID — активные кредиты пользователя
func (r *CreditRepository) FindActiveByUserID(userID string) ([]models.Credit, error) {
	query := `
        SELECT id, user_id, account_id, amount, term, interest_rate, status, created_at
        FROM credits
        WHERE user_id = $1 AND status = 'active'
        ORDER BY created_at DESC
    `
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query active credits: %w", err)
	}
	defer rows.Close()

	var credits []models.Credit
	for rows.Next() {
		var c models.Credit
		if err := rows.Scan(
			&c.ID, &c.UserID, &c.AccountID, &c.Amount,
			&c.Term, &c.InterestRate, &c.Status, &c.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan credit: %w", err)
		}
		credits = append(credits, c)
	}
	return credits, rows.Err()
}

// FindScheduledPayments возвращает запланированные платежи по счету
func (r *CreditRepository) FindScheduledPayments(accountID string, days int) ([]models.PaymentSchedule, error) {
	query := `
        SELECT ps.id, ps.credit_id, ps.due_date, ps.amount, ps.status
        FROM payment_schedules ps
        JOIN credits c ON ps.credit_id = c.id
        WHERE c.account_id = $1
        AND ps.due_date BETWEEN NOW() AND NOW() + ($2 * INTERVAL '1 day')
        AND ps.status = 'pending'
        ORDER BY ps.due_date ASC
    `

	rows, err := r.db.Query(query, accountID, days)
	if err != nil {
		return nil, fmt.Errorf("failed to query scheduled payments: %w", err)
	}
	defer rows.Close()

	var payments []models.PaymentSchedule
	for rows.Next() {
		var payment models.PaymentSchedule
		if err := rows.Scan(
			&payment.ID,
			&payment.CreditID,
			&payment.DueDate,
			&payment.Amount,
			&payment.Status,
		); err != nil {
			return nil, fmt.Errorf("failed to scan payment: %w", err)
		}
		payments = append(payments, payment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return payments, nil
}
