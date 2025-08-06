package models

import (
	"database/sql"
	"internal-transfer-system/internal/pkg/errors"

	"github.com/jmoiron/sqlx"
)

type TransactionRepository struct {
	DB *sqlx.DB
}

func NewTransactionRepository(db *sqlx.DB) *TransactionRepository {
	return &TransactionRepository{DB: db}
}

//go:generate mockgen -source=transaction_repo.go -destination=../mocks/mock_transaction_repo.go -package=mocks TransactionRepositoryInterface
type TransactionRepositoryInterface interface {
	GetAccountForUpdate(tx *sqlx.Tx, accountID int64) (*Account, error)
	UpdateAccountBalance(tx *sqlx.Tx, accountID int64, balance float64) error
	InsertTransactionLog(tx *sqlx.Tx, sourceID, destID int64, amount string) error
}

// GetAccountForUpdate retrieves account details by accountID with a row-level lock (FOR UPDATE).
// This ensures the account row is locked for concurrent updates during a transaction.
func (r *TransactionRepository) GetAccountForUpdate(tx *sqlx.Tx, accountID int64) (*Account, error) {
	var acc Account
	err := tx.Get(&acc, "SELECT * FROM accounts WHERE account_id = $1 FOR UPDATE", accountID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.ErrAccountNotFound
		}
		return nil, errors.ErrInternalServer
	}
	return &acc, nil
}

// UpdateAccountBalance updates the balance of an account identified by accountID within a transaction.
func (r *TransactionRepository) UpdateAccountBalance(tx *sqlx.Tx, accountID int64, balance float64) error {
	_, err := tx.Exec("UPDATE accounts SET balance = $1 WHERE account_id = $2", balance, accountID)
	if err != nil {
		return errors.ErrInternalServer
	}
	return nil
}

// InsertTransactionLog inserts a new transaction record into the transactions table.
func (r *TransactionRepository) InsertTransactionLog(tx *sqlx.Tx, sourceID, destID int64, amount string) error {
	_, err := tx.Exec(`INSERT INTO transactions (source_account_id, destination_account_id, amount) VALUES ($1, $2, $3)`,
		sourceID, destID, amount)
	if err != nil {
		return errors.ErrInternalServer
	}
	return nil
}
