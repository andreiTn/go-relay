package domain

import "time"

type Event struct {
	AccountID  string
	EventID    string
	Units      int
	OccurredAt time.Time
}
