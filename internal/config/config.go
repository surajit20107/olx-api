package config

import (
	"os"

	"github.com/joho/godotenv"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type Config struct {
	Port string
	Env  string
	DatabaseUrl string
}

func MustLoadConfig() *Config {
	godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		panic("PORT environment variable is not set")
	}

	env := os.Getenv("ENV")
	if env == "" {
		panic("ENV environment variable is not set")
	}

	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		panic("DATABASE_URL environment variable is not set")
	}

	return &Config {
		Port: port,
		Env:  env,
		DatabaseUrl: dbUrl,
	}
}
