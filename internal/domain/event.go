package domain

import "time"

// Event is one electricity reading from a customer's meter.
// AccountID is the business on the invoice, such as Harbor Cafe.
// EventID is that meter's own id for this reading. The same pair stored again is one row.
// Units is kilowatt-hours. A statement sums a time window and charges 5 cents per unit.
type Event struct {
	AccountID  string
	EventID    string
	Units      int
	OccurredAt time.Time
}

type Statement struct {
	ID          string
	AccountID   string
	WindowStart time.Time
	WindowEnd   time.Time
	Status      string
	Units       *int
	TotalCents  *int
}
