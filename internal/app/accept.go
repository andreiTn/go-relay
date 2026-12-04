package app

import (
	"errors"

	"relay/internal/domain"
)

var ErrInvalid = errors.New("invalid batch")

func Accept(events []domain.Event, publish func(domain.Event) error) error {
	if len(events) == 0 {
		return ErrInvalid
	}

	// validata the events
	for _, event := range events {
		if event.AccountID == "" || event.EventID == "" || event.Units < 1 || event.OccurredAt.IsZero() {
			return ErrInvalid
		}
	}

	// publish each event
	for _, event := range events {
		if err := publish(event); err != nil {
			return err
		}
	}
	return nil
}
