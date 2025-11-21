CREATE TABLE IF NOT EXISTS assigned_games (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
    game_id TEXT NOT NULL,
    game_type TEXT CHECK (game_type IN ('WINGO','BINGO')) NOT NULL,
    status TEXT CHECK (status IN ('confirmed','pending','rejected')) NOT NULL,
    assigned_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);