package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/fjnkt98/estante/backend/internal/config"
	outboxdomain "github.com/fjnkt98/estante/backend/internal/domain/outbox"
	"github.com/fjnkt98/estante/backend/internal/platform/awsx"
	"github.com/fjnkt98/estante/backend/internal/platform/postgres"
	outboxrepository "github.com/fjnkt98/estante/backend/internal/repository/outbox"
	outboxusecase "github.com/fjnkt98/estante/backend/internal/usecase/outbox"
	"github.com/fjnkt98/estante/observability"
	"github.com/google/uuid"
	"github.com/urfave/cli/v3"
)

func main() {
	cmd := &cli.Command{
		Name:   "worker",
		Usage:  "run the outbox worker",
		Flags:  append(append(config.WorkerFlags(), config.AWSCredentialFlags()...), observability.Flags()...),
		Action: run,
	}
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		slog.New(slog.NewJSONHandler(os.Stdout, nil)).Error("worker", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cmd *cli.Command) error {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	shutdown, err := observability.Setup(ctx, "estante-worker", observability.Load(cmd))
	if err != nil {
		return err
	}
	defer func() { _ = shutdown(context.Background()) }()
	cfg, err := config.LoadWorker(cmd)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	awsCfg, err := awsx.Load(ctx, awsx.Options{
		Region:          cfg.AWSRegion,
		Endpoint:        cfg.AWSEndpoint,
		AccessKeyID:     cmd.String("aws-access-key-id"),
		SecretAccessKey: cmd.String("aws-secret-access-key"),
	})
	if err != nil {
		return err
	}
	sqsClient := sqs.NewFromConfig(awsCfg)
	publisher := outboxrepository.NewSQSPublisher(sqsClient, cfg.QueueURL)
	publish := outboxusecase.NewPublishPending(outboxrepository.NewStore(db), publisher)
	indexer := outboxrepository.NewOpenSearchIndexer(cfg.OpenSearch)
	if err := indexer.EnsureIndex(ctx); err != nil {
		log.Error("opensearch index", "err", err)
	}
	consume := outboxusecase.NewConsume(indexer, log)

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	log.Info("worker started")
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if _, err := publish.RunOnce(ctx, 20); err != nil {
				log.Error("publish outbox", "err", err)
			}
			if err := poll(ctx, sqsClient, cfg.QueueURL, consume); err != nil {
				log.Error("consume", "err", err)
			}
		}
	}
}

func poll(ctx context.Context, client *sqs.Client, queueURL string, consume *outboxusecase.Consume) error {
	out, err := client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl:            &queueURL,
		MaxNumberOfMessages: 10,
		WaitTimeSeconds:     1,
	})
	if err != nil {
		return err
	}
	for _, msg := range out.Messages {
		var body struct {
			ID            string          `json:"id"`
			TenantID      string          `json:"tenantId"`
			AggregateType string          `json:"aggregateType"`
			AggregateID   string          `json:"aggregateId"`
			EventType     string          `json:"eventType"`
			Payload       json.RawMessage `json:"payload"`
		}
		if err := json.Unmarshal([]byte(*msg.Body), &body); err != nil {
			return err
		}
		record := outboxdomain.Record{
			ID:            uuid.MustParse(body.ID),
			TenantID:      uuid.MustParse(body.TenantID),
			AggregateType: body.AggregateType,
			AggregateID:   uuid.MustParse(body.AggregateID),
			EventType:     body.EventType,
			Payload:       body.Payload,
		}
		if err := consume.Handle(ctx, record); err != nil {
			return err
		}
		_, err := client.DeleteMessage(ctx, &sqs.DeleteMessageInput{
			QueueUrl:      &queueURL,
			ReceiptHandle: msg.ReceiptHandle,
		})
		if err != nil {
			return err
		}
	}
	return nil
}
