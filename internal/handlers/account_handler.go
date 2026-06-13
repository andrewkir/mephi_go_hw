package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"mephi_go_hw/internal/models"
	"mephi_go_hw/internal/services"
)

type AccountHandler struct {
	accountService *services.AccountService
}

func NewAccountHandler(accountService *services.AccountService) *AccountHandler {
	return &AccountHandler{accountService: accountService}
}

func (h *AccountHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	account, err := h.accountService.CreateAccount(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.NewSuccessResponse(account))
}

func (h *AccountHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	accountID := mux.Vars(r)["id"]

	account, err := h.accountService.GetAccount(accountID, userID)
	if err != nil {
		if err.Error() == "доступ к счету запрещен" {
			http.Error(w, err.Error(), http.StatusForbidden)
		} else {
			http.Error(w, err.Error(), http.StatusNotFound)
		}
		return
	}

	json.NewEncoder(w).Encode(models.NewSuccessResponse(account))
}
