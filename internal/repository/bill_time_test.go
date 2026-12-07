package repository

import (
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/hiiamtrong/go-imap-bot/internal/database"
	_ "github.com/mattn/go-sqlite3"
)

// A bill with no mail (a virtual bill stores mail_id = 0, and a stray row can sit at mails.id = 0)
// must still be listed by the reminders, dated by the transaction itself instead of the stray mail.
func TestBillTimeFallsBackToTransactionWithoutMail(t *testing.T) {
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

	stray := time.Unix(1748337193, 0) // the mails row at id 0 that bills with mail_id = 0 hit
	if _, err := conn.Exec(`INSERT INTO mails (id, uid, subject, from_account, to_account, timestamp) VALUES (0, 0, 'Bill ảo', 'Virtual Bill', 'Virtual Bill', ?)`, stray.Unix()); err != nil {
		t.Fatal(err)
	}
	res, err := conn.Exec(`INSERT INTO mails (uid, subject, from_account, to_account, timestamp) VALUES (1, 'Biên lai', 'bank@x.vn', 'me@x.com', 1788422399)`)
	if err != nil {
		t.Fatal(err)
	}
	mailID, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}

	for i := 1; i <= 3; i++ {
		if _, err := conn.Exec(`INSERT INTO users (id, email, name) VALUES (?, ?, ?)`, i, "u"+string(rune('0'+i))+"@x.com", "U"); err != nil {
			t.Fatal(err)
		}
	}

	virtualAt, err := time.Parse("2006-01-02 15:04:05.999999999-07:00", "2026-11-30 14:17:25.850284574+07:00")
	if err != nil {
		t.Fatal(err)
	}
	orphanAt, err := time.Parse("2006-01-02 15:04:05.999999999-07:00", "2026-12-04 09:33:53.992347702+07:00")
	if err != nil {
		t.Fatal(err)
	}
	for _, tx := range []struct {
		userID    int64
		mailID    int64
		amount    int64
		timestamp string
	}{
		{1, mailID, 450000, "2026-09-03 14:59:59+07:00"},
		{2, 0, 931000, "2026-11-30 14:17:25.850284574+07:00"},
		{3, 999, 200000, "2026-12-04 09:33:53.992347702+07:00"},
	} {
		res, err := conn.Exec(`INSERT INTO transactions (mail_id, amount, description, type, timestamp, created_at) VALUES (?, ?, 'Cơm', 'subtract', ?, ?)`,
			tx.mailID, tx.amount, tx.timestamp, tx.timestamp)
		if err != nil {
			t.Fatal(err)
		}
		txID, err := res.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := conn.Exec(`INSERT INTO transaction_splits (transaction_id, user_id, amount, completed) VALUES (?, ?, ?, 0)`, txID, tx.userID, tx.amount); err != nil {
			t.Fatal(err)
		}
	}

	want := map[int64]time.Time{1: time.Unix(1788422399, 0), 2: virtualAt.Truncate(time.Second), 3: orphanAt.Truncate(time.Second)}
	r := NewTransactionSplitRepository(&database.Database{Conn: conn})

	for userID, expected := range want {
		splits, err := r.GetPendingSplitsByUserID(userID)
		if err != nil {
			t.Fatal(err)
		}
		if len(splits) != 1 {
			t.Fatalf("user %d: got %d pending splits, want 1", userID, len(splits))
		}
		if !splits[0].BillCreatedAt.Equal(expected) {
			t.Errorf("user %d GetPendingSplitsByUserID bill time = %v, want %v", userID, splits[0].BillCreatedAt, expected)
		}

		splits, err = r.GetByIDs([]int64{splits[0].ID})
		if err != nil {
			t.Fatal(err)
		}
		if len(splits) != 1 {
			t.Fatalf("user %d: GetByIDs returned %d splits, want 1", userID, len(splits))
		}
		if !splits[0].BillCreatedAt.Equal(expected) {
			t.Errorf("user %d GetByIDs bill time = %v, want %v", userID, splits[0].BillCreatedAt, expected)
		}
	}
}
