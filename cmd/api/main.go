package main 

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/spf13/viper"

	"hotel.booking.natali/internal/handlers"
	"hotel.booking.natali/api"
	"hotel.booking.natali/internal/messaging/producer"
	"hotel.booking.natali/internal/repository"
	"hotel.booking.natali/pkg/kafka"
	"hotel.booking.natali/pkg/postgres"
)

func checkPoolCreationError(err error, logger *slog.Logger) {
	if err != nil {
		logger.Error("Postgres pool creation error",
			slog.Any("error", err))
	}
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	var cfg api.Config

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

	var repo repository.Repository
	switch cfg.Db.Client {
	case "pgx":
		pg_pool, pool_creation_error := postgres.NewPool(cfg.Db, logger)
		checkPoolCreationError(pool_creation_error, logger)
		defer pg_pool.Close()
		repo = repository.NewRepository(pg_pool, logger)
	case "gorm":
		db, pool_creation_error := postgres.NewGormPool(cfg.Db, logger)
		checkPoolCreationError(pool_creation_error, logger)
		repo = repository.NewGormRepository(db, logger)
	default:
		logger.Error(fmt.Sprintf("Configuration db.client type has unexpected value %s", cfg.Db.Client))
	}

	confluent_producer, err := kafka.NewConfluentProducer(cfg.Producer)
	if err != nil {
		logger.Error("Producer initialization error", slog.Any("error", err))
	}
	
	defer confluent_producer.Close()

	app := &api.Application{
		Config:       cfg,
		SystemLogger: &handlers.SystemLogger{logger},
		Repository:   &repo,
		Producer: &producer.KafkaProducer{
			Producer: confluent_producer,
			Logger:   logger,
		},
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

	logger.Info(fmt.Sprintf("Starting %s http server on %s", cfg.Env, server.Addr))

	err = server.ListenAndServe()
	if err != nil {
		logger.Error("Http server error", slog.Any("error", err))
	}
}
