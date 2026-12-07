package postgres

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/tracelog"
	"hotel.booking.natali/api"
)

func NewPool(db_config api.DbConfig, logger *slog.Logger) (*pgxpool.Pool, error) {
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s", db_config.User, db_config.Password, db_config.Host, db_config.Dbname)
	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	poolConfig.MaxConns = int32(db_config.MaxOpenConns)
	// todo: parse
	// poolConfig.MaxConnIdleTime = db_config.MaxIdleTime
	poolConfig.ConnConfig.Tracer = &tracelog.TraceLog{
		Logger:   &loggerAdapter{logger: logger},
		LogLevel: tracelog.LogLevelTrace,
	}

	//todo: сделать так, чтобы при отмене запроса, запрос к БД тоже отменялся, прерывался 
	ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}

	return pool, nil
}

type loggerAdapter struct {
	logger *slog.Logger
}

// todo: start using context.Context to pass logs between goroutines
func (l *loggerAdapter) Log(ctx context.Context, level tracelog.LogLevel, msg string, data map[string]interface{}) {
	switch level {
	case tracelog.LogLevelTrace:
		l.logger.DebugContext(ctx, msg, slog.Any("data", data))
	case tracelog.LogLevelDebug:
		l.logger.DebugContext(ctx, msg, slog.Any("data", data))
	case tracelog.LogLevelInfo:
		l.logger.InfoContext(ctx, msg, slog.Any("data", data))
	case tracelog.LogLevelWarn:
		l.logger.WarnContext(ctx, msg, slog.Any("data", data))
	case tracelog.LogLevelError:
		l.logger.ErrorContext(ctx, msg, slog.Any("data", data))
	case tracelog.LogLevelNone:
		l.logger.ErrorContext(ctx, msg, slog.Any("data", data))
	}
}
