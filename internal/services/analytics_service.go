package services

import (
	"mephi_go_hw/internal/repositories"
	"time"
)

type AnalyticsService struct {
	transactionRepo *repositories.TransactionRepository
	creditRepo      *repositories.CreditRepository
}

func NewAnalyticsService(
	transactionRepo *repositories.TransactionRepository,
	creditRepo *repositories.CreditRepository,
) *AnalyticsService {
	return &AnalyticsService{
		transactionRepo: transactionRepo,
		creditRepo:      creditRepo,
	}
}

// GetMonthlyStats — статистика доходов/расходов за текущий месяц
func (s *AnalyticsService) GetMonthlyStats(userID string) (income, expenses float64, err error) {
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	end := start.AddDate(0, 1, 0)

	transactions, err := s.transactionRepo.FindByUserIDAndPeriod(userID, start, end)
	if err != nil {
		return 0, 0, err
	}

	for _, tx := range transactions {
		if tx.Amount > 0 {
			income += tx.Amount
		} else {
			expenses += tx.Amount
		}
	}

	return income, expenses, nil
}

// CreditLoad — аналитика кредитной нагрузки
type CreditLoad struct {
	ActiveCredits   int     `json:"active_credits"`
	TotalDebt       float64 `json:"total_debt"`
	MonthlyPayments float64 `json:"monthly_payments"`
}

// GetCreditLoad — возвращает кредитную нагрузку пользователя
func (s *AnalyticsService) GetCreditLoad(userID string) (*CreditLoad, error) {
	credits, err := s.creditRepo.FindActiveByUserID(userID)
	if err != nil {
		return nil, err
	}

	load := &CreditLoad{ActiveCredits: len(credits)}
	for _, c := range credits {
		load.TotalDebt += c.Amount

		payments, err := s.creditRepo.GetPaymentsByCreditID(c.ID)
		if err != nil {
			continue
		}
		// Ближайший платёж текущего месяца
		now := time.Now()
		for _, p := range payments {
			if p.Status == "pending" && p.DueDate.Month() == now.Month() && p.DueDate.Year() == now.Year() {
				load.MonthlyPayments += p.Amount
				break
			}
		}
	}

	return load, nil
}

// PredictBalance — прогноз баланса на N дней (максимум 365)
func (s *AnalyticsService) PredictBalance(accountID string, days int) (float64, error) {
	if days > 365 {
		days = 365
	}

	scheduledPayments, err := s.creditRepo.FindScheduledPayments(accountID, days)
	if err != nil {
		return 0, err
	}

	predicted, err := s.transactionRepo.GetAccountBalance(accountID)
	if err != nil {
		return 0, err
	}

	for _, payment := range scheduledPayments {
		predicted -= payment.Amount
	}

	return predicted, nil
}
