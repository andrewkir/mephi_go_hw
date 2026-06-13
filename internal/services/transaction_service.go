package services

import (
	"errors"

	"github.com/sirupsen/logrus"
	"mephi_go_hw/internal/models"
	"mephi_go_hw/internal/repositories"
)

type TransactionService struct {
	accountRepo     *repositories.AccountRepository
	transactionRepo *repositories.TransactionRepository
}

func NewTransactionService(
	accountRepo *repositories.AccountRepository,
	transactionRepo *repositories.TransactionRepository,
) *TransactionService {
	return &TransactionService{accountRepo: accountRepo, transactionRepo: transactionRepo}
}

func (s *TransactionService) Transfer(fromAccountID, toAccountID string, amount float64) error {
	fromAccount, err := s.accountRepo.FindByID(fromAccountID)
	if err != nil {
		return errors.New("счет отправителя не найден")
	}

	_, err = s.accountRepo.FindByID(toAccountID)
	if err != nil {
		return errors.New("счет получателя не найден")
	}

	if fromAccount.Balance < amount {
		return errors.New("недостаточно средств на счете")
	}

	tx, err := s.transactionRepo.BeginTransaction()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := s.accountRepo.UpdateBalanceTx(tx, fromAccountID, -amount); err != nil {
		logrus.Errorf("Ошибка списания: %v", err)
		return err
	}

	if err := s.accountRepo.UpdateBalanceTx(tx, toAccountID, amount); err != nil {
		logrus.Errorf("Ошибка зачисления: %v", err)
		return err
	}

	if err := s.transactionRepo.CreateTransaction(tx, &models.Transaction{
		AccountID:   fromAccountID,
		Amount:      -amount,
		Type:        models.TransactionTransfer,
		Description: "Перевод на счет " + toAccountID,
	}); err != nil {
		return err
	}

	if err := s.transactionRepo.CreateTransaction(tx, &models.Transaction{
		AccountID:   toAccountID,
		Amount:      amount,
		Type:        models.TransactionTransfer,
		Description: "Перевод со счета " + fromAccountID,
	}); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *TransactionService) Deposit(accountID string, amount float64) error {
	if amount <= 0 {
		return errors.New("сумма должна быть положительной")
	}

	tx, err := s.transactionRepo.BeginTransaction()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := s.accountRepo.UpdateBalanceTx(tx, accountID, amount); err != nil {
		return err
	}

	if err := s.transactionRepo.CreateTransaction(tx, &models.Transaction{
		AccountID:   accountID,
		Amount:      amount,
		Type:        models.TransactionDeposit,
		Description: "Пополнение счета",
	}); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *TransactionService) Withdraw(accountID string, amount float64) error {
	account, err := s.accountRepo.FindByID(accountID)
	if err != nil {
		return err
	}

	if account.Balance < amount {
		return errors.New("недостаточно средств")
	}

	tx, err := s.transactionRepo.BeginTransaction()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := s.accountRepo.UpdateBalanceTx(tx, accountID, -amount); err != nil {
		return err
	}

	if err := s.transactionRepo.CreateTransaction(tx, &models.Transaction{
		AccountID:   accountID,
		Amount:      -amount,
		Type:        models.TransactionWithdraw,
		Description: "Списание со счета",
	}); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *TransactionService) GetTransactions(accountID string) ([]models.Transaction, error) {
	return s.transactionRepo.FindByAccountID(accountID)
}
