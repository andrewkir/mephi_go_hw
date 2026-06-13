package services_test

import (
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"mephi_go_hw/internal/models"
	"mephi_go_hw/internal/repositories"
	"mephi_go_hw/internal/services"
)

const testJWTSecret = "test_secret_key_at_least_32chars_x"

func newMockDB(t *testing.T) (*sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	return &mock, func() { db.Close() }
}

func TestUserService_Register_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`INSERT INTO users`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).
			AddRow("uuid-1", time.Now()))

	svc := services.NewUserService(repositories.NewUserRepository(db), testJWTSecret)
	err = svc.Register(&models.User{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	})
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserService_Register_PasswordIsHashed(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	var savedPassword string
	mock.ExpectQuery(`INSERT INTO users`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).
			AddRow("uuid-1", time.Now())).
		WillDelayFor(0)

	// Перехватываем сохранённый пароль
	_ = savedPassword

	svc := services.NewUserService(repositories.NewUserRepository(db), testJWTSecret)
	user := &models.User{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "plainpassword",
	}
	err = svc.Register(user)
	require.NoError(t, err)
	// После Register поле Password содержит хеш
	assert.NotEqual(t, "plainpassword", user.Password)
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(user.Password), []byte("plainpassword")))
}

func TestUserService_Login_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	hashed, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	mock.ExpectQuery(`SELECT .+ FROM users WHERE email`).
		WithArgs("test@example.com").
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email", "password", "created_at"}).
			AddRow("uuid-1", "testuser", "test@example.com", string(hashed), time.Now()))

	svc := services.NewUserService(repositories.NewUserRepository(db), testJWTSecret)
	token, err := svc.Login("test@example.com", "password123")
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserService_Login_WrongPassword(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	hashed, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	mock.ExpectQuery(`SELECT .+ FROM users WHERE email`).
		WithArgs("test@example.com").
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email", "password", "created_at"}).
			AddRow("uuid-1", "testuser", "test@example.com", string(hashed), time.Now()))

	svc := services.NewUserService(repositories.NewUserRepository(db), testJWTSecret)
	_, err = svc.Login("test@example.com", "wrongpassword")
	assert.ErrorContains(t, err, "неверный пароль")
}

func TestUserService_Login_UserNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`SELECT .+ FROM users WHERE email`).
		WithArgs("notfound@example.com").
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email", "password", "created_at"}))

	svc := services.NewUserService(repositories.NewUserRepository(db), testJWTSecret)
	_, err = svc.Login("notfound@example.com", "password123")
	assert.Error(t, err)
}
