package services

import (
	"financial-system/internal/errors"
	"financial-system/internal/models"
	"financial-system/internal/repository"
)

type TransactionService struct {
	transactionRepo *repository.TransactionRepository
	balanceRepo     *repository.BalanceRepository
}

func NewTransactionService(transactionRepo *repository.TransactionRepository, balanceRepo *repository.BalanceRepository) *TransactionService {
	return &TransactionService{
		transactionRepo: transactionRepo,
		balanceRepo:     balanceRepo,
	}
}

func (s *TransactionService) Credit(userID int, amount float64) (*models.Transaction, error) {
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

func (s *TransactionService) Debit(userID int, amount float64) (*models.Transaction, error) {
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

func (s *TransactionService) Transfer(fromUserID, toUserID int, amount float64) (*models.Transaction, error) {
	if fromUserID == toUserID {
		return nil, errors.NewCannotTransferToSelfError()
	}

	// Create transfer transaction
	transaction := &models.Transaction{
		FromUserID: &fromUserID,
		ToUserID:   &toUserID,
		Amount:     amount,
		Type:       models.TransactionTypeTransfer,
		Status:     models.TransactionStatusPending,
	}

	// Start database transaction
	tx, err := s.transactionRepo.GetDB().Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Check if from user has sufficient balance
	fromBalance, err := s.balanceRepo.GetByUserIDForUpdateWithTx(tx, fromUserID)
	if err != nil {
		return nil, err
	}

	if fromBalance.Amount < amount {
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

	// Debit from user
	if err := s.balanceRepo.DecrementAmountWithTx(tx, fromUserID, amount); err != nil {
		return nil, err
	}

	// Credit to user
	if err := s.balanceRepo.IncrementAmountWithTx(tx, toUserID, amount); err != nil {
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

func (s *TransactionService) GetByID(id int) (*models.Transaction, error) {
	return s.transactionRepo.GetByID(id)
}

func (s *TransactionService) GetHistory(userID int, limit, offset int) (*models.TransactionHistoryResponse, error) {
	transactions, total, err := s.transactionRepo.GetByUserID(userID, limit, offset)
	if err != nil {
		return nil, err
	}

	return &models.TransactionHistoryResponse{
		Transactions: transactions,
		Total:        total,
		Limit:        limit,
		Offset:       offset,
	}, nil
}

// Custom errors moved to errors package 