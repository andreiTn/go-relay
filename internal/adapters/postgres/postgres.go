package postgres

import (
	"database/sql"
	"fmt"
	"time"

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

func InsertMeterReading(db *sql.DB, meterReading domain.MeterReading) (bool, error) {
	res, err := db.Exec(`
		insert into meter_readings (account_id, meter_reading_id, units, occurred_at)
		values ($1, $2, $3, $4)
		on conflict (account_id, meter_reading_id) do nothing
	`, meterReading.AccountID, meterReading.MeterReadingID, meterReading.Units, meterReading.OccurredAt)
	if err != nil {
		return false, fmt.Errorf("insert meter reading: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("insert meter reading: %w", err)
	}

	// one = inserted / 0 = conflict
	return n == 1, nil
}

func RecordFailure(db *sql.DB, accountID, meterReadingID string) (int, error) {
	var attempts int
	err := db.QueryRow(`
		insert into meter_reading_failures (account_id, meter_reading_id, attempts)
		values ($1, $2, 1)
		on conflict (account_id, meter_reading_id)
		do update set attempts = meter_reading_failures.attempts + 1
		returning attempts
	`, accountID, meterReadingID).Scan(&attempts)
	if err != nil {
		return 0, fmt.Errorf("record failure: %w", err)
	}
	return attempts, nil
}

func CountMeterReadings(db *sql.DB) (int, error) {
	var n int
	err := db.QueryRow(`select count(*) from meter_readings`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count meter readings: %w", err)
	}
	return n, nil
}

func AddDuplicate(db *sql.DB) error {
	_, err := db.Exec(`update counters set value = value + 1 where name = 'duplicates'`)
	if err != nil {
		return fmt.Errorf("add duplicate: %w", err)
	}
	return nil
}

func CountDuplicates(db *sql.DB) (int, error) {
	var n int
	err := db.QueryRow(`select value from counters where name = 'duplicates'`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count duplicates: %w", err)
	}
	return n, nil
}

func AddInFlight(db *sql.DB) error {
	_, err := db.Exec(`update counters set value = value + 1 where name = 'worker_in_flight'`)
	if err != nil {
		return fmt.Errorf("add in flight: %w", err)
	}
	return nil
}

func FinishInFlight(db *sql.DB) error {
	_, err := db.Exec(`update counters set value = value - 1 where name = 'worker_in_flight'`)
	if err != nil {
		return fmt.Errorf("finish in flight: %w", err)
	}
	return nil
}

func CountInFlight(db *sql.DB) (int, error) {
	var n int
	err := db.QueryRow(`select value from counters where name = 'worker_in_flight'`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count in flight: %w", err)
	}
	return n, nil
}

func SetLastError(db *sql.DB, message string) error {
	_, err := db.Exec(`update status set last_error = $1 where id = 1`, message)
	if err != nil {
		return fmt.Errorf("set last error: %w", err)
	}
	return nil
}

func LastError(db *sql.DB) (string, error) {
	var message string
	err := db.QueryRow(`select last_error from status where id = 1`).Scan(&message)
	if err != nil {
		return "", fmt.Errorf("last error: %w", err)
	}
	return message, nil
}

func InsertStatement(db *sql.DB, id, accountID string, start, end time.Time) error {
	_, err := db.Exec(`
		insert into statements (id, account_id, window_start, window_end, status)
		values ($1, $2, $3, $4, 'pending')
	`, id, accountID, start, end)
	if err != nil {
		return fmt.Errorf("insert statement: %w", err)
	}
	return nil
}

func GetStatement(db *sql.DB, id string) (domain.Statement, error) {
	var s domain.Statement
	err := db.QueryRow(`
		select id, account_id, window_start, window_end, status, units, total_cents, emailed
		from statements
		where id = $1
	`, id).Scan(&s.ID, &s.AccountID, &s.WindowStart, &s.WindowEnd, &s.Status, &s.Units, &s.TotalCents, &s.Emailed)
	if err != nil {
		return domain.Statement{}, fmt.Errorf("get statement: %w", err)
	}
	return s, nil
}

// ClaimStatementEmailed sets emailed=true only when it was false.
// The worker claims before SMTP so a redelivery does not send twice.
func ClaimStatementEmailed(db *sql.DB, id string) (bool, error) {
	var claimedID string
	err := db.QueryRow(`
		update statements
		set emailed = true
		where id = $1 and emailed = false
		returning id
	`, id).Scan(&claimedID)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("claim statement emailed: %w", err)
	}
	return true, nil
}

// ClearStatementEmailed undoes a claim when SMTP fails so a later delivery can try again.
func ClearStatementEmailed(db *sql.DB, id string) error {
	_, err := db.Exec(`
		update statements
		set emailed = false
		where id = $1
	`, id)
	if err != nil {
		return fmt.Errorf("clear statement emailed: %w", err)
	}
	return nil
}

func SumUnits(db *sql.DB, accountID string, start, end time.Time) (int, error) {
	var n int
	err := db.QueryRow(`
		select coalesce(sum(units), 0)
		from meter_readings
		where account_id = $1
		  and occurred_at >= $2
		  and occurred_at < $3
	`, accountID, start, end).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("sum units: %w", err)
	}
	return n, nil
}

func StoreStatementTotal(db *sql.DB, id string, units, cents int) error {
	_, err := db.Exec(`
		update statements
		set units = $2, total_cents = $3, status = 'ready'
		where id = $1 and status = 'pending'
	`, id, units, cents)
	if err != nil {
		return fmt.Errorf("store statement total: %w", err)
	}
	return nil
}

func CountStatements(db *sql.DB, status string) (int, error) {
	var n int
	err := db.QueryRow(`
		select count(*) from statements where status = $1
	`, status).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count statements: %w", err)
	}
	return n, nil
}
