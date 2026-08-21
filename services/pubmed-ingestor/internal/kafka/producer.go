package kafka

import (
	"context"
	"data_ingestion_service/internal/model"
	"encoding/json"
	"time"

	"github.com/segmentio/kafka-go"
)

type Producer struct {
	rawWriter *kafka.Writer
	dlqWriter *kafka.Writer
}

func NewProducer(brokers []string, rawTopic, dlqTopic string) *Producer {
	return &Producer{
		rawWriter: &kafka.Writer{
			Addr:                   kafka.TCP(brokers...),
			Topic:                  rawTopic,
			Balancer:               &kafka.Hash{},
			BatchTimeout:           50 * time.Millisecond,
			RequiredAcks:           kafka.RequireOne,
			AllowAutoTopicCreation: true,
		},
		dlqWriter: &kafka.Writer{
			Addr:                   kafka.TCP(brokers...),
			Topic:                  dlqTopic,
			Balancer:               &kafka.LeastBytes{},
			BatchTimeout:           50 * time.Millisecond,
			AllowAutoTopicCreation: true,
		},
	}
}

func (p *Producer) ProduceRaw(ctx context.Context, article model.Article) error {
	payload, err := json.Marshal(article)
	if err != nil {
		return err
	}

	return p.rawWriter.WriteMessages(ctx, kafka.Message{
		Key:   []byte(payload),
		Value: payload,
		Time:  time.Now(),
	})
}

func (p *Producer) ProduceDlq(ctx context.Context, rawData any, reason error) error {
	dlqMsg := model.DLQMessage{
		RawData:   rawData,
		Error:     reason.Error(),
		Attempts:  1,
		Timestamp: time.Now().UTC(),
	}

	payload, err := json.Marshal(dlqMsg)
	if err != nil {
		return err
	}
	return p.dlqWriter.WriteMessages(ctx, kafka.Message{
		Value: payload,
		Time:  time.Now(),
	})
}

func (p *Producer) Close() error {
	if err := p.rawWriter.Close(); err != nil {
		return err
	}
	return p.dlqWriter.Close()
}
