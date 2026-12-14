package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/RicardoEmm/support-ticket-queue/internal/domain"
	"github.com/RicardoEmm/support-ticket-queue/internal/dto"
	"github.com/RicardoEmm/support-ticket-queue/internal/httpx"
	"github.com/aws/aws-lambda-go/events"
)

type TicketCreator interface {
	Create(ctx context.Context, in domain.TicketInput, ticketID string, now time.Time) (domain.TicketReceipt, error)
}

type CreateTicket struct {
	tickets TicketCreator
}

func NewCreateTicket(t TicketCreator) *CreateTicket {
	return &CreateTicket{tickets: t}
}

func (h *CreateTicket) Handle(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	requestID := req.RequestContext.RequestID

	if req.RequestContext.HTTP.Method != http.MethodPost {
		return httpx.Error(
			http.StatusMethodNotAllowed,
			"METHOD_NOT_ALLOWED",
			"Method not allowed",
			requestID,
		), nil
	}

	var in dto.CreateTicketRequest
	if err := json.Unmarshal([]byte(req.Body), &in); err != nil {
		return httpx.Error(
			http.StatusBadRequest,
			"INVALID_JSON",
			"Invalid JSON",
			requestID,
		), nil
	}

	receipt, err := h.tickets.Create(
		ctx,
		domain.TicketInput{
			Email:    in.Email,
			Subject:  in.Subject,
			Message:  in.Message,
			Priority: domain.TicketPriority(in.Priority),
		},
		"T-"+requestID,
		time.Now().UTC().Truncate(time.Second),
	)
	if err != nil {
		return mapCreateError(err, requestID), nil
	}

	return httpx.JSON(http.StatusAccepted, dto.CreateTicketResponse{
		TicketID:  receipt.TicketID,
		Status:    receipt.Status,
		Priority:  string(receipt.Priority),
		MessageID: receipt.MessageID,
		QueuedAt:  receipt.QueuedAt,
	}), nil
}

func mapCreateError(err error, requestID string) events.APIGatewayV2HTTPResponse {
	var vErr *domain.ValidationError

	if errors.As(err, &vErr) {
		return httpx.Error(
			http.StatusBadRequest,
			"VALIDATION_ERROR",
			"missing required fields: "+strings.Join(vErr.Fields, ", "),
			requestID,
		)
	}

	slog.Error("create ticket failed", "requestId", requestID, "error", err)

	return httpx.Error(
		http.StatusInternalServerError,
		"INTERNAL_SERVER_ERROR",
		"Internal server errror",
		requestID,
	)
}
