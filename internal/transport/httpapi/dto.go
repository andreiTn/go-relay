package httpapi

import "time"

type EventRequest struct {
	AccountID  string    `json:"account_id"`
	EventID    string    `json:"event_id"`
	Units      int       `json:"units"`
	OccurredAt time.Time `json:"occurred_at"`
}

type StatsResponse struct {
	EventsAccepted    int    `json:"events_accepted"`
	EventsStored      int    `json:"events_stored"`
	Duplicates        int    `json:"duplicates"`
	WorkerInFlight    int    `json:"worker_in_flight"`
	StatementsPending int    `json:"statements_pending"`
	StatementsReady   int    `json:"statements_ready"`
	LastError         string `json:"last_error"`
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
