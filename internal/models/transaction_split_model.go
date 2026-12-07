package models

import "time"

type TransactionSplit struct {
	ID                   int64
	TransactionID        int64
	UserID               int64
	Amount               int64
	Currency             string
	Reason               string
	Completed            bool
	CreatedAt            time.Time
	TotalBillAmount      int64
	TransactionCreatedAt time.Time
	BillCreatedAt        time.Time
}

// BillPayment is what a reminder hash settled: the bills of one person, so a transfer that carries the
// hash can say which bills it paid instead of showing only the bank memo.
type BillPayment struct {
	Hash    string
	Bills   int
	Amount  int64
	Users   []string
	Settled bool
}
