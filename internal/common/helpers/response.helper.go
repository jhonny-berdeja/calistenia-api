package response

import (
	"encoding/json"
	"net/http"
)

// Response is the envelope every endpoint of the API answers with.
// Data is omitted from the JSON when it is nil, which is always the case for errors.
type Response struct {
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// JSON writes a successful answer: a message and the data of the endpoint.
func JSON(w http.ResponseWriter, status int, message string, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(Response{Message: message, Data: data})
}

// Error writes a failed answer: only the message, never data.
func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, message, nil)
}
