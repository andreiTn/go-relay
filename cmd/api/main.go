package main

import (
	"fmt"
	"net/http"
	"os"

	"relay/internal/adapters/postgres"
	"relay/internal/config"
	"relay/internal/transport/httpapi"
)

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
