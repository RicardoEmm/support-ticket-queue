package domain

import (
	"errors"
	"strings"
)

// ErrSimulatedFailure is returned by Ticket.Process when the subject contains
// the "[fail]" marker. It exists to exercise the retry and dlq flow.
var ErrSimulatedFailure = errors.New("subject contains [fail]")

// Process applies the business rules to a ticket.
//
// It reports escalated=true when the tickets has high priority, and returns
// ErrSimulatedFailure when the subject contains "[fail]".
func (t Ticket) Process() (escalated bool, err error) {
	if strings.Contains(strings.ToLower(t.Subject), "[fail]") {
		return false, ErrSimulatedFailure
	}

	return t.Priority == TicketPriorityHigh, nil
}
