package services

import (
	"internal-transfer-system/internal/app/transaction/dto"
	transactionModels "internal-transfer-system/internal/app/transaction/models"
	customErr "internal-transfer-system/internal/pkg/errors"
	"strconv"

	"github.com/jmoiron/sqlx"
)

type TransactionService struct {
	DB         *sqlx.DB
	Repository transactionModels.TransactionRepositoryInterface
}

func NewTransactionService(db *sqlx.DB) *TransactionService {
	return &TransactionService{
		DB:         db,
		Repository: transactionModels.NewTransactionRepository(db),
	}
}

//go:generate mockgen -source=transaction_service.go -destination=../mocks/mock_transaction_service.go -package=mocks TransactionServiceInterface
type TransactionServiceInterface interface {
	ProcessTransaction(req dto.CreateTransactionRequest) error
}

// ProcessTransaction processes a fund transfer between two accounts.
// It performs validations, updates account balances, logs the transaction, and manages DB transactions.
func (s *TransactionService) ProcessTransaction(req dto.CreateTransactionRequest) error {

	tx, err := s.DB.Beginx()
	if err != nil {
		return customErr.ErrInternalServer
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()

	sourceAcc, err := s.Repository.GetAccountForUpdate(tx, req.SourceAccountID)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	destAcc, err := s.Repository.GetAccountForUpdate(tx, req.DestinationAccountID)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	srcBal, _ := strconv.ParseFloat(sourceAcc.Balance, 64)
	destBal, _ := strconv.ParseFloat(destAcc.Balance, 64)
	amount, _ := strconv.ParseFloat(req.Amount, 64)

	if srcBal < amount {
		_ = tx.Rollback()
		return customErr.ErrInsufficientFunds
	}

	if err := s.Repository.UpdateAccountBalance(tx, req.SourceAccountID, srcBal-amount); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := s.Repository.UpdateAccountBalance(tx, req.DestinationAccountID, destBal+amount); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := s.Repository.InsertTransactionLog(tx, req.SourceAccountID, req.DestinationAccountID, req.Amount); err != nil {
		_ = tx.Rollback()
		return err
	}

	return nil
}
