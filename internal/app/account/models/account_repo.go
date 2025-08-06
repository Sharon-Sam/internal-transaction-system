package models

import (
	"database/sql"
	customErr "internal-transfer-system/internal/pkg/errors"

	"github.com/jmoiron/sqlx"
)

type AccountRepository struct {
	DB *sqlx.DB
}

func NewAccountRepository(db *sqlx.DB) *AccountRepository {
	return &AccountRepository{DB: db}
}

//go:generate mockgen -source=account_repo.go -destination=../mocks/mock_account_repo.go -package=mocks AccountRepositoryInterface
type AccountRepositoryInterface interface {
	GetAccount(accountID int64) (*Account, error)
	IsAccountExists(accountID int64) (bool, error)
	CreateAccount(account Account) error
}

// GetAccount retrieves an account's details by accountID.
// Returns ErrAccountNotFound if the account does not exist.
func (r *AccountRepository) GetAccount(accountID int64) (*Account, error) {
	var account Account
	err := r.DB.Get(&account, "SELECT account_id, balance FROM accounts WHERE account_id = $1", accountID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, customErr.ErrAccountNotFound
		}
		return nil, customErr.ErrInternalServer
	}
	return &account, nil
}

// IsAccountExists checks if an account exists for the given accountID.
// Returns true if account exists, false if not.
func (r *AccountRepository) IsAccountExists(accountID int64) (bool, error) {
	var existing int64
	err := r.DB.Get(&existing, "SELECT account_id FROM accounts WHERE account_id = $1", accountID)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, customErr.ErrInternalServer
	}
	return true, nil
}

// CreateAccount inserts a new account record into the accounts table.
func (r *AccountRepository) CreateAccount(account Account) error {
	_, err := r.DB.NamedExec(`INSERT INTO accounts (account_id, balance) VALUES (:account_id, :balance)`, &account)
	if err != nil {
		return customErr.ErrInternalServer
	}
	return nil
}
