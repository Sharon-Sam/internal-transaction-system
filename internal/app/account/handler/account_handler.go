package handler

import (
	"encoding/json"
	"internal-transfer-system/internal/app/account/dto"
	"internal-transfer-system/internal/app/account/models"
	accountServices "internal-transfer-system/internal/app/account/services"
	customErr "internal-transfer-system/internal/pkg/errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type AccountHandler struct {
	Service accountServices.AccountServiceInterface
}

// CreateAccount handles HTTP POST requests to create a new account.
// It validates the request payload and delegates the account creation to the service layer.
func (h *AccountHandler) CreateAccount(c *gin.Context) {
	var req dto.CreateAccountRequest

	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		c.JSON(http.StatusBadRequest, customErr.NewAPIError(http.StatusBadRequest, customErr.ErrInvalidInput.Error()))
		return
	}

	if req.AccountID == 0 {
		c.JSON(http.StatusBadRequest, customErr.NewAPIError(http.StatusBadRequest, customErr.ErrAccountIDMissing.Error()))
		return
	}

	if req.InitialBalance == "" {
		c.JSON(http.StatusBadRequest, customErr.NewAPIError(http.StatusBadRequest, customErr.ErrInitialBalanceMissing.Error()))
		return
	}
	balance, err := strconv.ParseFloat(req.InitialBalance, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, customErr.NewAPIError(http.StatusBadRequest, customErr.ErrInitialBalanceInvalidFormat.Error()))
		return
	}

	if !isValidDecimalPrecision(req.InitialBalance, 5) {
		c.JSON(http.StatusBadRequest, customErr.NewAPIError(http.StatusBadRequest, customErr.ErrInvalidInput.Error()))
		return
	}

	if balance < 0 {
		c.JSON(http.StatusBadRequest, customErr.NewAPIError(http.StatusBadRequest, customErr.ErrInitialBalanceNegative.Error()))
		return
	}

	err = h.Service.CreateAccount(models.Account{
		AccountID: req.AccountID,
		Balance:   req.InitialBalance,
	})

	if err != nil {
		switch err {
		case customErr.ErrAccountAlreadyExists:
			c.JSON(http.StatusConflict, customErr.NewAPIError(http.StatusConflict, err.Error()))
		default:
			c.JSON(http.StatusInternalServerError, customErr.NewAPIError(http.StatusInternalServerError, err.Error()))
		}
		return
	}

	c.Status(http.StatusOK)
}

// GetAccount handles HTTP GET requests to fetch account details by account ID.
// It validates the input parameter and retrieves account information via the service layer.
func (h *AccountHandler) GetAccount(c *gin.Context) {
	accountIDStr := c.Param("account_id")
	accountID, err := strconv.ParseInt(accountIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, customErr.NewAPIError(http.StatusBadRequest, customErr.ErrInvalidInput.Error()))
		return
	}

	account, err := h.Service.GetAccount(accountID)
	if err != nil {
		switch err {
		case customErr.ErrAccountNotFound:
			c.JSON(http.StatusNotFound, customErr.NewAPIError(http.StatusNotFound, err.Error()))
		default:
			c.JSON(http.StatusInternalServerError, customErr.NewAPIError(http.StatusInternalServerError, err.Error()))
		}
		return
	}

	c.JSON(http.StatusOK, dto.AccountResponse{
		AccountID: account.AccountID,
		Balance:   account.Balance,
	})
}

func isValidDecimalPrecision(number string, maxPrecision int) bool {
	parts := strings.Split(number, ".")
	if len(parts) != 2 {
		return true
	}
	return len(parts[1]) <= maxPrecision
}
