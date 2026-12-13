package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port string
	Env  string
}

func MustLoadConfig() Config {
	godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		// port = "8080"
		panic("PORT environment variable is not set")
	}

	env := os.Getenv("ENV")
	if env == "" {
		// env = "development"
		panic("ENV environment variable is not set")
	}

	return Config{
		Port: port,
		Env:  env,
	}
}
