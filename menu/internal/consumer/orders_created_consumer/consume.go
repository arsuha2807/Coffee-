package orders_created_consumer

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"coffee/menu/internal/models"

	"github.com/segmentio/kafka-go"
)

func (c *OrdersCreatedConsumer) Consume(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{Brokers: []string{c.broker}, GroupID: "menu-statistics", Topic: c.topic, MinBytes: 1, MaxBytes: 1024 * 1024})
	defer r.Close()
	for ctx.Err() == nil {
		msg, err := r.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Print(err)
			time.Sleep(time.Second)
			continue
		}
		var event models.OrderCreated
		if err = json.Unmarshal(msg.Value, &event); err == nil {
			for ctx.Err() == nil {
				err = c.processor.Handle(ctx, event)
				if err == nil || errors.Is(err, models.ErrInvalid) {
					break
				}
				log.Print(err)
				time.Sleep(time.Second)
			}
		}
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			log.Printf("invalid event: %v", err)
		}
		for ctx.Err() == nil {
			if err = r.CommitMessages(ctx, msg); err == nil {
				break
			}
			log.Print(err)
			time.Sleep(time.Second)
		}
	}
}
