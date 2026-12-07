package kafka

import (
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"hotel.booking.natali/api"
)

//todo: add logging
//returns consumer, or init error
func NewConfluentConsumer(cfg api.ConsumerConfig) (*kafka.Consumer, error){
	c, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers": cfg.Host,
		"group.id":          cfg.GroupId,
		"auto.offset.reset": cfg.OffsetReset, //earliest
	})

	if err != nil {
		return nil, err
	}

	//"^aRegex.*[Tt]opic"	
	err = c.SubscribeTopics([]string{cfg.Topic}, nil)

	if err != nil {
		return nil, err
	}
	return c, err
}