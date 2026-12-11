package main

import (
	"github.com/RicardoEmm/support-ticket-queue/internal/dto/handler"
	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	h := handler.NewHealthHandler()

	lambda.Start(h.Handle)
}
