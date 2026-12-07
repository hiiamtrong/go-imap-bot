package repository

import (
	"database/sql"
	"os"
	"testing"

	"github.com/hiiamtrong/go-imap-bot/internal/database"
	_ "github.com/mattn/go-sqlite3"
)

// A transfer only says "Bill TRX..." in its memo, so the list needs the hash looked up to name the bills
// it paid. Unknown hashes must stay out of the result instead of showing an empty payment.
func TestBillPaymentsByHashes(t *testing.T) {
	conn, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	conn.SetMaxOpenConns(1)
	schema, err := os.ReadFile("../../init/init.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(string(schema)); err != nil {
		t.Fatal(err)
	}

	for _, u := range []struct {
		id   int64
		name string
	}{{1, "Đức Phùng"}, {2, "Ngọc Vũ"}} {
		if _, err := conn.Exec(`INSERT INTO users (id, email, name) VALUES (?, ?, ?)`, u.id, u.name+"@x.com", u.name); err != nil {
			t.Fatal(err)
		}
	}
	for _, tx := range []struct {
		id     int64
		amount int64
	}{{1, 450000}, {2, 119260}, {3, 220600}} {
		if _, err := conn.Exec(`INSERT INTO transactions (id, amount, description, type) VALUES (?, ?, 'Cơm', 'subtract')`, tx.id, tx.amount); err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range []struct {
		tx     int64
		user   int64
		amount int64
		done   bool
	}{{1, 1, 186200, true}, {2, 1, 34400, false}, {3, 2, 220600, true}} {
		if _, err := conn.Exec(`INSERT INTO transaction_splits (transaction_id, user_id, amount, completed) VALUES (?, ?, ?, ?)`, s.tx, s.user, s.amount, s.done); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := conn.Exec(`INSERT INTO split_hashes (hash, split_ids) VALUES ('TRXPAIDTHISONG', '1,2'), ('TRXRESENTAGAINONG', '1,2'), ('TRXOTHERXYZONG', '3')`); err != nil {
		t.Fatal(err)
	}

	r := NewTransactionSplitRepository(&database.Database{Conn: conn})
	// The hash comes from a bank memo, which is not always uppercase.
	payments, err := r.BillPaymentsByHashes([]string{"trxPaidThisOng", "TRXRESENTAGAINONG", "TRXGONE0000ONG"})
	if err != nil {
		t.Fatal(err)
	}

	paid := payments["TRXPAIDTHISONG"]
	if paid == nil {
		t.Fatalf("hash was not resolved: %v", payments)
	}
	if paid.Bills != 2 || paid.Amount != 220600 || paid.Settled {
		t.Errorf("bills=%d amount=%d settled=%v, want 2 bills, 220600, still open", paid.Bills, paid.Amount, paid.Settled)
	}
	if len(paid.Users) != 1 || paid.Users[0] != "Đức Phùng" {
		t.Errorf("users = %v, want only Đức Phùng", paid.Users)
	}
	resent := payments["TRXRESENTAGAINONG"]
	if resent == nil || resent.Bills != 2 || resent.Amount != 220600 {
		t.Errorf("a resent reminder reuses the first one's splits, got %+v", resent)
	}
	if _, ok := payments["TRXGONE0000ONG"]; ok {
		t.Error("an unknown hash must not produce a payment")
	}
}
