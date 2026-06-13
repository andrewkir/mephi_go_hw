package services

import (
	"errors"
	"fmt"
	"math"
	"time"

	"mephi_go_hw/internal/models"
	"mephi_go_hw/internal/repositories"

	"github.com/sirupsen/logrus"
)

type CreditService struct {
	repo            *repositories.CreditRepository
	accountRepo     *repositories.AccountRepository
	userRepo        *repositories.UserRepository
	emailService    *EmailService
	centralBankRate float64
}

func NewCreditService(
	repo *repositories.CreditRepository,
	accountRepo *repositories.AccountRepository,
	userRepo *repositories.UserRepository,
	emailService *EmailService,
	centralBankRate float64,
) *CreditService {
	return &CreditService{
		repo:            repo,
		accountRepo:     accountRepo,
		userRepo:        userRepo,
		emailService:    emailService,
		centralBankRate: centralBankRate,
	}
}

func (s *CreditService) CreateCredit(userID, accountID string, amount float64, termMonths int) (*models.Credit, error) {
	if amount <= 0 {
		return nil, errors.New("сумма кредита должна быть положительной")
	}

	interestRate := s.centralBankRate + 5.0
	monthlyRate := interestRate / 12 / 100

	// Аннуитетный платёж: A = P * r*(1+r)^n / ((1+r)^n - 1)
	pow := math.Pow(1+monthlyRate, float64(termMonths))
	annuity := amount * (monthlyRate * pow) / (pow - 1)

	credit := &models.Credit{
		UserID:       userID,
		AccountID:    accountID,
		Amount:       amount,
		Term:         termMonths,
		InterestRate: interestRate,
		Status:       "active",
	}

	if err := s.repo.Create(credit); err != nil {
		return nil, err
	}

	for i := 1; i <= termMonths; i++ {
		payment := models.PaymentSchedule{
			CreditID: credit.ID,
			DueDate:  time.Now().AddDate(0, i, 0),
			Amount:   math.Round(annuity*100) / 100,
			Status:   "pending",
		}
		if err := s.repo.AddPayment(&payment); err != nil {
			return nil, err
		}
	}

	if err := s.accountRepo.UpdateBalance(accountID, amount); err != nil {
		return nil, err
	}

	return credit, nil
}

// CheckOverduePayments вызывается шедулером каждые 12 часов.
// Если на счёте достаточно средств — списывает платёж и помечает paid.
// Если нет — начисляет штраф +10% и помечает overdue.
func (s *CreditService) CheckOverduePayments() error {
	overduePayments, err := s.repo.FindOverduePayments()
	if err != nil {
		return err
	}

	for _, payment := range overduePayments {
		credit, err := s.repo.GetCreditByID(payment.CreditID)
		if err != nil {
			logrus.Errorf("Не удалось получить кредит %s: %v", payment.CreditID, err)
			continue
		}

		account, err := s.accountRepo.FindByID(credit.AccountID)
		if err != nil {
			logrus.Errorf("Не удалось получить счёт %s: %v", credit.AccountID, err)
			continue
		}

		if account.Balance >= payment.Amount {
			if err := s.accountRepo.UpdateBalance(credit.AccountID, -payment.Amount); err != nil {
				logrus.Errorf("Ошибка списания платежа %s: %v", payment.ID, err)
				continue
			}
			if err := s.repo.UpdatePaymentStatus(payment.ID, "paid"); err != nil {
				logrus.Errorf("Ошибка обновления статуса платежа %s: %v", payment.ID, err)
			}
			logrus.Infof("Платёж %s списан со счёта %s", payment.ID, credit.AccountID)

			s.sendPaymentEmail(credit.UserID, payment.Amount)
		} else {
			newAmount := math.Round((payment.Amount*1.1)*100) / 100
			if err := s.repo.UpdatePaymentAmount(payment.ID, newAmount); err != nil {
				logrus.Errorf("Ошибка начисления штрафа по платежу %s: %v", payment.ID, err)
				continue
			}
			if err := s.repo.UpdatePaymentStatus(payment.ID, "overdue"); err != nil {
				logrus.Errorf("Ошибка обновления статуса платежа %s: %v", payment.ID, err)
			}
			logrus.Warnf("Штраф начислен по платежу %s, новая сумма: %.2f", payment.ID, newAmount)
		}
	}

	return nil
}

func (s *CreditService) sendPaymentEmail(userID string, amount float64) {
	if s.emailService == nil {
		return
	}
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		logrus.Warnf("Не удалось найти пользователя %s для email-уведомления: %v", userID, err)
		return
	}
	if err := s.emailService.SendPaymentNotification(user.Email, amount); err != nil {
		logrus.Warnf("Ошибка отправки email пользователю %s: %v", user.Email, err)
	}
}

func (s *CreditService) GetPaymentSchedule(creditID string) ([]PaymentScheduleWithCredit, error) {
	credit, err := s.repo.GetCreditByID(creditID)
	if err != nil {
		return nil, fmt.Errorf("кредит не найден: %w", err)
	}

	payments, err := s.repo.GetPaymentsByCreditID(creditID)
	if err != nil {
		return nil, fmt.Errorf("ошибка получения графика платежей: %w", err)
	}

	result := make([]PaymentScheduleWithCredit, 0, len(payments))
	for _, payment := range payments {
		result = append(result, PaymentScheduleWithCredit{
			PaymentSchedule: payment,
			Credit:          *credit,
		})
	}
	return result, nil
}

type PaymentScheduleWithCredit struct {
	models.PaymentSchedule
	models.Credit
}

func (s *CreditService) IsCreditOwner(userID, creditID string) bool {
	credit, err := s.repo.GetCreditByID(creditID)
	if err != nil {
		return false
	}
	return credit.UserID == userID
}
