package api

import (
	"log/slog"
	"time"

	"hotel.booking.natali/internal/messaging/producer"
	"hotel.booking.natali/internal/repository"
	"hotel.booking.natali/internal/handlers"
)


// one producer for all is better
// batching, less tcp connections
// BUT use separate per topic for failure isolation if needed
type ProducerConfig struct {
	Host string
}

type BookingConfig struct {
	Topic string
}

// type MovieConfig struct {
// 	Topic string
// }

type DbConfig struct {
	Client       string
	Host         string
	Port         string
	Dbname       string
	User         string
	Password     string
	MaxOpenConns int           `mapstructure:"maxOpenConns"`
	MaxIdleTime  time.Duration `mapstructure:"maxIdleTime"`
}

type ServerConfig struct {
	Port int
}

type Config struct {
	Env      string
	Server   ServerConfig
	Db       DbConfig
	Producer ProducerConfig
	Booking  BookingConfig
}


type Application struct {
	*handlers.SystemLogger
	Config     Config
	Repository *repository.Repository
	Producer   *producer.KafkaProducer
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
	Config Config
	Logger *slog.Logger
}
