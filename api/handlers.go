package api

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"hotel.booking.natali/internal/domain"
	"hotel.booking.natali/internal/handlers"
)

// todo:
// сейчас createMovieHandler зависит от Repository напрямую
// а должен зависеть от MoviewService,
// в котором будет объявлена своя movieRepo с урезанным функционалом
func (app *Application) createMovieHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title       *string         `json:"title"`
		ReleaseDate *domain.Date    `json:"releaseDate"`
		Runtime     *domain.Runtime `json:"runtime"`
		Genres      *[]string       `json:"genres"`
		Language    *string         `json:"language"`
	}
	err := handlers.ReadJSON(w, r, &input)
	if err != nil {
		app.BadRequestResponse(w, r, &err)
		return
	}

	movie := &domain.Movie{
		Title:       input.Title,
		ReleaseDate: input.ReleaseDate,
		Runtime:     input.Runtime,
		Genres:      input.Genres,
		Language:    input.Language,
	}

	err = (*app.Repository).InsertMovie(r.Context(), movie)

	if err != nil {
		app.ServerErrorResponse(w, r, err)
		return
	}

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/v1/movies/%d", movie.ID))
	err = handlers.WriteJSON(w, http.StatusCreated, handlers.Envelope{"movie": movie},
		headers)
	if err != nil {
		app.ServerErrorResponse(w, r, err)
	}

	//%v the value in a default format. when printing structs, the plus flag adds fiels names
	// fmt.Fprintf(w, "%+v\n", movie)
}

func (app *Application) reserveBookingHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ShowtimeID string   `json:"showtimeId"`
		SeatsIDs   []string `json:"seatsIds"`
	}
	err := handlers.ReadJSON(w, r, &input)
	if err != nil {
		app.BadRequestResponse(w, r, &err)
		return
	}

	// need select for update
	//1. check if seats are available (what if second transaction buys this seats)
	//2. count price for seats and check if it hasnt changed
	//3. create booking with this price
	//4. mark seats as unavailable

	id, err := uuid.Parse(input.ShowtimeID)
	if err != nil {
		//start sendign 400 Bad Request
		app.ServerErrorResponse(w, r, err)
		return
	}

	customer_id, err := uuid.Parse("0380fcb0-9fb4-48ac-aa3b-3fc303f04331")
	if err != nil {
		//start sendign 400 Bad Request
		app.ServerErrorResponse(w, r, err)
		return
	}

	booking := &domain.Booking{
		ShowtimeID:    id,
		CustomerID:    customer_id,
		PriceInRubles: 123,
	}

	err = (*app.Repository).InsertBooking(r.Context(), booking)

	if err != nil {
		app.ServerErrorResponse(w, r, err)
		return
	}

	//todo: take real movie name by showtimeId
	err = app.Producer.Produce(app.Config.Booking.Topic,
		struct {
			ID        uuid.UUID `json:"id"`
			MovieName string    `json:"moviename"`
		}{
			ID:        booking.ID,
			MovieName: "Dune",
		})

	if err != nil {
		app.Logger.Error("Error while producing message for booking", slog.Any("error", err))
		return
	}

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/v1/bookings/%d", booking.ID))
	err = handlers.WriteJSON(w, http.StatusCreated, handlers.Envelope{"booking": booking},
		headers)
	if err != nil {
		app.ServerErrorResponse(w, r, err)
	}
}

func (app *Application) deleteMovieHandler(w http.ResponseWriter, r *http.Request) {
	successFlag, id := app.parseId(w, r)
	if !successFlag {
		return
	}

	movie, err := (*app.Repository).DeleteMovie(r.Context(), id)
	if err != nil {
		app.ServerErrorResponse(w, r, err)
	} else {
		err = handlers.WriteJSON(w, http.StatusOK, handlers.Envelope{"movie": movie}, nil)
		if err != nil {
			app.ServerErrorResponse(w, r, err)
		}
	}

}

func (app *Application) updateMovieHandler(w http.ResponseWriter, r *http.Request) {
	//todo: cut into separate funtion
	var input struct {
		Title       *string         `json:"title"`
		ReleaseDate *domain.Date    `json:"releaseDate"`
		Runtime     *domain.Runtime `json:"runtime"`
		Genres      *[]string       `json:"genres"`
		Language    *string         `json:"language"`
		Version     int32          `json:"version"`
	}
	err := handlers.ReadJSON(w, r, &input)
	if err != nil {
		app.BadRequestResponse(w, r, &err)
		return
	}

	successFlag, id := app.parseId(w, r)
	if !successFlag {
		return
	}

	movie := &domain.Movie{
		ID:          id,
		Title:       input.Title,
		ReleaseDate: input.ReleaseDate,
		Runtime:     input.Runtime,
		Genres:      input.Genres,
		Language:    input.Language,
		Version:     input.Version,
	}

	err = (*(app.Repository)).UpdateMovie(r.Context(), movie)

	if err != nil {
		app.ServerErrorResponse(w, r, err)
		return
	}

	err = handlers.WriteJSON(w, http.StatusCreated, handlers.Envelope{"movie": *movie}, nil)
	if err != nil {
		app.ServerErrorResponse(w, r, err)
	}

	//%v the value in a default format. when printing structs, the plus flag adds fiels names
	// fmt.Fprintf(w, "%+v\n", movie)
}

// if err != nil {
// 	switch {
// 	case errors.Is(err, repository.ErrRecordNotFound):
// 	app.notFoundResponse(w, r)
// 	default:
// 	app.ServerErrorResponse(w, r, err)
// 	}
// 	return
// 	}

func (app *Application) parseId(w http.ResponseWriter, r *http.Request) (bool, uuid.UUID) {
	strID := chi.URLParam(r, "id")
	id, err := uuid.Parse(strID)
	if err != nil {
		app.BadRequestResponse(w, r, nil)
		return false, uuid.Nil
	} else {
		return true, id
	}
}

func (app *Application) showMovieHandler(w http.ResponseWriter, r *http.Request) {
	//TODO: make uuid
	successFlag, id := app.parseId(w, r)
	if !successFlag {
		return
	}

	//todo: add filter by id
	movies, err := (*app.Repository).GetMovie(r.Context(), id)
	if err != nil {
		app.ServerErrorResponse(w, r, err)
	} else {
		err = handlers.WriteJSON(w, http.StatusOK, handlers.Envelope{"movie": movies}, nil)
		if err != nil {
			app.ServerErrorResponse(w, r, err)
		}
	}
}
