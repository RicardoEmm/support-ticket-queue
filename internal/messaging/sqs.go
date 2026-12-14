package messaging

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/RicardoEmm/support-ticket-queue/internal/domain"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
)

type SQSClient interface {
	SendMessage(ctx context.Context, params *sqs.SendMessageInput, optFns ...func(*sqs.Options)) (*sqs.SendMessageOutput, error)
}

type TicketPublisher struct {
	client   SQSClient
	queueURL string
}

func NewTicketPublisher(client SQSClient, queueURL string) *TicketPublisher {
	return &TicketPublisher{client: client, queueURL: queueURL}
}

func (p *TicketPublisher) Publish(ctx context.Context, t domain.Ticket) (string, error) {
	body, err := json.Marshal(TicketMessage{
		TicketID:  t.ID,
		Email:     t.Email,
		Subject:   t.Subject,
		Message:   t.Message,
		Priority:  string(t.Priority),
		CreatedAt: t.CreatedAt,
	})
	if err != nil {
		return "", fmt.Errorf("marshal ticket message: %w", err)
	}

	out, err := p.client.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:    aws.String(p.queueURL),
		MessageBody: aws.String(string(body)),
		MessageAttributes: map[string]types.MessageAttributeValue{
			"priority": {
				DataType:    aws.String("String"),
				StringValue: aws.String(string(t.Priority)),
			},
			"ticketId": {
				DataType:    aws.String("String"),
				StringValue: aws.String(t.ID),
			},
		},
	})
	if err != nil {
		return "", fmt.Errorf("send message to sqs: %w", err)
	}

	return aws.ToString(out.MessageId), nil
}
