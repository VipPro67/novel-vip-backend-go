package messaging

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

const chapterAudioQueue = "chapter.audio.queue"

type ChapterAudioMessage struct {
	ChapterID     uuid.UUID  `json:"chapterId"`
	JobID         uuid.UUID  `json:"jobId"`
	NovelID       *uuid.UUID `json:"novelId,omitempty"`
	NovelSlug     string     `json:"novelSlug,omitempty"`
	ChapterNumber *int       `json:"chapterNumber,omitempty"`
	UserID        uuid.UUID  `json:"userId"`
}

type ChapterAudioPublisher interface {
	PublishChapterAudio(ctx context.Context, message ChapterAudioMessage) error
}

type RabbitMQPublisher struct {
	url string
}

func NewRabbitMQPublisher(url string) *RabbitMQPublisher {
	return &RabbitMQPublisher{url: url}
}

func (p *RabbitMQPublisher) PublishChapterAudio(ctx context.Context, message ChapterAudioMessage) error {
	if p == nil || p.url == "" {
		return fmt.Errorf("rabbitmq url is not configured")
	}

	conn, err := amqp.Dial(p.url)
	if err != nil {
		return fmt.Errorf("connect rabbitmq: %w", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open rabbitmq channel: %w", err)
	}
	defer ch.Close()

	if _, err := ch.QueueDeclare(
		chapterAudioQueue,
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("declare chapter audio queue: %w", err)
	}

	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("marshal chapter audio message: %w", err)
	}

	if err := ch.PublishWithContext(
		ctx,
		"",
		chapterAudioQueue,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
		},
	); err != nil {
		return fmt.Errorf("publish chapter audio message: %w", err)
	}

	return nil
}
