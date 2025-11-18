package config

import (
	"os"
	"time"
)

type DBConfig struct {
	DSN          string
	MaxOpenConns int
	MaxIdleConns int
	MaxIdleTime  time.Duration
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

/*
config struct:
- Holds application-wide configuration settings such as:
  - `port`: The port number on which the server will listen.
  - `env`: The current environment (e.g., "development", "production").
*/
type Config struct {
	Port  int
	Env   string
	DB    DBConfig
	Redis RedisConfig
}

func Load() Config {
	return Config{
		Port: 4000,
		Env:  "development",
		DB: DBConfig{
			DSN: "user=postgres password=mysecretpassword dbname=postgres sslmode=disable",

			MaxOpenConns: 25,
			MaxIdleConns: 25,
			MaxIdleTime:  time.Minute,
		},
		Redis: RedisConfig{
			Addr:     os.Getenv("REDIS_ADDR"),
			Password: os.Getenv("REDIS_PASSWORD"),
			DB:       0,
		},
	}
}
