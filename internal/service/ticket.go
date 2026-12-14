package service

import (
	"context"
	"fmt"
	"time"

	"github.com/RicardoEmm/support-ticket-queue/internal/domain"
)

type TicketPublisher interface {
	Publish(ctx context.Context, t domain.Ticket) (messageID string, err error)
}

type TicketService struct {
	publisher TicketPublisher
}

func NewTicketService(p TicketPublisher) *TicketService {
	return &TicketService{publisher: p}
}

func (s *TicketService) Create(ctx context.Context, in domain.TicketInput, ticketID string, now time.Time) (domain.TicketReceipt, error) {
	input, err := in.Normalize()
	if err != nil {
		return domain.TicketReceipt{}, err
	}

	messageID, err := s.publisher.Publish(ctx, domain.Ticket{
		ID:        ticketID,
		Email:     input.Email,
		Subject:   input.Subject,
		Message:   input.Message,
		Priority:  input.Priority,
		CreatedAt: now,
	})
	if err != nil {
		return domain.TicketReceipt{}, fmt.Errorf("publish ticket: %w", err)
	}

	return domain.TicketReceipt{
		TicketID:  ticketID,
		Status:    domain.StatusQueued,
		Priority:  string(input.Priority),
		MessageID: messageID,
		QueuedAt:  now,
	}, nil
}
