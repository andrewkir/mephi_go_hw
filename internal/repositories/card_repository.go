package repositories

import (
	"database/sql"

	"golang.org/x/crypto/bcrypt"
	"mephi_go_hw/internal/models"
)

type CardRepository struct {
	db *sql.DB
}

func NewCardRepository(db *sql.DB) *CardRepository {
	return &CardRepository{db: db}
}

func (r *CardRepository) Create(card *models.Card) error {
	hashedCVV, err := bcrypt.GenerateFromPassword([]byte(card.CVV), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO cards (user_id, account_id, number, expiry, cvv_hash, hmac)
		VALUES ($1, $2, pgp_sym_encrypt($3, 'aes_key'), $4, $5, $6)
		RETURNING id, created_at
	`
	return r.db.QueryRow(query,
		card.UserID, card.AccountID, card.Number, card.Expiry, hashedCVV, card.HMAC,
	).Scan(&card.ID, &card.CreatedAt)
}

func (r *CardRepository) FindByUserID(userID string) ([]models.Card, error) {
	query := `
		SELECT id, account_id, pgp_sym_decrypt(number::bytea, 'aes_key') as number, expiry, hmac, created_at
		FROM cards WHERE user_id = $1
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []models.Card
	for rows.Next() {
		var card models.Card
		if err := rows.Scan(&card.ID, &card.AccountID, &card.Number, &card.Expiry, &card.HMAC, &card.CreatedAt); err != nil {
			return nil, err
		}
		cards = append(cards, card)
	}
	return cards, nil
}
