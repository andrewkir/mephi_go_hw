package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"mephi_go_hw/internal/models"
	"mephi_go_hw/internal/services"
)

type CardHandler struct {
	cardService    *services.CardService
	accountService *services.AccountService
}

func NewCardHandler(cardService *services.CardService, accountService *services.AccountService) *CardHandler {
	return &CardHandler{cardService: cardService, accountService: accountService}
}

func (h *CardHandler) CreateCard(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	accountID := mux.Vars(r)["account_id"]

	if _, err := h.accountService.GetAccount(accountID, userID); err != nil {
		http.Error(w, "Доступ к счёту запрещён", http.StatusForbidden)
		return
	}

	card, err := h.cardService.CreateCard(userID, accountID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.NewSuccessResponse(card))
}

func (h *CardHandler) GetCards(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	cards, err := h.cardService.GetUserCards(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(models.NewSuccessResponse(cards))
}
