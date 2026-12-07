package domain

import (
	"github.com/google/uuid"
	// "github.com/go-json-experiment/json"
	// "github.com/go-json-experiment/json.ExperimentalSupportFormatTag"
)

type Movie struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Title       *string    `json:"title" db:"title"`
	ReleaseDate *Date      `json:"releaseDate" db:"release_date"`
	//moview int64 runtime in minutes
	//replace with time.Duration
	//Runtime time.Duration  `json:"runtime,omitempty" db:"runtime"`
	Runtime  *Runtime  `json:"runtime" db:"runtime"`
	Genres   *[]string `json:"genres" db:"genres"`
	Language *string   `json:"language" db:"language"`
	//for optimistic locking
	Version int32 `json:"version" db:"version"`
}

// type Booking struct {
// 	ID         uuid.UUID   `json:"id"`
// 	ShowtimeID uuid.UUID   `json:"showtime_id"`
// 	SeatsIDs  []uuid.UUID `json:"seats_ids"`
// }

// todo: start using https://github.com/Rhymond/go-money
type Booking struct {
	ID            uuid.UUID `json:"id" db:"id"`
	ShowtimeID    uuid.UUID `json:"showtime_id" db:"showtime_id"`
	CustomerID    uuid.UUID `json:"customer_id" db:"customer_id"`
	PriceInRubles int64     `json:"price" db:"price"`
}
