package queries

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"hotel.booking.natali/internal/domain"
)

// nice to have: modified_at
const searchMoviesQuery = `SELECT * FROM movies;`
const getMovieQuery = `SELECT * FROM movies WHERE id = $1;`
const insertMoviesQuery = `INSERT INTO movies (title, release_date, runtime, genres, language) 
VALUES ($1, $2, $3, $4, $5) RETURNING id, version;`
const insertBookingQuery = `INSERT INTO reservations (showtime_id, customer_id, price) 
VALUES ($1, $2, $3) RETURNING id;`

// todo: need to increment version atomically with update for optimistic concurrency control
// for now it will always be 1

// 1)
// const updateMovie = `UPDATE movies
// SET (title, release_date, runtime, genres, language) = ($1, $2, $3, $4, $5)
// WHERE id = $6;`
// 2)
// const updateMovie = `UPDATE movies
// SET (title, release_date, runtime, genres, language, version) = ($1, $2, $3, $4, $5, version+1)
// WHERE id = $6 AND version = $7 RETURNING *;`
//3
//cool for partial update but bad for performance
const updateMovie = `UPDATE movies
SET (title, release_date, runtime, genres, language, version) = (
COALESCE($1, title), COALESCE($2, release_date), COALESCE($3, runtime), COALESCE($4, genres), 
COALESCE($5, language), version+1)
WHERE id = $6 AND version = $7 RETURNING *;`
const deleteMovie = `DELETE FROM movies WHERE id = $1 RETURNING *;`

type DbMovie struct {
	ID          uuid.UUID       `db:"id"`
	Title       string          `db:"title"`
	ReleaseDate pgtype.Date     `db:"release_date"`
	Runtime     pgtype.Interval `db:"runtime"`
	Genres      []string        `db:"genres"`
	Language    string          `db:"language"`
	Version     int32           `db:"version"`
}

func (q *Queries) DeleteMovie(ctx context.Context, id uuid.UUID) (*domain.Movie, error) {
	// need to use QueryRowS to check if there was no movie, or there was an error???
	rows, err := q.pool.Query(ctx, deleteMovie, id)
	dbMovie, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DbMovie])
	if err != nil {
		q.logger.Error("Database query error happenned during movie deletion",
			slog.Any("error", err))
		return nil, err
	}

	release_date := domain.Date(dbMovie.ReleaseDate.Time)
	runtime := domain.Runtime((time.Duration(dbMovie.Runtime.Microseconds) * time.Microsecond).Minutes())
	deleted_movie := domain.Movie{
		ID:          dbMovie.ID,
		Title:       &dbMovie.Title,
		ReleaseDate: &release_date,
		Runtime:     &runtime,
		Genres:      &dbMovie.Genres,
		Language:    &dbMovie.Language,
		Version:     dbMovie.Version,
	}
	q.logger.Info("Movie was successfully deleted", slog.Any("deleted_movie", deleted_movie))
	return &deleted_movie, nil
}

// nice to have: add genres
// todo: generalize error handling

// optimistic version control
func (q *Queries) UpdateMovie(ctx context.Context, movie *domain.Movie) error {
	pgDate := pgtype.Date{
		Time:  time.Time(time.Now()),
		Valid: true,
	}
	args := []interface{}{movie.Title, pgDate, fmt.Sprintf("%d minutes", *movie.Runtime),
		pgtype.FlatArray[string](*movie.Genres), movie.Language, movie.ID, movie.Version}

	rows, err := q.pool.Query(ctx, updateMovie, args...)
	if err != nil {
		q.logger.Error("Database query error happenned during movie update", slog.Any("error", err))
		return err
	}

	dbMovie, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[DbMovie])
	if err != nil {
		q.logger.Error("Database query error happenned during movie update",
			slog.Any("error", err), slog.Any("update_movie", movie))
		return err
	}

	// q.logger.Info("dbMovie", dbMovie)

	// release_date := domain.Date(dbMovie.ReleaseDate.Time)
	// runtime := domain.Runtime((time.Duration(dbMovie.Runtime.Microseconds) * time.Microsecond).Minutes())
	// movie = &domain.Movie{
	// 	ID:          dbMovie.ID,
	// 	Title:       &dbMovie.Title,
	// 	ReleaseDate: &release_date,
	// 	Runtime:     &runtime,
	// 	Genres:      &dbMovie.Genres,
	// 	Language:    &dbMovie.Language,
	// 	Version:     dbMovie.Version,
	// }
	movie.Language = &dbMovie.Language

	// commandTag, err := q.pool.Exec(ctx, updateMovie, args...)
	// if err != nil {
	// 	q.logger.Error("Database query error happenned during movie update",
	// 		slog.Any("error", err), slog.Any("update_movie", movie))
	// 	return err
	// }

	// if commandTag.RowsAffected() == 0 {
	// 	q.logger.Error("Database query error happenned during movie update: no rows affected", slog.Any("movie", movie))
	// 	//todo: return error
	// } else {
	// 	q.logger.Info("Movie was successfully updated", slog.Any("movie", movie))
	// }

	return nil
}

