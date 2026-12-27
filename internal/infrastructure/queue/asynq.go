package queue

import (
	"context"
	"encoding/json"
	"fmt"

	"job-portal-backend/config"

	"github.com/hibiken/asynq"
)

const (
	TaskTypeSendEmail = "email:send"
	TaskTypeJobAlert  = "job:alert"
)

type AsynqClient struct {
	client *asynq.Client
}

func NewAsynqClient(cfg *config.Config) *AsynqClient {
	redisOpt := asynq.RedisClientOpt{
		Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	}
	return &AsynqClient{
		client: asynq.NewClient(redisOpt),
	}
}

func (q *AsynqClient) EnqueueEmail(to, subject, body string) error {
	payload, err := json.Marshal(map[string]string{
		"to": to, "subject": subject, "body": body,
	})
	if err != nil {
		return err
	}
	task := asynq.NewTask(TaskTypeSendEmail, payload)
	_, err = q.client.EnqueueContext(context.Background(), task)
	return err
}