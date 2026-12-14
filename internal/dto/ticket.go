package dto

import "time"

type CreateTicketRequest struct {
	Email    string `json:"email"`
	Subject  string `json:"subject"`
	Message  string `json:"message"`
	Priority string `json:"priority"`
}

type CreateTicketResponse struct {
	TicketID  string    `json:"ticketId"`
	Status    string    `json:"status"`
	Priority  string    `json:"priority"`
	MessageID string    `json:"messageId"`
	QueuedAt  time.Time `json:"queuedAt"`
}
