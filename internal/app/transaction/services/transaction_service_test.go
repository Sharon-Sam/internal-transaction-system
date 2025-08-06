package services

import (
	"errors"
	"internal-transfer-system/internal/app/transaction/dto"
	"internal-transfer-system/internal/app/transaction/mocks"
	"internal-transfer-system/internal/app/transaction/models"
	customErr "internal-transfer-system/internal/pkg/errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/golang/mock/gomock"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

func TestProcessTransaction(t *testing.T) {
	testCases := []struct {
		name        string
		input       dto.CreateTransactionRequest
		buildStubs  func(mockRepo *mocks.MockTransactionRepositoryInterface, mock sqlmock.Sqlmock)
		expectedErr error
	}{
		{
			name: "Successful transaction",
			input: dto.CreateTransactionRequest{
				SourceAccountID:      1,
				DestinationAccountID: 2,
				Amount:               "50.00",
			},
			buildStubs: func(mockRepo *mocks.MockTransactionRepositoryInterface, mock sqlmock.Sqlmock) {
				mock.ExpectBegin()

				mockRepo.EXPECT().GetAccountForUpdate(gomock.Any(), int64(1)).
					Return(&models.Account{AccountID: 1, Balance: "100.00"}, nil)
				mockRepo.EXPECT().GetAccountForUpdate(gomock.Any(), int64(2)).
					Return(&models.Account{AccountID: 2, Balance: "50.00"}, nil)

				mockRepo.EXPECT().UpdateAccountBalance(gomock.Any(), int64(1), 50.00).Return(nil)
				mockRepo.EXPECT().UpdateAccountBalance(gomock.Any(), int64(2), 100.00).Return(nil)

				mockRepo.EXPECT().InsertTransactionLog(gomock.Any(), int64(1), int64(2), "50.00").Return(nil)

				mock.ExpectCommit()
			},
			expectedErr: nil,
		},
		{
			name: "Insufficient funds",
			input: dto.CreateTransactionRequest{
				SourceAccountID:      1,
				DestinationAccountID: 2,
				Amount:               "200.00",
			},
			buildStubs: func(mockRepo *mocks.MockTransactionRepositoryInterface, mock sqlmock.Sqlmock) {
				mock.ExpectBegin()

				mockRepo.EXPECT().GetAccountForUpdate(gomock.Any(), int64(1)).
					Return(&models.Account{AccountID: 1, Balance: "100.00"}, nil)
				mockRepo.EXPECT().GetAccountForUpdate(gomock.Any(), int64(2)).
					Return(&models.Account{AccountID: 2, Balance: "50.00"}, nil)

				mock.ExpectRollback()
			},
			expectedErr: customErr.ErrInsufficientFunds,
		},
		{
			name: "Error fetching source account",
			input: dto.CreateTransactionRequest{
				SourceAccountID:      1,
				DestinationAccountID: 2,
				Amount:               "50.00",
			},
			buildStubs: func(mockRepo *mocks.MockTransactionRepositoryInterface, mock sqlmock.Sqlmock) {
				mock.ExpectBegin()

				mockRepo.EXPECT().GetAccountForUpdate(gomock.Any(), int64(1)).
					Return(nil, errors.New("db error"))

				mock.ExpectRollback()
			},
			expectedErr: errors.New("db error"),
		},
		{
			name: "Error updating destination account balance",
			input: dto.CreateTransactionRequest{
				SourceAccountID:      1,
				DestinationAccountID: 2,
				Amount:               "50.00",
			},
			buildStubs: func(mockRepo *mocks.MockTransactionRepositoryInterface, mock sqlmock.Sqlmock) {
				mock.ExpectBegin()

				mockRepo.EXPECT().GetAccountForUpdate(gomock.Any(), int64(1)).
					Return(&models.Account{AccountID: 1, Balance: "100.00"}, nil)
				mockRepo.EXPECT().GetAccountForUpdate(gomock.Any(), int64(2)).
					Return(&models.Account{AccountID: 2, Balance: "50.00"}, nil)

				mockRepo.EXPECT().UpdateAccountBalance(gomock.Any(), int64(1), 50.00).Return(nil)
				mockRepo.EXPECT().UpdateAccountBalance(gomock.Any(), int64(2), 100.00).
					Return(errors.New("update error"))

				mock.ExpectRollback()
			},
			expectedErr: errors.New("update error"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer db.Close()

			sqlxDB := sqlx.NewDb(db, "sqlmock")

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := mocks.NewMockTransactionRepositoryInterface(ctrl)
			tc.buildStubs(mockRepo, mock)

			service := &TransactionService{
				DB:         sqlxDB,
				Repository: mockRepo,
			}

			err = service.ProcessTransaction(tc.input)

			if tc.expectedErr != nil {
				require.Error(t, err)
				require.Equal(t, tc.expectedErr.Error(), err.Error())
			} else {
				require.NoError(t, err)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
