package messaging

import "time"

type TicketMessage struct {
	TicketID  string    `json:"ticket_id"`
	Email     string    `json:"email"`
	Subject   string    `json:"subject"`
	Message   string    `json:"message"`
	Priority  string    `json:"priority"`
	CreatedAt time.Time `json:"created_at"`
}
