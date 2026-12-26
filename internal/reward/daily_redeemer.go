package reward

import (
	"context"
	"errors"
	"fmt"
	"time"

	"jijabot/internal/dailywindow"
	"jijabot/internal/store"
	"jijabot/internal/users"
	"jijabot/internal/wallet"
)

type Clock interface {
	Now() time.Time
}

type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now() }

type Option func(*DailyRedeemer)

func WithClock(clock Clock) Option {
	return func(dr *DailyRedeemer) { dr.clock = clock }
}

type DailyRedeemer struct {
	txBeginner              store.TxBeginner
	userRepository          users.Repository
	redeemHistoryRepository RedeemHistoryRepository
	walletRepository        wallet.Repository
	clock                   Clock

	amount    int64
	resetHour int
}

func NewDailyRedeemer(
	txBeginner store.TxBeginner,
	userRepository users.Repository,
	redeemHistoryRepository RedeemHistoryRepository,
	walletRepository wallet.Repository,
	amount int64,
	resetHour int,
	options ...Option,
) *DailyRedeemer {
	dailyRedeemer := &DailyRedeemer{
		txBeginner:              txBeginner,
		userRepository:          userRepository,
		redeemHistoryRepository: redeemHistoryRepository,
		walletRepository:        walletRepository,
		clock:                   RealClock{},
		amount:                  amount,
		resetHour:               resetHour,
	}

	for _, o := range options {
		o(dailyRedeemer)
	}

	return dailyRedeemer
}

func (dr *DailyRedeemer) Amount() int64 { return dr.amount }

func (dr *DailyRedeemer) ResetHour() int { return dr.resetHour }

func (dr *DailyRedeemer) Redeem(ctx context.Context, twitchUserID, username string) (int64, error) {
	tx, err := dr.txBeginner.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	userTx := dr.userRepository.WithExecutor(tx)
	redeemTx := dr.redeemHistoryRepository.WithExecutor(tx)
	walletTx := dr.walletRepository.WithExecutor(tx)

	user, err := userTx.GetOrCreate(ctx, twitchUserID, username)
	if err != nil {
		return 0, fmt.Errorf("failed to get or create user: %w", err)
	}

	period := dailywindow.Key(dr.clock.Now(), dr.resetHour)

	if err := redeemTx.Record(ctx, user.ID, dr.amount, period); err != nil {
		if errors.Is(err, ErrAlreadyRedeemed) {
			return 0, ErrAlreadyRedeemed
		}

		return 0, fmt.Errorf("failed to record redeem: %w", err)
	}

	balance, err := walletTx.Credit(ctx, user.ID, dr.amount)
	if err != nil {
		return 0, fmt.Errorf("failed to credit wallet: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return 0, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return balance, nil
}
