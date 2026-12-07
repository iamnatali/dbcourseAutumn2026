package queries

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/lib/pq"
	"gorm.io/gorm/clause"

	// "gorm.io/gorm"
	"hotel.booking.natali/internal/domain"
)

type DbMovieGorm struct {
	// gorm.Model
	ID          uuid.UUID       `gorm:"primary_key;type:uuid;default:gen_random_uuid()"`
	Title       string          `gorm:"type:text"`
	ReleaseDate pgtype.Date     `gorm:"type:date"`
	Runtime     pgtype.Interval `gorm:"type:interval"`
	Genres      pq.StringArray  `gorm:"type:text[]"`
	Language    string          `gorm:"type:text"`
	Version     int32           `gorm:"type:integer"`
}

func (dbMovie DbMovieGorm) toModel() domain.Movie {
	release_date := domain.Date(dbMovie.ReleaseDate.Time)	
	runtime := domain.Runtime((time.Duration(dbMovie.Runtime.Microseconds) * time.Microsecond).Minutes())
	genres := ([]string)(dbMovie.Genres)
	return domain.Movie{
		ID:          dbMovie.ID,
		Title:       &dbMovie.Title,
		ReleaseDate: &release_date,
		Runtime:     &runtime,
		Genres:      &genres,
		Language:    &dbMovie.Language,
		Version:     dbMovie.Version,
	}
}

func (dbMovie *DbMovieGorm) toDbModel(movie domain.Movie) {
	*dbMovie = DbMovieGorm{
		Title:       *movie.Title,
		ReleaseDate: pgtype.Date{Time: time.Time(*movie.ReleaseDate), InfinityModifier: pgtype.Finite, Valid: true},
		Runtime:     pgtype.Interval{Microseconds: (time.Duration(int32(*movie.Runtime)) * time.Minute).Microseconds(), Valid: true},
		Genres:      *movie.Genres,
		Language:    *movie.Language,
		Version:     movie.Version,
	}
}

func (dbMovie DbMovieGorm) TableName() string {
	return "movies"
}

const deleteMovieGorm = `DELETE FROM movies WHERE id = $1 RETURNING *;`

func (q *GormQueries) DeleteMovie(ctx context.Context, id uuid.UUID) (*domain.Movie, error) {
	// rows, err := q.pool.Query(ctx, deleteMovie, id)
	// dbMovie, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DbMovie])
	// if err != nil {
	// 	q.logger.Error("Database query error happenned during movie deletion",
	// 		slog.Any("error", err))
	// 	return nil, err
	// }

	// deleted_movie := domain.Movie{
	// 	ID:          dbMovie.ID,
	// 	Title:       dbMovie.Title,
	// 	ReleaseDate: domain.Date(dbMovie.ReleaseDate.Time),
	// 	Runtime:     domain.Runtime((time.Duration(dbMovie.Runtime.Microseconds) * time.Microsecond).Minutes()),
	// 	Genres:      dbMovie.Genres,
	// 	Language:    dbMovie.Language,
	// 	Version:     dbMovie.Version,
	// }
	// q.logger.Info("Movie was successfully deleted", slog.Any("deleted_movie", deleted_movie))
	// return &deleted_movie, nil

	return nil, nil
}

func (q *GormQueries) UpdateMovie(ctx context.Context, movie *domain.Movie) error {
	var dbMovie DbMovieGorm
	dbMovie.toDbModel(*movie)

	var updatedDbMovie DbMovieGorm
	result := q.db.Model(&updatedDbMovie).Table("movies").Where("id = ?", movie.ID).Clauses(clause.Returning{}).Updates(&dbMovie)

	if result.Error != nil {
		q.logger.Error("Database query error happenned during movie update", slog.Any("error", result.Error))
		return result.Error
	} else if result.RowsAffected == 0 {
		errorMessage := "Database query error happenned during movie update: no rows updated"
		q.logger.Error(errorMessage)
		return errors.New(errorMessage)
	} else {
		*movie = updatedDbMovie.toModel()
		q.logger.Info("Movie updated successfully", slog.Any("movie", updatedDbMovie))
	}

	return nil
}

func (q *GormQueries) InsertMovie(ctx context.Context, movie *domain.Movie) error {
	var dbMovie DbMovieGorm
	dbMovie.toDbModel(*movie)
	result := q.db.Table("movies").Select("Title", "ReleaseDate", "Runtime", "Genres", "Language").Clauses(clause.Returning{}).Create(&dbMovie)

	if result.Error != nil {
		q.logger.Error("Database query error happenned during movie insert", slog.Any("error", result.Error))
		return result.Error
	}

	*movie = dbMovie.toModel()

	q.logger.Info("Movie inserted successfully", slog.Any("movie", movie))

	return nil
}


func (q *GormQueries) InsertBooking(ctx context.Context, movie *domain.Booking) error{
	return nil
}

func (q *GormQueries) GetMovie(ctx context.Context, id uuid.UUID) (domain.Movie, error) {
	var dbMovie DbMovieGorm
	result := q.db.Table("movies").First(&dbMovie, "id = ?", id)

	var movie domain.Movie
	if result.Error != nil {
		q.logger.Error("Database query error happenned during movie insert", slog.Any("error", result.Error))
		return movie, result.Error
	}
	return dbMovie.toModel(), nil
}

func (q *GormQueries) SearchMovies(ctx context.Context) ([]domain.Movie, error) {
	return nil, nil
}
