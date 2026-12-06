package main

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"

	gotenberg "relay/internal/adapters/gotemberg"
	"relay/internal/adapters/mqtt"
	"relay/internal/adapters/postgres"
	"relay/internal/adapters/s3"
	"relay/internal/config"
	"relay/internal/domain"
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

	endpoint := os.Getenv("S3_ENDPOINT")
	bucket := os.Getenv("S3_BUCKET")
	if endpoint == "" || bucket == "" {
		fmt.Println("missing S3_ENDPOINT or S3_BUCKET")
		os.Exit(1)
	}

	gotembergURL := os.Getenv("GOTENBERG_URL")
	if gotembergURL == "" {
		fmt.Println(err)
		os.Exit(1)
	}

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
				handleDelivery(db, worker, delivery)
			}
		}(i)
	}

	if err := mqtt.SubscribeMeterReadings(client, jobs); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	statements := make(chan mqtt.Delivery, 1)
	go func() {
		for delivery := range statements {
			handleStatement(db, endpoint, bucket, gotembergURL, delivery)
		}
	}()

	if err := mqtt.SubscribeStatements(client, statements); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	slog.Info("worker subscribed", "client_id", mqtt.MqttWorkerClientId, "pool", cfg.WorkerPool)

	select {}
}

func handleDelivery(db *sql.DB, worker int, delivery mqtt.Delivery) {
	if err := postgres.AddInFlight(db); err != nil {
		slog.Error("meter reading", "worker", worker, "err", err)
		return
	}
	defer func() {
		if err := postgres.FinishInFlight(db); err != nil {
			slog.Error("meter reading", "worker", worker, "err", err)
		}
	}()

	meterReading, err := mqtt.DecodeMeterReading(delivery.Payload)
	if err != nil {
		slog.Error("meter reading", "worker", worker, "err", err)
		if setErr := postgres.SetLastError(db, err.Error()); setErr != nil {
			slog.Error("meter reading", "worker", worker, "err", setErr)
			return
		}
		delivery.Ack()
		return
	}

	inserted, err := postgres.InsertMeterReading(db, meterReading)
	if err != nil {
		attempts, recErr := postgres.RecordFailure(db, meterReading.AccountID, meterReading.MeterReadingID)
		if recErr != nil {
			slog.Error("meter reading", "worker", worker, "err", recErr)
			return
		}

		slog.Error("meter reading failed", "worker", worker, "account_id", meterReading.AccountID, "meter_reading_id", meterReading.MeterReadingID, "attempts", attempts)
		if setErr := postgres.SetLastError(db, err.Error()); setErr != nil {
			slog.Error("meter reading", "worker", worker, "err", setErr)
			return
		}
		if attempts >= 5 {
			delivery.Ack()
			slog.Info("meter reading dropped", "account_id", meterReading.AccountID, "meter_reading_id", meterReading.MeterReadingID, "attempts", attempts)
		}
		return
	}

	if !inserted {
		if err := postgres.AddDuplicate(db); err != nil {
			slog.Error("meter reading", "worker", worker, "err", err)
			if setErr := postgres.SetLastError(db, err.Error()); setErr != nil {
				slog.Error("meter reading", "worker", worker, "err", setErr)
			}
			return
		}
	}
	if err := postgres.SetLastError(db, ""); err != nil {
		slog.Error("meter reading", "worker", worker, "err", err)
		return
	}
	delivery.Ack()
	slog.Info("stored", "worker", worker, "account_id", meterReading.AccountID, "meter_reading_id", meterReading.MeterReadingID)
}

func handleStatement(db *sql.DB, endpoint string, bucket string, gotenbergURL string, delivery mqtt.Delivery) {
	id, err := mqtt.DecodeStatement(delivery.Payload)
	if err != nil {
		slog.Error("statement", "err", err)
		delivery.Ack()
		return
	}

	statement, err := postgres.GetStatement(db, id)
	if err != nil {
		slog.Error("statement", "id", id, "err", err)
		return
	}
	if statement.Status != "pending" {
		delivery.Ack()
		return
	}

	units, err := postgres.SumUnits(db, statement.AccountID, statement.WindowStart, statement.WindowEnd)
	if err != nil {
		slog.Error("statement", "id", id, "err", err)
		return
	}

	there, err := s3.Exists(endpoint, bucket, id, os.Getenv("MINIO_ROOT_USER"), os.Getenv("MINIO_ROOT_PASSWORD"))
	if err != nil {
		slog.Error("statement", "id", id, "err", err)
		return
	}
	if there {
		slog.Info("pdf already stored", "key", id)
	} else {
		html := fmt.Sprintf("<!DOCTYPE html><html><body><h1>%s</h1><p>%d units, %d cents.</p></body></html>", statement.AccountID, units, domain.Cents(units))
		pdf, err := gotenberg.PDF(gotenbergURL, []byte(html))
		if err != nil {
			slog.Error("statement", "id", id, "err", err)
			return
		}
		if err := s3.Put(endpoint, bucket, id, os.Getenv("MINIO_ROOT_USER"), os.Getenv("MINIO_ROOT_PASSWORD"), pdf); err != nil {
			slog.Error("statement", "id", id, "err", err)
			return
		}
		slog.Info("pdf put", "key", id)
	}

	if err := postgres.StoreStatementTotal(db, id, units, domain.Cents(units)); err != nil {
		slog.Error("statement", "id", id, "err", err)
		return
	}
	delivery.Ack()
	slog.Info("statement totaled", "id", id, "units", units, "total_cents", domain.Cents(units))
}
