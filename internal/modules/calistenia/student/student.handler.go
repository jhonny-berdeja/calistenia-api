package student

import (
	"encoding/json"
	"net/http"
)

// service is declared on the consumer side so the handler depends
// on an abstraction and not on the concrete Service.
type service interface {
	GetRoutines() string
}

type Handler struct {
	svc service
}

func NewHandler(svc service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetRoutines(w http.ResponseWriter, r *http.Request) {
	writeMessage(w, h.svc.GetRoutines())
}

func writeMessage(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(MessageResponse{Message: msg})
}
