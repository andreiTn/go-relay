package app

import (
	"errors"

	"relay/internal/domain"
)

var ErrInvalid = errors.New("invalid batch")

func Accept(meterReadings []domain.MeterReading, publish func(domain.MeterReading) error) error {
	if len(meterReadings) == 0 {
		return ErrInvalid
	}

	for _, meterReading := range meterReadings {
		if meterReading.AccountID == "" || meterReading.MeterReadingID == "" || meterReading.Units < 1 || meterReading.OccurredAt.IsZero() {
			return ErrInvalid
		}
	}

	for _, meterReading := range meterReadings {
		if err := publish(meterReading); err != nil {
			return err
		}
	}
	return nil
}
