package kafka

import (
	"fmt"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"hotel.booking.natali/api"
)

// todo: add logging
func NewConfluentProducer(cfg api.ProducerConfig) (*kafka.Producer, error) {

	p, err := kafka.NewProducer(&kafka.ConfigMap{
		"bootstrap.servers": cfg.Host,
		//can retry queries, but no duplicates send to broker
		//enabled by default
		"enable.idempotence": "true",
	})
	if err != nil {
		return nil, err
	}


	// Delivery report handler for produced messages
	go func() {
		for e := range p.Events() {
			switch ev := e.(type) {
			case *kafka.Message:
				if ev.TopicPartition.Error != nil {
					fmt.Printf("Delivery failed: %v\n", ev.TopicPartition)
				} else {
					fmt.Printf("Delivered message to %v\n", ev.TopicPartition)
				}
			}
		}
	}()

	return p, nil
}
