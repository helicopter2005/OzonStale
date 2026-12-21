package producer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"dispatch/internal/models"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

func (p *Producer) Publish(ctx context.Context, orderID uuid.UUID, event *models.Event) error {
	if event == nil {
		return fmt.Errorf("отсутствует событие для отправки")
	}

	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("ошибка сериализации события Kafka: %w", err)
	}

	message := kafka.Message{
		Key:   []byte(orderID.String()),
		Value: data,
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := p.writer.WriteMessages(ctx, message); err != nil {
		return fmt.Errorf("отправка события %s в Kafka: %w", event.EventID, err)
	}

	return nil
}
