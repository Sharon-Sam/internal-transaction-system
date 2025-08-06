package handler

import (
	"bytes"
	"encoding/json"
	"internal-transfer-system/internal/app/account/dto"
	"internal-transfer-system/internal/app/account/mocks"
	"internal-transfer-system/internal/app/account/models"
	customErr "internal-transfer-system/internal/pkg/errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestAccountHandler_CreateAccount(t *testing.T) {
	testCases := []struct {
		name         string
		requestBody  interface{}
		buildStubs   func(mockService *mocks.MockAccountServiceInterface)
		expectedCode int
	}{
		{
			name: "Successful Account Creation",
			requestBody: dto.CreateAccountRequest{
				AccountID:      123,
				InitialBalance: "100.00",
			},
			buildStubs: func(mockService *mocks.MockAccountServiceInterface) {
				mockService.EXPECT().CreateAccount(gomock.Any()).Return(nil)
			},
			expectedCode: http.StatusOK,
		},
		{
			name: "Missing Account ID",
			requestBody: dto.CreateAccountRequest{
				AccountID:      0,
				InitialBalance: "100.00",
			},
			buildStubs:   func(mockService *mocks.MockAccountServiceInterface) {},
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "Invalid Initial Balance Format",
			requestBody: map[string]interface{}{
				"account_id":      123,
				"initial_balance": "abc",
			},
			buildStubs:   func(mockService *mocks.MockAccountServiceInterface) {},
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "Negative Initial Balance",
			requestBody: dto.CreateAccountRequest{
				AccountID:      123,
				InitialBalance: "-100.00",
			},
			buildStubs:   func(mockService *mocks.MockAccountServiceInterface) {},
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "Account Already Exists",
			requestBody: dto.CreateAccountRequest{
				AccountID:      123,
				InitialBalance: "100.00",
			},
			buildStubs: func(mockService *mocks.MockAccountServiceInterface) {
				mockService.EXPECT().CreateAccount(gomock.Any()).Return(customErr.ErrAccountAlreadyExists)
			},
			expectedCode: http.StatusConflict,
		},
		{
			name: "Initial Balance Exceeds 5 Decimal Places",
			requestBody: dto.CreateAccountRequest{
				AccountID:      123,
				InitialBalance: "100.123456",
			},
			buildStubs:   func(mockService *mocks.MockAccountServiceInterface) {},
			expectedCode: http.StatusBadRequest,
		},

		{
			name: "Internal Server Error",
			requestBody: dto.CreateAccountRequest{
				AccountID:      123,
				InitialBalance: "100.00",
			},
			buildStubs: func(mockService *mocks.MockAccountServiceInterface) {
				mockService.EXPECT().CreateAccount(gomock.Any()).Return(customErr.ErrInternalServer)
			},
			expectedCode: http.StatusInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockService := mocks.NewMockAccountServiceInterface(ctrl)
			tc.buildStubs(mockService)

			accountHandler := &AccountHandler{Service: mockService}

			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)

			body, _ := json.Marshal(tc.requestBody)
			req, _ := http.NewRequest(http.MethodPost, "/accounts", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			c.Request = req
			accountHandler.CreateAccount(c)

			assert.Equal(t, tc.expectedCode, recorder.Code)
		})
	}
}

func TestAccountHandler_GetAccount(t *testing.T) {
	testCases := []struct {
		name         string
		accountID    string
		buildStubs   func(mockService *mocks.MockAccountServiceInterface)
		expectedCode int
	}{
		{
			name:      "Successful Account Fetch",
			accountID: "123",
			buildStubs: func(mockService *mocks.MockAccountServiceInterface) {
				mockService.EXPECT().GetAccount(int64(123)).Return(&models.Account{
					AccountID: 123,
					Balance:   "100.00",
				}, nil)
			},
			expectedCode: http.StatusOK,
		},
		{
			name:         "Invalid Account ID Param",
			accountID:    "abc",
			buildStubs:   func(mockService *mocks.MockAccountServiceInterface) {},
			expectedCode: http.StatusBadRequest,
		},
		{
			name:      "Account Not Found",
			accountID: "999",
			buildStubs: func(mockService *mocks.MockAccountServiceInterface) {
				mockService.EXPECT().GetAccount(int64(999)).Return(nil, customErr.ErrAccountNotFound)
			},
			expectedCode: http.StatusNotFound,
		},
		{
			name:      "Internal Server Error",
			accountID: "123",
			buildStubs: func(mockService *mocks.MockAccountServiceInterface) {
				mockService.EXPECT().GetAccount(int64(123)).Return(nil, customErr.ErrInternalServer)
			},
			expectedCode: http.StatusInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockService := mocks.NewMockAccountServiceInterface(ctrl)
			tc.buildStubs(mockService)

			accountHandler := &AccountHandler{Service: mockService}

			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)

			req, _ := http.NewRequest(http.MethodGet, "/accounts/"+tc.accountID, nil)
			c.Request = req
			c.Params = []gin.Param{{Key: "account_id", Value: tc.accountID}}

			accountHandler.GetAccount(c)

			assert.Equal(t, tc.expectedCode, recorder.Code)
		})
	}
}
