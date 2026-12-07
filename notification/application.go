package notification

import (
	"hotel.booking.natali/internal/handlers"
	"hotel.booking.natali/internal/messaging/consumer"
)


type ServerConfig struct {
	Port int
}

type ConsumerConfig struct {
	Host        string
	GroupId     string `mapstructure:"groupId"`
	OffsetReset string `mapstructure:"offsetReset"`
	Topic       string
}

type NotificationConfig struct {
	Env      string
	Server   ServerConfig
	Consumer ConsumerConfig
}

type NotificationApplication struct {
	*handlers.SystemLogger
	Config NotificationConfig
	Consumer *consumer.KafkaConsumer
}
