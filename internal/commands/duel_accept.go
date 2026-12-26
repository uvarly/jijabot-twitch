package commands

import (
	"context"
	"errors"

	"jijabot/internal/duelling"
	"jijabot/internal/logger"
)

const (
	phrasebookDuelAccept                  = "duel_accept"
	phrasebookDuelAcceptInternalError     = "internal_error"
	phrasebookDuelAcceptNoIncomingDuel    = "no_incoming_duel"
	phrasebookDuelAcceptInsufficientFunds = "insufficient_funds"
	phrasebookDuelAcceptSuccessWithWinner = "success_with_winner"
	phrasebookDuelAcceptSuccessWithDraw   = "success_with_draw"
)

type duelAcceptErrorData struct {
	User string
}

type duelAcceptSuccessData struct {
	ChallengerUser        string
	OpponentUser          string
	ChallengerRoll        int
	OpponentRoll          int
	Winner                string
	Stake                 int64
	Pot                   int64
	NewChallengerBalance  int64
	NewOpponentBalance    int64
	ChallengerRatingDelta int
	OpponentRatingDelta   int
}

type DuelAcceptCommand struct {
	duellist     Duellist
	phrasePicker PhrasePicker
	log          logger.Logger
}

func NewDuelAcceptCommand(duellist Duellist, phrasePicker PhrasePicker, log logger.Logger) *DuelAcceptCommand {
	return &DuelAcceptCommand{
		duellist:     duellist,
		phrasePicker: phrasePicker,
		log:          log.With("command", "!duel_accept"),
	}
}

func (c *DuelAcceptCommand) Name() string {
	return "!duel_accept"
}

func (c *DuelAcceptCommand) Execute(ctx context.Context, p Payload, r Responder) error {
	if p.UserID == "" {
		c.log.ErrorContext(ctx, "duel_accept command attempted without a twitch user id", "user_id", p.UserID)
		return r.Say(c.pickError(ctx, phrasebookDuelAcceptInternalError, p))
	}

	result, err := c.duellist.Accept(ctx, p.UserID, p.User)

	switch {
	case errors.Is(err, duelling.ErrNoIncomingDuel):
		return r.Say(c.pickError(ctx, phrasebookDuelAcceptNoIncomingDuel, p))
	case errors.Is(err, duelling.ErrInsufficientFunds):
		return r.Say(c.pickError(ctx, phrasebookDuelAcceptInsufficientFunds, p))
	case err != nil:
		c.log.ErrorContext(ctx, "failed to accept duel", "user", p.User, "error", err)
		return r.Say(c.pickError(ctx, phrasebookDuelAcceptInternalError, p))
	}

	data := duelAcceptSuccessData{
		ChallengerUser:        result.ChallengerName,
		OpponentUser:          result.OpponentName,
		ChallengerRoll:        result.ChallengerRoll,
		OpponentRoll:          result.OpponentRoll,
		Winner:                result.ChallengerName,
		Stake:                 result.Stake,
		Pot:                   result.Pot,
		NewChallengerBalance:  result.NewChallengerBalance,
		NewOpponentBalance:    result.NewOpponentBalance,
		ChallengerRatingDelta: result.ChallengerRatingDelta,
		OpponentRatingDelta:   result.OpponentRatingDelta,
	}

	switch result.Result {
	case duelling.DuelResultChallengerWon:
		data.Winner = result.ChallengerName
	case duelling.DuelResultOpponentWon:
		data.Winner = result.OpponentName
	case duelling.DuelResultDraw:
		data.Winner = "Ничья"
		return r.Say(pickPhraseOrFallback(ctx, c.log, c.phrasePicker, phrasebookDuelAccept, phrasebookDuelAcceptSuccessWithDraw, p.User, data))
	}

	return r.Say(pickPhraseOrFallback(ctx, c.log, c.phrasePicker, phrasebookDuelAccept, phrasebookDuelAcceptSuccessWithWinner, p.User, data))
}

func (c *DuelAcceptCommand) pickError(ctx context.Context, scenario string, p Payload) string {
	return pickPhraseOrFallback(ctx, c.log, c.phrasePicker, phrasebookDuelAccept, scenario, p.User, duelAcceptErrorData{User: p.User})
}
