package services

import (
	"errors"
	"mephi_go_hw/internal/models"
	"mephi_go_hw/internal/repositories"
)

type AccountService struct {
	repo *repositories.AccountRepository
}

func NewAccountService(repo *repositories.AccountRepository) *AccountService {
	return &AccountService{repo: repo}
}

func (s *AccountService) GetAccount(accountID, userID string) (*models.Account, error) {
	account, err := s.repo.FindByID(accountID)
	if err != nil {
		return nil, err
	}
	if account.UserID != userID {
		return nil, errors.New("доступ к счету запрещен")
	}
	return account, nil
}

func (s *AccountService) CreateAccount(userID string) (*models.Account, error) {
	account := &models.Account{
		UserID:   userID,
		Balance:  0,
		Currency: "RUB",
	}
	return account, s.repo.Create(account)
}

func (s *AccountService) Deposit(accountID string, amount float64) error {
	if amount <= 0 {
		return errors.New("сумма должна быть положительной")
	}
	return s.repo.UpdateBalance(accountID, amount)
}

func (s *AccountService) Withdraw(accountID string, amount float64) error {
	account, err := s.repo.FindByID(accountID)
	if err != nil {
		return err
	}
	if account.Balance < amount {
		return errors.New("недостаточно средств")
	}
	return s.repo.UpdateBalance(accountID, -amount)
}

func (s *AccountService) Transfer(fromAccountID, toAccountID string, amount float64) error {
	if err := s.Withdraw(fromAccountID, amount); err != nil {
		return err
	}
	return s.Deposit(toAccountID, amount)
}
