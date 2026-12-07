package consumer

import (
	"fmt"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

type KafkaConsumer struct {
	Consumer *kafka.Consumer
	MsgChannel chan<- string 
}

func (c *KafkaConsumer) ConsumeLoop(){
	defer c.Consumer.Close()
	//12 factor app
	//run := true for graceful shutdown
	//вечный loop
	for {
		msg, err := c.Consumer.ReadMessage(time.Second)
		if err == nil {
			payload := msg.Value
			fmt.Printf("Message on %s: %s\n", msg.TopicPartition, string(msg.Value))
			//process message
			c.MsgChannel <- string(payload)

		} else if !err.(kafka.Error).IsTimeout() {
			// The client will automatically try to recover from all errors.
			// Timeout is not considered an error because it is raised by
			// ReadMessage in absence of messages.
			fmt.Printf("Consumer error: %v (%v)\n", err, msg)
		}
	}
}