package models

import (
	"testing"
	"time"
)

func TestUserModel(t *testing.T) {
	user := &User{
		ID:           1,
		Username:     "testuser",
		Email:        "test@example.com",
		PasswordHash: "hashedpassword",
		Role:         "user",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if user.Username != "testuser" {
		t.Errorf("Expected username 'testuser', got '%s'", user.Username)
	}

	if user.Email != "test@example.com" {
		t.Errorf("Expected email 'test@example.com', got '%s'", user.Email)
	}

	if user.Role != "user" {
		t.Errorf("Expected role 'user', got '%s'", user.Role)
	}
}

func TestBalanceModel(t *testing.T) {
	balance := &Balance{
		UserID:        1,
		Amount:        100.50,
		LastUpdatedAt: time.Now(),
	}

	if balance.UserID != 1 {
		t.Errorf("Expected user ID 1, got %d", balance.UserID)
	}

	if balance.Amount != 100.50 {
		t.Errorf("Expected amount 100.50, got %f", balance.Amount)
	}
}

func TestTransactionModel(t *testing.T) {
	fromUserID := 1
	toUserID := 2
	amount := 50.25

	transaction := &Transaction{
		ID:         1,
		FromUserID: &fromUserID,
		ToUserID:   &toUserID,
		Amount:     amount,
		Type:       TransactionTypeTransfer,
		Status:     TransactionStatusPending,
		CreatedAt:  time.Now(),
	}

	if transaction.Type != TransactionTypeTransfer {
		t.Errorf("Expected transaction type 'transfer', got '%s'", transaction.Type)
	}

	if transaction.Status != TransactionStatusPending {
		t.Errorf("Expected transaction status 'pending', got '%s'", transaction.Status)
	}

	if transaction.Amount != amount {
		t.Errorf("Expected amount %f, got %f", amount, transaction.Amount)
	}
} 