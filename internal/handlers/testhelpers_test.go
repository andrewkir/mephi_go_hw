package handlers_test

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"time"

	"mephi_go_hw/internal/repositories"
	"mephi_go_hw/internal/services"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "test_secret_key_32_characters_xxx"

func makeAuthToken(userID string) string {
	claims := &jwt.RegisteredClaims{
		Subject:   userID,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, _ := token.SignedString([]byte(testSecret))
	return s
}

func reqWithUser(method, url, body, userID string) *http.Request {
	var req *http.Request
	if body != "" {
		req, _ = http.NewRequest(method, url, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req, _ = http.NewRequest(method, url, nil)
	}
	ctx := context.WithValue(req.Context(), "userID", userID)
	return req.WithContext(ctx)
}

// newTestServices создаёт все сервисы на основе sqlmock DB
func newTestServices(db *sql.DB) (
	*services.UserService,
	*services.AccountService,
	*services.CardService,
	*services.TransactionService,
	*services.CreditService,
	*services.AnalyticsService,
) {
	userRepo := repositories.NewUserRepository(db)
	accountRepo := repositories.NewAccountRepository(db)
	cardRepo := repositories.NewCardRepository(db)
	txRepo := repositories.NewTransactionRepository(db)
	creditRepo := repositories.NewCreditRepository(db)

	return services.NewUserService(userRepo, testSecret),
		services.NewAccountService(accountRepo),
		services.NewCardService(cardRepo, "hmac_secret"),
		services.NewTransactionService(accountRepo, txRepo),
		services.NewCreditService(creditRepo, accountRepo, userRepo, nil, 16.0),
		services.NewAnalyticsService(txRepo, creditRepo)
}

func newMockDB() (*sql.DB, sqlmock.Sqlmock) {
	db, mock, _ := sqlmock.New()
	return db, mock
}

func stringReader(s string) *strings.Reader {
	return strings.NewReader(s)
}
