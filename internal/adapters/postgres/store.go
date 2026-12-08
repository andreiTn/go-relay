package postgres

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"time"

	"relay/internal/domain"
)

// Store is the API's view of the database. allAccounts bypasses RLS for
// stats and id lookups; currentAccount sets app.current_account for writes.
type Store struct {
	allAccounts    *sql.DB
	currentAccount *sql.DB
}

func NewStore(allAccounts, currentAccount *sql.DB) Store {
	return Store{allAccounts: allAccounts, currentAccount: currentAccount}
}

func (s Store) CountMeterReadings() (int, error) {
	return CountMeterReadings(s.allAccounts)
}

func (s Store) CountDuplicates() (int, error) {
	return CountDuplicates(s.allAccounts)
}

func (s Store) CountInFlight() (int, error) {
	return CountInFlight(s.allAccounts)
}

func (s Store) LastError() (string, error) {
	return LastError(s.allAccounts)
}

func (s Store) CountStatements(status string) (int, error) {
	return CountStatements(s.allAccounts, status)
}

func (s Store) CreateStatement(accountID string, start, end time.Time) (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	id := hex.EncodeToString(b[:])
	if err := InsertStatement(s.currentAccount, id, accountID, start, end); err != nil {
		return "", err
	}
	return id, nil
}

func (s Store) GetStatement(id string) (domain.Statement, error) {
	return GetStatement(s.allAccounts, id)
}
