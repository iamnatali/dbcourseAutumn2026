package api

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"hotel.booking.natali/internal/handlers"
	// slogchi "github.com/samber/slog-chi"
)

func (app *Application) Routes() *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	//r.Use(middleware.Logger)
	// r.Use(slogchi.New(app.Logger))
	r.Get("/v1/healthcheck", (&handlers.HealthCheckApp{
		Env:          app.Config.Env,
		SystemLogger: app.SystemLogger,
	}).HealthcheckHandler)
	r.Post("/v1/movies", app.createMovieHandler)
	r.Get("/v1/movies/{id}", app.showMovieHandler)
	r.Put("/v1/movies/{id}", app.updateMovieHandler)
	r.Delete("/v1/movies/{id}", app.deleteMovieHandler)
	r.Post("/v1/bookings/reserve", app.reserveBookingHandler)
	r.NotFound(app.NotFoundResponse)
	r.MethodNotAllowed(app.MethodNotAllowedResponse)
	return r
}
