package dto

type CreateAccountRequest struct {
	AccountID      int64  `json:"account_id" binding:"required"`
	InitialBalance string `json:"initial_balance" binding:"required"`
}

type AccountResponse struct {
	AccountID int64  `json:"account_id"`
	Balance   string `json:"balance"`
}
