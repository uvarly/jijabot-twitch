package mining_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"jijabot/internal/database"
	"jijabot/internal/mining"
	"jijabot/internal/users"
	"jijabot/internal/wallet"
)

type fakeClock struct {
	now time.Time
}

func (c *fakeClock) Now() time.Time { return c.now }

func (c *fakeClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

type fakeRNG struct {
	value int64
}

func (r fakeRNG) Int64N(_ int64) int64 { return r.value }

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", "file::memory:?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	db.SetMaxIdleConns(1)
	db.SetMaxOpenConns(1)

	if err := database.Migrate(context.Background(), db); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("failed to close test database: %v", err)
		}
	})

	return db
}

func newTestMiner(
	t *testing.T,
	db *sql.DB,
	minAmount int64,
	maxAmount int64,
	cooldown time.Duration,
	clock mining.Clock,
	rng mining.RNG,
) *mining.Miner {
	t.Helper()

	return mining.NewMiner(
		db,
		users.NewSQLiteRepository(db),
		mining.NewSQLiteMineHistoryRepository(db),
		wallet.NewSQLiteRepository(db),
		minAmount,
		maxAmount,
		cooldown,
		mining.WithClock(clock),
		mining.WithRNG(rng),
	)
}

func userIDByUsername(t *testing.T, db *sql.DB, username string) int64 {
	t.Helper()

	var id int64

	err := db.QueryRowContext(context.Background(),
		`SELECT id FROM users WHERE username = ?`, username).Scan(&id)
	if err != nil {
		t.Fatalf("failed to query user: %v", err)
	}

	return id
}

func walletBalance(t *testing.T, db *sql.DB, userID int64) (int64, bool) {
	t.Helper()

	var balance int64

	err := db.QueryRowContext(context.Background(),
		`SELECT balance FROM jija_coin_wallets WHERE user_id = ?`, userID).Scan(&balance)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false
	}

	if err != nil {
		t.Fatalf("failed to query wallet balance: %v", err)
	}

	return balance, true
}

func mineAmounts(t *testing.T, db *sql.DB, userID int64) []int64 {
	t.Helper()

	rows, err := db.QueryContext(context.Background(),
		`SELECT amount FROM jija_coin_mine_history WHERE user_id = ? ORDER BY mined_at`, userID)
	if err != nil {
		t.Fatalf("failed to query mine history: %v", err)
	}
	defer rows.Close()

	var amounts []int64

	for rows.Next() {
		var amount int64

		if err := rows.Scan(&amount); err != nil {
			t.Fatalf("failed to scan mine history row: %v", err)
		}

		amounts = append(amounts, amount)
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("failed to iterate mine history rows: %v", err)
	}

	return amounts
}

func TestMiner_Mine(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		minAmount int64
		maxAmount int64
		rng       mining.RNG
		want      mining.Result
	}{
		{
			name:      "rolls minimum amount",
			minAmount: 5,
			maxAmount: 15,
			rng:       fakeRNG{value: 0},
			want:      mining.Result{Amount: 5, NewBalance: 5},
		},
		{
			name:      "rolls middle amount",
			minAmount: 5,
			maxAmount: 15,
			rng:       fakeRNG{value: 5},
			want:      mining.Result{Amount: 10, NewBalance: 10},
		},
		{
			name:      "rolls maximum amount",
			minAmount: 5,
			maxAmount: 15,
			rng:       fakeRNG{value: 10},
			want:      mining.Result{Amount: 15, NewBalance: 15},
		},
		{
			name:      "fixed amount range",
			minAmount: 7,
			maxAmount: 7,
			rng:       fakeRNG{value: 0},
			want:      mining.Result{Amount: 7, NewBalance: 7},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := newTestDB(t)
			clock := &fakeClock{now: time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)}
			miner := newTestMiner(t, db, tt.minAmount, tt.maxAmount, time.Hour, clock, tt.rng)

			got, err := miner.Mine(context.Background(), "twitch-1", "foo")
			if err != nil {
				t.Fatalf("Mine failed: %v", err)
			}

			if got != tt.want {
				t.Errorf("result mismatch: got %+v, want %+v", got, tt.want)
			}

			userID := userIDByUsername(t, db, "foo")

			balance, found := walletBalance(t, db, userID)
			if !found {
				t.Fatal("wallet was not created")
			}

			if balance != tt.want.NewBalance {
				t.Errorf("wallet balance mismatch: got %d, want %d", balance, tt.want.NewBalance)
			}

			amounts := mineAmounts(t, db, userID)
			if len(amounts) != 1 {
				t.Fatalf("mine history count mismatch: got %d, want 1", len(amounts))
			}

			if amounts[0] != tt.want.Amount {
				t.Errorf("mine history amount mismatch: got %d, want %d", amounts[0], tt.want.Amount)
			}
		})
	}
}

// func TestMiner_Mine_Cooldown(t *testing.T) {
// 	t.Parallel()

// 	db := newTestDB(t)
// 	clock := &fakeClock{now: time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)}
// 	miner := newTestMiner(t, db, 10, 10, time.Hour, clock, fakeRNG{value: 0})

// 	first, err := miner.Mine(context.Background(), "twitch-1", "foo")
// 	if err != nil {
// 		t.Fatalf("first Mine failed: %v", err)
// 	}

// 	if first.NewBalance != 10 {
// 		t.Errorf("first balance mismatch: got %d, want %d", first.NewBalance, 10)
// 	}

// 	_, err = miner.Mine(context.Background(), "twitch-1", "foo")
// 	if !errors.Is(err, mining.ErrCooldown) {
// 		t.Fatalf("second Mine error mismatch: got %v, want %v", err, mining.ErrCooldown)
// 	}

// 	userID := userIDByUsername(t, db, "foo")

// 	if amounts := mineAmounts(t, db, userID); len(amounts) != 1 {
// 		t.Errorf("mine history count mismatch after cooldown: got %d, want 1", len(amounts))
// 	}

// 	clock.Advance(time.Hour)

// 	second, err := miner.Mine(context.Background(), "twitch-1", "foo")
// 	if err != nil {
// 		t.Fatalf("third Mine failed: %v", err)
// 	}

// 	if second.NewBalance != 20 {
// 		t.Errorf("second balance mismatch: got %d, want %d", second.NewBalance, 20)
// 	}
// }
