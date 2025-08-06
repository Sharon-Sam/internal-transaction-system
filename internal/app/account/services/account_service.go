package services

import (
	"internal-transfer-system/internal/app/account/models"
	customErr "internal-transfer-system/internal/pkg/errors"

	"github.com/jmoiron/sqlx"
)

type AccountService struct {
	DB         *sqlx.DB
	Repository models.AccountRepositoryInterface
}

func NewAccountService(db *sqlx.DB) *AccountService {
	return &AccountService{
		DB:         db,
		Repository: models.NewAccountRepository(db),
	}
}

//go:generate mockgen -source=account_service.go -destination=../mocks/mock_account_service.go -package=mocks AccountServiceInterface
type AccountServiceInterface interface {
	CreateAccount(account models.Account) error
	GetAccount(accountID int64) (*models.Account, error)
}

// CreateAccount validates and creates a new account.
// Returns ErrAccountAlreadyExists if the account ID already exists in the system.
func (s *AccountService) CreateAccount(account models.Account) error {
	exists, err := s.Repository.IsAccountExists(account.AccountID)
	if err != nil {
		return err
	}

	if exists {
		return customErr.ErrAccountAlreadyExists
	}

	return s.Repository.CreateAccount(account)
}

// GetAccount retrieves account details for the given accountID.
// Returns ErrAccountNotFound if no account exists for the given ID.
func (s *AccountService) GetAccount(accountID int64) (*models.Account, error) {
	return s.Repository.GetAccount(accountID)
}
