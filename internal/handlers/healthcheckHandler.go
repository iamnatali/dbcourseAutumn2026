package handlers

import (
	"net/http"
)

type HealthCheckApp struct {
	Env string
	*SystemLogger
}

func (app *HealthCheckApp) HealthcheckHandler(w http.ResponseWriter, r *http.Request) {
	version := "1.0.0"
	data := Envelope{
		"status": "available",
		"system_info": map[string]string{
			"environment": app.Env,
			"version":     version,
		},
	}

	err := WriteJSON(w, 200, data, nil)
	if err != nil {
		app.ServerErrorResponse(w, r, err)
	}
}
