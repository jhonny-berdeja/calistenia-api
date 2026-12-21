package student

import "net/http"

func Routes() http.Handler {
	h := NewHandler(NewService())

	mux := http.NewServeMux()
	mux.HandleFunc("GET /routines", h.GetRoutines)
	return RequireStudent(mux)
}
