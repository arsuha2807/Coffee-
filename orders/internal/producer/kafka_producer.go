package producer

import (
	"time"

	"github.com/segmentio/kafka-go"
)

type KafkaProducer struct{ writer *kafka.Writer }

func NewKafkaProducer(addr string) *KafkaProducer {
	return &KafkaProducer{writer: &kafka.Writer{Addr: kafka.TCP(addr), RequiredAcks: kafka.RequireAll, WriteTimeout: 5 * time.Second, BatchTimeout: 100 * time.Millisecond, MaxAttempts: 1}}
}

func (p *KafkaProducer) Close() error { return p.writer.Close() }
