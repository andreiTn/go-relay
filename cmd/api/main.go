package main

import (
	"fmt"
	"net/http"
	"os"
	"relay/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Println("Api started")
	_ = cfg.DatabaseUrl

	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	err = http.ListenAndServe(cfg.ApiUrl, nil)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
