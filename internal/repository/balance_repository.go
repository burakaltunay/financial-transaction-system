package repository

import (
	"database/sql"
	"financial-system/internal/models"
	"fmt"
)

type BalanceRepository struct {
	db *sql.DB
}

func NewBalanceRepository(db *sql.DB) *BalanceRepository {
	return &BalanceRepository{db: db}
}

func (r *BalanceRepository) GetByUserID(userID int) (*models.Balance, error) {
	query := `
		SELECT user_id, amount, last_updated_at
		FROM balances WHERE user_id = $1`

	balance := &models.Balance{}
	err := r.db.QueryRow(query, userID).Scan(
		&balance.UserID,
		&balance.Amount,
		&balance.LastUpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("balance not found")
		}
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}

	return balance, nil
}

func (r *BalanceRepository) GetByUserIDForUpdate(userID int) (*models.Balance, error) {
	query := `
		SELECT user_id, amount, last_updated_at
		FROM balances WHERE user_id = $1
		FOR UPDATE`

	balance := &models.Balance{}
	err := r.db.QueryRow(query, userID).Scan(
		&balance.UserID,
		&balance.Amount,
		&balance.LastUpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("balance not found")
		}
		return nil, fmt.Errorf("failed to get balance for update: %w", err)
	}

	return balance, nil
}

func (r *BalanceRepository) GetByUserIDForUpdateWithTx(tx *sql.Tx, userID int) (*models.Balance, error) {
	query := `
		SELECT user_id, amount, last_updated_at
		FROM balances WHERE user_id = $1
		FOR UPDATE`

	balance := &models.Balance{}
	err := tx.QueryRow(query, userID).Scan(
		&balance.UserID,
		&balance.Amount,
		&balance.LastUpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("balance not found")
		}
		return nil, fmt.Errorf("failed to get balance for update: %w", err)
	}

	return balance, nil
}

func (r *BalanceRepository) UpdateAmount(userID int, newAmount float64) error {
	query := `
		UPDATE balances 
		SET amount = $1, last_updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $2`

	result, err := r.db.Exec(query, newAmount, userID)
	if err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("balance not found")
	}

	return nil
}

func (r *BalanceRepository) Create(userID int, amount float64) error {
	query := `
		INSERT INTO balances (user_id, amount)
		VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE SET
		amount = EXCLUDED.amount,
		last_updated_at = CURRENT_TIMESTAMP`

	_, err := r.db.Exec(query, userID, amount)
	if err != nil {
		return fmt.Errorf("failed to create/update balance: %w", err)
	}

	return nil
}

func (r *BalanceRepository) IncrementAmount(userID int, amount float64) error {
	query := `
		UPDATE balances 
		SET amount = amount + $1, last_updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $2`

	result, err := r.db.Exec(query, amount, userID)
	if err != nil {
		return fmt.Errorf("failed to increment balance: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("balance not found")
	}

	return nil
}

func (r *BalanceRepository) IncrementAmountWithTx(tx *sql.Tx, userID int, amount float64) error {
	query := `
		UPDATE balances 
		SET amount = amount + $1, last_updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $2`

	result, err := tx.Exec(query, amount, userID)
	if err != nil {
		return fmt.Errorf("failed to increment balance: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("balance not found")
	}

	return nil
}

func (r *BalanceRepository) DecrementAmount(userID int, amount float64) error {
	query := `
		UPDATE balances 
		SET amount = amount - $1, last_updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $2 AND amount >= $1`

	result, err := r.db.Exec(query, amount, userID)
	if err != nil {
		return fmt.Errorf("failed to decrement balance: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("insufficient balance or balance not found")
	}

	return nil
}

func (r *BalanceRepository) DecrementAmountWithTx(tx *sql.Tx, userID int, amount float64) error {
	query := `
		UPDATE balances 
		SET amount = amount - $1, last_updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $2 AND amount >= $1`

	result, err := tx.Exec(query, amount, userID)
	if err != nil {
		return fmt.Errorf("failed to decrement balance: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("insufficient balance or balance not found")
	}

	return nil
} 