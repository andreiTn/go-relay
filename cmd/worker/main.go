package main

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"

	gotenberg "relay/internal/adapters/gotemberg"
	"relay/internal/adapters/mailpit"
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

	allAccounts, err := postgres.Open(cfg.DatabaseUrlAllAccounts)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer allAccounts.Close()

	currentAccount, err := postgres.Open(cfg.DatabaseUrlCurrentAccount)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer currentAccount.Close()

	endpoint := cfg.S3Endpoint
	bucket := cfg.S3Bucket
	if err := s3.EnsureBucket(endpoint, bucket, cfg.MinioRootUser, cfg.MinioRootPassword); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	slog.Info("s3 bucket ready", "bucket", bucket)

	gotembergURL := os.Getenv("GOTENBERG_URL")
	if gotembergURL == "" {
		fmt.Println("missing GOTENBERG_URL")
		os.Exit(1)
	}

	client, err := mqtt.ConnectWorker(cfg.MqttUrl)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer client.Disconnect(250)

	// batch insert
	jobs := make(chan mqtt.Message, cfg.WorkerPool)
	for i := 0; i < cfg.WorkerPool; i++ {
		go func(worker int) {
			for message := range jobs {
				handleMeterReading(allAccounts, currentAccount, worker, message)
			}
		}(i)
	}

	if err := mqtt.SubscribeMeterReadings(client, jobs); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	statements := make(chan mqtt.Message, 1)
	go func() {
		for message := range statements {
			handleStatement(allAccounts, currentAccount, cfg, message)
		}
	}()

	if err := mqtt.SubscribeStatements(client, statements); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	slog.Info("worker subscribed", "client_id", mqtt.MqttWorkerClientId, "pool", cfg.WorkerPool)

	select {}
}

func handleMeterReading(allAccounts, currentAccount *sql.DB, worker int, message mqtt.Message) {
	if err := postgres.AddInFlight(allAccounts); err != nil {
		slog.Error("meter reading", "worker", worker, "err", err)
		return
	}
	defer func() {
		if err := postgres.FinishInFlight(allAccounts); err != nil {
			slog.Error("meter reading", "worker", worker, "err", err)
		}
	}()

	meterReading, err := mqtt.DecodeMeterReading(message.Payload)
	if err != nil {
		slog.Error("meter reading", "worker", worker, "err", err)
		if setErr := postgres.SetLastError(allAccounts, err.Error()); setErr != nil {
			slog.Error("meter reading", "worker", worker, "err", setErr)
			return
		}
		message.Ack()
		return
	}

	inserted, err := postgres.InsertMeterReading(currentAccount, meterReading)
	if err != nil {
		// attempts is how many times this reading failed to insert.
		// at 5 it is acked and not retried.
		attempts, recErr := postgres.RecordFailure(currentAccount, meterReading.AccountID, meterReading.MeterReadingID)
		if recErr != nil {
			slog.Error("meter reading", "worker", worker, "err", recErr)
			return
		}

		slog.Error("meter reading failed", "worker", worker, "account_id", meterReading.AccountID, "meter_reading_id", meterReading.MeterReadingID, "attempts", attempts)
		if setErr := postgres.SetLastError(allAccounts, err.Error()); setErr != nil {
			slog.Error("meter reading", "worker", worker, "err", setErr)
			return
		}
		if attempts >= 5 {
			message.Ack()
			slog.Info("meter reading dropped", "account_id", meterReading.AccountID, "meter_reading_id", meterReading.MeterReadingID, "attempts", attempts)
		}
		return
	}

	if !inserted {
		if err := postgres.AddDuplicate(allAccounts); err != nil {
			slog.Error("meter reading", "worker", worker, "err", err)
			if setErr := postgres.SetLastError(allAccounts, err.Error()); setErr != nil {
				slog.Error("meter reading", "worker", worker, "err", setErr)
			}
			message.Ack()
			return
		}
	}
	if err := postgres.SetLastError(allAccounts, ""); err != nil {
		slog.Error("meter reading", "worker", worker, "err", err)
	}
	message.Ack()
	slog.Info("stored", "worker", worker, "account_id", meterReading.AccountID, "meter_reading_id", meterReading.MeterReadingID)
}

func handleStatement(allAccounts, currentAccount *sql.DB, cfg config.Config, message mqtt.Message) {
	id, err := mqtt.DecodeStatement(message.Payload)
	if err != nil {
		slog.Error("statement", "err", err)
		message.Ack()
		return
	}

	statement, err := postgres.GetStatement(allAccounts, id)
	if err != nil {
		slog.Error("statement", "id", id, "err", err)
		return
	}
	if statement.Status == "ready" && statement.Emailed {
		message.Ack()
		return
	}

	needTotal := statement.Status == "pending"
	var units int
	if needTotal {
		units, err = postgres.SumUnits(currentAccount, statement.AccountID, statement.WindowStart, statement.WindowEnd)
		if err != nil {
			slog.Error("statement", "id", id, "err", err)
			return
		}

		endpoint := cfg.S3Endpoint
		bucket := cfg.S3Bucket

		there, err := s3.Exists(endpoint, bucket, id, os.Getenv("MINIO_ROOT_USER"), os.Getenv("MINIO_ROOT_PASSWORD"))
		if err != nil {
			slog.Error("statement", "id", id, "err", err)
			return
		}
		if there {
			slog.Info("pdf already stored", "key", id)
		} else {
			html, err := gotenberg.RenderInvoice(
				statement.AccountID,
				id,
				statement.WindowStart,
				statement.WindowEnd,
				units,
				domain.Cents(units),
			)
			if err != nil {
				slog.Error("statement", "id", id, "err", err)
				return
			}
			pdf, err := gotenberg.PDF(os.Getenv("GOTENBERG_URL"), html)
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
	}

	if !statement.Emailed {
		claimed, err := postgres.ClaimStatementEmailed(currentAccount, statement.AccountID, id)
		if err != nil {
			slog.Error("statement", "id", id, "err", err)
			return
		}
		if claimed {
			link := cfg.PublicAPIURL + "/v1/statements/" + id + "/download?token=" + cfg.DemoToken
			body := "Your statement is ready\r\n" + link + "\r\n"
			if err := mailpit.Send(cfg.SMTPAddr, cfg.MailFrom, cfg.MailTo, "Statement "+id, body); err != nil {
				if clearErr := postgres.ClearStatementEmailed(currentAccount, statement.AccountID, id); clearErr != nil {
					slog.Error("statement", "id", id, "err", clearErr)
				}
				slog.Error("statement", "id", id, "err", err)
				return
			}
			slog.Info("statement emailed", "id", id)
		}
	}

	if needTotal {
		if err := postgres.StoreStatementTotal(currentAccount, statement.AccountID, id, units, domain.Cents(units)); err != nil {
			slog.Error("statement", "id", id, "err", err)
			return
		}
		slog.Info("statement totaled", "id", id, "units", units, "total_cents", domain.Cents(units))
	}
	message.Ack()
}
