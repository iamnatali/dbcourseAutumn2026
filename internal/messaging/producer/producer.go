package producer

import (
	"encoding/json"
	"log/slog"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

type KafkaProducer struct {
	Producer *kafka.Producer
	Logger   *slog.Logger
}

//todo: delete
type User struct {
	Name           string `json:"name"`
	FavoriteNumber int    `json:"favorite_number"`
}

func (p *KafkaProducer) Produce(topic string, value interface{}) error {
	// Produce a message to the topic (asynchronously)
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}

	err = p.Producer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{Topic: &topic, Partition: kafka.PartitionAny},
		Value:          payload,
	}, nil)

	return err
}