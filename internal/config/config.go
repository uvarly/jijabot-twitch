package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/go-playground/validator/v10"
	"gopkg.in/yaml.v3"
)

func baseDir() string {
	if _, err := os.Stat(filepath.Join("config", "config.yaml")); err == nil {
		return "."
	}

	if exe, err := os.Executable(); err == nil {
		root := filepath.Dir(filepath.Dir(exe))
		if _, err := os.Stat(filepath.Join(root, "config", "config.yaml")); err == nil {
			return root
		}
	}

	return "."
}

func resolvePath(base, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(base, p)
}

type Config struct {
	Database   DatabaseConfig   `yaml:"database"`
	Phrasebook PhrasebookConfig `yaml:"phrasebook"`
	TwitchBot  TwitchBotConfig  `yaml:"twitch_bot"`
	Oauth      OauthConfig      `yaml:"oauth"`
	JijaBot    JijaBotConfig    `yaml:"jija_bot"`
	Logging    LoggingConfig    `yaml:"logging"`
}

type DatabaseConfig struct {
	Path string `yaml:"path" validate:"required"`
}

type PhrasebookConfig struct {
	Path            string   `yaml:"path" validate:"required"`
	RequiredEntries []string `yaml:"required_entries" validate:"required"`
}

type TwitchBotConfig struct {
	Username     string `yaml:"username" validate:"required"`
	Channel      string `yaml:"channel" validate:"required"`
	ClientID     string `yaml:"client_id" validate:"required"`
	ClientSecret string `yaml:"client_secret" validate:"required"`
}

type OauthConfig struct {
	TokenFilePath string `yaml:"token_file_path" validate:"required"`
}

type JijaBotConfig struct {
	Ranks                []RanksEntry   `yaml:"ranks" validate:"required"`
	Commands             CommandsConfig `yaml:"commands" validate:"required"`
	StreamerTwitchUserID string         `yaml:"streamer_twitch_user_id" validate:"required"`
}

type RanksEntry struct {
	Name      string `yaml:"name" validate:"required"`
	MinRating int    `yaml:"min_rating" validate:"min=0"`
}

type CommandsConfig struct {
	Daily    DailyConfig    `yaml:"daily" validate:"required"`
	Mine     MineConfig     `yaml:"mine" validate:"required"`
	Bet      BetConfig      `yaml:"bet" validate:"required"`
	Duel     DuelConfig     `yaml:"duel" validate:"required"`
	ArenaTop ArenaTopConfig `yaml:"arena_top" validate:"required"`
}

type DailyConfig struct {
	JijaCoinAmount int64 `yaml:"jija_coin_amount" validate:"min=0"`
	ResetHourUTC   int   `yaml:"reset_hour_utc" validate:"min=0,max=23"`
}

type MineConfig struct {
	MinAmount int64         `yaml:"min_amount" validate:"required,min=1"`
	MaxAmount int64         `yaml:"max_amount" validate:"required,gtefield=MinAmount"`
	Cooldown  time.Duration `yaml:"cooldown" validate:"required,min=1s"`
}

type BetConfig struct {
	BaseProbability float64 `yaml:"base_probability" validate:"gte=0.0,lte=1.0"`
	PayoutMultiple  float64 `yaml:"payout_multiple" validate:"gte=0.0"`
	DailyLimit      int     `yaml:"daily_limit" validate:"min=0"`
	ResetHourUTC    int     `yaml:"reset_hour_utc" validate:"min=0,max=23"`
}

type DuelConfig struct {
	MMR MMRConfig `yaml:"mmr" validate:"required"`

	DailyLimit     int           `yaml:"daily_limit" validate:"min=0"`
	ResetHourUTC   int           `yaml:"reset_hour_utc" validate:"min=0,max=23"`
	ExpiryDuration time.Duration `yaml:"expiry_duration" validate:"min=1m,max=24h"`
}

type ArenaTopConfig struct {
	Limit int `yaml:"limit" validate:"min=0"`
}

type MMRConfig struct {
	ELO ELOConfig `yaml:"elo" validate:"required"`
}

type ELOConfig struct {
	DefaultRating int `yaml:"default_rating" validate:"min=0"`
	KFactor       int `yaml:"k_factor" validate:"min=0"`
}

type LoggingConfig struct {
	Level string `yaml:"level" validate:"required"`
}

func NewConfig() (Config, error) {
	base := baseDir()

	data, err := os.ReadFile(filepath.Join(base, "config", "config.yaml"))
	if err != nil {
		return Config{}, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	cfg.Database.Path = resolvePath(base, cfg.Database.Path)
	cfg.Phrasebook.Path = resolvePath(base, cfg.Phrasebook.Path)
	cfg.Oauth.TokenFilePath = resolvePath(base, cfg.Oauth.TokenFilePath)

	validate := validator.New()
	if err := validate.Struct(cfg); err != nil {
		return Config{}, fmt.Errorf("failed to validate config: %w", err)
	}

	return cfg, nil
}
