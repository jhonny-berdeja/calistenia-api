package calistenia

import (
	"net/http"

	"github.com/jhonny-berdeja/calistenia-api/internal/modules/calistenia/student"
	"github.com/jhonny-berdeja/calistenia-api/internal/modules/calistenia/teacher"
)

func Routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/teacher/", http.StripPrefix("/teacher", teacher.Routes()))
	mux.Handle("/student/", http.StripPrefix("/student", student.Routes()))
	return mux
}
