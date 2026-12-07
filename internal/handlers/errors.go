package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
)

func (logger *SystemLogger) LogError(err error) {
	logger.Error("Application error happenned", slog.Any("error", err))
}

// NOTE: it is okay to make separate structure for error response,
// but I decided not to :)
func (logger *SystemLogger) ErrorResponse(w http.ResponseWriter, r *http.Request,
	status int, message interface{}) {
	env := Envelope{"error": message}
	err := WriteJSON(w, status, env, nil)
	if err != nil {
		logger.LogError(err)
		w.WriteHeader(500)
	}
}

func (logger *SystemLogger) ServerErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	logger.LogError(err)
	message := "The server encountered a problem and could not process your request"
	logger.ErrorResponse(w, r, http.StatusInternalServerError, message)
}

func (logger *SystemLogger) NotFoundResponse(w http.ResponseWriter, r *http.Request) {
	message := "The requested resource could not be found"
	logger.ErrorResponse(w, r, http.StatusNotFound, message)
}

func (logger *SystemLogger) MethodNotAllowedResponse(w http.ResponseWriter, r *http.Request) {
	message := fmt.Sprintf("The %s method is not supported for this resource", r.Method)
	logger.ErrorResponse(w, r, http.StatusMethodNotAllowed, message)
}

func (logger *SystemLogger) BadRequestResponse(w http.ResponseWriter, r *http.Request, err *error) {
	if err == nil {
		logger.ErrorResponse(w, r, http.StatusBadRequest, "Bad request was recieved")
	} else {
		logger.ErrorResponse(w, r, http.StatusBadRequest, (*err).Error())
	}
}
