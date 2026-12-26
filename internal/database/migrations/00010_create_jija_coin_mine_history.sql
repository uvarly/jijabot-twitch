-- +goose Up
CREATE TABLE jija_coin_mine_history (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id  INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    amount   INTEGER NOT NULL CHECK (amount > 0),
    mined_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_jija_coin_mine_history_user_id_mined_at ON jija_coin_mine_history (user_id, mined_at);

-- +goose Down
DROP TABLE jija_coin_mine_history;
