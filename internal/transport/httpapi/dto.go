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
