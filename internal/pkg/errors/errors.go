package errors

import (
	"errors"
)

var (
	ErrAccountNotFound      = errors.New("account not found")
	ErrAccountAlreadyExists = errors.New("account already exists")
	ErrInvalidInput         = errors.New("invalid input")
	ErrInsufficientFunds    = errors.New("insufficient funds")
	ErrInternalServer       = errors.New("internal server error")
)

// Validation Errors for Account Creation
var (
	ErrAccountIDMissing            = errors.New("account_id is required")
	ErrInitialBalanceMissing       = errors.New("initial_balance is required")
	ErrInitialBalanceNegative      = errors.New("initial_balance must be positive")
	ErrInitialBalanceInvalidFormat = errors.New("initial_balance must be a valid number")
)

// Validation Errors for Transaction
var (
	ErrSourceAccountIDMissing         = errors.New("source_account_id is required")
	ErrDestinationAccountIDMissing    = errors.New("destination_account_id is required")
	ErrTransactionAmountMissing       = errors.New("amount is required")
	ErrTransactionAmountNegative      = errors.New("amount must be positive")
	ErrTransactionAmountZero          = errors.New("amount must be greater than zero")
	ErrTransactionAmountInvalidFormat = errors.New("amount must be a valid number")
	ErrSourceAndDestinationSame       = errors.New("source and destination accounts must be different")
)

type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func NewAPIError(code int, msg string) *APIError {
	return &APIError{Code: code, Message: msg}
}
