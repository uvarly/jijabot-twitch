package commands

import (
	"context"
	"errors"
	"fmt"
	"time"

	"jijabot/internal/logger"
	"jijabot/internal/mining"
)

const (
	phrasebookMine              = "mine"
	phrasebookMineInternalError = "internal_error"
	phrasebookMineOnCooldown    = "on_cooldown"
	phrasebookMineSuccess       = "success"
)

type mineErrorData struct {
	User string
}

type mineCooldownData struct {
	User          string
	TimeRemaining string
}

type mineSuccessData struct {
	User       string
	Amount     int64
	NewBalance int64
}

type MineCommand struct {
	miner        Miner
	phrasePicker PhrasePicker
	log          logger.Logger
}

func NewMineCommand(miner Miner, phrasePicker PhrasePicker, log logger.Logger) *MineCommand {
	return &MineCommand{
		miner:        miner,
		phrasePicker: phrasePicker,
		log:          log.With("command", "!mine"),
	}
}

func (c *MineCommand) Name() string {
	return "!mine"
}

func (c *MineCommand) Execute(ctx context.Context, p Payload, r Responder) error {
	if p.UserID == "" {
		c.log.ErrorContext(ctx, "mine command attempted without a twitch user id", "user_id", p.UserID)
		return r.Say(c.pickError(ctx, phrasebookMineInternalError, p))
	}

	result, err := c.miner.Mine(ctx, p.UserID, p.User)

	if cooldownErr, ok := errors.AsType[*mining.CooldownError](err); ok {
		data := mineCooldownData{User: p.User, TimeRemaining: formatTimeRemaining(cooldownErr.Remaining)}

		return r.Say(pickPhraseOrFallback(ctx, c.log, c.phrasePicker, phrasebookMine, phrasebookMineOnCooldown, p.User, data))
	}

	if err != nil {
		c.log.ErrorContext(ctx, "failed to mine", "user_id", p.UserID, "error", err)
		return r.Say(c.pickError(ctx, phrasebookMineInternalError, p))
	}

	data := mineSuccessData{
		User:       p.User,
		Amount:     result.Amount,
		NewBalance: result.NewBalance,
	}

	return r.Say(pickPhraseOrFallback(ctx, c.log, c.phrasePicker, phrasebookMine, phrasebookMineSuccess, p.User, data))
}

func (c *MineCommand) pickError(ctx context.Context, scenario string, p Payload) string {
	return pickPhraseOrFallback(ctx, c.log, c.phrasePicker, phrasebookMine, scenario, p.User, mineErrorData{User: p.User})
}

func formatTimeRemaining(d time.Duration) string {
	seconds := int64((d + time.Second - 1) / time.Second)

	if seconds < 60 {
		return fmt.Sprintf("%d сек", seconds)
	}

	return fmt.Sprintf("%d мин %02d сек", seconds/60, seconds%60)
}
