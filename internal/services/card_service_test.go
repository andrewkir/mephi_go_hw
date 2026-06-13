package services_test

import (
	"testing"
	"time"

	"mephi_go_hw/internal/repositories"
	"mephi_go_hw/internal/services"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCardService_CreateCard_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`INSERT INTO cards`).
		WithArgs("user-1", "acc-1", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).
			AddRow("card-1", time.Now()))

	svc := services.NewCardService(repositories.NewCardRepository(db), "secret_hmac_key")
	card, err := svc.CreateCard("user-1", "acc-1")

	assert.NoError(t, err)
	require.NotNil(t, card)
	assert.Equal(t, "user-1", card.UserID)
	assert.Equal(t, "acc-1", card.AccountID)
	assert.NotEmpty(t, card.Number)
	assert.NotEmpty(t, card.Expiry)
	assert.NotEmpty(t, card.HMAC)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestCardService_CreateCard_LuhnValid(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`INSERT INTO cards`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).
			AddRow("card-1", time.Now()))

	svc := services.NewCardService(repositories.NewCardRepository(db), "secret_hmac_key")
	card, err := svc.CreateCard("user-1", "acc-1")
	require.NoError(t, err)

	assert.True(t, LuhnCheck(card.Number), "номер карты должен проходить проверку Луна: %s", card.Number)
}

func TestCardService_GetUserCards_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`SELECT .+ FROM cards WHERE user_id`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "account_id", "number", "expiry", "hmac", "created_at"}).
			AddRow("card-1", "acc-1", "4242424242424242", "01/28", "hmacvalue", time.Now()).
			AddRow("card-2", "acc-1", "4242424242424243", "02/28", "hmacvalue2", time.Now()))

	svc := services.NewCardService(repositories.NewCardRepository(db), "secret")
	cards, err := svc.GetUserCards("user-1")

	assert.NoError(t, err)
	assert.Len(t, cards, 2)
	assert.Equal(t, "card-1", cards[0].ID)
}

func TestCardService_GetUserCards_Empty(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`SELECT .+ FROM cards WHERE user_id`).
		WithArgs("user-no-cards").
		WillReturnRows(sqlmock.NewRows([]string{"id", "account_id", "number", "expiry", "hmac", "created_at"}))

	svc := services.NewCardService(repositories.NewCardRepository(db), "secret")
	cards, err := svc.GetUserCards("user-no-cards")

	assert.NoError(t, err)
	assert.Empty(t, cards)
}

func LuhnCheck(number string) bool {
	if len(number) < 2 {
		return false
	}
	payload := number[:len(number)-1]
	checkDigit := int(number[len(number)-1] - '0')

	sum := 0
	for i := 0; i < len(payload); i++ {
		digit := int(payload[i] - '0')
		if i%2 == 0 {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
	}
	return (sum+checkDigit)%10 == 0
}
