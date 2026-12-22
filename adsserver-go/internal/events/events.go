package events

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
)

type Producer interface {
	Publish(ctx context.Context, topic string, payload interface{}) error
}

type KafkaProducer struct {
	writer *kafka.Writer
}

func NewKafkaProducer(brokers []string) *KafkaProducer {
	return &KafkaProducer{
		writer: &kafka.Writer{
			Addr:     kafka.TCP(brokers...),
			Balancer: &kafka.LeastBytes{},
		},
	}
}

func (p *KafkaProducer) Publish(ctx context.Context, topic string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	return p.writer.WriteMessages(ctx, kafka.Message{
		Topic: topic,
		Value: data,
	})
}

func (p *KafkaProducer) Close() error {
	return p.writer.Close()
}

type RedisProducer struct {
	client *redis.Client
}

func NewRedisProducer(client *redis.Client) *RedisProducer {
	return &RedisProducer{client: client}
}

func (p *RedisProducer) Publish(ctx context.Context, topic string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return p.client.RPush(ctx, topic, data).Err()
}

// MemoryProducer is a fallback for tests
type MemoryProducer struct {
	Events map[string][]interface{}
}

func NewMemoryProducer() *MemoryProducer {
	return &MemoryProducer{
		Events: make(map[string][]interface{}),
	}
}

func (p *MemoryProducer) Publish(ctx context.Context, topic string, payload interface{}) error {
	p.Events[topic] = append(p.Events[topic], payload)
	return nil
}
