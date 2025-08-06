package models

type Account struct {
	AccountID int64  `db:"account_id"`
	Balance   string `db:"balance"`
}
