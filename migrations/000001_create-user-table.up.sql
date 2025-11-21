CREATE TABLE IF NOT EXISTS users (
    id bigserial PRIMARY KEY,
    createdAt timestamp(0) with time zone NOT NULL DEFAULT NOW(),
    username text NOT NULL ,
    phoneNumber text UNIQUE,
    email text UNIQUE,
    password text NOT NULL,
    assignedGames JSONB DEFAULT '[]',
);