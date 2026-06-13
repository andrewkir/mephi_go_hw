package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gorilla/mux"
	"mephi_go_hw/internal/models"
	"mephi_go_hw/internal/services"
)

type CreditHandler struct {
	creditService *services.CreditService
}

func NewCreditHandler(cs *services.CreditService) *CreditHandler {
	return &CreditHandler{creditService: cs}
}

func (h *CreditHandler) CreateCredit(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	var req struct {
		AccountID  string  `json:"account_id"`
		Amount     float64 `json:"amount"`
		TermMonths int     `json:"term_months"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	credit, err := h.creditService.CreateCredit(userID, req.AccountID, req.Amount, req.TermMonths)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.NewSuccessResponse(credit))
}

func (h *CreditHandler) GetPaymentSchedule(w http.ResponseWriter, r *http.Request) {
	creditID := mux.Vars(r)["credit_id"]
	userID := r.Context().Value("userID").(string)

	if !h.creditService.IsCreditOwner(userID, creditID) {
		http.Error(w, "Доступ к графику платежей запрещен", http.StatusForbidden)
		return
	}

	schedule, err := h.creditService.GetPaymentSchedule(creditID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Кредит не найден", http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	json.NewEncoder(w).Encode(models.NewSuccessResponse(schedule))
}
