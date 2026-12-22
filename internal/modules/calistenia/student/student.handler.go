package student

import (
	"context"
	"log"
	"net/http"

	response "github.com/jhonny-berdeja/calistenia-api/internal/common/helpers"
	"github.com/jhonny-berdeja/calistenia-api/internal/modules/auth"
)

type service interface {
	GetRoutines(ctx context.Context, userID int64) ([]RoutineResponse, error)
}

type Handler struct {
	svc service
}

func NewHandler(svc service) *Handler {
	return &Handler{svc: svc}
}

// GetRoutines godoc
// @Summary      List my routines
// @Description  Returns the routines assigned to the authenticated student, each with its exercises.
// @Tags         student
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  response.Response{data=[]student.RoutineResponse}
// @Failure      401  {object}  response.Response  "Missing or invalid token"
// @Failure      403  {object}  response.Response  "The user is not a student"
// @Failure      500  {object}  response.Response
// @Router       /calistenia/student/routines [get]
func (h *Handler) GetRoutines(w http.ResponseWriter, r *http.Request) {
	principal, _ := auth.PrincipalFromContext(r.Context())

	routines, getErr := h.svc.GetRoutines(r.Context(), principal.UserID)
	if getErr != nil {
		log.Printf("get routines: %v", getErr)
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, "routines found", routines)
}
