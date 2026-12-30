package outbox

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	outboxdomain "github.com/fjnkt98/estante/backend/internal/domain/outbox"
)

type SQSPublisher struct {
	client   *sqs.Client
	queueURL string
}

func NewSQSPublisher(client *sqs.Client, queueURL string) *SQSPublisher {
	return &SQSPublisher{client: client, queueURL: queueURL}
}

func (p *SQSPublisher) Publish(ctx context.Context, record outboxdomain.Record) error {
	body, err := json.Marshal(map[string]any{
		"id":            record.ID.String(),
		"tenantId":      record.TenantID.String(),
		"aggregateType": record.AggregateType,
		"aggregateId":   record.AggregateID.String(),
		"eventType":     record.EventType,
		"payload":       json.RawMessage(record.Payload),
	})
	if err != nil {
		return err
	}
	_, err = p.client.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:    aws.String(p.queueURL),
		MessageBody: aws.String(string(body)),
	})
	if err != nil {
		return fmt.Errorf("sqs send: %w", err)
	}
	return nil
}
