package errors

import "fmt"

// Custom error types that implement the error interface
type InsufficientBalanceError struct {
	Amount float64
}

func (e *InsufficientBalanceError) Error() string {
	return fmt.Sprintf("insufficient balance: required %.2f", e.Amount)
}

type UsernameTakenError struct {
	Username string
}

func (e *UsernameTakenError) Error() string {
	return fmt.Sprintf("username already taken: %s", e.Username)
}

type EmailTakenError struct {
	Email string
}

func (e *EmailTakenError) Error() string {
	return fmt.Sprintf("email already taken: %s", e.Email)
}

type InvalidPasswordError struct{}

func (e *InvalidPasswordError) Error() string {
	return "invalid current password"
}

type CannotTransferToSelfError struct{}

func (e *CannotTransferToSelfError) Error() string {
	return "cannot transfer to yourself"
}

// Helper functions to create errors
func NewInsufficientBalanceError(amount float64) *InsufficientBalanceError {
	return &InsufficientBalanceError{Amount: amount}
}

func NewUsernameTakenError(username string) *UsernameTakenError {
	return &UsernameTakenError{Username: username}
}

func NewEmailTakenError(email string) *EmailTakenError {
	return &EmailTakenError{Email: email}
}

func NewInvalidPasswordError() *InvalidPasswordError {
	return &InvalidPasswordError{}
}

func NewCannotTransferToSelfError() *CannotTransferToSelfError {
	return &CannotTransferToSelfError{}
} 