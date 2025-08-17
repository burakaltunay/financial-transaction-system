package services

import (
	"financial-system/internal/errors"
	"financial-system/internal/models"
	"financial-system/internal/repository"
)

type BalanceService struct {
	balanceRepo     *repository.BalanceRepository
	transactionRepo *repository.TransactionRepository
}

func NewBalanceService(balanceRepo *repository.BalanceRepository, transactionRepo *repository.TransactionRepository) *BalanceService {
	return &BalanceService{
		balanceRepo:     balanceRepo,
		transactionRepo: transactionRepo,
	}
}

func (s *BalanceService) GetCurrentBalance(userID int) (*models.Balance, error) {
	balance, err := s.balanceRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	return balance, nil
}

func (s *BalanceService) Credit(userID int, amount float64) (*models.Transaction, error) {
	// Create credit transaction
	transaction := &models.Transaction{
		FromUserID: nil,
		ToUserID:   &userID,
		Amount:     amount,
		Type:       models.TransactionTypeCredit,
		Status:     models.TransactionStatusPending,
	}

	// Start database transaction
	tx, err := s.transactionRepo.GetDB().Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Create transaction record
	if err := s.transactionRepo.CreateWithTx(tx, transaction); err != nil {
		return nil, err
	}

	// Update balance
	if err := s.balanceRepo.IncrementAmountWithTx(tx, userID, amount); err != nil {
		return nil, err
	}

	// Update transaction status to success
	transaction.Status = models.TransactionStatusSuccess
	if err := s.transactionRepo.UpdateStatusWithTx(tx, transaction.ID, models.TransactionStatusSuccess); err != nil {
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return transaction, nil
}

func (s *BalanceService) Debit(userID int, amount float64) (*models.Transaction, error) {
	// Create debit transaction
	transaction := &models.Transaction{
		FromUserID: &userID,
		ToUserID:   nil,
		Amount:     amount,
		Type:       models.TransactionTypeDebit,
		Status:     models.TransactionStatusPending,
	}

	// Start database transaction
	tx, err := s.transactionRepo.GetDB().Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Check if user has sufficient balance
	balance, err := s.balanceRepo.GetByUserIDForUpdateWithTx(tx, userID)
	if err != nil {
		return nil, err
	}

	if balance.Amount < amount {
		transaction.Status = models.TransactionStatusFailed
		if err := s.transactionRepo.CreateWithTx(tx, transaction); err != nil {
			return nil, err
		}
		tx.Commit()
		return nil, errors.NewInsufficientBalanceError(amount)
	}

	// Create transaction record
	if err := s.transactionRepo.CreateWithTx(tx, transaction); err != nil {
		return nil, err
	}

	// Update balance
	if err := s.balanceRepo.DecrementAmountWithTx(tx, userID, amount); err != nil {
		return nil, err
	}

	// Update transaction status to success
	transaction.Status = models.TransactionStatusSuccess
	if err := s.transactionRepo.UpdateStatusWithTx(tx, transaction.ID, models.TransactionStatusSuccess); err != nil {
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return transaction, nil
}

// Custom errors - moved to transaction service 