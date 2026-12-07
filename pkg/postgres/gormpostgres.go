package postgres

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"hotel.booking.natali/api"
)

func NewGormPool(db_config api.DbConfig, logger *slog.Logger) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		db_config.Host, db_config.User, db_config.Password, db_config.Dbname, db_config.Port)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: &loggerAdapterGorm{logger: logger},
	})
	return db, err
}

type loggerAdapterGorm struct {
	logger *slog.Logger
}

// todo: take into account log level
func (l loggerAdapterGorm) LogMode(logger.LogLevel) logger.Interface {
	return l
}
func (l loggerAdapterGorm) Info(ctx context.Context, msg string, data ...interface{}) {
	l.logger.InfoContext(ctx, msg, slog.Any("data", data))
}
func (l loggerAdapterGorm) Warn(ctx context.Context, msg string, data ...interface{}) {
	l.logger.InfoContext(ctx, msg, slog.Any("data", data))
}
func (l loggerAdapterGorm) Error(ctx context.Context, msg string, data ...interface{}) {
	l.logger.InfoContext(ctx, msg, slog.Any("data", data))
}
func (l loggerAdapterGorm) Trace(ctx context.Context, begin time.Time,
	fc func() (sql string, rowsAffected int64), err error) {
	elapsed := time.Since(begin)
	sql, rows := fc()
	l.logger.InfoContext(ctx, "gorm query executed",
		slog.Any("elapsed", elapsed), slog.Any("sqlquery", sql), slog.Any("rows", rows))
}
