package mining

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"

	"jijabot/internal/store"
	"jijabot/internal/users"
	"jijabot/internal/wallet"
)

type CooldownError struct {
	Remaining time.Duration
}

func (e *CooldownError) Error() string {
	return fmt.Sprintf("mining: cooldown is active, %s remaining", e.Remaining)
}

type Result struct {
	Amount     int64
	NewBalance int64
}

type Clock interface {
	Now() time.Time
}

type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now() }

type RNG interface {
	Int64N(n int64) int64
}

type MathRandRNG struct{}

func (MathRandRNG) Int64N(n int64) int64 { return rand.Int64N(n) }

type Option func(*Miner)

func WithClock(clock Clock) Option {
	return func(m *Miner) { m.clock = clock }
}

func WithRNG(rng RNG) Option {
	return func(m *Miner) { m.rng = rng }
}

type Miner struct {
	txBeginner            store.TxBeginner
	userRepository        users.Repository
	mineHistoryRepository MineHistoryRepository
	walletRepository      wallet.Repository
	clock                 Clock
	rng                   RNG

	minAmount int64
	maxAmount int64
	cooldown  time.Duration
}

func NewMiner(
	txBeginner store.TxBeginner,
	userRepository users.Repository,
	mineHistoryRepository MineHistoryRepository,
	walletRepository wallet.Repository,
	minAmount int64,
	maxAmount int64,
	cooldown time.Duration,
	options ...Option,
) *Miner {
	miner := &Miner{
		txBeginner:            txBeginner,
		userRepository:        userRepository,
		mineHistoryRepository: mineHistoryRepository,
		walletRepository:      walletRepository,
		clock:                 RealClock{},
		rng:                   MathRandRNG{},
		minAmount:             minAmount,
		maxAmount:             maxAmount,
		cooldown:              cooldown,
	}

	for _, o := range options {
		o(miner)
	}

	return miner
}

func (m *Miner) Mine(ctx context.Context, twitchUserID, username string) (Result, error) {
	tx, err := m.txBeginner.BeginTx(ctx, nil)
	if err != nil {
		return Result{}, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	userTx := m.userRepository.WithExecutor(tx)
	mineHistoryTx := m.mineHistoryRepository.WithExecutor(tx)
	walletTx := m.walletRepository.WithExecutor(tx)

	user, err := userTx.GetOrCreate(ctx, twitchUserID, username)
	if err != nil {
		return Result{}, fmt.Errorf("failed to get or create user: %w", err)
	}

	now := m.clock.Now()

	lastMinedAt, found, err := mineHistoryTx.LastMinedAt(ctx, user.ID)
	if err != nil {
		return Result{}, fmt.Errorf("failed to get last mine time: %w", err)
	}

	if found {
		if remaining := m.cooldown - now.Sub(lastMinedAt); remaining > 0 {
			return Result{}, &CooldownError{Remaining: remaining}
		}
	}

	amount := m.minAmount + m.rng.Int64N(m.maxAmount-m.minAmount+1)

	if err := mineHistoryTx.Record(ctx, user.ID, amount, now); err != nil {
		return Result{}, fmt.Errorf("failed to record mine: %w", err)
	}

	newBalance, err := walletTx.Credit(ctx, user.ID, amount)
	if err != nil {
		return Result{}, fmt.Errorf("failed to credit wallet: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return Result{}, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return Result{
		Amount:     amount,
		NewBalance: newBalance,
	}, nil
}
