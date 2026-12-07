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
		postgres.NewStore(db),
		mqttPublisher{client: client},
		func() error {
			if err := db.Ping(); err != nil {
				return fmt.Errorf("postgress %w", err)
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

	db := connectToDb(cfg)
	defer db.Close()

	if err := s3.EnsureBucket(cfg.S3Endpoint, cfg.S3Bucket, cfg.MinioRootUser, cfg.MinioRootPassword); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	client := connectToMqtt(cfg)
	defer client.Disconnect(250)

	listenAndServe(cfg, db, client)
}
