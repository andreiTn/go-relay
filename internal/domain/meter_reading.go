package domain

import "time"

// MeterReading is one electricity reading from a customer's meter.
// AccountID is the business on the invoice, such as Harbor Cafe.
// MeterReadingID is that meter's own id for this reading. The same pair stored again is one row.
// Units is kilowatt-hours. A statement sums a time window and charges 5 cents per unit.
type MeterReading struct {
	AccountID      string
	MeterReadingID string
	Units          int
	OccurredAt     time.Time
}
