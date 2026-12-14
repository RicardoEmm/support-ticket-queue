package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/RicardoEmm/support-ticket-queue/internal/domain"
	"github.com/RicardoEmm/support-ticket-queue/internal/messaging"
	"github.com/aws/aws-lambda-go/events"
)

// ProcessTicket handles batches of tickets delivered by SQS
//
// It is not an HTTP handler, the lambda is triggered by an event source
// mapping on the tickets queue and has no API Gateway route.
type ProcessTicket struct{}

func NewProcessTicket() *ProcessTicket {
	return &ProcessTicket{}
}

// Handle processes one SQS batch and reports which messages failed.
//
// Failed messages are returned in BatchItemFailures, so SQS retries only those
// and deleted the rest.
func (h *ProcessTicket) Handle(ctx context.Context, event events.SQSEvent) (events.SQSEventResponse, error) {
	failures := make([]events.SQSBatchItemFailure, 0)

	for _, record := range event.Records {
		if err := h.processRecord(record); err != nil {
			failures = append(failures, events.SQSBatchItemFailure{ItemIdentifier: record.MessageId})
		}
	}

	return events.SQSEventResponse{BatchItemFailures: failures}, nil
}

// processRecord decodes and process a single SQS message.
//
// It returns an error when the body is not a valid JSON or when the ticket
// fails processing. Logs include the ticket ID and receive count.
func (h *ProcessTicket) processRecord(record events.SQSMessage) error {
	receiveCount := record.Attributes["ApproximateReceiveCount"]

	var msg messaging.TicketMessage
	if err := json.Unmarshal([]byte(record.Body), &msg); err != nil {
		slog.Error(
			"ticket failed",
			"message_id", record.MessageId,
			"reason", "invalid JSON body",
			"receive_count", receiveCount,
		)
		return fmt.Errorf("decode message: %w", err)
	}

	ticket := domain.Ticket{
		ID:        msg.TicketID,
		Email:     msg.Email,
		Subject:   msg.Subject,
		Message:   msg.Message,
		Priority:  domain.TicketPriority(msg.Priority),
		CreatedAt: msg.CreatedAt,
	}

	escalated, err := ticket.Process()
	if err != nil {
		slog.Error(
			"ticket failed",
			"ticket_id", ticket.ID,
			"reason", err.Error(),
			"receive_count", receiveCount,
		)
		return err
	}

	slog.Info(
		"ticket processed",
		"ticket_id", ticket.ID,
		"priority", string(ticket.Priority),
		"escalated", escalated,
		"receive_count", receiveCount,
	)

	return nil
}
