package main

import (
	"fmt"
	"os"

	"relay/internal/config"
)

func main() {
	config, err := config.Load()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Println("Worker started")
	_ = config.DatabaseUrl
}
