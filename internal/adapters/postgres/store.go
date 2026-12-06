package postgres

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"time"

	"relay/internal/domain"
)

// Store is the API's view of the database. The worker keeps calling the package functions.
type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) Store {
	return Store{db: db}
}

func (s Store) CountMeterReadings() (int, error) {
	return CountMeterReadings(s.db)
}

func (s Store) CountDuplicates() (int, error) {
	return CountDuplicates(s.db)
}

func (s Store) CountInFlight() (int, error) {
	return CountInFlight(s.db)
}

func (s Store) LastError() (string, error) {
	return LastError(s.db)
}

func (s Store) CountStatements(status string) (int, error) {
	return CountStatements(s.db, status)
}

func (s Store) CreateStatement(accountID string, start, end time.Time) (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	id := hex.EncodeToString(b[:])
	if err := InsertStatement(s.db, id, accountID, start, end); err != nil {
		return "", err
	}
	return id, nil
}

func (s Store) GetStatement(id string) (domain.Statement, error) {
	return GetStatement(s.db, id)
}