func (q *Queries) InsertMovie(ctx context.Context, movie *domain.Movie) error {
	pgDate := pgtype.Date{
		Time:  time.Time(*movie.ReleaseDate),
		Valid: true,
	}
	args := []interface{}{movie.Title, pgDate, fmt.Sprintf("%d minutes", movie.Runtime),
		pgtype.FlatArray[string](*movie.Genres), movie.Language}

	row := q.pool.QueryRow(ctx, insertMoviesQuery, args...)
	err := row.Scan(&movie.ID, &movie.Version)

	if err != nil {
		q.logger.Error("Database query error happenned during movie insert", slog.Any("error", err))
		return err
	}

	q.logger.Info("Movie was successfully inserted")
	return nil
}

func (q *Queries) InsertBooking(ctx context.Context, booking *domain.Booking) error {
	q.logger.Info("Try to insert booking")
	args := []interface{}{
		booking.ShowtimeID,
		booking.CustomerID,
		booking.PriceInRubles,
	}

	row := q.pool.QueryRow(ctx, insertBookingQuery, args...)
	err := row.Scan(&booking.ID)

	if err != nil {
		q.logger.Error("Database query error happenned during booking insert", slog.Any("error", err))
		return err
	}

	q.logger.Info("Booking was successfully inserted")
	return nil
}

const selectError = "Database query error happenned during movies select"

func (q *Queries) GetMovie(ctx context.Context, id uuid.UUID) (domain.Movie, error) {
	rows, err := q.pool.Query(ctx, getMovieQuery, id)
	var movie domain.Movie
	if err != nil {
		q.logger.Error("Database query error happenned during movie get", slog.Any("error", err))
		return movie, err
	}

	dbMovie, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[DbMovie])

	if err != nil {
		q.logger.Error("Database query error happenned during movie get", slog.Any("error", err))
		return movie, err
	}

	release_date := domain.Date(dbMovie.ReleaseDate.Time)
	runtime := domain.Runtime((time.Duration(dbMovie.Runtime.Microseconds) * time.Microsecond).Minutes())
	return domain.Movie{
		ID:          dbMovie.ID,
		Title:       &dbMovie.Title,
		ReleaseDate: &release_date,
		Runtime:     &runtime,
		Genres:      &dbMovie.Genres,
		Language:    &dbMovie.Language,
		Version:     dbMovie.Version,
	}, nil
}

func (q *Queries) SearchMovies(ctx context.Context) ([]domain.Movie, error) {
	rows, err := q.pool.Query(ctx, searchMoviesQuery)
	if err != nil {
		q.logger.Error(selectError, slog.Any("error", err))
		return nil, err
	}

	//todo: use rows CollectRows
	//numbers, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Movie])
	//if err != nil {
	//return err
	//}

	defer rows.Close()

	var candles []domain.Movie
	for rows.Next() {
		var c domain.Movie
		var runtimeInt int32
		err = rows.Scan(&c.ID, &c.Title, &c.ReleaseDate, &runtimeInt, &c.Genres, &c.Language, &c.Version)
		runtime := domain.Runtime(runtimeInt)
		c.Runtime = &runtime
		if err != nil {
			return nil, err
		}
		candles = append(candles, c)
	}
	if err = rows.Err(); err != nil {
		q.logger.Error(selectError, slog.Any("error", err))
		return nil, err
	}

	return candles, nil
}
