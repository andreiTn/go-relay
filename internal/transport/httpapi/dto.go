package httpapi

import "time"

type MeterReadingRequest struct {
	AccountID      string    `json:"account_id"`
	MeterReadingID string    `json:"meter_reading_id"`
	Units          int       `json:"units"`
	OccurredAt     time.Time `json:"occurred_at"`
}

type StatsResponse struct {
	MeterReadingsAccepted int    `json:"meter_readings_accepted"`
	MeterReadingsStored   int    `json:"meter_readings_stored"`
	Duplicates            int    `json:"duplicates"`
	WorkerInFlight        int    `json:"worker_in_flight"`
	StatementsPending     int    `json:"statements_pending"`
	StatementsReady       int    `json:"statements_ready"`
	LastError             string `json:"last_error"`
}

type StatementRequest struct {
	AccountID   string    `json:"account_id"`
	WindowStart time.Time `json:"window_start"`
	WindowEnd   time.Time `json:"window_end"`
}

type StatementResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type StatementView struct {
	ID         string `json:"id"`
	AccountID  string `json:"account_id"`
	Status     string `json:"status"`
	Units      *int   `json:"units"`
	TotalCents *int   `json:"total_cents"`
}
