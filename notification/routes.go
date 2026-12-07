package notification

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"hotel.booking.natali/internal/handlers"
	// slogchi "github.com/samber/slog-chi"
)

func (app *NotificationApplication) Routes() *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	//r.Use(middleware.Logger)
	// r.Use(slogchi.New(app.Logger))
	r.Get("/v1/healthcheck", (&handlers.HealthCheckApp{
		Env:          app.Config.Env,
		SystemLogger: app.SystemLogger,
	}).HealthcheckHandler)
	r.Post("/v1/notifications/send", app.sendNotificationHandler)
	// r.Post("/v1/templates", app.insertTemplateHandler)
	r.NotFound(app.NotFoundResponse)
	r.MethodNotAllowed(app.MethodNotAllowedResponse)
	return r
}
