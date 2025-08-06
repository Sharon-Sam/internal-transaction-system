package models

type Transaction struct {
	ID                   int64  `db:"id"`
	SourceAccountID      int64  `db:"source_account_id"`
	DestinationAccountID int64  `db:"destination_account_id"`
	Amount               string `db:"amount"`
	CreatedAt            string `db:"created_at"`
}

type Account struct {
	AccountID int64  `db:"account_id"`
	Balance   string `db:"balance"`
}
