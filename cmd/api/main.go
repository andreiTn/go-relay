package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"

	"relay/internal/adapters/postgres"
	"relay/internal/config"
	"relay/internal/transport/httpapi"
)

func connectToDB(cfg config.Config) (*sql.DB, error) {
	db, err := sql.Open("pgx", cfg.DatabaseUrl)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	db, err := postgres.Open(cfg)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer db.Close()

	server := httpapi.NewServer()
	err = http.ListenAndServe(cfg.ApiUrl, server.Handler())
}
