package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"sync/atomic"

	"relay/internal/adapters/mqtt"
	"relay/internal/adapters/postgres"
	"relay/internal/adapters/s3"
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

func connectToDb(url string) *sql.DB {
	db, err := postgres.Open(url)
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
	allAccounts *sql.DB,
	currentAccount *sql.DB,
	client pahomqtt.Client,
) {
	server := httpapi.NewServer(
		postgres.NewStore(allAccounts, currentAccount),
		mqttPublisher{client: client},
		func() error {
			if err := allAccounts.Ping(); err != nil {
				return fmt.Errorf("postgres all accounts %w", err)
			}
			if err := currentAccount.Ping(); err != nil {
				return fmt.Errorf("postgres current account %w", err)
			}
			if !client.IsConnectionOpen() {
				return fmt.Errorf("mqtt disconnected")
			}
			return nil
		},
		func() int {
			return int(accepted.Load())
		},
		func(key string) (string, error) {
			return s3.Presign(cfg.S3PublicEndpoint, cfg.S3Bucket, key, cfg.MinioRootUser, cfg.MinioRootPassword)
		},
		cfg.DemoToken,
	)

	err := http.ListenAndServe(cfg.ApiUrl, server.Handler())
	if err != nil {
		fmt.Println(err)
	}
}

type mqttPublisher struct {
	client pahomqtt.Client
}

func (p mqttPublisher) PublishMeterReading(meterReading domain.MeterReading) error {
	if err := mqtt.PublishMeterReading(p.client, meterReading); err != nil {
		return err
	}
	accepted.Add(1)
	return nil
}

func (p mqttPublisher) PublishStatement(id string) error {
	return mqtt.PublishStatement(p.client, id)
}

func main() {
	cfg := loadConfig()

	allAccounts := connectToDb(cfg.DatabaseUrlAllAccounts)
	defer allAccounts.Close()
	currentAccount := connectToDb(cfg.DatabaseUrlCurrentAccount)
	defer currentAccount.Close()

	if err := s3.EnsureBucket(cfg.S3Endpoint, cfg.S3Bucket, cfg.MinioRootUser, cfg.MinioRootPassword); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	client := connectToMqtt(cfg)
	defer client.Disconnect(250)

	listenAndServe(cfg, allAccounts, currentAccount, client)
}
