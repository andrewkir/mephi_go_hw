package services

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"mephi_go_hw/internal/models"
	"mephi_go_hw/internal/repositories"
	"strconv"
	"time"
)

type CardService struct {
	repo      *repositories.CardRepository
	secretKey string
}

func NewCardService(repo *repositories.CardRepository, secretKey string) *CardService {
	return &CardService{repo: repo, secretKey: secretKey}
}

func generateCardNumber() string {
	prefix := "424242"
	randomPart := fmt.Sprintf("%010d", time.Now().UnixNano()%10000000000)
	number := prefix + randomPart

	sum := 0
	for i, c := range number {
		digit, _ := strconv.Atoi(string(c))
		if i%2 == 0 {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
	}
	checkDigit := (10 - (sum % 10)) % 10
	return number + strconv.Itoa(checkDigit)
}

func (s *CardService) CreateCard(userID, accountID string) (*models.Card, error) {
	card := &models.Card{
		UserID:    userID,
		AccountID: accountID,
		Number:    generateCardNumber(),
		Expiry:    time.Now().AddDate(3, 0, 0).Format("01/06"),
		CVV:       fmt.Sprintf("%03d", time.Now().UnixNano()%1000),
	}

	h := hmac.New(sha256.New, []byte(s.secretKey))
	h.Write([]byte(card.Number + card.Expiry))
	card.HMAC = hex.EncodeToString(h.Sum(nil))

	return card, s.repo.Create(card)
}

func (s *CardService) GetUserCards(userID string) ([]models.Card, error) {
	return s.repo.FindByUserID(userID)
}
