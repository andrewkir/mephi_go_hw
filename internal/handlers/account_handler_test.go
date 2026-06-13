package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"mephi_go_hw/internal/handlers"
	"mephi_go_hw/internal/models"
)

func TestAccountHandler_CreateAccount_Success(t *testing.T) {
	db, mock := newMockDB()
	defer db.Close()

	mock.ExpectQuery(`INSERT INTO accounts`).
		WithArgs("user-1", 0.0, "RUB").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("acc-1"))

	_, accountSvc, _, _, _, _ := newTestServices(db)
	h := handlers.NewAccountHandler(accountSvc)

	req := reqWithUser("POST", "/accounts", "", "user-1")
	rr := httptest.NewRecorder()
	h.CreateAccount(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)
	var resp models.ApiResponse
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.True(t, resp.Success)
}

func TestAccountHandler_GetAccount_Success(t *testing.T) {
	db, mock := newMockDB()
	defer db.Close()

	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-1", "user-1", 1500.0, "RUB"))

	_, accountSvc, _, _, _, _ := newTestServices(db)
	h := handlers.NewAccountHandler(accountSvc)

	req := reqWithUser("GET", "/accounts/acc-1", "", "user-1")
	req = setMuxVar(req, "id", "acc-1")
	rr := httptest.NewRecorder()
	h.GetAccount(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var resp models.ApiResponse
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.True(t, resp.Success)
}

func TestAccountHandler_GetAccount_Forbidden(t *testing.T) {
	db, mock := newMockDB()
	defer db.Close()

	mock.ExpectQuery(`SELECT .+ FROM accounts WHERE id`).
		WithArgs("acc-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "balance", "currency"}).
			AddRow("acc-1", "other-user", 1500.0, "RUB"))

	_, accountSvc, _, _, _, _ := newTestServices(db)
	h := handlers.NewAccountHandler(accountSvc)

	req := reqWithUser("GET", "/accounts/acc-1", "", "user-1")
	req = setMuxVar(req, "id", "acc-1")
	rr := httptest.NewRecorder()
	h.GetAccount(rr, req)

	assert.Equal(t, http.StatusForbidden, rr.Code)
}

// setMuxVar добавляет переменные пути gorilla/mux в запрос
func setMuxVar(r *http.Request, key, value string) *http.Request {
	vars := map[string]string{key: value}
	return mux.SetURLVars(r, vars)
}
