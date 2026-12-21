package teacher

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/auth/roles"
	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/auth/users"
	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/calistenia/exercises"
	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/calistenia/routines"
	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/calistenia/routines_exercises"
	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/calistenia/users_routines"
	"github.com/jhonny-berdeja/calistenia-api/internal/modules/auth"
)

func Routes(pool *pgxpool.Pool, jwtSecret string) http.Handler {
	service := NewService(
		exercises.NewRepository(pool),
		routines.NewRepository(pool),
		routines_exercises.NewRepository(pool),
		users_routines.NewRepository(pool),
		users.NewRepository(pool),
		roles.NewRepository(pool),
	)
	h := NewHandler(service)

	mux := http.NewServeMux()
	mux.Handle("GET /routines", http.HandlerFunc(h.ListRoutines))
	mux.Handle("GET /exercises", http.HandlerFunc(h.ListExercises))
	mux.Handle("GET /students", http.HandlerFunc(h.ListStudents))
	mux.Handle("POST /routines", ValidateName(http.HandlerFunc(h.CreateRoutine)))
	mux.Handle("POST /exercises", ValidateName(http.HandlerFunc(h.CreateExercise)))
	mux.Handle("POST /routines/{routineID}/exercises", ValidateAssignExercise(http.HandlerFunc(h.AssignExerciseToRoutine)))
	mux.Handle("POST /students/{studentID}/routines", ValidateAssignRoutine(http.HandlerFunc(h.AssignRoutineToStudent)))

	return auth.Authenticate(jwtSecret)(auth.RequireRole(auth.RoleTeacher)(mux))
}
