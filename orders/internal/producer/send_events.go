package producer

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/segmentio/kafka-go"
)

func (p *KafkaProducer) SendEvent(ctx context.Context, topic string, eventID string, event interface{}) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("ошибка сериализации события: %w", err)
	}
	err = p.writer.WriteMessages(ctx, kafka.Message{Topic: topic, Key: []byte(eventID), Value: data})
	if err != nil {
		return fmt.Errorf("ошибка отправки события в kafka: %w", err)
	}

	return nil
}
