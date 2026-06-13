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

func setupTransactionSvc(t *testing.T) (*services.TransactionService, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	svc := services.NewTransactionService(
		repositories.NewAccountRepository(db),
		repositories.NewTransactionRepository(db),
	)
	return svc, mock, func() { db.Close() }
}

// ─── Transfer ────────────────────────────────────────────────────────────────

func TestTransactionService_Transfer_Success(t *testing.T) {
	svc, mock, cleanup := setupTransactionSvc(t)
	defer cleanup()

	// FindByID fromAccount
	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-from").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-from", "user-1", 5000.0, "RUB"))
	// FindByID toAccount
	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-to").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-to", "user-2", 0.0, "RUB"))

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE accounts`).
		WithArgs(-1000.0, "acc-from").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`UPDATE accounts`).
		WithArgs(1000.0, "acc-to").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(`INSERT INTO transactions`).
		WithArgs("acc-from", -1000.0, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow("tx-1", time.Now()))
	mock.ExpectQuery(`INSERT INTO transactions`).
		WithArgs("acc-to", 1000.0, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow("tx-2", time.Now()))
	mock.ExpectCommit()

	err := svc.Transfer("acc-from", "acc-to", 1000.0)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTransactionService_Transfer_SenderNotFound(t *testing.T) {
	svc, mock, cleanup := setupTransactionSvc(t)
	defer cleanup()

	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-missing").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}))

	err := svc.Transfer("acc-missing", "acc-to", 100.0)
	assert.ErrorContains(t, err, "отправителя не найден")
}

func TestTransactionService_Transfer_ReceiverNotFound(t *testing.T) {
	svc, mock, cleanup := setupTransactionSvc(t)
	defer cleanup()

	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-from").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-from", "user-1", 5000.0, "RUB"))
	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-missing").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}))

	err := svc.Transfer("acc-from", "acc-missing", 100.0)
	assert.ErrorContains(t, err, "получателя не найден")
}

func TestTransactionService_Transfer_InsufficientFunds(t *testing.T) {
	svc, mock, cleanup := setupTransactionSvc(t)
	defer cleanup()

	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-from").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-from", "user-1", 50.0, "RUB"))
	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-to").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-to", "user-2", 0.0, "RUB"))

	err := svc.Transfer("acc-from", "acc-to", 1000.0)
	assert.ErrorContains(t, err, "недостаточно средств")
}

func TestTransactionService_Transfer_RollbackOnError(t *testing.T) {
	svc, mock, cleanup := setupTransactionSvc(t)
	defer cleanup()

	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).WithArgs("acc-from").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-from", "user-1", 5000.0, "RUB"))
	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).WithArgs("acc-to").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-to", "user-2", 0.0, "RUB"))

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE accounts`).
		WithArgs(-1000.0, "acc-from").
		WillReturnError(assert.AnError)
	mock.ExpectRollback()

	err := svc.Transfer("acc-from", "acc-to", 1000.0)
	assert.Error(t, err)
}

// ─── Deposit ─────────────────────────────────────────────────────────────────

func TestTransactionService_Deposit_Success(t *testing.T) {
	svc, mock, cleanup := setupTransactionSvc(t)
	defer cleanup()

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE accounts`).
		WithArgs(500.0, "acc-1").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(`INSERT INTO transactions`).
		WithArgs("acc-1", 500.0, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow("tx-1", time.Now()))
	mock.ExpectCommit()

	err := svc.Deposit("acc-1", 500.0)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTransactionService_Deposit_ZeroAmount(t *testing.T) {
	svc, _, cleanup := setupTransactionSvc(t)
	defer cleanup()

	err := svc.Deposit("acc-1", 0)
	assert.ErrorContains(t, err, "должна быть положительной")
}

func TestTransactionService_Deposit_NegativeAmount(t *testing.T) {
	svc, _, cleanup := setupTransactionSvc(t)
	defer cleanup()

	err := svc.Deposit("acc-1", -100.0)
	assert.ErrorContains(t, err, "должна быть положительной")
}

// ─── Withdraw ────────────────────────────────────────────────────────────────

func TestTransactionService_Withdraw_Success(t *testing.T) {
	svc, mock, cleanup := setupTransactionSvc(t)
	defer cleanup()

	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-1", "user-1", 1000.0, "RUB"))
	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE accounts`).
		WithArgs(-300.0, "acc-1").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(`INSERT INTO transactions`).
		WithArgs("acc-1", -300.0, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow("tx-1", time.Now()))
	mock.ExpectCommit()

	err := svc.Withdraw("acc-1", 300.0)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTransactionService_Withdraw_InsufficientFunds(t *testing.T) {
	svc, mock, cleanup := setupTransactionSvc(t)
	defer cleanup()

	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-1", "user-1", 100.0, "RUB"))

	err := svc.Withdraw("acc-1", 500.0)
	assert.ErrorContains(t, err, "недостаточно средств")
}

func TestTransactionService_Withdraw_AccountNotFound(t *testing.T) {
	svc, mock, cleanup := setupTransactionSvc(t)
	defer cleanup()

	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-missing").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}))

	err := svc.Withdraw("acc-missing", 100.0)
	assert.Error(t, err)
}

// ─── GetTransactions ─────────────────────────────────────────────────────────

func TestTransactionService_GetTransactions_Success(t *testing.T) {
	svc, mock, cleanup := setupTransactionSvc(t)
	defer cleanup()

	mock.ExpectQuery(`SELECT .+ FROM transactions WHERE account_id`).
		WithArgs("acc-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "account_id", "amount", "type", "description", "created_at"}).
			AddRow("tx-1", "acc-1", 1000.0, "deposit", "Пополнение", time.Now()).
			AddRow("tx-2", "acc-1", -200.0, "withdraw", "Списание", time.Now()))

	txs, err := svc.GetTransactions("acc-1")
	assert.NoError(t, err)
	assert.Len(t, txs, 2)
	assert.Equal(t, 1000.0, txs[0].Amount)
	assert.Equal(t, -200.0, txs[1].Amount)
}

func TestTransactionService_GetTransactions_Empty(t *testing.T) {
	svc, mock, cleanup := setupTransactionSvc(t)
	defer cleanup()

	mock.ExpectQuery(`SELECT .+ FROM transactions WHERE account_id`).
		WithArgs("acc-empty").
		WillReturnRows(sqlmock.NewRows([]string{"id", "account_id", "amount", "type", "description", "created_at"}))

	txs, err := svc.GetTransactions("acc-empty")
	assert.NoError(t, err)
	assert.Empty(t, txs)
}
