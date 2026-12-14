package main

import (
	"context"
	"log"
	"log/slog"
	"os"

	"github.com/RicardoEmm/support-ticket-queue/internal/handler"
	"github.com/RicardoEmm/support-ticket-queue/internal/messaging"
	"github.com/RicardoEmm/support-ticket-queue/internal/service"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	queueURL := os.Getenv("QUEUE_URL")
	if queueURL == "" {
		log.Fatal("QUEUE_URL is required")
	}

	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Fatalf("load aws config: %v", err)
	}

	publisher := messaging.NewTicketPublisher(sqs.NewFromConfig(cfg), queueURL)
	svc := service.NewTicketService(publisher)
	h := handler.NewCreateTicket(svc)

	lambda.Start(h.Handle)
}
