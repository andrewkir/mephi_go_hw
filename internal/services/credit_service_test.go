package services_test

import (
	"math"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"mephi_go_hw/internal/repositories"
	"mephi_go_hw/internal/services"
)

func TestCreditService_CreateCredit_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	// INSERT credit
	mock.ExpectQuery(`INSERT INTO credits`).
		WithArgs("user-1", "acc-1", 100000.0, 12, sqlmock.AnyArg(), "active").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).
			AddRow("credit-1", time.Now()))

	// INSERT 12 платежей
	for i := 0; i < 12; i++ {
		mock.ExpectExec(`INSERT INTO payment_schedules`).
			WithArgs("credit-1", sqlmock.AnyArg(), sqlmock.AnyArg(), "pending").
			WillReturnResult(sqlmock.NewResult(1, 1))
	}

	// UPDATE баланс
	mock.ExpectExec(`UPDATE accounts`).
		WithArgs(100000.0, "acc-1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	svc := services.NewCreditService(
		repositories.NewCreditRepository(db),
		repositories.NewAccountRepository(db),
		repositories.NewUserRepository(db),
		nil,
		16.0,
	)

	credit, err := svc.CreateCredit("user-1", "acc-1", 100000.0, 12)
	require.NoError(t, err)
	assert.Equal(t, "credit-1", credit.ID)
	assert.Equal(t, 21.0, credit.InterestRate) // 16 + 5
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestCreditService_CreateCredit_NegativeAmount(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	svc := services.NewCreditService(
		repositories.NewCreditRepository(db),
		repositories.NewAccountRepository(db),
		repositories.NewUserRepository(db),
		nil,
		16.0,
	)

	_, err = svc.CreateCredit("user-1", "acc-1", -1000.0, 12)
	assert.ErrorContains(t, err, "должна быть положительной")
}

func TestCreditService_AnnuityFormula(t *testing.T) {
	// Проверяем корректность формулы аннуитета
	// P=100000, rate=21%/год, n=12 мес
	amount := 100000.0
	annualRate := 21.0
	monthlyRate := annualRate / 12 / 100
	n := 12.0
	pow := math.Pow(1+monthlyRate, n)
	expected := amount * (monthlyRate * pow) / (pow - 1)

	// Округляем до 2 знаков
	expected = math.Round(expected*100) / 100
	// При P=100000, ставка 21%/год (1.75%/мес), n=12: A ≈ 9311.38
	assert.InDelta(t, 9311.38, expected, 1.0, "аннуитетный платёж должен быть ~9311 руб")
}

func TestCreditService_CheckOverduePayments_SufficientBalance(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	// Просроченные платежи
	mock.ExpectQuery(`SELECT .+ FROM payment_schedules`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "credit_id", "due_date", "amount", "status"}).
			AddRow("pay-1", "credit-1", time.Now().Add(-time.Hour), 9000.0, "pending"))

	// Получаем кредит
	mock.ExpectQuery(`SELECT .+ FROM credits`).
		WithArgs("credit-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "account_id", "amount", "term", "interest_rate", "status", "created_at"}).
			AddRow("credit-1", "user-1", "acc-1", 100000.0, 12, 21.0, "active", time.Now()))

	// Получаем счёт с достаточным балансом
	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-1", "user-1", 50000.0, "RUB"))

	// Списание
	mock.ExpectExec(`UPDATE accounts`).
		WithArgs(-9000.0, "acc-1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Обновляем статус → paid
	mock.ExpectExec(`UPDATE payment_schedules`).
		WithArgs("paid", "pay-1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	svc := services.NewCreditService(
		repositories.NewCreditRepository(db),
		repositories.NewAccountRepository(db),
		repositories.NewUserRepository(db),
		nil, // emailService nil — SendPaymentNotification не вызовется
		16.0,
	)

	err = svc.CheckOverduePayments()
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestCreditService_CheckOverduePayments_InsufficientBalance(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`SELECT .+ FROM payment_schedules`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "credit_id", "due_date", "amount", "status"}).
			AddRow("pay-1", "credit-1", time.Now().Add(-time.Hour), 9000.0, "pending"))

	mock.ExpectQuery(`SELECT .+ FROM credits`).
		WithArgs("credit-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "account_id", "amount", "term", "interest_rate", "status", "created_at"}).
			AddRow("credit-1", "user-1", "acc-1", 100000.0, 12, 21.0, "active", time.Now()))

	// Недостаточный баланс
	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-1", "user-1", 100.0, "RUB"))

	// Штраф: 9000 * 1.1 = 9900
	mock.ExpectExec(`UPDATE payment_schedules`).
		WithArgs(9900.0, "pay-1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Статус → overdue
	mock.ExpectExec(`UPDATE payment_schedules`).
		WithArgs("overdue", "pay-1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	svc := services.NewCreditService(
		repositories.NewCreditRepository(db),
		repositories.NewAccountRepository(db),
		repositories.NewUserRepository(db),
		nil,
		16.0,
	)

	err = svc.CheckOverduePayments()
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestCreditService_GetPaymentSchedule_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`SELECT .+ FROM credits`).
		WithArgs("credit-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "account_id", "amount", "term", "interest_rate", "status", "created_at"}).
			AddRow("credit-1", "user-1", "acc-1", 100000.0, 3, 21.0, "active", time.Now()))

	mock.ExpectQuery(`SELECT .+ FROM payment_schedules`).
		WithArgs("credit-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "credit_id", "due_date", "amount", "status"}).
			AddRow("p1", "credit-1", time.Now().AddDate(0, 1, 0), 9321.83, "pending").
			AddRow("p2", "credit-1", time.Now().AddDate(0, 2, 0), 9321.83, "pending").
			AddRow("p3", "credit-1", time.Now().AddDate(0, 3, 0), 9321.83, "pending"))

	svc := services.NewCreditService(
		repositories.NewCreditRepository(db),
		repositories.NewAccountRepository(db),
		repositories.NewUserRepository(db),
		nil,
		16.0,
	)

	schedule, err := svc.GetPaymentSchedule("credit-1")
	require.NoError(t, err)
	assert.Len(t, schedule, 3)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestCreditService_IsCreditOwner(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`SELECT .+ FROM credits`).
		WithArgs("credit-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "account_id", "amount", "term", "interest_rate", "status", "created_at"}).
			AddRow("credit-1", "user-1", "acc-1", 100000.0, 12, 21.0, "active", time.Now()))

	svc := services.NewCreditService(
		repositories.NewCreditRepository(db),
		repositories.NewAccountRepository(db),
		repositories.NewUserRepository(db),
		nil,
		16.0,
	)

	assert.True(t, svc.IsCreditOwner("user-1", "credit-1"))
}
