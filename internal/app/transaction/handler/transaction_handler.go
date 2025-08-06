package handler

import (
	"encoding/json"
	"internal-transfer-system/internal/app/transaction/dto"
	transactionServices "internal-transfer-system/internal/app/transaction/services"
	customErr "internal-transfer-system/internal/pkg/errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	Service transactionServices.TransactionServiceInterface
}

// ProcessTransaction processes a fund transfer between two accounts.
// It validates the request body and invokes the transaction service to perform the transaction.
func (h *TransactionHandler) ProcessTransaction(c *gin.Context) {
	var req dto.CreateTransactionRequest

	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		c.JSON(http.StatusBadRequest, customErr.NewAPIError(http.StatusBadRequest, customErr.ErrInvalidInput.Error()))
		return
	}

	if req.SourceAccountID == 0 {
		c.JSON(http.StatusBadRequest, customErr.NewAPIError(http.StatusBadRequest, customErr.ErrSourceAccountIDMissing.Error()))
		return
	}

	if req.DestinationAccountID == 0 {
		c.JSON(http.StatusBadRequest, customErr.NewAPIError(http.StatusBadRequest, customErr.ErrDestinationAccountIDMissing.Error()))
		return
	}

	if req.Amount == "" {
		c.JSON(http.StatusBadRequest, customErr.NewAPIError(http.StatusBadRequest, customErr.ErrTransactionAmountMissing.Error()))
		return
	}
	if req.SourceAccountID == req.DestinationAccountID {
		c.JSON(http.StatusBadRequest, customErr.NewAPIError(http.StatusBadRequest, customErr.ErrSourceAndDestinationSame.Error()))
		return
	}

	amount, err := strconv.ParseFloat(req.Amount, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, customErr.NewAPIError(http.StatusBadRequest, customErr.ErrTransactionAmountInvalidFormat.Error()))
		return
	}

	if strings.Contains(req.Amount, ".") {
		parts := strings.Split(req.Amount, ".")
		if len(parts[1]) > 5 {
			c.JSON(http.StatusBadRequest, customErr.NewAPIError(http.StatusBadRequest, customErr.ErrInvalidInput.Error()))
			return
		}
	}
	if amount < 0 {
		c.JSON(http.StatusBadRequest, customErr.NewAPIError(http.StatusBadRequest, customErr.ErrTransactionAmountNegative.Error()))
		return
	}

	if amount == 0 {
		c.JSON(http.StatusBadRequest, customErr.NewAPIError(http.StatusBadRequest, customErr.ErrTransactionAmountZero.Error()))
		return
	}

	err = h.Service.ProcessTransaction(req)
	if err != nil {
		switch err {
		case customErr.ErrAccountNotFound:
			c.JSON(http.StatusNotFound, customErr.NewAPIError(http.StatusNotFound, err.Error()))
		case customErr.ErrInsufficientFunds:
			c.JSON(http.StatusBadRequest, customErr.NewAPIError(http.StatusBadRequest, err.Error()))
		default:
			c.JSON(http.StatusInternalServerError, customErr.NewAPIError(http.StatusInternalServerError, err.Error()))
		}
		return
	}

	c.Status(http.StatusOK)
}
