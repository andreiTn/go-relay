package config

import (
	"fmt"
	"os"
)

type Config struct {
	DatabaseUrl string
	ApiUrl      string
}

func Load() (Config, error) {
	databaseUrl := os.Getenv("DATABASE_URL")
	if databaseUrl == "" {
		return Config{}, fmt.Errorf("missing DATABASE_URL")
	}

	return Config{
		DatabaseUrl: databaseUrl,
		ApiUrl:      ":8080",
	}, nil
}
