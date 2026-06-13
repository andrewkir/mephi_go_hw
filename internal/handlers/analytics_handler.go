package handlers

import (
	"encoding/json"
	"mephi_go_hw/internal/models"
	"mephi_go_hw/internal/services"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type AnalyticsHandler struct {
	analyticsService *services.AnalyticsService
}

func NewAnalyticsHandler(as *services.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{analyticsService: as}
}

// GetMonthlyStats — статистика доходов/расходов за месяц
func (h *AnalyticsHandler) GetMonthlyStats(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	income, expenses, err := h.analyticsService.GetMonthlyStats(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(models.NewSuccessResponse(map[string]float64{
		"income":   income,
		"expenses": expenses,
	}))
}

// GetCreditLoad — аналитика кредитной нагрузки
func (h *AnalyticsHandler) GetCreditLoad(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	load, err := h.analyticsService.GetCreditLoad(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(models.NewSuccessResponse(load))
}

// PredictBalance — прогноз баланса на N дней
func (h *AnalyticsHandler) PredictBalance(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["account_id"]

	daysStr := r.URL.Query().Get("days")
	days, err := strconv.Atoi(daysStr)
	if err != nil || days <= 0 {
		days = 30
	}

	predicted, err := h.analyticsService.PredictBalance(accountID, days)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(models.NewSuccessResponse(map[string]interface{}{
		"account_id":        accountID,
		"days":              days,
		"predicted_balance": predicted,
	}))
}
