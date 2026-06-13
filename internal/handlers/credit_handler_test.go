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

func TestCreditHandler_CreateCredit_Success(t *testing.T) {
	db, mock := newMockDB()
	defer db.Close()

	mock.ExpectQuery(`INSERT INTO credits`).
		WithArgs("user-1", "acc-1", 50000.0, 12, sqlmock.AnyArg(), "active").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).
			AddRow("credit-1", time.Now()))

	for i := 0; i < 12; i++ {
		mock.ExpectExec(`INSERT INTO payment_schedules`).
			WithArgs("credit-1", sqlmock.AnyArg(), sqlmock.AnyArg(), "pending").
			WillReturnResult(sqlmock.NewResult(1, 1))
	}

	mock.ExpectExec(`UPDATE accounts`).
		WithArgs(50000.0, "acc-1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	_, _, _, _, creditSvc, _ := newTestServices(db)
	h := handlers.NewCreditHandler(creditSvc)

	body := `{"account_id":"acc-1","amount":50000,"term_months":12}`
	req := reqWithUser("POST", "/credits", body, "user-1")
	rr := httptest.NewRecorder()
	h.CreateCredit(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)
	var resp models.ApiResponse
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.True(t, resp.Success)
}

func TestCreditHandler_CreateCredit_InvalidBody(t *testing.T) {
	db, _ := newMockDB()
	defer db.Close()

	_, _, _, _, creditSvc, _ := newTestServices(db)
	h := handlers.NewCreditHandler(creditSvc)

	req := reqWithUser("POST", "/credits", "not json", "user-1")
	rr := httptest.NewRecorder()
	h.CreateCredit(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestCreditHandler_GetPaymentSchedule_Success(t *testing.T) {
	db, mock := newMockDB()
	defer db.Close()

	now := time.Now()

	// IsCreditOwner
	mock.ExpectQuery(`SELECT .+ FROM credits`).
		WithArgs("credit-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "account_id", "amount", "term", "interest_rate", "status", "created_at"}).
			AddRow("credit-1", "user-1", "acc-1", 50000.0, 3, 21.0, "active", now))

	// GetPaymentSchedule - GetCreditByID
	mock.ExpectQuery(`SELECT .+ FROM credits`).
		WithArgs("credit-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "account_id", "amount", "term", "interest_rate", "status", "created_at"}).
			AddRow("credit-1", "user-1", "acc-1", 50000.0, 3, 21.0, "active", now))

	// GetPaymentsByCreditID
	mock.ExpectQuery(`SELECT .+ FROM payment_schedules`).
		WithArgs("credit-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "credit_id", "due_date", "amount", "status"}).
			AddRow("p1", "credit-1", now.AddDate(0, 1, 0), 4660.91, "pending").
			AddRow("p2", "credit-1", now.AddDate(0, 2, 0), 4660.91, "pending").
			AddRow("p3", "credit-1", now.AddDate(0, 3, 0), 4660.91, "pending"))

	_, _, _, _, creditSvc, _ := newTestServices(db)
	h := handlers.NewCreditHandler(creditSvc)

	req := reqWithUser("GET", "/credits/credit-1/schedule", "", "user-1")
	req = setMuxVar(req, "credit_id", "credit-1")
	rr := httptest.NewRecorder()
	h.GetPaymentSchedule(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var resp models.ApiResponse
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.True(t, resp.Success)
}

func TestCreditHandler_GetPaymentSchedule_Forbidden(t *testing.T) {
	db, mock := newMockDB()
	defer db.Close()

	// Кредит принадлежит другому пользователю
	mock.ExpectQuery(`SELECT .+ FROM credits`).
		WithArgs("credit-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "account_id", "amount", "term", "interest_rate", "status", "created_at"}).
			AddRow("credit-1", "other-user", "acc-1", 50000.0, 3, 21.0, "active", time.Now()))

	_, _, _, _, creditSvc, _ := newTestServices(db)
	h := handlers.NewCreditHandler(creditSvc)

	req := reqWithUser("GET", "/credits/credit-1/schedule", "", "user-1")
	req = setMuxVar(req, "credit_id", "credit-1")
	rr := httptest.NewRecorder()
	h.GetPaymentSchedule(rr, req)

	assert.Equal(t, http.StatusForbidden, rr.Code)
}
