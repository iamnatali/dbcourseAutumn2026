package repository

import (
	"context"
	"errors"
	"log/slog"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"hotel.booking.natali/internal/domain"
	"hotel.booking.natali/internal/repository/queries"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrRecordNotFound = errors.New("record not found")
)

type repo struct {
	*queries.Queries
	pool   *pgxpool.Pool
	logger *slog.Logger
}

type gormrepo struct {
	*queries.GormQueries
	db     *gorm.DB
	logger *slog.Logger
}

func NewRepository(pgxPool *pgxpool.Pool, logger *slog.Logger) Repository {
	return &repo{
		Queries: queries.New(pgxPool, logger),
		pool:    pgxPool,
		logger:  logger,
	}
}

func NewGormRepository(db *gorm.DB, logger *slog.Logger) Repository {
	return &gormrepo{
		GormQueries: queries.NewGorm(db, logger),
		db:      db,
		logger:  logger,
	}
}

type Repository interface {
	DeleteMovie(ctx context.Context, id uuid.UUID) (*domain.Movie, error)
	UpdateMovie(ctx context.Context, movie *domain.Movie) error
	GetMovie(ctx context.Context, id uuid.UUID) (domain.Movie, error)
	SearchMovies(context.Context) ([]domain.Movie, error)
	InsertMovie(ctx context.Context, movie *domain.Movie) error
	InsertBooking(ctx context.Context, movie *domain.Booking) error
}
