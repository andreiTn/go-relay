package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"relay/internal/adapters/mqtt"
	"relay/internal/adapters/postgres"
	"relay/internal/config"
	"relay/internal/domain"
	"relay/internal/transport/httpapi"

	pahomqtt "github.com/eclipse/paho.mqtt.golang"
)

var accepted atomic.Int64

func loadConfig() config.Config {
	cfg, err := config.Load()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	return cfg
}

func connectToDb(cfg config.Config) *sql.DB {
	db, err := postgres.Open(cfg)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	return db
}

func connectToMqtt(cfg config.Config) pahomqtt.Client {
	client, err := mqtt.Connect(cfg.MqttUrl)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	return client
}

func listenAndServe(
	cfg config.Config,
	db *sql.DB,
	client pahomqtt.Client,
) {
	server := httpapi.NewServer(
		func(event domain.Event) error {
			err := mqtt.Publish(client, event)
			if err != nil {
				return err
			}
			accepted.Add(1)
			return nil
		},
		func() error {
			if err := db.Ping(); err != nil {
				return fmt.Errorf("postgress %w", err)
			}
			open := client.IsConnectionOpen()
			if !open {
				return fmt.Errorf("mqtt disconnected")
			}

			return nil
		},
		func() (int, error) {
			return postgres.CountEvents(db)
		},
		func() int {
			return int(accepted.Load())
		},
		func() (int, error) {
			return postgres.CountDuplicates(db)
		},
		func() (int, error) {
			return postgres.CountInFlight(db)
		},
		func() (string, error) {
			return postgres.LastError(db)
		},
		func(accountID string, start, end time.Time) (string, error) {
			var b [16]byte
			rand.Read(b[:])
			id := hex.EncodeToString(b[:])
			err := postgres.InsertStatement(db, id, accountID, start, end)
			if err != nil {
				return "", err
			}
			return id, nil
		},
		func(id string) (domain.Statement, error) {
			return postgres.GetStatement(db, id)
		},
		func(id string) error {
			return mqtt.PublishStatement(client, id)
		},
		func() (int, error) {
			return postgres.CountStatements(db, "pending")
		},
		func() (int, error) {
			return postgres.CountStatements(db, "ready")
		},
	)

	err := http.ListenAndServe(cfg.ApiUrl, server.Handler())
	if err != nil {
		fmt.Println(err)
	}
}

func main() {
	cfg := loadConfig()

	db := connectToDb(cfg)
	defer db.Close()

	client := connectToMqtt(cfg)
	defer client.Disconnect(250)

	listenAndServe(cfg, db, client)
}
