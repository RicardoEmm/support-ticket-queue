package domain

import (
	"strings"
	"time"
)

const StatusQueued = "queued"

type TicketInput struct {
	Email    string
	Subject  string
	Message  string
	Priority TicketPriority
}

type Ticket struct {
	ID        string
	Email     string
	Subject   string
	Message   string
	Priority  TicketPriority
	CreatedAt time.Time
}

type TicketReceipt struct {
	TicketID  string
	Status    string
	Priority  string
	MessageID string
	QueuedAt  time.Time
}

type ValidationError struct {
	Fields []string
}

func (e *ValidationError) Error() string {
	return "missing required fields: " + strings.Join(e.Fields, ", ")
}

func (t *TicketInput) Normalize() (TicketInput, error) {
	email := strings.TrimSpace(t.Email)
	subject := strings.TrimSpace(t.Subject)

	var missing []string
	if email == "" {
		missing = append(missing, "email")
	}

	if subject == "" {
		missing = append(missing, "subject")
	}
	if len(missing) > 0 {
		return TicketInput{}, &ValidationError{Fields: missing}
	}

	priority := TicketPriority(strings.ToLower(strings.TrimSpace(string(t.Priority))))
	if !t.Priority.IsValid() {
		priority = TicketPriorityNormal
	}

	return TicketInput{
		Email:    t.Email,
		Subject:  t.Subject,
		Message:  t.Message,
		Priority: priority,
	}, nil
}
