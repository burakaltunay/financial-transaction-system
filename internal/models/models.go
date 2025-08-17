package models

import (
	"time"
)

type User struct {
	ID           int       `json:"id" db:"id"`
	Username     string    `json:"username" db:"username"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	Role         string    `json:"role" db:"role"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type Balance struct {
	UserID         int       `json:"user_id" db:"user_id"`
	Amount         float64   `json:"amount" db:"amount"`
	LastUpdatedAt  time.Time `json:"last_updated_at" db:"last_updated_at"`
}

type Transaction struct {
	ID           int                `json:"id" db:"id"`
	FromUserID   *int               `json:"from_user_id,omitempty" db:"from_user_id"`
	ToUserID     *int               `json:"to_user_id,omitempty" db:"to_user_id"`
	Amount       float64            `json:"amount" db:"amount"`
	Type         TransactionType    `json:"type" db:"type"`
	Status       TransactionStatus  `json:"status" db:"status"`
	CreatedAt    time.Time          `json:"created_at" db:"created_at"`
}

type TransactionType string

const (
	TransactionTypeCredit   TransactionType = "credit"
	TransactionTypeDebit    TransactionType = "debit"
	TransactionTypeTransfer TransactionType = "transfer"
)

type TransactionStatus string

const (
	TransactionStatusPending TransactionStatus = "pending"
	TransactionStatusSuccess TransactionStatus = "success"
	TransactionStatusFailed  TransactionStatus = "failed"
)

// Request/Response models
type RegisterRequest struct {
	Username string `json:"username" validate:"required,min=3,max=50"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	User         User   `json:"user"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type CreditRequest struct {
	Amount float64 `json:"amount" validate:"required,gt=0"`
}

type DebitRequest struct {
	Amount float64 `json:"amount" validate:"required,gt=0"`
}

type TransferRequest struct {
	ToUserID int     `json:"to_user_id" validate:"required,gt=0"`
	Amount   float64 `json:"amount" validate:"required,gt=0"`
}

type TransactionHistoryRequest struct {
	Limit  int `json:"limit" validate:"min=1,max=100"`
	Offset int `json:"offset" validate:"min=0"`
}

type TransactionHistoryResponse struct {
	Transactions []Transaction `json:"transactions"`
	Total        int           `json:"total"`
	Limit        int           `json:"limit"`
	Offset       int           `json:"offset"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
	RequestID string `json:"request_id,omitempty"`
} 