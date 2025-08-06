package services

import (
	"errors"
	"internal-transfer-system/internal/app/account/mocks"
	"internal-transfer-system/internal/app/account/models"
	customErr "internal-transfer-system/internal/pkg/errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestCreateAccount(t *testing.T) {
	testCases := []struct {
		name        string
		input       models.Account
		buildStubs  func(mockRepo *mocks.MockAccountRepositoryInterface)
		expectedErr error
	}{
		{
			name: "Account already exists",
			input: models.Account{
				AccountID: 1,
			},
			buildStubs: func(mockRepo *mocks.MockAccountRepositoryInterface) {
				mockRepo.EXPECT().IsAccountExists(int64(1)).Return(true, nil)
			},
			expectedErr: customErr.ErrAccountAlreadyExists,
		},
		{
			name: "Repository returns error",
			input: models.Account{
				AccountID: 2,
			},
			buildStubs: func(mockRepo *mocks.MockAccountRepositoryInterface) {
				mockRepo.EXPECT().IsAccountExists(int64(2)).Return(false, errors.New("db error"))
			},
			expectedErr: errors.New("db error"),
		},
		{
			name: "Successful account creation",
			input: models.Account{
				AccountID: 3,
			},
			buildStubs: func(mockRepo *mocks.MockAccountRepositoryInterface) {
				mockRepo.EXPECT().IsAccountExists(int64(3)).Return(false, nil)
				mockRepo.EXPECT().CreateAccount(models.Account{AccountID: 3}).Return(nil)
			},
			expectedErr: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := mocks.NewMockAccountRepositoryInterface(ctrl)
			tc.buildStubs(mockRepo)

			service := &AccountService{
				Repository: mockRepo,
			}

			err := service.CreateAccount(tc.input)
			if tc.expectedErr != nil {
				require.Error(t, err)
				require.Equal(t, tc.expectedErr.Error(), err.Error())
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestGetAccount(t *testing.T) {
	testCases := []struct {
		name        string
		accountID   int64
		buildStubs  func(mockRepo *mocks.MockAccountRepositoryInterface)
		expectedAcc *models.Account
		expectedErr error
	}{
		{
			name:      "Account found",
			accountID: 1,
			buildStubs: func(mockRepo *mocks.MockAccountRepositoryInterface) {
				mockRepo.EXPECT().GetAccount(int64(1)).Return(&models.Account{AccountID: 1}, nil)
			},
			expectedAcc: &models.Account{AccountID: 1},
			expectedErr: nil,
		},
		{
			name:      "Account not found",
			accountID: 2,
			buildStubs: func(mockRepo *mocks.MockAccountRepositoryInterface) {
				mockRepo.EXPECT().GetAccount(int64(2)).Return(nil, customErr.ErrAccountNotFound)
			},
			expectedAcc: nil,
			expectedErr: customErr.ErrAccountNotFound,
		},
		{
			name:      "Repository returns error",
			accountID: 3,
			buildStubs: func(mockRepo *mocks.MockAccountRepositoryInterface) {
				mockRepo.EXPECT().GetAccount(int64(3)).Return(nil, errors.New("db error"))
			},
			expectedAcc: nil,
			expectedErr: errors.New("db error"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := mocks.NewMockAccountRepositoryInterface(ctrl)
			tc.buildStubs(mockRepo)

			service := &AccountService{
				Repository: mockRepo,
			}

			acc, err := service.GetAccount(tc.accountID)
			if tc.expectedErr != nil {
				require.Error(t, err)
				require.Equal(t, tc.expectedErr.Error(), err.Error())
				require.Nil(t, acc)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.expectedAcc, acc)
			}
		})
	}
}
