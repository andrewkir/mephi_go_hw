package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"mephi_go_hw/internal/models"
	"mephi_go_hw/internal/services"
)

type TransactionHandler struct {
	transactionService *services.TransactionService
	accountService     *services.AccountService
}

func NewTransactionHandler(ts *services.TransactionService, as *services.AccountService) *TransactionHandler {
	return &TransactionHandler{transactionService: ts, accountService: as}
}

func (h *TransactionHandler) Transfer(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	var req models.TransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if _, err := h.accountService.GetAccount(req.FromAccountID, userID); err != nil {
		http.Error(w, "Доступ к счёту запрещён", http.StatusForbidden)
		return
	}

	if err := h.transactionService.Transfer(req.FromAccountID, req.ToAccountID, req.Amount); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(models.NewSuccessResponse(nil))
}

func (h *TransactionHandler) Deposit(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	accountID := mux.Vars(r)["account_id"]

	if _, err := h.accountService.GetAccount(accountID, userID); err != nil {
		http.Error(w, "Доступ к счёту запрещён", http.StatusForbidden)
		return
	}

	var req struct {
		Amount float64 `json:"amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.transactionService.Deposit(accountID, req.Amount); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(models.NewSuccessResponse(nil))
}

func (h *TransactionHandler) Withdraw(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	accountID := mux.Vars(r)["account_id"]

	if _, err := h.accountService.GetAccount(accountID, userID); err != nil {
		http.Error(w, "Доступ к счёту запрещён", http.StatusForbidden)
		return
	}

	var req struct {
		Amount float64 `json:"amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.transactionService.Withdraw(accountID, req.Amount); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(models.NewSuccessResponse(nil))
}

func (h *TransactionHandler) GetTransactions(w http.ResponseWriter, r *http.Request) {
	accountID := mux.Vars(r)["account_id"]

	transactions, err := h.transactionService.GetTransactions(accountID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(models.NewSuccessResponse(transactions))
}
