package domain

import "time"

type Statement struct {
	ID          string
	AccountID   string
	WindowStart time.Time
	WindowEnd   time.Time
	Status      string
	Units       *int
	TotalCents  *int
	Emailed     bool
}
