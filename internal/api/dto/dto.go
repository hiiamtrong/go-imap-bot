package dto

import "time"

// Response wrappers
type Response struct {
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

// Transaction DTOs
type TransactionResponse struct {
	ID           int64           `json:"id"`
	MailID       int64           `json:"mail_id"`
	Amount       int64           `json:"amount"`
	Balance      int64           `json:"balance"`
	Currency     string          `json:"currency"`
	Type         string          `json:"type"`
	Description  string          `json:"description"`
	Completed    bool            `json:"completed"`
	Timestamp    time.Time       `json:"timestamp"`
	From         string          `json:"from"`
	To           string          `json:"to"`
	Account      string          `json:"account"`
	Counterparty string          `json:"counterparty"`
	Tags         []TagResponse   `json:"tags,omitempty"`
	Splits       []SplitResponse `json:"splits,omitempty"`
	Mail         *MailResponse   `json:"mail,omitempty"` // only on the detail endpoint
	// BillPayment is set on a transfer whose memo carries a reminder hash.
	BillPayment *BillPaymentResponse `json:"bill_payment,omitempty"`

	SuspectedGroupSpend bool `json:"suspected_group_spend"`
}

// BillPaymentResponse names the bills a transfer paid: the reminder hash in its memo points at them.
type BillPaymentResponse struct {
	Hash    string   `json:"hash"`
	Bills   int      `json:"bills"`
	Amount  int64    `json:"amount"`
	Users   []string `json:"users"`
	Settled bool     `json:"settled"`
}

// MailResponse is the source mail of a transaction. Body is empty for mails saved before bodies were kept.
type MailResponse struct {
	ID      int64     `json:"id"`
	Subject string    `json:"subject"`
	From    string    `json:"from"`
	To      string    `json:"to"`
	Date    time.Time `json:"date"`
	Body    string    `json:"body"`
}

type CreateVirtualBillRequest struct {
	Amount      int64  `json:"amount" validate:"required,gt=0"`
	Description string `json:"description" validate:"required"`
}

type CompleteTransactionsRequest struct {
	IDs []int64 `json:"ids"`
}

type UpdateDescriptionRequest struct {
	Description string `json:"description" validate:"required"`
}

// User DTOs
type UserResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Whitelist bool      `json:"whitelist"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateUserRequest struct {
	Name      string `json:"name" validate:"required"`
	Email     string `json:"email" validate:"required,email"`
	Whitelist bool   `json:"whitelist"`
}

type UpdateUserRequest struct {
	Name      string `json:"name"`
	Email     string `json:"email" validate:"omitempty,email"`
	Whitelist *bool  `json:"whitelist"`
}

// Tag DTOs
type TagResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type CreateTagRequest struct {
	Name string `json:"name" validate:"required"`
}

// Split DTOs
type SplitResponse struct {
	ID            int64         `json:"id"`
	TransactionID int64         `json:"transaction_id"`
	UserID        int64         `json:"user_id"`
	Amount        int64         `json:"amount"`
	Reason        string        `json:"reason,omitempty"`
	Completed     bool          `json:"completed"`
	User          *UserResponse `json:"user,omitempty"`
	SplitHash     string        `json:"split_hash,omitempty"`
	CreatedAt     time.Time     `json:"created_at"`
}

type CreateSplitRequest struct {
	TransactionID int64              `json:"transaction_id" validate:"required"`
	Users         []SplitUserRequest `json:"users" validate:"required,dive"`
	Aliases       []AliasRequest     `json:"aliases"`
}

// AliasRequest is a bill's own name for a person, saved when the split is confirmed.
type AliasRequest struct {
	Alias  string `json:"alias"`
	UserID int64  `json:"user_id"`
}

type SplitUserRequest struct {
	UserID int64   `json:"user_id" validate:"required"`
	Amount float64 `json:"amount" validate:"required,gt=0"`
	Reason string  `json:"reason"`
}

type UpdateSplitRequest struct {
	Amount *float64 `json:"amount"`
	Reason *string  `json:"reason"`
}

// Reminder DTOs
type SendReminderRequest struct {
	SplitIDs []int64 `json:"split_ids" validate:"required,min=1"`
	Angry    bool    `json:"angry"`
}

// Statistics DTOs
type StatisticsResponse struct {
	TotalSpent       int64             `json:"totalSpent"`
	TotalReceived    int64             `json:"totalReceived"`
	Balance          int64             `json:"balance"`
	TransactionCount int               `json:"transactionCount"`
	PendingSplits    int               `json:"pendingSplits"`
	CompletedSplits  int               `json:"completedSplits"`
	SpendingByMonth  []MonthlySpending `json:"spendingByMonth,omitempty"`
	SpendingByTag    []TagSpending     `json:"spendingByTag,omitempty"`
}

type MonthlySpending struct {
	Month  string `json:"month"`
	Amount int64  `json:"amount"`
	Count  int    `json:"count"`
}

type TagSpending struct {
	Tag    string `json:"tag"`
	Amount int64  `json:"amount"`
	Count  int    `json:"count"`
}

// UserSplitSummary DTOs
type UserSplitSummary struct {
	User        UserResponse    `json:"user"`
	Splits      []SplitResponse `json:"splits"`
	TotalAmount int64           `json:"total_amount"`
	BillCount   int             `json:"bill_count"`
}

type ParseBillRequest struct {
	Text          string   `json:"text"`
	Images        []string `json:"images"`
	TransactionID int64    `json:"transaction_id"`
}

type ParsedShare struct {
	UserID int64  `json:"user_id"`
	Name   string `json:"name"`
	Amount int64  `json:"amount"`
	Alias  string `json:"alias,omitempty"`
	// Covers and Reason are set only for a person who also bears others' shares.
	Covers []string `json:"covers,omitempty"`
	Reason string   `json:"reason,omitempty"`
}

type ParseBillResponse struct {
	Description string        `json:"description"`
	Total       int64         `json:"total"`
	Shares      []ParsedShare `json:"shares"`
	Prorated    bool          `json:"prorated,omitempty"`
}
