package notification

import (
	"encoding/json"
	// "fmt"
	"log/slog"
	"net/http"
	"os"
	"text/template"

	"hotel.booking.natali/internal/handlers"
)

// todo
func (app *NotificationApplication) SendNotificationKafkaHandler(kafka_msg string) {
	var data map[string]any
	err := json.Unmarshal([]byte(kafka_msg), &data)
	if err != nil {
		app.SystemLogger.Logger.Error(
			"Error recieved while unmashalling kafka message",
			slog.Any("error", err))
	}

	// fmt.Println(data)

	tmpl, err := template.New("bookingNotification").Parse("You successfully booked seats for {{.moviename}}. Your booking id is {{.id}}")
	if err != nil {
		app.SystemLogger.Logger.Error(
			"Error recieved while handling kafka message",
			slog.Any("error", err))
	}
	//todo: start sending to email
	err = tmpl.Execute(os.Stdout, data)
	if err != nil {
		app.SystemLogger.Logger.Error(
			"Error recieved while handling kafka message",
			slog.Any("error", err))
	}
}

func (app *NotificationApplication) sendNotificationHandler(w http.ResponseWriter,
	r *http.Request) {

	var input map[string]any
	err := handlers.ReadJSON(w, r, &input)
	if err != nil {
		app.BadRequestResponse(w, r, &err)
		return
	}

	tmpl, err := template.New("bookingNotification").Parse("You successfully booked seats for {{.moviename}}. Your booking id is {{.id}}")
	if err != nil {
		app.ServerErrorResponse(w, r, err)
	}
	//todo: start sending to email
	err = tmpl.Execute(os.Stdout, input)

	err = handlers.WriteJSON(w, http.StatusCreated,
		handlers.Envelope{"message": "Notification was successfully send"}, nil)
	if err != nil {
		app.ServerErrorResponse(w, r, err)
	}
}
