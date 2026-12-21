package consumer

import (
	"context"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

type processor interface {
	Handle(ctx context.Context, key, value []byte) error
}
type Consumer struct {
	reader    *kafka.Reader
	processor processor
}

func NewConsumer(address, topic string, p processor) *Consumer {
	return &Consumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers: []string{address}, Topic: topic, GroupID: "order",
			StartOffset: kafka.FirstOffset, CommitInterval: 0,
		}),
		processor: p,
	}
}

// До успешной обработки и фиксации offset не читаем следующее сообщение.
func (c *Consumer) Consume(ctx context.Context) {
	defer c.reader.Close()
	for ctx.Err() == nil {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("чтение Kafka: %v", err)
			if !waitRetry(ctx) {
				return
			}
			continue
		}
		for {
			err = c.processor.Handle(ctx, msg.Key, msg.Value)
			if err == nil {
				err = c.reader.CommitMessages(ctx, msg)
			}
			if err == nil {

				break
			}
			if ctx.Err() != nil {
				return
			}
			log.Printf("повтор %s partition=%d offset=%d: %v", msg.Topic, msg.Partition, msg.Offset, err)
			if !waitRetry(ctx) {
				return
			}
		}
	}
}

func waitRetry(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(2 * time.Second):
		return true
	}
}
