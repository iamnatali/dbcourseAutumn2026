package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/spf13/viper"

	"hotel.booking.natali/api"
	"hotel.booking.natali/internal/handlers"
	"hotel.booking.natali/internal/messaging/consumer"
	"hotel.booking.natali/notification"
	"hotel.booking.natali/pkg/kafka"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	var cfg notification.NotificationConfig

	viper.SetConfigName("config")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./cmd/api")

	read_err := viper.ReadInConfig()
	if read_err != nil {
		logger.Error("Unable read config", slog.Any("error", read_err))
	}

	cfg_err := viper.Unmarshal(&cfg)
	if cfg_err != nil {
		logger.Error("Unable to decode into struct", slog.Any("error", cfg_err))
	}

	app := &notification.NotificationApplication{
		Config:       cfg,
		SystemLogger: &handlers.SystemLogger{Logger: logger},
	}

	r := app.Routes()
	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:           r,
		IdleTimeout:       time.Minute,
		ReadTimeout:       10 * time.Second, //todo: move read timeout behavior to handlers
		ReadHeaderTimeout: time.Second,
		WriteTimeout:      30 * time.Second,
	}

	logger.Info("Starting %s http server on %s", cfg.Env, server.Addr)

	confluent_consumer, err := kafka.NewConfluentConsumer(
		api.ConsumerConfig(cfg.Consumer),
	)
	if err != nil {
		logger.Error("Consumer creation error", slog.Any("error", err))
	}
	msg_chan := make(chan string, 64)

	consumer := consumer.KafkaConsumer{
		Consumer: confluent_consumer,
		MsgChannel: msg_chan,
	}

	go consumer.ConsumeLoop()
	
	go func() {
		for msg := range msg_chan {
			go app.SendNotificationKafkaHandler(msg)		
		} 
	}()

	err = server.ListenAndServe()
	if err != nil {
		logger.Error("Http server error", slog.Any("error", err))
	}
}
