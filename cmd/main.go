package main

import (
	accHandler "internal-transfer-system/internal/app/account/handler"
	accService "internal-transfer-system/internal/app/account/services"
	txnHandler "internal-transfer-system/internal/app/transaction/handler"
	txnService "internal-transfer-system/internal/app/transaction/services"
	"internal-transfer-system/internal/pkg/database"

	"github.com/gin-gonic/gin"
)

func main() {
	db := database.SetupDatabase()

	// Account Wiring
	accountSvc := accService.NewAccountService(db)
	accountHdlr := &accHandler.AccountHandler{Service: accountSvc}

	// Transaction Wiring
	transactionSvc := txnService.NewTransactionService(db)
	transactionHdlr := &txnHandler.TransactionHandler{Service: transactionSvc}

	r := gin.Default()

	r.POST("/accounts", accountHdlr.CreateAccount)
	r.GET("/accounts/:account_id", accountHdlr.GetAccount)
	r.POST("/transactions", transactionHdlr.ProcessTransaction)

	r.Run(":8080")
}
