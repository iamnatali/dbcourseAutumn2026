package queries

import (
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

type Queries struct {
	pool *pgxpool.Pool
	logger *slog.Logger
}

func New(pgxPool *pgxpool.Pool, logger *slog.Logger) *Queries {
	return &Queries{pool: pgxPool, logger: logger}
}

type GormQueries struct {
	db *gorm.DB
	logger *slog.Logger
}

func NewGorm(db *gorm.DB, logger *slog.Logger) *GormQueries {
	return &GormQueries{db: db, logger: logger}
}
