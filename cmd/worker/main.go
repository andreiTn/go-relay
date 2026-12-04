package main

import (
	"fmt"
	"log/slog"
	"os"

	"relay/internal/adapters/mqtt"
	"relay/internal/adapters/postgres"
	"relay/internal/config"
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

	client, err := mqtt.ConnectWorker(cfg.MqttUrl)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer client.Disconnect(250)

	// batch insert
	jobs := make(chan mqtt.Delivery, cfg.WorkerPool)
	for i := 0; i < cfg.WorkerPool; i++ {
		go func(worker int) {
			for delivery := range jobs {
				event, err := mqtt.Decode(delivery.Payload)
				if err != nil {
					slog.Error("event", "worker", worker, "err", err)
					continue
				}
				if err := postgres.InsertEvent(db, event); err != nil {
					attempts, recErr := postgres.RecordFailure(db, event.AccountID, event.EventID)
					if recErr != nil {
						slog.Error("event", "worker", worker, "err", recErr)
						continue
					}

					slog.Error("event failed", "worker", worker, "account_id", event.AccountID, "event_id", event.EventID, "attempts", attempts)
					if attempts >= 5 {
						delivery.Ack()
						slog.Info("event dropped", "account_id", event.AccountID, "event_id", event.EventID, "attempts", attempts)
					}
					continue
				}
				delivery.Ack()
				slog.Info("stored", "worker", worker, "account_id", event.AccountID, "event_id", event.EventID)
			}
		}(i)
	}
	if err := mqtt.Subscribe(client, jobs); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	slog.Info("worker subscribed", "client_id", mqtt.MqttWorkerClientId, "pool", cfg.WorkerPool)
	select {}
}
