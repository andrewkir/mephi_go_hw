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

func TestAnalyticsHandler_GetMonthlyStats_Success(t *testing.T) {
	db, mock := newMockDB()
	defer db.Close()

	mock.ExpectQuery(`SELECT .+ FROM transactions`).
		WithArgs("user-1", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "account_id", "amount", "type", "description", "related_id", "created_at"}).
			AddRow("tx-1", "acc-1", 10000.0, "deposit", "", nil, time.Now()).
			AddRow("tx-2", "acc-1", -3000.0, "withdraw", "", nil, time.Now()))

	_, _, _, _, _, analyticsSvc := newTestServices(db)
	h := handlers.NewAnalyticsHandler(analyticsSvc)

	req := reqWithUser("GET", "/analytics/monthly", "", "user-1")
	rr := httptest.NewRecorder()
	h.GetMonthlyStats(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var resp models.ApiResponse
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.True(t, resp.Success)
	data := resp.Data.(map[string]interface{})
	assert.Equal(t, 10000.0, data["income"])
	assert.Equal(t, -3000.0, data["expenses"])
}

func TestAnalyticsHandler_GetCreditLoad_Success(t *testing.T) {
	db, mock := newMockDB()
	defer db.Close()

	now := time.Now()

	mock.ExpectQuery(`SELECT .+ FROM credits`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "account_id", "amount", "term", "interest_rate", "status", "created_at"}).
			AddRow("credit-1", "user-1", "acc-1", 100000.0, 12, 21.0, "active", now))

	mock.ExpectQuery(`SELECT .+ FROM payment_schedules`).
		WithArgs("credit-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "credit_id", "due_date", "amount", "status"}).
			AddRow("p1", "credit-1", time.Date(now.Year(), now.Month(), 15, 0, 0, 0, 0, now.Location()), 9321.83, "pending"))

	_, _, _, _, _, analyticsSvc := newTestServices(db)
	h := handlers.NewAnalyticsHandler(analyticsSvc)

	req := reqWithUser("GET", "/analytics/credit-load", "", "user-1")
	rr := httptest.NewRecorder()
	h.GetCreditLoad(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var resp models.ApiResponse
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.True(t, resp.Success)
}

func TestAnalyticsHandler_PredictBalance_Success(t *testing.T) {
	db, mock := newMockDB()
	defer db.Close()

	mock.ExpectQuery(`SELECT .+ FROM payment_schedules`).
		WithArgs("acc-1", 30).
		WillReturnRows(sqlmock.NewRows([]string{"id", "credit_id", "due_date", "amount", "status"}).
			AddRow("p1", "credit-1", time.Now().AddDate(0, 0, 15), 9000.0, "pending"))

	mock.ExpectQuery(`SELECT balance FROM accounts`).
		WithArgs("acc-1").
		WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(50000.0))

	_, _, _, _, _, analyticsSvc := newTestServices(db)
	h := handlers.NewAnalyticsHandler(analyticsSvc)

	req := reqWithUser("GET", "/accounts/acc-1/predict?days=30", "", "user-1")
	req = setMuxVar(req, "account_id", "acc-1")
	rr := httptest.NewRecorder()
	h.PredictBalance(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var resp models.ApiResponse
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.True(t, resp.Success)
	data := resp.Data.(map[string]interface{})
	assert.InDelta(t, 41000.0, data["predicted_balance"], 1.0)
}

func TestAnalyticsHandler_PredictBalance_DefaultDays(t *testing.T) {
	db, mock := newMockDB()
	defer db.Close()

	// days не указан — должен использоваться default=30
	mock.ExpectQuery(`SELECT .+ FROM payment_schedules`).
		WithArgs("acc-1", 30).
		WillReturnRows(sqlmock.NewRows([]string{"id", "credit_id", "due_date", "amount", "status"}))

	mock.ExpectQuery(`SELECT balance FROM accounts`).
		WithArgs("acc-1").
		WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(10000.0))

	_, _, _, _, _, analyticsSvc := newTestServices(db)
	h := handlers.NewAnalyticsHandler(analyticsSvc)

	req := reqWithUser("GET", "/accounts/acc-1/predict", "", "user-1")
	req = setMuxVar(req, "account_id", "acc-1")
	rr := httptest.NewRecorder()
	h.PredictBalance(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
}
