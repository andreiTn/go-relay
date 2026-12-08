package postgres

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"relay/internal/domain"
)

func Open(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return db, nil
}

// withAccount runs fn inside a transaction after setting app.current_account
// so RLS policies on tenant tables can see the right rows.
func withAccount(db *sql.DB, accountID string, fn func(tx *sql.Tx) error) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`select set_config('app.current_account', $1, true)`, accountID); err != nil {
		return fmt.Errorf("set account: %w", err)
	}
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

func InsertMeterReading(currentAccount *sql.DB, meterReading domain.MeterReading) (bool, error) {
	var inserted bool
	err := withAccount(currentAccount, meterReading.AccountID, func(tx *sql.Tx) error {
		res, err := tx.Exec(`
			insert into meter_readings (account_id, meter_reading_id, units, occurred_at)
			values ($1, $2, $3, $4)
			on conflict (account_id, meter_reading_id) do nothing
		`, meterReading.AccountID, meterReading.MeterReadingID, meterReading.Units, meterReading.OccurredAt)
		if err != nil {
			return fmt.Errorf("insert meter reading: %w", err)
		}

		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("insert meter reading: %w", err)
		}

		// one = inserted / 0 = conflict
		inserted = n == 1
		return nil
	})
	if err != nil {
		return false, err
	}
	return inserted, nil
}

func RecordFailure(currentAccount *sql.DB, accountID, meterReadingID string) (int, error) {
	var attempts int
	err := withAccount(currentAccount, accountID, func(tx *sql.Tx) error {
		return tx.QueryRow(`
			insert into meter_reading_failures (account_id, meter_reading_id, attempts)
			values ($1, $2, 1)
			on conflict (account_id, meter_reading_id)
			do update set attempts = meter_reading_failures.attempts + 1
			returning attempts
		`, accountID, meterReadingID).Scan(&attempts)
	})
	if err != nil {
		return 0, fmt.Errorf("record failure: %w", err)
	}
	return attempts, nil
}

func CountMeterReadings(allAccounts *sql.DB) (int, error) {
	var n int
	err := allAccounts.QueryRow(`select count(*) from meter_readings`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count meter readings: %w", err)
	}
	return n, nil
}

func AddDuplicate(allAccounts *sql.DB) error {
	_, err := allAccounts.Exec(`update counters set value = value + 1 where name = 'duplicates'`)
	if err != nil {
		return fmt.Errorf("add duplicate: %w", err)
	}
	return nil
}

func CountDuplicates(allAccounts *sql.DB) (int, error) {
	var n int
	err := allAccounts.QueryRow(`select value from counters where name = 'duplicates'`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count duplicates: %w", err)
	}
	return n, nil
}

func AddInFlight(allAccounts *sql.DB) error {
	_, err := allAccounts.Exec(`update counters set value = value + 1 where name = 'worker_in_flight'`)
	if err != nil {
		return fmt.Errorf("add in flight: %w", err)
	}
	return nil
}

func FinishInFlight(allAccounts *sql.DB) error {
	_, err := allAccounts.Exec(`update counters set value = value - 1 where name = 'worker_in_flight'`)
	if err != nil {
		return fmt.Errorf("finish in flight: %w", err)
	}
	return nil
}

func CountInFlight(allAccounts *sql.DB) (int, error) {
	var n int
	err := allAccounts.QueryRow(`select value from counters where name = 'worker_in_flight'`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count in flight: %w", err)
	}
	return n, nil
}

func SetLastError(allAccounts *sql.DB, message string) error {
	_, err := allAccounts.Exec(`update status set last_error = $1 where id = 1`, message)
	if err != nil {
		return fmt.Errorf("set last error: %w", err)
	}
	return nil
}

func LastError(allAccounts *sql.DB) (string, error) {
	var message string
	err := allAccounts.QueryRow(`select last_error from status where id = 1`).Scan(&message)
	if err != nil {
		return "", fmt.Errorf("last error: %w", err)
	}
	return message, nil
}

func InsertStatement(currentAccount *sql.DB, id, accountID string, start, end time.Time) error {
	return withAccount(currentAccount, accountID, func(tx *sql.Tx) error {
		_, err := tx.Exec(`
			insert into statements (id, account_id, window_start, window_end, status)
			values ($1, $2, $3, $4, 'pending')
		`, id, accountID, start, end)
		if err != nil {
			return fmt.Errorf("insert statement: %w", err)
		}
		return nil
	})
}

// GetStatement loads by id via the all-accounts role (BYPASSRLS). API get/download
// and the worker bootstrap path use this when account context is not set yet.
func GetStatement(allAccounts *sql.DB, id string) (domain.Statement, error) {
	var s domain.Statement
	err := allAccounts.QueryRow(`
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
func ClaimStatementEmailed(currentAccount *sql.DB, accountID, id string) (bool, error) {
	var claimed bool
	err := withAccount(currentAccount, accountID, func(tx *sql.Tx) error {
		var claimedID string
		err := tx.QueryRow(`
			update statements
			set emailed = true
			where id = $1 and emailed = false
			returning id
		`, id).Scan(&claimedID)
		if err == sql.ErrNoRows {
			claimed = false
			return nil
		}
		if err != nil {
			return fmt.Errorf("claim statement emailed: %w", err)
		}
		claimed = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return claimed, nil
}

// ClearStatementEmailed undoes a claim when SMTP fails so a later delivery can try again.
func ClearStatementEmailed(currentAccount *sql.DB, accountID, id string) error {
	return withAccount(currentAccount, accountID, func(tx *sql.Tx) error {
		_, err := tx.Exec(`
			update statements
			set emailed = false
			where id = $1
		`, id)
		if err != nil {
			return fmt.Errorf("clear statement emailed: %w", err)
		}
		return nil
	})
}

func SumUnits(currentAccount *sql.DB, accountID string, start, end time.Time) (int, error) {
	var n int
	err := withAccount(currentAccount, accountID, func(tx *sql.Tx) error {
		return tx.QueryRow(`
			select coalesce(sum(units), 0)
			from meter_readings
			where account_id = $1
			  and occurred_at >= $2
			  and occurred_at < $3
		`, accountID, start, end).Scan(&n)
	})
	if err != nil {
		return 0, fmt.Errorf("sum units: %w", err)
	}
	return n, nil
}

func StoreStatementTotal(currentAccount *sql.DB, accountID, id string, units, cents int) error {
	return withAccount(currentAccount, accountID, func(tx *sql.Tx) error {
		_, err := tx.Exec(`
			update statements
			set units = $2, total_cents = $3, status = 'ready'
			where id = $1 and status = 'pending'
		`, id, units, cents)
		if err != nil {
			return fmt.Errorf("store statement total: %w", err)
		}
		return nil
	})
}

func CountStatements(allAccounts *sql.DB, status string) (int, error) {
	var n int
	err := allAccounts.QueryRow(`
		select count(*) from statements where status = $1
	`, status).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count statements: %w", err)
	}
	return n, nil
}
