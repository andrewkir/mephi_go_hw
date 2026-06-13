package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"mephi_go_hw/internal/handlers"
	"mephi_go_hw/internal/models"
)

func TestTransactionHandler_Transfer_Success(t *testing.T) {
	db, mock := newMockDB()
	defer db.Close()

	// Проверка владельца fromAccount
	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-from").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-from", "user-1", 5000.0, "RUB"))

	// Проверка fromAccount в Transfer (достаточно средств)
	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-from").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-from", "user-1", 5000.0, "RUB"))

	// Проверка toAccount
	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-to").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-to", "user-2", 0.0, "RUB"))

	// Транзакция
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

	_, accountSvc, _, txSvc, _, _ := newTestServices(db)
	h := handlers.NewTransactionHandler(txSvc, accountSvc)

	body := `{"from_account_id":"acc-from","to_account_id":"acc-to","amount":1000}`
	req := reqWithUser("POST", "/transfer", body, "user-1")
	rr := httptest.NewRecorder()
	h.Transfer(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var resp models.ApiResponse
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.True(t, resp.Success)
}

func TestTransactionHandler_Transfer_Forbidden(t *testing.T) {
	db, mock := newMockDB()
	defer db.Close()

	// fromAccount принадлежит другому пользователю
	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-from").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-from", "other-user", 5000.0, "RUB"))

	_, accountSvc, _, txSvc, _, _ := newTestServices(db)
	h := handlers.NewTransactionHandler(txSvc, accountSvc)

	body := `{"from_account_id":"acc-from","to_account_id":"acc-to","amount":1000}`
	req := reqWithUser("POST", "/transfer", body, "user-1")
	rr := httptest.NewRecorder()
	h.Transfer(rr, req)

	assert.Equal(t, http.StatusForbidden, rr.Code)
}

func TestTransactionHandler_Deposit_Success(t *testing.T) {
	db, mock := newMockDB()
	defer db.Close()

	// Проверка владельца счёта
	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-1", "user-1", 100.0, "RUB"))

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE accounts`).
		WithArgs(500.0, "acc-1").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(`INSERT INTO transactions`).
		WithArgs("acc-1", 500.0, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow("tx-1", time.Now()))
	mock.ExpectCommit()

	_, accountSvc, _, txSvc, _, _ := newTestServices(db)
	h := handlers.NewTransactionHandler(txSvc, accountSvc)

	req := reqWithUser("POST", "/accounts/acc-1/deposit", `{"amount":500}`, "user-1")
	req = setMuxVar(req, "account_id", "acc-1")
	rr := httptest.NewRecorder()
	h.Deposit(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
}

func TestTransactionHandler_Withdraw_InsufficientFunds(t *testing.T) {
	db, mock := newMockDB()
	defer db.Close()

	// Проверка владельца
	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-1", "user-1", 100.0, "RUB"))

	// Проверка баланса в Withdraw
	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-1", "user-1", 100.0, "RUB"))

	_, accountSvc, _, txSvc, _, _ := newTestServices(db)
	h := handlers.NewTransactionHandler(txSvc, accountSvc)

	req := reqWithUser("POST", "/accounts/acc-1/withdraw", `{"amount":9999}`, "user-1")
	req = setMuxVar(req, "account_id", "acc-1")
	rr := httptest.NewRecorder()
	h.Withdraw(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}
