package services_test

import (
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"mephi_go_hw/internal/repositories"
	"mephi_go_hw/internal/services"
)

func TestAnalyticsService_GetMonthlyStats_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`SELECT .+ FROM transactions`).
		WithArgs("user-1", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "account_id", "amount", "type", "description", "related_id", "created_at"}).
			AddRow("tx-1", "acc-1", 5000.0, "deposit", "Пополнение", nil, time.Now()).
			AddRow("tx-2", "acc-1", -1000.0, "withdraw", "Списание", nil, time.Now()).
			AddRow("tx-3", "acc-1", 3000.0, "transfer", "Перевод", nil, time.Now()))

	svc := services.NewAnalyticsService(
		repositories.NewTransactionRepository(db),
		repositories.NewCreditRepository(db),
	)

	income, expenses, err := svc.GetMonthlyStats("user-1")
	assert.NoError(t, err)
	assert.Equal(t, 8000.0, income)
	assert.Equal(t, -1000.0, expenses)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAnalyticsService_GetMonthlyStats_NoTransactions(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`SELECT .+ FROM transactions`).
		WithArgs("user-empty", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "account_id", "amount", "type", "description", "related_id", "created_at"}))

	svc := services.NewAnalyticsService(
		repositories.NewTransactionRepository(db),
		repositories.NewCreditRepository(db),
	)

	income, expenses, err := svc.GetMonthlyStats("user-empty")
	assert.NoError(t, err)
	assert.Equal(t, 0.0, income)
	assert.Equal(t, 0.0, expenses)
}

func TestAnalyticsService_GetCreditLoad_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	now := time.Now()

	// FindActiveByUserID
	mock.ExpectQuery(`SELECT .+ FROM credits`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "account_id", "amount", "term", "interest_rate", "status", "created_at"}).
			AddRow("credit-1", "user-1", "acc-1", 100000.0, 12, 21.0, "active", now).
			AddRow("credit-2", "user-1", "acc-2", 50000.0, 6, 21.0, "active", now))

	// GetPaymentsByCreditID for credit-1
	mock.ExpectQuery(`SELECT .+ FROM payment_schedules`).
		WithArgs("credit-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "credit_id", "due_date", "amount", "status"}).
			AddRow("p1", "credit-1", time.Date(now.Year(), now.Month(), 15, 0, 0, 0, 0, now.Location()), 9321.83, "pending"))

	// GetPaymentsByCreditID for credit-2
	mock.ExpectQuery(`SELECT .+ FROM payment_schedules`).
		WithArgs("credit-2").
		WillReturnRows(sqlmock.NewRows([]string{"id", "credit_id", "due_date", "amount", "status"}).
			AddRow("p2", "credit-2", time.Date(now.Year(), now.Month(), 20, 0, 0, 0, 0, now.Location()), 8500.0, "pending"))

	svc := services.NewAnalyticsService(
		repositories.NewTransactionRepository(db),
		repositories.NewCreditRepository(db),
	)

	load, err := svc.GetCreditLoad("user-1")
	require.NoError(t, err)
	assert.Equal(t, 2, load.ActiveCredits)
	assert.Equal(t, 150000.0, load.TotalDebt)
	assert.InDelta(t, 17821.83, load.MonthlyPayments, 0.01)
}

func TestAnalyticsService_PredictBalance_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	// FindScheduledPayments
	mock.ExpectQuery(`SELECT .+ FROM payment_schedules`).
		WithArgs("acc-1", 30).
		WillReturnRows(sqlmock.NewRows([]string{"id", "credit_id", "due_date", "amount", "status"}).
			AddRow("p1", "credit-1", time.Now().AddDate(0, 0, 15), 9321.83, "pending"))

	// GetAccountBalance
	mock.ExpectQuery(`SELECT balance FROM accounts`).
		WithArgs("acc-1").
		WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(50000.0))

	svc := services.NewAnalyticsService(
		repositories.NewTransactionRepository(db),
		repositories.NewCreditRepository(db),
	)

	balance, err := svc.PredictBalance("acc-1", 30)
	assert.NoError(t, err)
	assert.InDelta(t, 40678.17, balance, 0.01)
}

func TestAnalyticsService_PredictBalance_ExceedsMaxDays(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	// Запрос должен быть с days=365, а не 400
	mock.ExpectQuery(`SELECT .+ FROM payment_schedules`).
		WithArgs("acc-1", 365).
		WillReturnRows(sqlmock.NewRows([]string{"id", "credit_id", "due_date", "amount", "status"}))

	mock.ExpectQuery(`SELECT balance FROM accounts`).
		WithArgs("acc-1").
		WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(10000.0))

	svc := services.NewAnalyticsService(
		repositories.NewTransactionRepository(db),
		repositories.NewCreditRepository(db),
	)

	balance, err := svc.PredictBalance("acc-1", 400) // > 365, должен обрезаться
	assert.NoError(t, err)
	assert.Equal(t, 10000.0, balance)
	assert.NoError(t, mock.ExpectationsWereMet())
}
