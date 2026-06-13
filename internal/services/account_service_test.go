package services_test

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"mephi_go_hw/internal/repositories"
	"mephi_go_hw/internal/services"
)

func TestAccountService_CreateAccount_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`INSERT INTO accounts`).
		WithArgs("user-1", 0.0, "RUB").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("acc-1"))

	svc := services.NewAccountService(repositories.NewAccountRepository(db))
	acc, err := svc.CreateAccount("user-1")

	assert.NoError(t, err)
	assert.Equal(t, "acc-1", acc.ID)
	assert.Equal(t, "user-1", acc.UserID)
	assert.Equal(t, "RUB", acc.Currency)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAccountService_GetAccount_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-1", "user-1", 1000.0, "RUB"))

	svc := services.NewAccountService(repositories.NewAccountRepository(db))
	acc, err := svc.GetAccount("acc-1", "user-1")

	assert.NoError(t, err)
	assert.Equal(t, "acc-1", acc.ID)
	assert.Equal(t, 1000.0, acc.Balance)
}

func TestAccountService_GetAccount_Forbidden(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-1", "owner-user", 1000.0, "RUB"))

	svc := services.NewAccountService(repositories.NewAccountRepository(db))
	_, err = svc.GetAccount("acc-1", "other-user")

	assert.ErrorContains(t, err, "доступ к счету запрещен")
}

func TestAccountService_Deposit_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectExec(`UPDATE accounts`).
		WithArgs(500.0, "acc-1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	svc := services.NewAccountService(repositories.NewAccountRepository(db))
	err = svc.Deposit("acc-1", 500.0)

	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAccountService_Deposit_NegativeAmount(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	svc := services.NewAccountService(repositories.NewAccountRepository(db))
	err = svc.Deposit("acc-1", -100.0)
	assert.ErrorContains(t, err, "сумма должна быть положительной")
}

func TestAccountService_Deposit_ZeroAmount(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	svc := services.NewAccountService(repositories.NewAccountRepository(db))
	err = svc.Deposit("acc-1", 0)
	assert.Error(t, err)
}

func TestAccountService_Withdraw_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-1", "user-1", 1000.0, "RUB"))
	mock.ExpectExec(`UPDATE accounts`).
		WithArgs(-300.0, "acc-1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	svc := services.NewAccountService(repositories.NewAccountRepository(db))
	err = svc.Withdraw("acc-1", 300.0)

	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAccountService_Withdraw_InsufficientFunds(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-1", "user-1", 100.0, "RUB"))

	svc := services.NewAccountService(repositories.NewAccountRepository(db))
	err = svc.Withdraw("acc-1", 500.0)

	assert.ErrorContains(t, err, "недостаточно средств")
}
