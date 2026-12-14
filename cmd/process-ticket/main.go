package main

import (
	"log/slog"
	"os"

	"github.com/RicardoEmm/support-ticket-queue/internal/handler"
	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	h := handler.NewProcessTicket()

	lambda.Start(h.Handle)
}
