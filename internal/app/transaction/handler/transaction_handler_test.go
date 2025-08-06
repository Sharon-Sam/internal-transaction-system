package handler

import (
	"bytes"
	"encoding/json"
	"internal-transfer-system/internal/app/transaction/dto"
	"internal-transfer-system/internal/app/transaction/mocks"

	// "internal-transfer-system/internal/app/transaction/mocks"
	customErr "internal-transfer-system/internal/pkg/errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestTransactionHandler_ProcessTransaction(t *testing.T) {
	testCases := []struct {
		name         string
		requestBody  interface{}
		buildStubs   func(mockService *mocks.MockTransactionServiceInterface)
		expectedCode int
	}{
		{
			name: "Successful Transaction",
			requestBody: dto.CreateTransactionRequest{
				SourceAccountID:      123,
				DestinationAccountID: 456,
				Amount:               "100.00",
			},
			buildStubs: func(mockService *mocks.MockTransactionServiceInterface) {
				mockService.EXPECT().ProcessTransaction(gomock.Any()).Return(nil)
			},
			expectedCode: http.StatusOK,
		},
		{
			name: "Invalid JSON Body",
			requestBody: map[string]interface{}{
				"source_account_id": 123,
			},
			buildStubs:   func(mockService *mocks.MockTransactionServiceInterface) {},
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "Missing SourceAccountID",
			requestBody: dto.CreateTransactionRequest{
				SourceAccountID:      0,
				DestinationAccountID: 456,
				Amount:               "100.00",
			},
			buildStubs:   func(mockService *mocks.MockTransactionServiceInterface) {},
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "Missing DestinationAccountID",
			requestBody: dto.CreateTransactionRequest{
				SourceAccountID:      123,
				DestinationAccountID: 0,
				Amount:               "100.00",
			},
			buildStubs:   func(mockService *mocks.MockTransactionServiceInterface) {},
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "Source and Destination Account Same",
			requestBody: dto.CreateTransactionRequest{
				SourceAccountID:      123,
				DestinationAccountID: 123,
				Amount:               "100.00",
			},
			buildStubs:   func(mockService *mocks.MockTransactionServiceInterface) {},
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "Invalid Amount Format",
			requestBody: dto.CreateTransactionRequest{
				SourceAccountID:      123,
				DestinationAccountID: 456,
				Amount:               "abc",
			},
			buildStubs:   func(mockService *mocks.MockTransactionServiceInterface) {},
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "Amount Exceeds 5 Decimal Places",
			requestBody: dto.CreateTransactionRequest{
				SourceAccountID:      123,
				DestinationAccountID: 456,
				Amount:               "100.123456",
			},
			buildStubs:   func(mockService *mocks.MockTransactionServiceInterface) {},
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "Negative Amount",
			requestBody: dto.CreateTransactionRequest{
				SourceAccountID:      123,
				DestinationAccountID: 456,
				Amount:               "-100.00",
			},
			buildStubs:   func(mockService *mocks.MockTransactionServiceInterface) {},
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "Zero Amount",
			requestBody: dto.CreateTransactionRequest{
				SourceAccountID:      123,
				DestinationAccountID: 456,
				Amount:               "0.00",
			},
			buildStubs:   func(mockService *mocks.MockTransactionServiceInterface) {},
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "Account Not Found",
			requestBody: dto.CreateTransactionRequest{
				SourceAccountID:      123,
				DestinationAccountID: 456,
				Amount:               "100.00",
			},
			buildStubs: func(mockService *mocks.MockTransactionServiceInterface) {
				mockService.EXPECT().ProcessTransaction(gomock.Any()).Return(customErr.ErrAccountNotFound)
			},
			expectedCode: http.StatusNotFound,
		},
		{
			name: "Insufficient Funds",
			requestBody: dto.CreateTransactionRequest{
				SourceAccountID:      123,
				DestinationAccountID: 456,
				Amount:               "100.00",
			},
			buildStubs: func(mockService *mocks.MockTransactionServiceInterface) {
				mockService.EXPECT().ProcessTransaction(gomock.Any()).Return(customErr.ErrInsufficientFunds)
			},
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "Internal Server Error",
			requestBody: dto.CreateTransactionRequest{
				SourceAccountID:      123,
				DestinationAccountID: 456,
				Amount:               "100.00",
			},
			buildStubs: func(mockService *mocks.MockTransactionServiceInterface) {
				mockService.EXPECT().ProcessTransaction(gomock.Any()).Return(customErr.ErrInternalServer)
			},
			expectedCode: http.StatusInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockService := mocks.NewMockTransactionServiceInterface(ctrl)
			tc.buildStubs(mockService)

			transactionHandler := &TransactionHandler{Service: mockService}

			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)

			body, _ := json.Marshal(tc.requestBody)
			req, _ := http.NewRequest(http.MethodPost, "/transactions", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			c.Request = req
			transactionHandler.ProcessTransaction(c)

			assert.Equal(t, tc.expectedCode, recorder.Code)
		})
	}
}
