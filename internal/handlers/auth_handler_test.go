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
	"golang.org/x/crypto/bcrypt"
	"mephi_go_hw/internal/handlers"
	"mephi_go_hw/internal/models"
)

func TestAuthHandler_Register_Success(t *testing.T) {
	db, mock := newMockDB()
	defer db.Close()

	mock.ExpectQuery(`INSERT INTO users`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).
			AddRow("user-1", time.Now()))

	userSvc, _, _, _, _, _ := newTestServices(db)
	h := handlers.NewAuthHandler(userSvc)

	body := `{"username":"testuser","email":"test@example.com","password":"password123"}`
	req, _ := http.NewRequest("POST", "/register", stringReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.Register(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)
	var resp models.ApiResponse
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.True(t, resp.Success)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAuthHandler_Register_InvalidBody(t *testing.T) {
	db, _ := newMockDB()
	defer db.Close()

	userSvc, _, _, _, _, _ := newTestServices(db)
	h := handlers.NewAuthHandler(userSvc)

	req, _ := http.NewRequest("POST", "/register", stringReader("not json"))
	rr := httptest.NewRecorder()
	h.Register(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestAuthHandler_Login_Success(t *testing.T) {
	db, mock := newMockDB()
	defer db.Close()

	hashed, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	mock.ExpectQuery(`SELECT .+ FROM users WHERE email`).
		WithArgs("test@example.com").
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email", "password", "created_at"}).
			AddRow("user-1", "testuser", "test@example.com", string(hashed), time.Now()))

	userSvc, _, _, _, _, _ := newTestServices(db)
	h := handlers.NewAuthHandler(userSvc)

	body := `{"email":"test@example.com","password":"password123"}`
	req, _ := http.NewRequest("POST", "/login", stringReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.Login(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var resp models.ApiResponse
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.True(t, resp.Success)
	data, ok := resp.Data.(map[string]interface{})
	require.True(t, ok)
	assert.NotEmpty(t, data["token"])
}

func TestAuthHandler_Login_WrongCredentials(t *testing.T) {
	db, mock := newMockDB()
	defer db.Close()

	hashed, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	mock.ExpectQuery(`SELECT .+ FROM users WHERE email`).
		WithArgs("test@example.com").
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email", "password", "created_at"}).
			AddRow("user-1", "testuser", "test@example.com", string(hashed), time.Now()))

	userSvc, _, _, _, _, _ := newTestServices(db)
	h := handlers.NewAuthHandler(userSvc)

	body := `{"email":"test@example.com","password":"wrongpassword"}`
	req, _ := http.NewRequest("POST", "/login", stringReader(body))
	rr := httptest.NewRecorder()
	h.Login(rr, req)

	assert.Equal(t, http.StatusUnauthorized, rr.Code)
}

