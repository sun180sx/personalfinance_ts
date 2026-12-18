package model

import "time"

type Transaction struct {
	ID          int64
	AccountID   int64
	CategoryID  int64
	Amount      int64
	Description string
	CreatedAt   time.Time
}


