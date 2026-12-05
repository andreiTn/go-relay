package postgres

import (
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"

	"relay/internal/config"
	"relay/internal/domain"
)

func Open(cfg config.Config) (*sql.DB, error) {
	db, err := sql.Open("pgx", cfg.DatabaseUrl)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return db, nil
}

func InsertEvent(db *sql.DB, event domain.Event) error {
	_, err := db.Exec(`
		insert into events (account_id, event_id, units, occurred_at)
		values ($1, $2, $3, $4)
		on conflict (account_id, event_id) do nothing
	`, event.AccountID, event.EventID, event.Units, event.OccurredAt)
	if err != nil {
		return fmt.Errorf("insert event: %w", err)
	}
	return nil
}

func RecordFailure(db *sql.DB, accountID, eventID string) (int, error) {
	var attempts int
	err := db.QueryRow(`
		insert into event_failures (account_id, event_id, attempts)
		values ($1, $2, 1)
		on conflict (account_id, event_id)
		do update set attempts = event_failures.attempts + 1
		returning attempts
	`, accountID, eventID).Scan(&attempts)
	if err != nil {
		return 0, fmt.Errorf("record failure: %w", err)
	}
	return attempts, nil
}

func CountEvents(db *sql.DB) (int, error) {
	var n int
	err := db.QueryRow(`select count(*) from events`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count events: %w", err)
	}
	return n, nil
}
