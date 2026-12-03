package httpapi

import "time"

type EventRequest struct {
	AccountID  string    `json:"account_id"`
	EventID    string    `json:"event_id"`
	Units      int       `json:"units"`
	OccurredAt time.Time `json:"occurred_at"`
}
