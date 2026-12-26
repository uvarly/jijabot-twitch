package mining

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"jijabot/internal/store"
)

type MineHistoryRepository interface {
	WithExecutor(executor store.Executor) MineHistoryRepository
	LastMinedAt(ctx context.Context, userID int64) (time.Time, bool, error)
	Record(ctx context.Context, userID, amount int64, minedAt time.Time) error
}

type SQLiteMineHistoryRepository struct {
	executor store.Executor
}

func NewSQLiteMineHistoryRepository(executor store.Executor) *SQLiteMineHistoryRepository {
	return &SQLiteMineHistoryRepository{executor: executor}
}

func (r *SQLiteMineHistoryRepository) WithExecutor(executor store.Executor) MineHistoryRepository {
	return &SQLiteMineHistoryRepository{executor: executor}
}

func (r *SQLiteMineHistoryRepository) LastMinedAt(ctx context.Context, userID int64) (time.Time, bool, error) {
	const query = `
		SELECT mined_at
		FROM jija_coin_mine_history
		WHERE user_id = ?
		ORDER BY mined_at DESC
		LIMIT 1
	`

	var minedAt time.Time

	if err := r.executor.QueryRowContext(ctx, query, userID).Scan(&minedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return time.Time{}, false, nil
		}

		return time.Time{}, false, fmt.Errorf("failed to get last mine time: %w", err)
	}

	return minedAt, true, nil
}

func (r *SQLiteMineHistoryRepository) Record(ctx context.Context, userID, amount int64, minedAt time.Time) error {
	const query = `
		INSERT INTO jija_coin_mine_history (user_id, amount, mined_at)
		VALUES (?, ?, ?)
	`

	if _, err := r.executor.ExecContext(ctx, query, userID, amount, minedAt); err != nil {
		return fmt.Errorf("failed to record mine history: %w", err)
	}

	return nil
}
